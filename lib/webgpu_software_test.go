package lib

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/internal"
	"github.com/TecharoHQ/anubis/lib/localization"
)

func TestPassChallengeSoftwareWebGPU(t *testing.T) {
	for _, tt := range []struct {
		name      string
		algorithm string
		markers   []string
		blocked   bool
	}{
		{name: "unmarked", algorithm: "sha256"},
		{name: "software", algorithm: "sha256", markers: []string{"current"}, blocked: true},
		{name: "stale", algorithm: "sha256", markers: []string{"stale"}},
		{name: "duplicate", algorithm: "sha256", markers: []string{"stale", "current"}, blocked: true},
		{name: "other-algorithm", algorithm: "fast", markers: []string{"current"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pol := loadPolicies(t, "testdata/zero_difficulty.yaml", 0)
			pol.Thresholds[0].Challenge.Algorithm = tt.algorithm
			srv := spawnAnubis(t, Options{Next: http.NewServeMux(), Policy: pol})
			ts := httptest.NewServer(internal.RemoteXRealIP(true, "tcp", srv))
			t.Cleanup(ts.Close)
			issued := makeChallenge(t, ts, httpClient(t))
			data, err := hex.DecodeString(issued.Challenge)
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(append(data, 0, 0, 0, 0))
			response := hex.EncodeToString(sum[:])
			if tt.algorithm == "fast" {
				response = internal.SHA256sum(issued.Challenge + "0")
			}
			req := httptest.NewRequest(http.MethodGet, "/?redir=/&id="+issued.ID+"&nonce=0&elapsedTime=1&response="+response, nil)
			req.Header.Set("X-Real-IP", "192.0.2.1")
			req.Header.Set("User-Agent", "Mozilla/5.0")
			req.AddCookie(&http.Cookie{Name: srv.cookieName(anubis.TestCookieName), Value: issued.ID})
			for _, marker := range tt.markers {
				if marker == "current" {
					marker = issued.Challenge
				}
				req.AddCookie(&http.Cookie{Name: "techaro.lol-anubis-webgpu-software", Value: marker})
			}
			rec := httptest.NewRecorder()
			srv.PassChallenge(rec, req)
			if tt.blocked {
				if rec.Code != http.StatusForbidden || authCookie(srv, rec.Result()) != nil {
					t.Fatalf("software adapter accepted: status=%d", rec.Code)
				}
				if !strings.Contains(rec.Body.String(), localization.GetLocalizer(req).T("client_error_browser")) {
					t.Fatalf("missing browser-update response: %s", rec.Body.String())
				}
			} else if rec.Code != http.StatusFound || authCookie(srv, rec.Result()) == nil {
				t.Fatalf("valid proof rejected: status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}
