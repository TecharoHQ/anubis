package lib

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis/lib/policy/checker"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/data"
	"github.com/TecharoHQ/anubis/internal"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/geoip/geoiptest"
	"github.com/TecharoHQ/anubis/lib/policy"
	"github.com/TecharoHQ/anubis/lib/store"
)

// TLogWriter implements io.Writer by logging each line to t.Log.
type TLogWriter struct {
	t *testing.T
}

// NewTLogWriter returns an io.Writer that sends output to t.Log.
func NewTLogWriter(t *testing.T) io.Writer {
	return &TLogWriter{t: t}
}

// Write splits input on newlines and logs each line separately.
func (w *TLogWriter) Write(p []byte) (n int, err error) {
	lines := strings.SplitSeq(string(p), "\n")
	for line := range lines {
		if line != "" {
			w.t.Log(line)
		}
	}
	return len(p), nil
}

func loadPolicies(t *testing.T, fname string, difficulty int) *policy.ParsedConfig {
	t.Helper()

	ctx := geoiptest.WithMockGeoIP(t)

	if fname == "" {
		fname = "./testdata/test_config.yaml"
	}

	t.Logf("loading policy file: %s", fname)

	anubisPolicy, err := LoadPoliciesOrDefault(ctx, fname, difficulty, "info", false)
	if err != nil {
		t.Fatal(err)
	}

	return anubisPolicy
}

func spawnAnubis(t *testing.T, opts Options) *Server {
	t.Helper()

	if opts.Policy == nil {
		opts.Policy = loadPolicies(t, "", 4)
	}

	s, err := New(opts)
	if err != nil {
		t.Fatalf("can't construct libanubis.Server: %v", err)
	}

	s.logger = slog.New(slog.NewJSONHandler(&TLogWriter{t: t}, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	}))

	return s
}

type challengeResp struct {
	ID        string `json:"id"`
	Challenge string `json:"challenge"`
}

func makeChallenge(t *testing.T, ts *httptest.Server, cli *http.Client) challengeResp {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, ts.URL+"/.within.website/x/cmd/anubis/api/make-challenge", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}

	q := req.URL.Query()
	q.Set("redir", "/")
	req.URL.RawQuery = q.Encode()

	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("can't request challenge: %v", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	var chall challengeResp
	if err := json.NewDecoder(resp.Body).Decode(&chall); err != nil {
		t.Fatalf("can't read challenge response body: %v", err)
	}

	return chall
}

func handleChallengeZeroDifficulty(t *testing.T, ts *httptest.Server, cli *http.Client, chall challengeResp) *http.Response {
	t.Helper()

	t.Logf("%#v", chall)

	nonce := 0
	elapsedTime := 420
	redir := "/"
	calculated := ""
	calcString := fmt.Sprintf("%s%d", chall.Challenge, nonce)
	calculated = internal.SHA256sum(calcString)

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}

	q := req.URL.Query()
	q.Set("response", calculated)
	q.Set("nonce", fmt.Sprint(nonce))
	q.Set("redir", redir)
	q.Set("elapsedTime", fmt.Sprint(elapsedTime))
	q.Set("id", chall.ID)
	req.URL.RawQuery = q.Encode()

	t.Log(q.Encode())

	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("can't do request: %v", err)
	}

	return resp
}

func handleChallengeInvalidProof(t *testing.T, ts *httptest.Server, cli *http.Client, chall challengeResp) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}

	q := req.URL.Query()
	q.Set("response", strings.Repeat("f", 64)) // "hash" that never starts with the nonce
	q.Set("nonce", "0")
	q.Set("redir", "/")
	q.Set("elapsedTime", "0")
	q.Set("id", chall.ID)
	req.URL.RawQuery = q.Encode()

	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("can't do request: %v", err)
	}

	return resp
}

type loggingCookieJar struct {
	t       *testing.T
	cookies map[string][]*http.Cookie
	lock    sync.Mutex
}

func (lcj *loggingCookieJar) Cookies(u *url.URL) []*http.Cookie {
	lcj.lock.Lock()
	defer lcj.lock.Unlock()

	// XXX(Xe): This is not RFC compliant in the slightest.
	result, ok := lcj.cookies[u.Host]
	if !ok {
		return nil
	}

	lcj.t.Logf("requested cookies for %s", u)

	for _, ckie := range result {
		lcj.t.Logf("get cookie: <- %s", ckie)
	}

	return result
}

func (lcj *loggingCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	lcj.lock.Lock()
	defer lcj.lock.Unlock()

	for _, ckie := range cookies {
		lcj.t.Logf("set cookie: %s -> %s", u, ckie)
	}

	// XXX(Xe): This is not RFC compliant in the slightest.
	lcj.cookies[u.Host] = append(lcj.cookies[u.Host], cookies...)
}

type userAgentRoundTripper struct {
	rt http.RoundTripper
}

func (u *userAgentRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	// Only set if not already present
	req = req.Clone(req.Context()) // avoid mutating original request
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Accept-Encoding", "gzip")
	return u.rt.RoundTrip(req)
}

func httpClient(t *testing.T) *http.Client {
	t.Helper()

	cli := &http.Client{
		Jar: &loggingCookieJar{t: t, cookies: map[string][]*http.Cookie{}},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &userAgentRoundTripper{
			rt: http.DefaultTransport,
		},
	}

	return cli
}

func TestLoadPolicies(t *testing.T) {
	for _, fname := range []string{"botPolicies.yaml"} {
		t.Run(fname, func(t *testing.T) {
			fin, err := data.BotPolicies.Open(fname)
			if err != nil {
				t.Fatal(err)
			}
			defer fin.Close() //nolint:errcheck

			if _, err := policy.ParseConfig(t.Context(), fin, fname, 4, "info", false); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Regression test for CVE-2025-24369
func TestCVE2025_24369(t *testing.T) {
	pol := loadPolicies(t, "", anubis.DefaultDifficulty)

	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: pol,
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	defer ts.Close()

	cli := httpClient(t)
	chall := makeChallenge(t, ts, cli)
	resp := handleChallengeInvalidProof(t, ts, cli, chall)

	if resp.StatusCode == http.StatusFound {
		t.Log("Regression on CVE-2025-24369")
		t.Errorf("wanted HTTP status %d, got: %d", http.StatusForbidden, resp.StatusCode)
	}
}

func TestCookieSettings(t *testing.T) {
	const cookieDomain = "127.0.0.1"

	testCases := []struct {
		name         string
		partitioned  bool
		secure       bool
		httpOnly     bool
		sameSite     http.SameSite
		wantSameSite http.SameSite
		expiration   time.Duration
	}{
		{
			name:         "secure samesite none is preserved",
			partitioned:  true,
			secure:       true,
			httpOnly:     false,
			sameSite:     http.SameSiteNoneMode,
			wantSameSite: http.SameSiteNoneMode,
			expiration:   anubis.CookieDefaultExpirationTime,
		},
		{
			name:         "secure samesite none with httponly is preserved",
			partitioned:  true,
			secure:       true,
			httpOnly:     true,
			sameSite:     http.SameSiteNoneMode,
			wantSameSite: http.SameSiteNoneMode,
			expiration:   anubis.CookieDefaultExpirationTime,
		},
		{
			name:         "insecure samesite none downgrades to lax",
			partitioned:  true,
			secure:       false,
			httpOnly:     false,
			sameSite:     http.SameSiteNoneMode,
			wantSameSite: http.SameSiteLaxMode,
			expiration:   anubis.CookieDefaultExpirationTime,
		},
		{
			name:         "insecure samesite lax with httponly is preserved",
			partitioned:  false,
			secure:       false,
			httpOnly:     true,
			sameSite:     http.SameSiteLaxMode,
			wantSameSite: http.SameSiteLaxMode,
			expiration:   anubis.CookieDefaultExpirationTime,
		},
		{
			name:         "custom expiration is honored",
			partitioned:  false,
			secure:       true,
			httpOnly:     false,
			sameSite:     http.SameSiteLaxMode,
			wantSameSite: http.SameSiteLaxMode,
			expiration:   10 * time.Minute,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// load per subtest: New() mutates the policy (appends the
			// honeypot bot), so sharing one instance leaks state across cases
			pol := loadPolicies(t, "testdata/zero_difficulty.yaml", 0)

			srv := spawnAnubis(t, Options{
				Next:   http.NewServeMux(),
				Policy: pol,

				CookieDomain:      cookieDomain,
				CookiePartitioned: tc.partitioned,
				CookieSecure:      tc.secure,
				CookieHttpOnly:    tc.httpOnly,
				CookieSameSite:    tc.sameSite,
				CookieExpiration:  tc.expiration,
			})

			ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
			defer ts.Close()

			cli := httpClient(t)
			chall := makeChallenge(t, ts, cli)

			resp := handleChallengeZeroDifficulty(t, ts, cli, chall)

			if resp.StatusCode != http.StatusFound {
				_ = resp.Write(os.Stderr) // if this fails we have bigger problems
				t.Errorf("wanted %d, got: %d", http.StatusFound, resp.StatusCode)
			}

			wantCookieName := srv.cookieName(anubis.CookieName)

			var ckie *http.Cookie
			for _, cookie := range resp.Cookies() {
				t.Logf("%#v", cookie)
				if cookie.Name == wantCookieName {
					ckie = cookie
					break
				}
			}
			if ckie == nil {
				t.Errorf("Cookie %q not found", wantCookieName)
				return
			}

			if ckie.Domain != cookieDomain {
				t.Errorf("cookie domain is wrong, wanted %s, got: %s", cookieDomain, ckie.Domain)
			}
			if ckie.Partitioned != tc.partitioned {
				t.Errorf("wanted partitioned flag %v, got: %v", tc.partitioned, ckie.Partitioned)
			}
			if ckie.HttpOnly != tc.httpOnly {
				t.Errorf("wanted httponly flag %v, got: %v", tc.httpOnly, ckie.HttpOnly)
			}
			if ckie.Secure != tc.secure {
				t.Errorf("wanted secure flag %v, got: %v", tc.secure, ckie.Secure)
			}
			if ckie.SameSite != tc.wantSameSite {
				t.Errorf("wanted same site option %v, got: %v", tc.wantSameSite, ckie.SameSite)
			}
			if got := time.Until(ckie.Expires); (got - tc.expiration).Abs() > time.Minute {
				t.Errorf("cookie expiry is wrong, wanted ~%s remaining, got: %s", tc.expiration, got)
			}
			if got := time.Duration(ckie.MaxAge) * time.Second; got != tc.expiration {
				t.Errorf("cookie max age is wrong, wanted %s, got: %s", tc.expiration, got)
			}
		})
	}
}

// Regression test for https://github.com/TecharoHQ/anubis/issues/1314
//
// A request without an Anubis cookie must not answer with a Set-Cookie that
// clears it. Browsers issue subresource requests in parallel with the
// challenge, so such a response can land after pass-challenge has already
// issued a valid cookie and would delete it. A request that does carry a
// cookie Anubis rejects must still have it cleared.
func TestChallengeDoesNotClearAbsentCookie(t *testing.T) {
	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: loadPolicies(t, "testdata/zero_difficulty.yaml", 0),
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	t.Cleanup(ts.Close)

	cookieName := srv.cookieName(anubis.CookieName)

	for _, tc := range []struct {
		name      string
		cookie    *http.Cookie
		wantClear bool
	}{
		{
			name:      "absent cookie is left alone",
			cookie:    nil,
			wantClear: false,
		},
		{
			name:      "unparseable token is cleared",
			cookie:    &http.Cookie{Name: cookieName, Value: "not-a-jwt"},
			wantClear: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
			if err != nil {
				t.Fatalf("can't make request: %v", err)
			}

			if tc.cookie != nil {
				req.AddCookie(tc.cookie)
			}

			resp, err := httpClient(t).Do(req)
			if err != nil {
				t.Fatalf("can't do request: %v", err)
			}
			t.Cleanup(func() { resp.Body.Close() }) //nolint:errcheck

			if resp.StatusCode != http.StatusOK {
				t.Errorf("wanted the challenge page with status %d, got: %d", http.StatusOK, resp.StatusCode)
			}

			var cleared bool
			for _, ckie := range resp.Cookies() {
				t.Logf("%#v", ckie)
				if ckie.Name == cookieName && ckie.MaxAge < 0 {
					cleared = true
				}
			}

			if cleared != tc.wantClear {
				t.Errorf("wanted cookie %q cleared: %v, got: %v", cookieName, tc.wantClear, cleared)
			}
		})
	}
}

func TestCheckDefaultDifficultyMatchesPolicy(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK") //nolint:errcheck
	})

	for i := 1; i < 10; i++ {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			anubisPolicy := loadPolicies(t, "testdata/test_config_no_thresholds.yaml", i)

			s, err := New(Options{
				Next:           h,
				Policy:         anubisPolicy,
				ServeRobotsTXT: true,
			})
			if err != nil {
				t.Fatalf("can't construct libanubis.Server: %v", err)
			}

			req, err := http.NewRequest(http.MethodGet, "/", nil)
			if err != nil {
				t.Fatal(err)
			}

			req.Header.Add("X-Real-IP", "127.0.0.1")

			meta, err := checker.MetadataFromRequest(req)
			if err != nil {
				t.Fatalf("creating metadata from request failed: %v", err)
			}

			cr, bot, err := s.check(meta, s.logger)
			if err != nil {
				t.Fatal(err)
			}

			t.Log(cr.Name)

			if bot.Challenge.Difficulty != i {
				t.Errorf("Challenge.Difficulty is wrong, wanted %d, got: %d", i, bot.Challenge.Difficulty)
			}
		})
	}
}

func TestBasePrefix(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK") //nolint:errcheck
	})

	testCases := []struct {
		name       string
		basePrefix string
		path       string
		expected   string
	}{
		{
			name:       "no prefix",
			basePrefix: "",
			path:       "/.within.website/x/cmd/anubis/api/make-challenge",
			expected:   "/.within.website/x/cmd/anubis/api/make-challenge",
		},
		{
			name:       "with prefix",
			basePrefix: "/myapp",
			path:       "/myapp/.within.website/x/cmd/anubis/api/make-challenge",
			expected:   "/myapp/.within.website/x/cmd/anubis/api/make-challenge",
		},
		{
			name:       "with prefix and trailing slash",
			basePrefix: "/myapp/",
			path:       "/myapp/.within.website/x/cmd/anubis/api/make-challenge",
			expected:   "/myapp/.within.website/x/cmd/anubis/api/make-challenge",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset the global BasePrefix before each test
			anubis.BasePrefix = ""

			pol := loadPolicies(t, "", 4)

			srv := spawnAnubis(t, Options{
				Next:       h,
				Policy:     pol,
				BasePrefix: tc.basePrefix,
			})

			ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
			defer ts.Close()

			cli := httpClient(t)

			req, err := http.NewRequest(http.MethodPost, ts.URL+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			q := req.URL.Query()
			redir := tc.basePrefix
			if tc.basePrefix == "" {
				redir = "/"
			}
			q.Set("redir", redir)
			req.URL.RawQuery = q.Encode()

			t.Log(req.URL.String())

			// Test API endpoint with prefix
			resp, err := cli.Do(req)
			if err != nil {
				t.Fatalf("can't request challenge: %v", err)
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					t.Fatal(err)
				}
			}()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("expected status code %d, got: %d", http.StatusOK, resp.StatusCode)
			}

			data, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("can't read body: %v", err)
			}

			t.Log(string(data))

			var chall challengeResp
			if err := json.NewDecoder(bytes.NewBuffer(data)).Decode(&chall); err != nil {
				t.Fatalf("can't read challenge response body: %v", err)
			}

			if chall.Challenge == "" {
				t.Errorf("expected non-empty challenge")
			}

			// Test cookie path when passing challenge
			// Find a nonce that produces a hash with the required number of leading zeros
			nonce := 0
			var calculated string
			for {
				calcString := fmt.Sprintf("%s%d", chall.Challenge, nonce)
				calculated = internal.SHA256sum(calcString)
				if strings.HasPrefix(calculated, strings.Repeat("0", pol.DefaultDifficulty)) {
					break
				}
				nonce++
			}
			elapsedTime := 420
			redir = "/"

			cli.CheckRedirect = func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			}

			// Construct the correct path for pass-challenge
			passChallengePath := tc.path
			passChallengePath = passChallengePath[:strings.LastIndex(passChallengePath, "/")+1] + "pass-challenge"

			req, err = http.NewRequest(http.MethodGet, ts.URL+passChallengePath, nil)
			if err != nil {
				t.Fatalf("can't make request: %v", err)
			}

			for _, ckie := range resp.Cookies() {
				req.AddCookie(ckie)
			}

			q = req.URL.Query()
			q.Set("response", calculated)
			q.Set("nonce", fmt.Sprint(nonce))
			q.Set("redir", redir)
			q.Set("elapsedTime", fmt.Sprint(elapsedTime))
			q.Set("id", chall.ID)
			req.URL.RawQuery = q.Encode()

			t.Log(req.URL.String())

			resp, err = cli.Do(req)
			if err != nil {
				t.Fatalf("can't do challenge passing: %v", err)
			}

			if resp.StatusCode != http.StatusFound {
				t.Errorf("wanted %d, got: %d", http.StatusFound, resp.StatusCode)
			}

			// Check cookie path
			wantCookieName := srv.cookieName(anubis.CookieName)

			var ckie *http.Cookie
			for _, cookie := range resp.Cookies() {
				if cookie.Name == wantCookieName {
					ckie = cookie
					break
				}
			}
			if ckie == nil {
				t.Errorf("Cookie %q not found", wantCookieName)
				return
			}

			expectedPath := "/"
			if tc.basePrefix != "" {
				expectedPath = strings.TrimSuffix(tc.basePrefix, "/") + "/"
			}

			if ckie.Path != expectedPath {
				t.Errorf("cookie path is wrong, wanted %s, got: %s", expectedPath, ckie.Path)
			}
		})
	}
}

func TestCustomStatusCodes(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Log(r.UserAgent())
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK") //nolint:errcheck
	})

	statusMap := map[string]int{
		"ALLOW":     200,
		"CHALLENGE": 401,
		"DENY":      403,
	}

	pol := loadPolicies(t, "./testdata/aggressive_403.yaml", 4)

	srv := spawnAnubis(t, Options{
		Next:   h,
		Policy: pol,
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	defer ts.Close()

	for userAgent, statusCode := range statusMap {
		t.Run(userAgent, func(t *testing.T) {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, ts.URL, nil)
			if err != nil {
				t.Fatal(err)
			}

			req.Header.Set("User-Agent", userAgent)

			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}

			if resp.StatusCode != statusCode {
				t.Errorf("wanted status code %d but got: %d", statusCode, resp.StatusCode)
			}
		})
	}
}

func TestNonGzipClientGetsDenyStatus(t *testing.T) {
	pol := loadPolicies(t, "testdata/aggressive_403.yaml", 0)

	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: pol,
	})

	var logs bytes.Buffer
	srv.logger = slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))

	const requests = 4096

	var challenged, denied int

	for i := 0; i < requests; i++ {
		req := httptest.NewRequest("GET", "http://example.com/", nil)
		req.Header.Set("X-Real-IP", "127.0.0.1")
		req.Header.Set("User-Agent", "CHALLENGE")
		req.Header.Set("Accept-Encoding", "br")

		w := httptest.NewRecorder()
		srv.maybeReverseProxyOrPage(w, req)

		switch w.Code {
		case pol.StatusCodes.Challenge:
			challenged++
		case pol.StatusCodes.Deny:
			denied++
		default:
			t.Fatalf("request %d: got status %d, wanted %d (challenge) or %d (deny)", i, w.Code, pol.StatusCodes.Challenge, pol.StatusCodes.Deny)
		}
	}

	t.Logf("%d of %d requests were challenged, %d were rejected", challenged, requests, denied)

	if denied == 0 {
		t.Fatalf("no request out of %d was rejected, the one in 64 gzip check never fired", requests)
	}

	const rejectionMessage = "client was given a challenge but does not in fact support gzip compression"

	var logged int

	for _, line := range strings.Split(logs.String(), "\n") {
		if !strings.Contains(line, rejectionMessage) {
			continue
		}

		logged++

		var record struct {
			Level string `json:"level"`
		}

		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("can't parse log line %q: %v", line, err)
		}

		if record.Level != slog.LevelInfo.String() {
			t.Errorf("rejection was logged at %s, wanted %s", record.Level, slog.LevelInfo)
		}
	}

	if logged != denied {
		t.Errorf("%d requests were rejected but %d rejections were logged", denied, logged)
	}
}

func assertHeaderValues(t *testing.T, header http.Header, name string, want ...string) {
	t.Helper()

	got := header.Values(name)
	if len(got) != len(want) {
		t.Fatalf("header %s has values %q, wanted %q", name, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("header %s has values %q, wanted %q", name, got, want)
		}
	}
}

func TestDownstreamAnubisHeadersAreAuthoritative(t *testing.T) {
	const attackerValue = "attacker-controlled"

	t.Run("explicit allow", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			spoof bool
		}{
			{name: "ordinary request"},
			{name: "spoofed headers", spoof: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var forwarded http.Header
				srv := spawnAnubis(t, Options{
					Next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						forwarded = r.Header.Clone()
						w.WriteHeader(http.StatusNoContent)
					}),
					Policy: loadPolicies(t, "testdata/permissive.yaml", 4),
				})

				req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
				req.Header.Set("X-Real-IP", "127.0.0.1")
				if tc.spoof {
					req.Header["X-Anubis-Rule"] = []string{attackerValue, "second-attacker-value"}
					req.Header["X-Anubis-Action"] = []string{attackerValue, "second-attacker-value"}
					req.Header["X-Anubis-Status"] = []string{attackerValue, "second-attacker-value"}
					req.Header.Set("Connection", "keep-alive, x-anubis-rule, X-Anubis-Status")
				}

				meta, err := checker.MetadataFromRequest(req)
				if err != nil {
					// Always fail
					t.Fatalf("MetadataFromRequest failed, err=%v", err)
				}

				cr, _, err := srv.check(meta, srv.logger)
				if err != nil {
					t.Fatal(err)
				}

				rr := httptest.NewRecorder()
				srv.maybeReverseProxyOrPage(rr, req)

				if forwarded == nil {
					t.Fatal("request was not forwarded")
				}
				assertHeaderValues(t, forwarded, "X-Anubis-Rule", cr.Name)
				assertHeaderValues(t, forwarded, "X-Anubis-Action", string(cr.Rule))
				assertHeaderValues(t, forwarded, "X-Anubis-Status")
				if tc.spoof {
					assertHeaderValues(t, forwarded, "Connection", "keep-alive")
				}
			})
		}
	})
}

func TestCloudflareWorkersRule(t *testing.T) {
	for _, variant := range []string{"cel", "header"} {
		t.Run(variant, func(t *testing.T) {
			pol := loadPolicies(t, "./testdata/cloudflare-workers-"+variant+".yaml", 0)

			h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintln(w, "OK") //nolint:errcheck
			})

			s, err := New(Options{
				Next:           h,
				Policy:         pol,
				ServeRobotsTXT: true,
			})
			if err != nil {
				t.Fatalf("can't construct libanubis.Server: %v", err)
			}

			t.Run("with-cf-worker-header", func(t *testing.T) {
				req, err := http.NewRequest(http.MethodGet, "/", nil)
				if err != nil {
					t.Fatal(err)
				}

				req.Header.Add("X-Real-IP", "127.0.0.1")
				req.Header.Add("Cf-Worker", "true")

				meta, err := checker.MetadataFromRequest(req)
				if err != nil {
					t.Fatalf("creating metadata from request failed: %v", err)
				}

				cr, _, err := s.check(meta, s.logger)
				if err != nil {
					t.Fatal(err)
				}

				if cr.Rule != config.RuleDeny {
					t.Errorf("rule is wrong, wanted %s, got: %s", config.RuleDeny, cr.Rule)
				}
			})

			t.Run("no-cf-worker-header", func(t *testing.T) {
				req, err := http.NewRequest(http.MethodGet, "/", nil)
				if err != nil {
					t.Fatal(err)
				}

				req.Header.Add("X-Real-IP", "127.0.0.1")

				meta, err := checker.MetadataFromRequest(req)
				if err != nil {
					t.Fatalf("creating metadata from request failed: %v", err)
				}

				cr, _, err := s.check(meta, s.logger)
				if err != nil {
					t.Fatal(err)
				}

				if cr.Rule != config.RuleAllow {
					t.Errorf("rule is wrong, wanted %s, got: %s", config.RuleAllow, cr.Rule)
				}
			})
		})
	}
}

func TestRuleChange(t *testing.T) {
	pol := loadPolicies(t, "testdata/rule_change.yaml", 0)
	ckieExpiration := 10 * time.Minute

	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: pol,

		CookieDomain:     "127.0.0.1",
		CookieExpiration: ckieExpiration,
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	defer ts.Close()

	cli := httpClient(t)

	chall := makeChallenge(t, ts, cli)
	resp := handleChallengeZeroDifficulty(t, ts, cli, chall)

	if resp.StatusCode != http.StatusFound {
		_ = resp.Write(os.Stderr) // if stderr fails, there are bigger problems
		t.Errorf("wanted %d, got: %d", http.StatusFound, resp.StatusCode)
	}
}

func TestStripBasePrefixFromRequest(t *testing.T) {
	testCases := []struct {
		name            string
		basePrefix      string
		requestPath     string
		expectedPath    string
		stripBasePrefix bool
	}{
		{
			name:            "strip disabled - no change",
			basePrefix:      "/foo",
			stripBasePrefix: false,
			requestPath:     "/foo/bar",
			expectedPath:    "/foo/bar",
		},
		{
			name:            "strip enabled - removes prefix",
			basePrefix:      "/foo",
			stripBasePrefix: true,
			requestPath:     "/foo/bar",
			expectedPath:    "/bar",
		},
		{
			name:            "strip enabled - root becomes slash",
			basePrefix:      "/foo",
			stripBasePrefix: true,
			requestPath:     "/foo",
			expectedPath:    "/",
		},
		{
			name:            "strip enabled - trailing slash on base prefix",
			basePrefix:      "/foo/",
			stripBasePrefix: true,
			requestPath:     "/foo/bar",
			expectedPath:    "/bar",
		},
		{
			name:            "strip enabled - no prefix match",
			basePrefix:      "/foo",
			stripBasePrefix: true,
			requestPath:     "/other/bar",
			expectedPath:    "/other/bar",
		},
		{
			name:            "strip enabled - empty base prefix",
			basePrefix:      "",
			stripBasePrefix: true,
			requestPath:     "/foo/bar",
			expectedPath:    "/foo/bar",
		},
		{
			name:            "strip enabled - nested path",
			basePrefix:      "/app",
			stripBasePrefix: true,
			requestPath:     "/app/api/v1/users",
			expectedPath:    "/api/v1/users",
		},
		{
			name:            "strip enabled - exact match becomes root",
			basePrefix:      "/myapp",
			stripBasePrefix: true,
			requestPath:     "/myapp/",
			expectedPath:    "/",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			srv := &Server{
				opts: Options{
					BasePrefix:      tc.basePrefix,
					StripBasePrefix: tc.stripBasePrefix,
				},
			}

			req := httptest.NewRequest(http.MethodGet, tc.requestPath, nil)
			originalPath := req.URL.Path

			result := srv.stripBasePrefixFromRequest(req)

			if result.URL.Path != tc.expectedPath {
				t.Errorf("expected path %q, got %q", tc.expectedPath, result.URL.Path)
			}

			// Ensure original request is not modified when no stripping should occur
			if !tc.stripBasePrefix || tc.basePrefix == "" || !strings.HasPrefix(tc.requestPath, strings.TrimSuffix(tc.basePrefix, "/")) {
				if result != req {
					t.Error("expected same request object when no modification needed")
				}
			} else {
				// Ensure original request is not modified when stripping occurs
				if req.URL.Path != originalPath {
					t.Error("original request was modified")
				}
			}
		})
	}
}

// TestCookieSuffixNotSet makes sure that setting DYNAMIC_COOKIE_SUFFIX=false
// won't create cookie names with suffixes.
func TestCookieSuffixNotSet(t *testing.T) {
	srv := spawnAnubis(t, Options{
		Next:                http.NewServeMux(),
		CookieDomain:        "127.0.0.1",
		DynamicCookieSuffix: false,
	})

	t.Run("make sure cookie has no suffix", func(t *testing.T) {
		if srv.cookieName(anubis.TestCookieName) != anubis.TestCookieName {
			t.Error("output and input of the cookieName method must be the same")
		}
	})
}

// TestCookieSuffixIsSet makes sure that leaving DYNAMIC_COOKIE_SUFFIX=true
// creates cookie names with suffixes.
func TestCookieSuffixIsSet(t *testing.T) {
	srv := spawnAnubis(t, Options{
		Next:                http.NewServeMux(),
		CookieDomain:        "127.0.0.1",
		DynamicCookieSuffix: true,
	})

	t.Run("make sure cookie has suffix", func(t *testing.T) {
		var testCookieWithSuffix = regexp.MustCompile("^" + anubis.TestCookieName + `-[a-z0-9]{8}$`)
		if !testCookieWithSuffix.MatchString(srv.cookieName(anubis.TestCookieName)) {
			t.Error("Test cookie does not have suffix")
		}
	})
}

// TestChallengeFor_ErrNotFound makes sure that users with invalid challenge IDs
// in the test cookie don't get rejected by the database lookup failing.
func TestChallengeFor_ErrNotFound(t *testing.T) {
	pol := loadPolicies(t, "testdata/aggressive_403.yaml", 0)
	ckieExpiration := 10 * time.Minute
	const wrongCookie = "wrong cookie"

	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: pol,

		CookieDomain:     "127.0.0.1",
		CookieExpiration: ckieExpiration,
	})

	req := httptest.NewRequest("GET", "http://example.com/", nil)
	req.Header.Set("X-Real-IP", "127.0.0.1")
	req.Header.Set("User-Agent", "CHALLENGE")
	req.AddCookie(&http.Cookie{Name: anubis.TestCookieName, Value: wrongCookie})

	w := httptest.NewRecorder()
	srv.maybeReverseProxyOrPage(w, req)

	resp := w.Result()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	body := new(strings.Builder)
	_, err := io.Copy(body, resp.Body)
	if err != nil {
		t.Fatalf("reading body should not fail: %v", err)
	}

	t.Run("make sure challenge page is issued", func(t *testing.T) {
		if !strings.Contains(body.String(), "anubis_challenge") {
			t.Error("should get a challenge page")
		}

		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("should get a 401 Unauthorized, got: %d", resp.StatusCode)
		}
	})

	t.Run("make sure that the body is not an error page", func(t *testing.T) {
		if strings.Contains(body.String(), "reject.webp") {
			t.Error("should not get an internal server error")
		}
	})

	t.Run("make sure new test cookie is issued", func(t *testing.T) {
		found := false
		for _, cookie := range resp.Cookies() {
			if cookie.Name == srv.cookieName(anubis.TestCookieName) {
				if cookie.Value == wrongCookie {
					t.Error("a new challenge cookie should be issued")
				}
				found = true
			}
		}
		if !found {
			t.Error("a new test cookie should be set")
		}
	})
}

func TestPassChallengeXSS(t *testing.T) {
	pol := loadPolicies(t, "", anubis.DefaultDifficulty)

	srv := spawnAnubis(t, Options{
		Next:   http.NewServeMux(),
		Policy: pol,
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	defer ts.Close()

	cli := httpClient(t)
	chall := makeChallenge(t, ts, cli)

	testCases := []struct {
		name  string
		redir string
	}{
		{
			name:  "javascript alert",
			redir: "javascript:alert('xss')",
		},
		{
			name:  "vbscript",
			redir: "vbscript:msgbox(\"XSS\")",
		},
		{
			name:  "data url",
			redir: "data:text/html;base64,PHNjcmlwdD5hbGVydCgneHNzJyk8L3NjcmlwdD4=",
		},
	}

	t.Run("with test cookie", func(t *testing.T) {
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				nonce := 0
				elapsedTime := 420
				calculated := ""
				calcString := fmt.Sprintf("%s%d", chall.Challenge, nonce)
				calculated = internal.SHA256sum(calcString)

				req, err := http.NewRequest(http.MethodGet, ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge", nil)
				if err != nil {
					t.Fatalf("can't make request: %v", err)
				}

				q := req.URL.Query()
				q.Set("response", calculated)
				q.Set("nonce", fmt.Sprint(nonce))
				q.Set("redir", tc.redir)
				q.Set("elapsedTime", fmt.Sprint(elapsedTime))
				req.URL.RawQuery = q.Encode()

				u, err := url.Parse(ts.URL)
				if err != nil {
					t.Fatal(err)
				}

				for _, ckie := range cli.Jar.Cookies(u) {
					if ckie.Name == anubis.TestCookieName {
						req.AddCookie(ckie)
					}
				}

				resp, err := cli.Do(req)
				if err != nil {
					t.Fatalf("can't do request: %v", err)
				}

				body, _ := io.ReadAll(resp.Body)

				if bytes.Contains(body, []byte(tc.redir)) {
					t.Log(string(body))
					t.Error("found XSS in HTML body")
				}

				if resp.StatusCode != http.StatusBadRequest {
					t.Errorf("wanted status %d, got %d. body: %s", http.StatusBadRequest, resp.StatusCode, body)
				}
			})
		}
	})

	t.Run("no test cookie", func(t *testing.T) {
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				nonce := 0
				elapsedTime := 420
				calculated := ""
				calcString := fmt.Sprintf("%s%d", chall.Challenge, nonce)
				calculated = internal.SHA256sum(calcString)

				req, err := http.NewRequest(http.MethodGet, ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge", nil)
				if err != nil {
					t.Fatalf("can't make request: %v", err)
				}

				q := req.URL.Query()
				q.Set("response", calculated)
				q.Set("nonce", fmt.Sprint(nonce))
				q.Set("redir", tc.redir)
				q.Set("elapsedTime", fmt.Sprint(elapsedTime))
				req.URL.RawQuery = q.Encode()

				resp, err := cli.Do(req)
				if err != nil {
					t.Fatalf("can't do request: %v", err)
				}

				body, _ := io.ReadAll(resp.Body)

				if bytes.Contains(body, []byte(tc.redir)) {
					t.Log(string(body))
					t.Error("found XSS in HTML body")
				}

				if resp.StatusCode != http.StatusBadRequest {
					t.Errorf("wanted status %d, got %d. body: %s", http.StatusBadRequest, resp.StatusCode, body)
				}
			})
		}
	})
}

// Regression test for https://github.com/TecharoHQ/anubis/issues/1596: the Referer
// header a visitor arrived with (e.g. an external social/referral link) must survive
// the challenge round trip instead of being replaced by the internal challenge page
// as the apparent referrer once the request reaches the upstream origin.
func TestPassChallengeRestoresOriginalReferer(t *testing.T) {
	const originalReferer = "https://example-external.test/some/post?utm=abc"

	var forwarded []string
	srv := spawnAnubis(t, Options{
		Next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			forwarded = append(forwarded, r.Header.Get("Referer"))
			w.WriteHeader(http.StatusNoContent)
		}),
		Policy:           loadPolicies(t, "testdata/zero_difficulty.yaml", 0),
		CookieExpiration: 10 * time.Minute,
	})

	ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
	defer ts.Close()

	cli := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// The visitor arrives from an external site and gets challenged.
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/.within.website/x/cmd/anubis/api/make-challenge", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}
	req.Header.Set("Referer", originalReferer)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	q := req.URL.Query()
	q.Set("redir", "/")
	req.URL.RawQuery = q.Encode()

	resp, err := cli.Do(req)
	if err != nil {
		t.Fatalf("can't request challenge: %v", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	var chall challengeResp
	if err := json.NewDecoder(resp.Body).Decode(&chall); err != nil {
		t.Fatalf("can't decode challenge: %v", err)
	}

	var testCookie *http.Cookie
	for _, c := range resp.Cookies() {
		if c.Name == srv.cookieName(anubis.TestCookieName) {
			testCookie = c
		}
	}
	if testCookie == nil {
		t.Fatal("make-challenge did not set the verification cookie")
	}

	// Solve the (zero-difficulty) challenge and pass it.
	nonce := 0
	calculated := internal.SHA256sum(fmt.Sprintf("%s%d", chall.Challenge, nonce))

	passReq, err := http.NewRequest(http.MethodGet, ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}
	passReq.Header.Set("User-Agent", "Mozilla/5.0")
	passReq.AddCookie(testCookie)
	pq := passReq.URL.Query()
	pq.Set("response", calculated)
	pq.Set("nonce", fmt.Sprint(nonce))
	pq.Set("redir", "/")
	pq.Set("elapsedTime", "420")
	pq.Set("id", chall.ID)
	passReq.URL.RawQuery = pq.Encode()

	passResp, err := cli.Do(passReq)
	if err != nil {
		t.Fatalf("can't do request: %v", err)
	}
	defer passResp.Body.Close() //nolint:errcheck

	if passResp.StatusCode != http.StatusFound {
		body, _ := io.ReadAll(passResp.Body)
		t.Fatalf("wanted %d from pass-challenge, got %d: %s", http.StatusFound, passResp.StatusCode, body)
	}

	var authCookie, relayCookie *http.Cookie
	for _, c := range passResp.Cookies() {
		switch c.Name {
		case srv.cookieName(anubis.CookieName):
			authCookie = c
		case srv.cookieName(anubis.OriginalRefererCookieName):
			relayCookie = c
		}
	}
	if authCookie == nil {
		t.Fatal("pass-challenge did not set the auth cookie")
	}
	if relayCookie == nil {
		t.Fatal("pass-challenge did not set the original referer relay cookie")
	}
	if want := url.QueryEscape(originalReferer); relayCookie.Value != want {
		t.Errorf("wanted relay cookie value %q, got %q", want, relayCookie.Value)
	}

	location := passResp.Header.Get("Location")
	if location == "" {
		t.Fatal("pass-challenge did not return a redirect Location")
	}

	// This simulates the browser's follow-up navigation to the real page. A real
	// browser sends the challenge page itself as Referer here (same-site redirect);
	// use that misleading value to prove Anubis overrides it with the true original
	// referer rather than just forwarding whatever the browser happened to send.
	followReq, err := http.NewRequest(http.MethodGet, ts.URL+location, nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}
	followReq.Header.Set("User-Agent", "Mozilla/5.0")
	followReq.Header.Set("Referer", ts.URL+"/.within.website/x/cmd/anubis/api/pass-challenge")
	followReq.AddCookie(authCookie)
	followReq.AddCookie(relayCookie)

	followResp, err := cli.Do(followReq)
	if err != nil {
		t.Fatalf("can't do request: %v", err)
	}
	defer followResp.Body.Close() //nolint:errcheck

	if len(forwarded) != 1 {
		t.Fatalf("wanted exactly one proxied request, got %d", len(forwarded))
	}
	if forwarded[0] != originalReferer {
		t.Errorf("wanted upstream Referer %q, got %q", originalReferer, forwarded[0])
	}

	var relayCleared bool
	for _, c := range followResp.Cookies() {
		if c.Name == srv.cookieName(anubis.OriginalRefererCookieName) && c.MaxAge < 0 {
			relayCleared = true
		}
	}
	if !relayCleared {
		t.Error("wanted the original referer relay cookie to be cleared after use")
	}

	// A later, ordinary navigation doesn't carry the (already consumed) relay cookie,
	// so its own Referer must pass through untouched.
	nextReferer := "https://example.test/some-other-internal-page"
	nextReq, err := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
	if err != nil {
		t.Fatalf("can't make request: %v", err)
	}
	nextReq.Header.Set("User-Agent", "Mozilla/5.0")
	nextReq.Header.Set("Referer", nextReferer)
	nextReq.AddCookie(authCookie)

	nextResp, err := cli.Do(nextReq)
	if err != nil {
		t.Fatalf("can't do request: %v", err)
	}
	defer nextResp.Body.Close() //nolint:errcheck

	if len(forwarded) != 2 {
		t.Fatalf("wanted exactly two proxied requests total, got %d", len(forwarded))
	}
	if forwarded[1] != nextReferer {
		t.Errorf("wanted upstream Referer %q on subsequent request, got %q", nextReferer, forwarded[1])
	}
}

// document.referrer itself can't be fixed (it's the browser's own record of the
// challenge-page navigation, not something a proxy or script can override), so
// withRefererAttributionQuery is the opt-in fallback: it hands the original
// referrer's host to the destination page via utm_source/utm_medium, which
// client-side analytics tools such as Plausible read instead of
// document.referrer when present.
func TestWithRefererAttributionQuery(t *testing.T) {
	for _, tc := range []struct {
		name        string
		enabled     bool
		redir       string
		origReferer string
		host        string
		want        string
	}{
		{
			name:        "disabled leaves redir untouched",
			enabled:     false,
			redir:       "/page",
			origReferer: "https://example-external.test/post",
			host:        "site.tld",
			want:        "/page",
		},
		{
			name:    "no captured referer leaves redir untouched",
			enabled: true,
			redir:   "/page",
			host:    "site.tld",
			want:    "/page",
		},
		{
			name:        "same-site referer leaves redir untouched",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://site.tld/other-page",
			host:        "site.tld",
			want:        "/page",
		},
		{
			name:        "unparseable referer leaves redir untouched",
			enabled:     true,
			redir:       "/page",
			origReferer: "://not a url",
			host:        "site.tld",
			want:        "/page",
		},
		{
			name:        "external referer with no existing query gets utm params",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://example-external.test/some/post",
			host:        "site.tld",
			want:        "/page?utm_medium=referral&utm_source=example-external.test",
		},
		{
			name:        "existing unrelated query is preserved alongside new params",
			enabled:     true,
			redir:       "/page?foo=bar",
			origReferer: "https://example-external.test/some/post",
			host:        "site.tld",
			want:        "/page?foo=bar&utm_medium=referral&utm_source=example-external.test",
		},
		{
			name:        "existing utm_source is not clobbered",
			enabled:     true,
			redir:       "/page?utm_source=newsletter",
			origReferer: "https://example-external.test/some/post",
			host:        "site.tld",
			want:        "/page?utm_source=newsletter",
		},
		{
			name:        "existing ref param is not clobbered",
			enabled:     true,
			redir:       "/page?ref=already-set",
			origReferer: "https://example-external.test/some/post",
			host:        "site.tld",
			want:        "/page?ref=already-set",
		},
		{
			name:        "existing gbraid param is not clobbered",
			enabled:     true,
			redir:       "/page?gbraid=abc",
			origReferer: "https://www.google.com/",
			host:        "site.tld",
			want:        "/page?gbraid=abc",
		},
		{
			name:        "existing wbraid param is not clobbered",
			enabled:     true,
			redir:       "/page?wbraid=abc",
			origReferer: "https://www.google.com/",
			host:        "site.tld",
			want:        "/page?wbraid=abc",
		},
		{
			name:        "google search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://www.google.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=google",
		},
		{
			name:        "google country search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://www.google.co.uk/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=google",
		},
		{
			name:        "google search without www is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://google.nl/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=google",
		},
		{
			name:        "search engine hostname is matched case-insensitively",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://WWW.GOOGLE.COM/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=google",
		},
		{
			name:        "bing search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://www.bing.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=bing",
		},
		{
			name:        "duckduckgo search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://duckduckgo.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=duckduckgo",
		},
		{
			name:        "yahoo search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://search.yahoo.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=yahoo",
		},
		{
			name:        "yahoo country search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://nl.search.yahoo.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=yahoo",
		},
		{
			name:        "ecosia search is organic",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://www.ecosia.org/",
			host:        "site.tld",
			want:        "/page?utm_medium=organic&utm_source=ecosia.org",
		},
		{
			name:        "existing query is preserved alongside organic params",
			enabled:     true,
			redir:       "/page?foo=bar",
			origReferer: "https://www.bing.com/",
			host:        "site.tld",
			want:        "/page?foo=bar&utm_medium=organic&utm_source=bing",
		},
		{
			name:        "google service other than search is referral",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://mail.google.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=referral&utm_source=mail.google.com",
		},
		{
			name:        "google subdomain of another site is referral",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://google.example.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=referral&utm_source=google.example.com",
		},
		{
			name:        "google under a private suffix is referral",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://google.netlify.app/",
			host:        "site.tld",
			want:        "/page?utm_medium=referral&utm_source=google.netlify.app",
		},
		{
			name:        "search engine domain must match on a label boundary",
			enabled:     true,
			redir:       "/page",
			origReferer: "https://notbing.com/",
			host:        "site.tld",
			want:        "/page?utm_medium=referral&utm_source=notbing.com",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := &Server{opts: Options{PreserveRefererQueryParam: tc.enabled}}

			got := srv.withRefererAttributionQuery(tc.redir, tc.origReferer, tc.host)
			if got != tc.want {
				t.Errorf("wanted %q, got %q", tc.want, got)
			}
		})
	}
}

func TestPassChallengeNilRuleChallengeFallback(t *testing.T) {
	pol := loadPolicies(t, "testdata/zero_difficulty.yaml", 0)

	srv := spawnAnubis(t, Options{
		Next:            http.NewServeMux(),
		Policy:          pol,
		RedirectDomains: []string{"allowed.example"},
	})

	allowThreshold, err := policy.ParsedThresholdFromConfig(config.Threshold{
		Name: "allow-all",
		Expression: &config.ExpressionOrList{
			Expression: "true",
		},
		Action: config.RuleAllow,
	})
	if err != nil {
		t.Fatalf("can't compile test threshold: %v", err)
	}
	srv.policy.Thresholds = []*policy.Threshold{allowThreshold}
	srv.policy.Bots = nil

	chall := challenge.Challenge{
		ID:         "test-challenge",
		Method:     "metarefresh",
		RandomData: "apple cider",
		IssuedAt:   time.Now().Add(-5 * time.Second),
		Difficulty: 1,
	}

	j := store.JSON[challenge.Challenge]{Underlying: srv.store}
	if err := j.Set(context.Background(), "challenge:"+chall.ID, chall, time.Minute); err != nil {
		t.Fatalf("can't insert challenge into store: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "https://example.com"+anubis.APIPrefix+"pass-challenge", nil)
	q := req.URL.Query()
	q.Set("redir", "/")
	q.Set("id", chall.ID)
	q.Set("challenge", chall.RandomData)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("X-Real-IP", "203.0.113.4")
	req.Header.Set("User-Agent", "NilChallengeTester/1.0")
	req.AddCookie(&http.Cookie{Name: srv.cookieName(anubis.TestCookieName), Value: chall.ID})

	for _, target := range []string{"https:///evil.com/", "https://evil.com/", "//evil.com", `/\evil.com`} {
		badReq := req.Clone(req.Context())
		badQuery := badReq.URL.Query()
		badQuery.Set("redir", target)
		badReq.URL.RawQuery = badQuery.Encode()
		badResponse := httptest.NewRecorder()
		srv.PassChallenge(badResponse, badReq)
		if badResponse.Code != http.StatusBadRequest || badResponse.Header().Get("Location") != "" || len(badResponse.Result().Cookies()) != 0 {
			t.Fatalf("invalid target %q: got %d, %v", target, badResponse.Code, badResponse.Header())
		}
		stored, err := j.Get(req.Context(), "challenge:"+chall.ID)
		if err != nil || stored.Spent {
			t.Fatalf("invalid redirect changed challenge state: spent=%v, err=%v", stored.Spent, err)
		}
	}
	const target = "https://allowed.example/safe%2Fpath?q=%2F%2Fevil.com#fragment"
	q.Set("redir", target)
	req.URL.RawQuery = q.Encode()

	rr := httptest.NewRecorder()

	srv.PassChallenge(rr, req)

	if rr.Code != http.StatusFound || rr.Header().Get("Location") != target || authCookie(srv, rr.Result()) == nil {
		t.Fatalf("stored challenge fallback failed: status %d, Location %q", rr.Code, rr.Header().Get("Location"))
	}
}

func TestXForwardedForNoDoubleComma(t *testing.T) {
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Forwarded-For", r.Header.Get("X-Forwarded-For"))
		fmt.Fprintln(w, "OK") //nolint:errcheck
	})

	h = internal.XForwardedForToXRealIP(h)
	h = internal.XForwardedForUpdate(false, h)

	pol := loadPolicies(t, "testdata/permissive.yaml", 4)

	srv := spawnAnubis(t, Options{
		Next:   h,
		Policy: pol,
	})
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	req, err := http.NewRequest(http.MethodGet, ts.URL, nil)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("X-Real-IP", "10.0.0.1")

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Errorf("response status is wrong, wanted %d but got: %s", http.StatusOK, resp.Status)
	}

	if xff := resp.Header.Get("X-Forwarded-For"); strings.HasPrefix(xff, ",,") {
		t.Errorf("X-Forwarded-For has two leading commas: %q", xff)
	}
}

func TestOpenGraphAllowCacheCannotBypassPolicy(t *testing.T) {
	for _, ua := range []string{"DENY", "CHALLENGE"} {
		t.Run(ua, func(t *testing.T) {
			pol := loadPolicies(t, "testdata/aggressive_403.yaml", 0)
			forwarded := false
			srv := spawnAnubis(t, Options{Policy: pol, OpenGraph: config.OpenGraph{Enabled: true}, Next: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { forwarded = true })})
			req := httptest.NewRequest("GET", "http://example.com/admin/secret.jpg", nil)
			req.Header.Set("X-Real-IP", "127.0.0.1")
			req.Header.Set("User-Agent", ua)
			req.Header.Set("Accept-Encoding", "gzip")
			if err := srv.store.Set(t.Context(), "ogtags:allow:"+req.Host+req.URL.String(), []byte("og:image"), time.Hour); err != nil {
				t.Fatal(err)
			}
			srv.maybeReverseProxyOrPage(httptest.NewRecorder(), req)
			if forwarded {
				t.Fatal("OpenGraph metadata bypassed policy")
			}
		})
	}
}

func TestDefaultPolicyWithoutGeoIP(t *testing.T) {
	fin, err := data.BotPolicies.Open("botPolicies.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fin.Close() }()
	parsed, err := policy.ParseConfig(t.Context(), fin, "botPolicies.yaml", 4, "info", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Bots) == 0 {
		t.Fatal("no rules were loaded")
	}
	for _, bot := range parsed.Bots {
		switch bot.Name {
		case "countries-with-aggressive-scrapers", "aggressive-asns-without-functional-abuse-contact":
			t.Errorf("loaded rule without its required database: %s", bot.Name)
		}
	}
}
