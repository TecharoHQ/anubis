package naive

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/store/memory"
)

func TestInvalidClientIP(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	i, err := New(&config.Honeypot{}, memory.New(ctx), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"", "invalid", "1.2.3.999"} {
		t.Run(ip, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://example.com/", nil)
			r.Header.Set("X-Real-IP", ip)
			w := httptest.NewRecorder()
			i.ServeHTTP(w, r)
			if w.Code != http.StatusTeapot {
				t.Errorf("status=%d", w.Code)
			}
			if match, err := i.CheckNetwork().Check(r); err != nil || match {
				t.Fatalf("match=%v err=%v", match, err)
			}
		})
	}
}

func TestHoneypotPagesAreNotIndexable(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	i, err := New(&config.Honeypot{}, memory.New(ctx), slog.Default())
	if err != nil {
		t.Fatal(err)
	}

	r := httptest.NewRequest("GET", "http://example.com/", nil)
	r.Header.Set("X-Real-IP", "198.51.100.1")
	w := httptest.NewRecorder()
	i.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want %d", w.Code, http.StatusOK)
	}
	if got := w.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
		t.Errorf("X-Robots-Tag=%q, want %q", got, "noindex, nofollow")
	}
	if !strings.Contains(w.Body.String(), `<meta name="robots" content="noindex,nofollow">`) {
		t.Error("response body is missing the robots noindex meta tag")
	}
}
