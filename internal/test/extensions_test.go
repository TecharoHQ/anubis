//go:build !windows

package test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/mxschmitt/playwright-go"
)

// Keep extension tests independent of host CPU count and worker startup pressure.
const extensionWorkerLimit = `Object.defineProperty(navigator, "hardwareConcurrency", {get: () => 2});`

func browserExtensionPolicy(t *testing.T, extensions []string) string {
	t.Helper()
	var policy strings.Builder
	policy.WriteString("bots:\n  - name: everyone\n    user_agent_regex: .\n    action: CHALLENGE\n    challenge:\n      algorithm: fast\n      difficulty: 1\n      extensions:\n")
	for _, name := range extensions {
		fmt.Fprintf(&policy, "        - %s\n", name)
	}
	policy.WriteString("dnsbl: false\n")
	name := filepath.Join(t.TempDir(), "policy.yaml")
	if err := os.WriteFile(name, []byte(policy.String()), 0600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestPlaywrightMetarefreshExtensionWait(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") != "" || os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("browser integration tests disabled")
	}
	startPlaywright(t)
	pw := setupPlaywright(t)
	t.Cleanup(func() { _ = pw.Stop() })
	policyName := browserExtensionPolicy(t, []string{"css-image", "image-answer", "module-chain"})
	policy, err := os.ReadFile(policyName)
	if err != nil {
		t.Fatal(err)
	}
	policy = []byte(strings.Replace(string(policy), "algorithm: fast", "algorithm: metarefresh", 1))
	if err := os.WriteFile(policyName, policy, 0600); err != nil {
		t.Fatal(err)
	}
	serverURL := spawnAnubisWithPolicy(t, policyName, "", "")
	for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
		t.Run(typ.Name(), func(t *testing.T) {
			browser, err := typ.Connect(buildBrowserConnect(typ.Name()))
			if err != nil {
				t.Fatal(err)
			}
			defer browser.Close()
			ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
				ExtraHttpHeaders: map[string]string{"X-Real-IP": placeholderIP},
				UserAgent:        playwright.String(testCases[0].userAgent),
			})
			if err != nil {
				t.Fatal(err)
			}
			defer ctx.Close()
			page, err := ctx.NewPage()
			if err != nil {
				t.Fatal(err)
			}
			if err := page.Route("**/ext/module-chain/**/dependency.mjs", func(route playwright.Route) {
				// Simulate a resource arriving after the native two-second refresh.
				//nosleep:bypass Deliberately test a resource slower than native refresh.
				time.Sleep(2500 * time.Millisecond)
				_ = route.Continue()
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := page.Goto(serverURL); err != nil {
				t.Fatal(err)
			}
			if err := page.Locator("#anubis-test").WaitFor(playwright.LocatorWaitForOptions{
				Timeout: playwright.Float(float64(challengeSolveTimeout.Milliseconds())),
			}); err != nil {
				t.Fatal(pwFail(t, page, "metarefresh did not wait for extension: %v", err))
			}
		})
	}
}

func TestPlaywrightChallengeExtensions(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") != "" || os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("browser integration tests disabled")
	}
	startPlaywright(t)
	pw := setupPlaywright(t)
	t.Cleanup(func() { _ = pw.Stop() })
	previousPrefix := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previousPrefix })
	all := []string{"css-image", "image-answer", "module-chain", "svg-answer", "worker-handshake"}
	for _, tc := range []struct {
		name       string
		extensions []string
		prefix     string
	}{
		{name: "css-image", extensions: []string{"css-image"}},
		{name: "image-answer", extensions: []string{"image-answer"}},
		{name: "module-chain", extensions: []string{"module-chain"}},
		{name: "svg-answer", extensions: []string{"svg-answer"}},
		{name: "worker-handshake", extensions: []string{"worker-handshake"}},
		{name: "combined", extensions: all},
		{name: "with-css-load", extensions: append(append([]string{}, all...), "css-load")},
		{name: "base-prefix", extensions: all, prefix: "/extension-test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			serverURL := spawnAnubisWithPolicy(t, browserExtensionPolicy(t, tc.extensions), tc.prefix, "")
			for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
				t.Run(typ.Name(), func(t *testing.T) {
					mustSolveChallenge(t, typ, serverURL+tc.prefix+"/", extensionWorkerLimit)
				})
			}
		})
	}

	for _, tc := range []struct {
		name     string
		pattern  string
		init     string
		badImage bool
		script   string
		svgExtra string
	}{
		{name: "blocked-css", pattern: "**/ext/css-image/**/style.css"},
		{name: "blocked-css-image", pattern: "**/static/img/css-image/**"},
		{name: "blocked-answer-image", pattern: "**/static/img/image-answer/**"},
		{name: "blocked-dependency", pattern: "**/ext/module-chain/**/dependency.mjs"},
		{name: "blocked-svg", pattern: "**/ext/svg-answer/**/scene.svg"},
		{name: "blocked-handshake-worker", pattern: "**/ext/worker-handshake/**/worker.js"},
		{name: "blocked-handshake-helper", pattern: "**/ext/worker-handshake/**/helper.js"},
		{name: "invalid-svg", pattern: "**/ext/svg-answer/**/scene.svg", badImage: true},
		{name: "invalid-css-image", pattern: "**/static/img/css-image/**", badImage: true},
		{name: "invalid-answer-image", pattern: "**/static/img/image-answer/**", badImage: true},
		{name: "blocked-canvas", init: `CanvasRenderingContext2D.prototype.getImageData = function () { throw new Error("canvas blocked"); };`},
		{name: "modified-canvas", init: `const read = CanvasRenderingContext2D.prototype.getImageData; CanvasRenderingContext2D.prototype.getImageData = function (...args) { const image = read.apply(this, args); image.data[0] = 127; return image; };`},
		{name: "blocked-svg-geometry", init: `SVGGraphicsElement.prototype.getBBox = function () { throw new Error("SVG geometry blocked"); };`},
		{name: "modified-svg-geometry", init: `const bounds = SVGGraphicsElement.prototype.getBBox; SVGGraphicsElement.prototype.getBBox = function () { const box = bounds.call(this); box.width += 1; return box; };`},
		{name: "wrong-worker-nonce", pattern: "**/ext/worker-handshake/**/worker.js", script: `self.onmessage = function () { self.postMessage({nonce: "wrong", answer: "wrong"}); };`},
		{name: "wrong-worker-answer", pattern: "**/ext/worker-handshake/**/worker.js", script: `self.onmessage = function (event) { self.postMessage({nonce: event.data.nonce, answer: "00000000000000000000000000000000:" + event.data.nonce}); };`},
		{name: "unknown-svg-element", pattern: "**/ext/svg-answer/**/scene.svg", svgExtra: "<constructor/>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var helperBlocked atomic.Bool
			var middlewares []func(http.Handler) http.Handler
			if tc.name == "blocked-handshake-helper" {
				middlewares = append(middlewares, func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if strings.Contains(r.URL.Path, "/ext/worker-handshake/") && strings.HasSuffix(r.URL.Path, "/helper.js") {
							helperBlocked.Store(true)
							http.Error(w, "helper unavailable", http.StatusServiceUnavailable)
							return
						}
						next.ServeHTTP(w, r)
					})
				})
			}
			serverURL := spawnAnubisWithPolicy(t, browserExtensionPolicy(t, all), "", "", middlewares...)
			for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
				t.Run(typ.Name(), func(t *testing.T) {
					helperBlocked.Store(false)
					browser, err := typ.Connect(buildBrowserConnect(typ.Name()))
					if err != nil {
						t.Fatal(err)
					}
					defer browser.Close()
					ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
						ExtraHttpHeaders: map[string]string{"X-Real-IP": placeholderIP},
						UserAgent:        playwright.String(testCases[0].userAgent),
					})
					if err != nil {
						t.Fatal(err)
					}
					defer ctx.Close()
					if err := ctx.AddInitScript(playwright.Script{Content: playwright.String(extensionWorkerLimit)}); err != nil {
						t.Fatal(err)
					}
					if tc.init != "" {
						if err := ctx.AddInitScript(playwright.Script{Content: playwright.String(tc.init)}); err != nil {
							t.Fatal(err)
						}
					}
					page, err := ctx.NewPage()
					if err != nil {
						t.Fatal(err)
					}
					var intercepted atomic.Bool
					if tc.pattern != "" && tc.name != "blocked-handshake-helper" {
						if err := ctx.Route(tc.pattern, func(route playwright.Route) {
							intercepted.Store(true)
							if tc.svgExtra != "" {
								original, err := route.Fetch()
								if err != nil {
									t.Errorf("could not fetch SVG: %v", err)
									_ = route.Abort()
									return
								}
								body, err := original.Text()
								_ = original.Dispose()
								if err != nil {
									t.Errorf("could not read SVG: %v", err)
									_ = route.Abort()
									return
								}
								at := strings.Index(body, ">") + 1
								body = body[:at] + tc.svgExtra + body[at:]
								_ = route.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(200), ContentType: playwright.String("image/svg+xml"), Body: body})
							} else if tc.script != "" {
								_ = route.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(200), ContentType: playwright.String("text/javascript"), Body: tc.script})
							} else if tc.badImage {
								original, err := route.Fetch()
								if err != nil {
									t.Errorf("could not fetch image before corrupting it: %v", err)
									_ = route.Abort()
									return
								}
								_ = original.Dispose()
								_ = route.Fulfill(playwright.RouteFulfillOptions{Status: playwright.Int(200), ContentType: playwright.String("text/html"), Body: "<html>proxy error</html>"})
							} else {
								_ = route.Abort()
							}
						}); err != nil {
							t.Fatal(err)
						}
					}
					response, err := page.ExpectResponse(func(response playwright.Response) bool {
						return strings.Contains(response.URL(), "/api/pass-challenge")
					}, func() error {
						_, err := page.Goto(serverURL)
						return err
					}, playwright.PageExpectResponseOptions{Timeout: playwright.Float(float64(challengeSolveTimeout.Milliseconds()))})
					if err != nil {
						t.Fatal(pwFail(t, page, "challenge did not reach server validation: %v", err))
					}
					if tc.name == "blocked-handshake-helper" && !helperBlocked.Load() {
						t.Fatal("worker helper failure was not exercised")
					}
					if tc.pattern != "" && tc.name != "blocked-handshake-helper" && !intercepted.Load() {
						t.Fatal("expected extension resource was not intercepted")
					}
					if response.Status() != http.StatusForbidden {
						t.Fatalf("wanted 403, got %d", response.Status())
					}
					cookies, err := ctx.Cookies()
					if err != nil {
						t.Fatal(err)
					}
					authName := regexp.MustCompile("^" + regexp.QuoteMeta(anubis.CookieName) + "(?:-[a-f0-9]{8})?$")
					for _, cookie := range cookies {
						if authName.MatchString(cookie.Name) && cookie.Value != "" {
							t.Fatal("failed extension minted an authentication cookie")
						}
					}
				})
			}
		})
	}
}

func TestPlaywrightMetarefreshCSSWithoutScripts(t *testing.T) {
	if os.Getenv("SKIP_INTEGRATION") != "" || os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("browser integration tests disabled")
	}
	startPlaywright(t)
	pw := setupPlaywright(t)
	t.Cleanup(func() { _ = pw.Stop() })
	policyName := browserExtensionPolicy(t, []string{"css-load"})
	policy, err := os.ReadFile(policyName)
	if err != nil {
		t.Fatal(err)
	}
	policy = []byte(strings.Replace(string(policy), "algorithm: fast", "algorithm: metarefresh", 1))
	if err := os.WriteFile(policyName, policy, 0600); err != nil {
		t.Fatal(err)
	}
	serverURL := spawnAnubisWithPolicy(t, policyName, "", "script-src 'none'")
	for _, javascript := range []bool{false, true} {
		for _, typ := range []playwright.BrowserType{pw.Chromium, pw.Firefox, pw.WebKit} {
			t.Run(fmt.Sprintf("%s/javascript=%t", typ.Name(), javascript), func(t *testing.T) {
				browser, err := typ.Connect(buildBrowserConnect(typ.Name()))
				if err != nil {
					t.Fatal(err)
				}
				defer browser.Close()
				ctx, err := browser.NewContext(playwright.BrowserNewContextOptions{
					JavaScriptEnabled: playwright.Bool(javascript),
					ExtraHttpHeaders:  map[string]string{"X-Real-IP": placeholderIP},
					UserAgent:         playwright.String(testCases[0].userAgent),
				})
				if err != nil {
					t.Fatal(err)
				}
				defer ctx.Close()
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
					t.Fatal(pwFail(t, page, "native CSS extension fallback failed: %v", err))
				}
			})
		}
	}
}
