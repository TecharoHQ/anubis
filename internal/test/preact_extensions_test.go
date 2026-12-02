//go:build !windows

package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/mxschmitt/playwright-go"
)

func TestPlaywrightPreactWaitsForExtensions(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") != "" || os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("browser integration tests disabled")
	}
	startPlaywright(t)
	pw := setupPlaywright(t)
	t.Cleanup(func() { _ = pw.Stop() })
	previousPrefix := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previousPrefix })
	for _, withExtension := range []bool{false, true} {
		name := "without-extension"
		if withExtension {
			name = "delayed-module-chain"
		}
		t.Run(name, func(t *testing.T) {
			policy := "bots:\n  - name: everyone\n    user_agent_regex: .\n    action: CHALLENGE\n    challenge:\n      algorithm: preact\n      difficulty: 1\n"
			if withExtension {
				policy += "      extensions:\n        - module-chain\n"
			}
			policy += "dnsbl: false\n"
			policyFile := filepath.Join(t.TempDir(), "policy.yaml")
			if err := os.WriteFile(policyFile, []byte(policy), 0600); err != nil {
				t.Fatal(err)
			}
			serverURL := spawnAnubisWithPolicy(t, policyFile, "", "")
			for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
				t.Run(typ.Name(), func(t *testing.T) {
					browser, err := typ.Connect(buildBrowserConnect(typ.Name()))
					if err != nil {
						t.Fatal(err)
					}
					defer browser.Close()
					ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{ExtraHttpHeaders: map[string]string{"X-Real-IP": placeholderIP}, UserAgent: playwright.String(testCases[0].userAgent)})
					if err != nil {
						t.Fatal(err)
					}
					defer ctx.Close()
					page, err := ctx.NewPage()
					if err != nil {
						t.Fatal(err)
					}
					if withExtension {
						if err := page.Route("**/ext/module-chain/**/dependency.mjs", func(route playwright.Route) {
							//nosleep:bypass Deliberately make dependency loading outlast the low-difficulty challenge.
							time.Sleep(500 * time.Millisecond)
							_ = route.Continue()
						}); err != nil {
							t.Fatal(err)
						}
					}
					response, err := page.ExpectResponse(func(response playwright.Response) bool {
						return strings.Contains(response.URL(), "/api/pass-challenge")
					}, func() error { _, err := page.Goto(serverURL); return err }, playwright.PageExpectResponseOptions{Timeout: playwright.Float(float64(challengeSolveTimeout.Milliseconds()))})
					if err != nil {
						t.Fatal(pwFail(t, page, "preact did not redeem its challenge: %v", err))
					}
					if response.Status() != 302 {
						t.Fatalf("preact redemption failed: wanted 302, got %d", response.Status())
					}
					if err := page.Locator("#anubis-test").WaitFor(playwright.LocatorWaitForOptions{Timeout: playwright.Float(float64(challengeSolveTimeout.Milliseconds()))}); err != nil {
						t.Fatal(pwFail(t, page, "preact challenge did not complete: %v", err))
					}
				})
			}
		})
	}
}
