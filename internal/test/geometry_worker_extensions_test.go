//go:build !windows

package test

import (
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mxschmitt/playwright-go"
)

func TestPlaywrightGeometryAndWorkerRedirects(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") != "" || os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("browser integration tests disabled")
	}
	startPlaywright(t)
	pw := setupPlaywright(t)
	t.Cleanup(func() { _ = pw.Stop() })
	for _, algorithm := range []string{"fast", "preact", "metarefresh"} {
		t.Run(algorithm, func(t *testing.T) {
			policyName := browserExtensionPolicy(t, []string{"svg-answer", "worker-handshake"})
			policy, err := os.ReadFile(policyName)
			if err != nil {
				t.Fatal(err)
			}
			policy = []byte(strings.Replace(string(policy), "algorithm: fast", "algorithm: "+algorithm, 1))
			if err := os.WriteFile(policyName, policy, 0600); err != nil {
				t.Fatal(err)
			}
			var helperDelayed atomic.Bool
			serverURL := spawnAnubisWithPolicy(t, policyName, "", "", func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.Contains(r.URL.Path, "/ext/worker-handshake/") && strings.HasSuffix(r.URL.Path, "/helper.js") {
						helperDelayed.Store(true)
						//nosleep:bypass Make worker loading outlast even the native metarefresh delay.
						time.Sleep(2500 * time.Millisecond)
					}
					next.ServeHTTP(w, r)
				})
			})
			for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
				t.Run(typ.Name(), func(t *testing.T) {
					helperDelayed.Store(false)
					browser, err := typ.Connect(buildBrowserConnect(typ.Name()))
					if err != nil {
						t.Fatal(err)
					}
					defer browser.Close()
					ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
						ExtraHttpHeaders:  map[string]string{"X-Real-IP": placeholderIP},
						UserAgent:         playwright.String(testCases[0].userAgent),
						DeviceScaleFactor: playwright.Float(2),
						Viewport:          &playwright.Size{Width: 731, Height: 487},
					})
					if err != nil {
						t.Fatal(err)
					}
					defer ctx.Close()
					if err := ctx.AddInitScript(playwright.Script{Content: playwright.String(extensionWorkerLimit + `
document.addEventListener("DOMContentLoaded", function () { document.body.style.transform = "scale(0.75)"; });`)}); err != nil {
						t.Fatal(err)
					}
					page, err := ctx.NewPage()
					if err != nil {
						t.Fatal(err)
					}
					if _, err := page.Goto(serverURL); err != nil {
						t.Fatal(err)
					}
					if err := page.Locator("#anubis-test").WaitFor(playwright.LocatorWaitForOptions{
						Timeout: playwright.Float(float64(challengeSolveTimeout.Milliseconds())),
					}); err != nil {
						t.Fatal(pwFail(t, page, "extensions did not complete with scaled SVG and delayed helper: %v", err))
					}
					if !helperDelayed.Load() {
						t.Fatal("worker helper delay was not exercised")
					}
				})
			}
		})
	}
}
