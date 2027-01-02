package ogtags

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"golang.org/x/net/html"
)

func TestFetchHTMLDocument(t *testing.T) {
	tests := []struct {
		name        string
		htmlContent string
		contentType string
		statusCode  int
		wantError   string
		expectError bool
	}{
		{
			name: "Valid HTML",
			htmlContent: `<!DOCTYPE html>
				<html>
				<head><title>Test</title></head>
				<body><p>Test content</p></body>
				</html>`,
			contentType: "text/html",
			statusCode:  http.StatusOK,
			expectError: false,
		},
		{
			name:        "Empty HTML",
			htmlContent: "",
			contentType: "text/html",
			statusCode:  http.StatusOK,
			expectError: false,
		},
		{
			name:        "Not found error",
			htmlContent: "",
			contentType: "text/html",
			statusCode:  http.StatusNotFound,
			expectError: true,
		},
		{
			name:        "Unsupported Content-Type",
			htmlContent: "*Insert rick roll here*",
			contentType: "video/mp4",
			statusCode:  http.StatusOK,
			expectError: true,
		},
		{
			name:        "Too large content",
			htmlContent: strings.Repeat("X", maxContentLength+1),
			contentType: "text/html",
			statusCode:  http.StatusOK,
			expectError: true,
			wantError:   "content too large: exceeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.contentType != "" {
					w.Header().Set("Content-Type", tt.contentType)
				}
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.htmlContent)) //nolint:errcheck
			}))
			defer ts.Close()

			cache := NewOGTagCache("", config.OpenGraph{
				Enabled:      true,
				TimeToLive:   time.Minute,
				ConsiderHost: false,
			}, memory.New(t.Context()), TargetOptions{})
			doc, err := cache.fetchHTMLDocument(t.Context(), ts.URL, "anything")

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				if tt.wantError != "" && (err == nil || !strings.Contains(err.Error(), tt.wantError)) {
					t.Errorf("expected error containing %q, got %v", tt.wantError, err)
				}
				if doc != nil {
					t.Error("expected nil document on error, got non-nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if doc == nil {
					t.Error("expected non-nil document, got nil")
				}
			}
		})
	}
}

func TestFetchHTMLDocumentInvalidURL(t *testing.T) {
	if os.Getenv("DONT_USE_NETWORK") != "" {
		t.Skip("test requires theoretical network egress")
	}

	cache := NewOGTagCache("", config.OpenGraph{
		Enabled:      true,
		TimeToLive:   time.Minute,
		ConsiderHost: false,
	}, memory.New(t.Context()), TargetOptions{})

	doc, err := cache.fetchHTMLDocument(t.Context(), "http://invalid.url.that.doesnt.exist.example", "anything")

	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}

	if doc != nil {
		t.Error("expected nil document for invalid URL, got non-nil")
	}
}

func TestGetOGTagsCachesUnsupportedContentType(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
	}{
		{
			name:        "PDF",
			contentType: "application/pdf",
		},
		{
			name:        "JPEG",
			contentType: "image/jpeg",
		},
		{
			name:        "Content-Type with parameters",
			contentType: "application/pdf; charset=binary",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write([]byte("%PDF-1.7"))
			}))
			defer ts.Close()

			cache := NewOGTagCache(ts.URL, config.OpenGraph{
				Enabled:      true,
				TimeToLive:   time.Minute,
				ConsiderHost: false,
			}, memory.New(t.Context()), TargetOptions{})

			parsedURL, err := url.Parse(ts.URL)
			if err != nil {
				t.Fatalf("failed to parse test server URL: %v", err)
			}

			for i := range 2 {
				tags, err := cache.GetOGTags(t.Context(), parsedURL, parsedURL.Host)
				if err != nil {
					t.Fatalf("call %d: unexpected error: %v", i+1, err)
				}
				if len(tags) != 0 {
					t.Errorf("call %d: expected empty tags, got %v", i+1, tags)
				}
			}

			if got := requests.Load(); got != 1 {
				t.Errorf("expected backend to be requested once, got %d", got)
			}

			cacheKey := cache.generateCacheKey(ts.URL, parsedURL.Host)
			cached := cache.checkCache(t.Context(), cacheKey)
			if cached == nil {
				t.Error("expected cached empty result, got cache miss")
			} else if len(cached) != 0 {
				t.Errorf("expected cached empty result, got %v", cached)
			}
		})
	}
}

// fetchHTMLDocument allows you to call fetchHTMLDocumentWithCache without a duplicate generateCacheKey call
func (c *OGTagCache) fetchHTMLDocument(ctx context.Context, urlStr string, originalHost string) (*html.Node, error) {
	cacheKey := c.generateCacheKey(urlStr, originalHost)
	return c.fetchHTMLDocumentWithCache(ctx, urlStr, originalHost, cacheKey)
}

// TestFetchForwardsOriginalHostHeader ensures the fetcher forwards the public
// hostname as X-Forwarded-Host so name-based backends can dispatch.
func TestFetchForwardsOriginalHostHeader(t *testing.T) {
	for _, tt := range []struct {
		name              string
		targetHost        string
		originalHost      string
		wantHost          string
		wantForwardedHost string
	}{
		{
			name:              "target host pinned, original host still forwarded",
			targetHost:        "origin-herisau.sp-ar.ch",
			originalHost:      "sp-ar.ch",
			wantHost:          "origin-herisau.sp-ar.ch",
			wantForwardedHost: "sp-ar.ch",
		},
		{
			name:              "no target host falls back to original host",
			targetHost:        "",
			originalHost:      "sp-ar.ch",
			wantHost:          "sp-ar.ch",
			wantForwardedHost: "sp-ar.ch",
		},
		{
			name:              "no original host means no forwarded host header",
			targetHost:        "origin-herisau.sp-ar.ch",
			originalHost:      "",
			wantHost:          "origin-herisau.sp-ar.ch",
			wantForwardedHost: "",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var gotHost, gotForwardedHost string
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotHost = r.Host
				gotForwardedHost = r.Header.Get("X-Forwarded-Host")
				w.Header().Set("Content-Type", "text/html")
				w.Write([]byte(`<html><head><meta property="og:title" content="ok"></head></html>`)) //nolint:errcheck
			}))
			defer ts.Close()

			cache := NewOGTagCache("", config.OpenGraph{
				Enabled:    true,
				TimeToLive: time.Minute,
			}, memory.New(t.Context()), TargetOptions{Host: tt.targetHost})

			if _, err := cache.fetchHTMLDocument(t.Context(), ts.URL, tt.originalHost); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if gotHost != tt.wantHost {
				t.Errorf("Host header: got %q, want %q", gotHost, tt.wantHost)
			}
			if gotForwardedHost != tt.wantForwardedHost {
				t.Errorf("X-Forwarded-Host header: got %q, want %q", gotForwardedHost, tt.wantForwardedHost)
			}
		})
	}
}
