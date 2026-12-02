package workerhandshake

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/challenge/extension"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/google/uuid"
)

type fixture struct {
	impl  extension.Impl
	mux   *http.ServeMux
	st    store.Interface
	chall *challenge.Challenge
	head  string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	impl, ok := extension.Get("worker-handshake")
	if !ok {
		t.Fatal("worker-handshake is not registered")
	}
	f := fixture{impl: impl, mux: http.NewServeMux(), st: memory.New(t.Context()), chall: &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}}
	if err := impl.Setup(f.mux, f.st); err != nil {
		t.Fatal(err)
	}
	f.head = f.render(t)
	return f
}

func (f fixture) render(t *testing.T) string {
	t.Helper()
	var head strings.Builder
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), f.chall).Render(t.Context(), &head); err != nil {
		t.Fatal(err)
	}
	return head.String()
}

func (f fixture) folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/worker-handshake/" + f.chall.ID + "/"
}

func (f fixture) request(t *testing.T, method, resource, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	f.mux.ServeHTTP(w, httptest.NewRequest(method, f.folder()+resource, strings.NewReader(body)))
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Error("missing no-store response")
	}
	return w
}

func (f fixture) validate() error {
	return f.impl.Validate(httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.ValidateInput{Challenge: f.chall})
}

func (f fixture) answer(t *testing.T) string {
	t.Helper()
	helper := f.request(t, "GET", "helper.js", "")
	if helper.Code != 200 {
		t.Fatalf("helper status %d", helper.Code)
	}
	match := regexp.MustCompile(`self\.__anubisWorkerHandshakeToken = ("[a-f0-9]{32}");`).FindStringSubmatch(helper.Body.String())
	if len(match) != 2 {
		t.Fatalf("invalid helper: %s", helper.Body.String())
	}
	var token string
	if err := json.Unmarshal([]byte(match[1]), &token); err != nil {
		t.Fatal(err)
	}
	nonce := regexp.MustCompile(`data-nonce="([a-f0-9]{32})"`).FindStringSubmatch(f.head)
	if len(nonce) != 2 {
		t.Fatalf("missing nonce: %s", f.head)
	}
	if strings.Contains(f.head, token) {
		t.Fatal("worker secret leaked in HTML")
	}
	return token + ":" + nonce[1]
}

func TestWorkerHandshakeAnswer(t *testing.T) {
	for _, tc := range []struct {
		name, answer string
		want         int
		valid        bool
	}{
		{name: "resources only"},
		{name: "wrong token", answer: strings.Repeat("0", 32) + ":" + strings.Repeat("0", 32), want: 403},
		{name: "wrong nonce", answer: "wrong-nonce", want: 403},
		{name: "short", answer: "a", want: 400},
		{name: "oversized", answer: strings.Repeat("a", 66), want: 400},
		{name: "correct", answer: "correct", want: 204, valid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			if f.validate() == nil {
				t.Fatal("unanswered challenge accepted")
			}
			worker := f.request(t, "GET", "worker.js", "")
			if worker.Code != 200 || worker.Header().Get("Content-Type") != "text/javascript; charset=utf-8" || !strings.Contains(worker.Body.String(), `importScripts("./helper.js")`) {
				t.Fatalf("invalid worker: %d %s", worker.Code, worker.Body.String())
			}
			answer := f.answer(t)
			if strings.Contains(worker.Body.String(), answer[:32]) {
				t.Fatal("worker secret leaked outside helper")
			}
			if tc.answer != "" {
				body := tc.answer
				if body == "correct" {
					body = answer
				}
				if body == "wrong-nonce" {
					body = answer[:33] + strings.Repeat("f", 32)
				}
				if w := f.request(t, "POST", "answer", body); w.Code != tc.want {
					t.Fatalf("answer status %d, wanted %d", w.Code, tc.want)
				}
			}
			if err := f.validate(); (err == nil) != tc.valid {
				t.Fatalf("validate = %v, wanted valid %t", err, tc.valid)
			}
		})
	}
}

func TestWorkerHandshakeReloadIsolationAndStaleCompletion(t *testing.T) {
	f := newFixture(t)
	answer := f.answer(t)
	if head := f.render(t); head != f.head {
		t.Fatal("reload changed handshake")
	}
	if !strings.Contains(f.head, "?cacheBuster=") || !strings.Contains(f.head, `data-worker-url="`) || !strings.Contains(f.head, `data-answer-url="`) {
		t.Fatal("incomplete bootstrap")
	}
	other := f
	other.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	other.head = other.render(t)
	if w := other.request(t, "POST", "answer", answer); w.Code != 403 {
		t.Fatalf("cross challenge status %d", w.Code)
	}
	if w := f.request(t, "POST", "answer", answer); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if f.validate() != nil {
		t.Fatal("correct answer rejected")
	}
	if err := f.st.Delete(t.Context(), "ext:worker-handshake:issued:"+f.chall.ID); err != nil {
		t.Fatal(err)
	}
	f.head = f.render(t)
	if answer == f.answer(t) {
		t.Fatal("state did not regenerate")
	}
	if f.validate() == nil {
		t.Fatal("stale completion accepted for new handshake")
	}
}

type testState struct {
	Token     string    `json:"token"`
	Nonce     string    `json:"nonce"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func TestWorkerHandshakeRejectsMissingExpiredAndMalformed(t *testing.T) {
	for _, mode := range []string{"missing", "expired", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			answer := f.answer(t)
			if w := f.request(t, "POST", "answer", answer); w.Code != 204 {
				t.Fatal(w.Code)
			}
			states := store.JSON[testState]{Underlying: f.st, Prefix: "ext:worker-handshake:issued:"}
			switch mode {
			case "missing":
				if err := states.Delete(t.Context(), f.chall.ID); err != nil {
					t.Fatal(err)
				}
			case "expired":
				value, err := states.Get(t.Context(), f.chall.ID)
				if err != nil {
					t.Fatal(err)
				}
				value.ExpiresAt = time.Now().Add(-time.Second)
				if err := states.Set(t.Context(), f.chall.ID, value, time.Minute); err != nil {
					t.Fatal(err)
				}
			case "malformed":
				f.chall.ID = strings.ReplaceAll(f.chall.ID, "-", "")
			}
			for _, resource := range []string{"worker.js", "helper.js"} {
				if w := f.request(t, "GET", resource, ""); w.Code != 404 {
					t.Fatalf("resource %s status %d", resource, w.Code)
				}
			}
			if w := f.request(t, "POST", "answer", answer); w.Code != 404 {
				t.Fatal(w.Code)
			}
			if !errors.Is(f.validate(), challenge.ErrFailed) {
				t.Fatal("invalid state accepted")
			}
		})
	}
}

type failingStore struct {
	store.Interface
	get, set bool
}

func (s failingStore) Get(ctx context.Context, key string) ([]byte, error) {
	if s.get {
		return nil, store.ErrCantDecode
	}
	return s.Interface.Get(ctx, key)
}
func (s failingStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if s.set {
		return store.ErrCantEncode
	}
	return s.Interface.Set(ctx, key, value, ttl)
}

func TestWorkerHandshakeStoreFailures(t *testing.T) {
	for _, mode := range []string{"get", "set"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			answer := f.answer(t)
			broken := failingStore{Interface: f.st, get: mode == "get", set: mode == "set"}
			f.mux = http.NewServeMux()
			if err := f.impl.Setup(f.mux, broken); err != nil {
				t.Fatal(err)
			}
			if w := f.request(t, "POST", "answer", answer); w.Code != 500 {
				t.Fatal(w.Code)
			}
			if f.validate() == nil {
				t.Fatal("unavailable store accepted")
			}
			if mode == "get" {
				for _, resource := range []string{"worker.js", "helper.js"} {
					if w := f.request(t, "GET", resource, ""); w.Code != 500 {
						t.Fatal(w.Code)
					}
				}
			}
			f.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
			err := f.impl.Head(httptest.NewRequest("GET", "/", nil), f.chall).Render(t.Context(), io.Discard)
			want := store.ErrCantDecode
			if mode == "set" {
				want = store.ErrCantEncode
			}
			if !errors.Is(err, want) {
				t.Fatalf("head error %v", err)
			}
		})
	}
}

func TestWorkerHandshakePrefixAndConcurrentReload(t *testing.T) {
	previous := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previous })
	anubis.BasePrefix = "/nested"
	f := newFixture(t)
	answer := f.answer(t)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			var out strings.Builder
			if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), f.chall).Render(t.Context(), &out); err != nil {
				t.Error(err)
			} else if out.String() != f.head {
				t.Error("reload changed bootstrap")
			}
		})
	}
	wg.Wait()
	if w := f.request(t, "POST", "answer", answer); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if f.validate() != nil {
		t.Fatal("reload lost answer")
	}
	anubis.BasePrefix = `/x"><script>bad</script>`
	if strings.Contains(f.render(t), `<script>bad`) {
		t.Fatal("unsafe bootstrap prefix")
	}
}

func TestWorkerHandshakeRejectsOldIssuance(t *testing.T) {
	f := newFixture(t)
	f.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now().Add(-31 * time.Minute)}
	if err := f.impl.Head(httptest.NewRequest("GET", "/", nil), f.chall).Render(t.Context(), io.Discard); err == nil {
		t.Fatal("expired challenge issued fresh state")
	}
}
