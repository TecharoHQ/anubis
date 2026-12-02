package modulechain

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/google/uuid"
)

type fixture struct {
	impl *Impl
	mux  *http.ServeMux
	id   string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	f := fixture{impl: &Impl{}, mux: http.NewServeMux(), id: uuid.NewString()}
	if err := f.impl.Setup(f.mux, memory.New(t.Context())); err != nil {
		t.Fatal(err)
	}
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: f.id}).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f fixture) request(t *testing.T, method, suffix, body string) *httptest.ResponseRecorder {
	t.Helper()
	rw := httptest.NewRecorder()
	f.mux.ServeHTTP(rw, httptest.NewRequest(method, f.impl.folder()+"/"+f.id+"/"+suffix, strings.NewReader(body)))
	if !strings.Contains(rw.Header().Get("Cache-Control"), "no-store") {
		t.Error("missing no-store header")
	}
	return rw
}

func (f fixture) validate() error {
	return f.impl.Validate(httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.ValidateInput{Challenge: &challenge.Challenge{ID: f.id}})
}

func TestModuleChainRequiresAnswer(t *testing.T) {
	for _, tc := range []struct {
		name       string
		resources  bool
		answer     string
		wantStatus int
		valid      bool
	}{
		{name: "no resources"},
		{name: "resources only", resources: true},
		{name: "wrong answer", resources: true, answer: strings.Repeat("0", 32), wantStatus: http.StatusForbidden},
		{name: "oversized answer", answer: strings.Repeat("a", 33), wantStatus: http.StatusBadRequest},
		{name: "short answer", answer: "a", wantStatus: http.StatusBadRequest},
		{name: "correct answer", resources: true, answer: "correct", wantStatus: http.StatusNoContent, valid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if tc.resources {
				root := f.request(t, "GET", "root.mjs", "")
				if root.Code != http.StatusOK || !strings.Contains(root.Body.String(), `from "./dependency.mjs"`) {
					t.Fatalf("invalid root module: %d %s", root.Code, root.Body.String())
				}
				dep := f.request(t, "GET", "dependency.mjs", "")
				if dep.Code != http.StatusOK || dep.Header().Get("Content-Type") != "text/javascript; charset=utf-8" {
					t.Fatalf("invalid dependency: %d %s", dep.Code, dep.Header())
				}
			}
			if tc.answer != "" {
				answer := tc.answer
				if answer == "correct" {
					state, err := f.impl.states().Get(t.Context(), f.id)
					if err != nil {
						t.Fatal(err)
					}
					answer = state.Token
				}
				if rw := f.request(t, "POST", "answer", answer); rw.Code != tc.wantStatus {
					t.Fatalf("answer status %d: %s", rw.Code, rw.Body.String())
				}
			}
			if err := f.validate(); (err == nil) != tc.valid {
				t.Fatalf("validate = %v, want valid %v", err, tc.valid)
			}
		})
	}
}

func TestModuleChainReloadAndChallengeIsolation(t *testing.T) {
	f := newFixture(t)
	state, err := f.impl.states().Get(t.Context(), f.id)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: f.id}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), state.Token) {
		t.Fatal("answer leaked in head")
	}
	if !strings.Contains(out.String(), "?cacheBuster=") {
		t.Fatal("bootstrap has no version query")
	}
	after, err := f.impl.states().Get(t.Context(), f.id)
	if err != nil || after != state {
		t.Fatalf("reload changed state: %v", err)
	}
	root := f.request(t, "GET", "root.mjs", "")
	if strings.Contains(root.Body.String(), state.Token) {
		t.Fatal("answer leaked in root")
	}
	other := uuid.NewString()
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: other}).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	originalID := f.id
	f.id = other
	if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusForbidden {
		t.Fatalf("cross-challenge answer accepted: %d", rw.Code)
	}
	f.id = originalID
	if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusNoContent {
		t.Fatalf("correct answer rejected: %d", rw.Code)
	}
	if err := f.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestModuleChainRejectsUnknownAndExpiredState(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*testing.T, fixture)
	}{
		{name: "unknown", mutate: func(t *testing.T, f fixture) {
			if err := f.impl.states().Delete(t.Context(), f.id); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "expired", mutate: func(t *testing.T, f fixture) {
			state, err := f.impl.states().Get(t.Context(), f.id)
			if err != nil {
				t.Fatal(err)
			}
			state.ExpiresAt = time.Now().Add(-time.Second)
			if err := f.impl.states().Set(t.Context(), f.id, state, time.Minute); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			state, err := f.impl.states().Get(t.Context(), f.id)
			if err != nil {
				t.Fatal(err)
			}
			if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusNoContent {
				t.Fatal(rw.Code)
			}
			tc.mutate(t, f)
			for _, resource := range []string{"root.mjs", "dependency.mjs"} {
				if rw := f.request(t, "GET", resource, ""); rw.Code != http.StatusNotFound {
					t.Fatalf("%s status %d", resource, rw.Code)
				}
			}
			if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusNotFound {
				t.Fatal(rw.Code)
			}
			if err := f.validate(); err == nil {
				t.Fatal("invalid state accepted")
			}
		})
	}
}

func TestModuleChainBasePrefixAndEscaping(t *testing.T) {
	previous := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previous })
	anubis.BasePrefix = "/nested"
	f := newFixture(t)
	if rw := f.request(t, "GET", "root.mjs", ""); rw.Code != http.StatusOK {
		t.Fatal(rw.Code)
	}
	var out strings.Builder
	anubis.BasePrefix = `/x"><script>bad</script>`
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: f.id}).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), `<script>bad`) {
		t.Fatal("unsafe prefix in head")
	}
}

type failingStore struct {
	store.Interface
	failGet, failSet bool
}

func (s failingStore) Get(ctx context.Context, key string) ([]byte, error) {
	if s.failGet {
		return nil, store.ErrCantDecode
	}
	return s.Interface.Get(ctx, key)
}
func (s failingStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if s.failSet {
		return store.ErrCantEncode
	}
	return s.Interface.Set(ctx, key, value, ttl)
}

func TestModuleChainStoreFailures(t *testing.T) {
	for _, mode := range []string{"get", "set"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			state, err := f.impl.states().Get(t.Context(), f.id)
			if err != nil {
				t.Fatal(err)
			}
			f.impl.st = failingStore{Interface: f.impl.st, failGet: mode == "get", failSet: mode == "set"}
			if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusInternalServerError {
				t.Fatalf("store failure accepted: %d", rw.Code)
			}
			if mode == "get" {
				for _, resource := range []string{"root.mjs", "dependency.mjs"} {
					if rw := f.request(t, "GET", resource, ""); rw.Code != http.StatusInternalServerError {
						t.Fatalf("resource accepted unavailable store: %s %d", resource, rw.Code)
					}
				}
			}
			if err := f.validate(); err == nil {
				t.Fatal("store failure accepted")
			}
			id := uuid.NewString()
			err = f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: id}).Render(t.Context(), io.Discard)
			if mode == "get" && !errors.Is(err, store.ErrCantDecode) {
				t.Fatalf("head error = %v", err)
			}
			if mode == "set" && !errors.Is(err, store.ErrCantEncode) {
				t.Fatalf("head error = %v", err)
			}
		})
	}
}

func TestModuleChainRejectsMalformedIDs(t *testing.T) {
	f := newFixture(t)
	for _, id := range []string{"not-a-uuid", strings.ToUpper(f.id), strings.ReplaceAll(f.id, "-", "")} {
		t.Run(id, func(t *testing.T) {
			f.id = id
			for _, resource := range []string{"root.mjs", "dependency.mjs"} {
				if rw := f.request(t, "GET", resource, ""); rw.Code != http.StatusNotFound {
					t.Fatalf("%s accepted malformed ID: %d", resource, rw.Code)
				}
			}
			if rw := f.request(t, "POST", "answer", strings.Repeat("a", 32)); rw.Code != http.StatusNotFound {
				t.Fatalf("answer accepted malformed ID: %d", rw.Code)
			}
			if err := f.validate(); err == nil {
				t.Fatal("validation accepted malformed ID")
			}
		})
	}
}

func TestModuleChainConcurrentReloadsKeepToken(t *testing.T) {
	f := fixture{impl: &Impl{}, mux: http.NewServeMux(), id: uuid.NewString()}
	if err := f.impl.Setup(f.mux, memory.New(t.Context())); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: f.id}).Render(t.Context(), io.Discard); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	state, err := f.impl.states().Get(t.Context(), f.id)
	if err != nil {
		t.Fatal(err)
	}
	if rw := f.request(t, "POST", "answer", state.Token); rw.Code != http.StatusNoContent {
		t.Fatal(rw.Code)
	}
	for range 20 {
		wg.Go(func() {
			if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: f.id}).Render(t.Context(), io.Discard); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if err := f.validate(); err != nil {
		t.Fatalf("reload invalidated completion: %v", err)
	}
}

func TestModuleChainCompletionIsBoundToIssuedToken(t *testing.T) {
	f := newFixture(t)
	if err := f.impl.completed().Set(t.Context(), f.id, strings.Repeat("invalid", 5), time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := f.validate(); err == nil {
		t.Fatal("completion for another token accepted")
	}
}
