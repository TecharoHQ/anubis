package lib

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRequestLoggerRequestHeaders(t *testing.T) {
	for _, tt := range []struct {
		name       string
		configured []string
		reqHeaders http.Header
		want       map[string]string
	}{
		{
			name:       "single header",
			configured: []string{"x-request-id"},
			reqHeaders: http.Header{"X-Request-ID": {"abc123"}},
			want:       map[string]string{"x-request-id": "abc123"},
		},
		{
			name:       "repeated header is joined",
			configured: []string{"x-request-id"},
			reqHeaders: http.Header{"X-Request-ID": {"a", "b"}},
			want:       map[string]string{"x-request-id": "a,b"},
		},
		{
			name:       "missing header logs empty value",
			configured: []string{"x-request-id"},
			want:       map[string]string{"x-request-id": ""},
		},
		{
			name:       "not configured",
			reqHeaders: http.Header{"X-Request-ID": {"a", "b"}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pol := loadPolicies(t, "", 4)
			pol.RequestHeaders = tt.configured

			srv := spawnAnubis(t, Options{Policy: pol})

			var buf bytes.Buffer
			srv.logger = slog.New(slog.NewJSONHandler(&buf, nil))

			req := httptest.NewRequest(http.MethodGet, "/", nil)

			for k, vs := range tt.reqHeaders {
				for _, v := range vs {
					req.Header.Add(k, v)
				}
			}

			lg, _ := srv.getRequestLogger(req)
			lg.Info("lorem ipsum")

			var got map[string]any
			if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
				t.Fatalf("can't decode log line %q: %v", buf.String(), err)
			}

			group, present := got["headers"]
			// test case: not configured
			if tt.want == nil {
				if present {
					t.Fatalf("headers group should not be in log line: %s", buf.String())
				}
				return
			}

			headers, ok := group.(map[string]any)
			if !ok {
				t.Fatalf("headers group is not an object in log line: %s", buf.String())
			}

			for k, want := range tt.want {
				v, ok := headers[k]
				if !ok {
					t.Errorf("key %q missing from log line: %s", k, buf.String())
					continue
				}
				if v != want {
					t.Errorf("key %q: want %q, got %q", k, want, v)
				}
			}
		})
	}
}
