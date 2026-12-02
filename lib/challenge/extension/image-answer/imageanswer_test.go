package imageanswer

import (
	"context"
	"errors"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/google/uuid"
)

func setup(t *testing.T) (*Impl, *http.ServeMux, *challenge.Challenge) {
	t.Helper()
	impl := &Impl{}
	mux := http.NewServeMux()
	if err := impl.Setup(mux, memory.New(t.Context())); err != nil {
		t.Fatal(err)
	}
	chall := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	return impl, mux, chall
}

func request(t *testing.T, mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == "POST" {
		r.Header.Set("Content-Type", "text/plain")
	}
	mux.ServeHTTP(w, r)
	return w
}

func answerFromImage(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("image status: %d: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type: %q", got)
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("image may be cached")
	}
	img, err := png.Decode(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 1 {
		t.Fatalf("unexpected dimensions: %v", img.Bounds())
	}
	var answer strings.Builder
	for x := 0; x < 128; x++ {
		r, g, b, a := img.At(x, 0).RGBA()
		if a != 65535 || r != g || r != b || (r != 0 && r != 65535) {
			t.Fatalf("pixel %d is not opaque black or white", x)
		}
		if r == 0 {
			answer.WriteByte('0')
		} else {
			answer.WriteByte('1')
		}
	}
	return answer.String()
}

func validate(impl *Impl, chall *challenge.Challenge) error {
	return impl.Validate(httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.ValidateInput{Challenge: chall})
}

func TestImageAnswerRequiresRecoveredPixels(t *testing.T) {
	impl, mux, chall := setup(t)
	if err := validate(impl, chall); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("unanswered challenge accepted: %v", err)
	}
	answer := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
	if err := validate(impl, chall); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("image request alone accepted: %v", err)
	}
	for _, wrong := range []string{"", "1", strings.Repeat("x", 128), strings.Repeat("0", 129)} {
		w := request(t, mux, "POST", impl.answerURL(chall.ID), wrong)
		if w.Code < 400 {
			t.Fatalf("invalid answer accepted: %q", wrong)
		}
	}
	w := request(t, mux, "POST", impl.answerURL(chall.ID), answer)
	if w.Code != http.StatusNoContent {
		t.Fatalf("correct answer: %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Fatal("answer response may be cached")
	}
	if err := validate(impl, chall); err != nil {
		t.Fatalf("completed challenge rejected: %v", err)
	}
}

func TestImageAnswerIsolationAndReload(t *testing.T) {
	impl, mux, chall := setup(t)
	answer := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
	var first, second strings.Builder
	r := httptest.NewRequest("GET", "/", nil)
	if err := impl.Head(r, chall).Render(t.Context(), &first); err != nil {
		t.Fatal(err)
	}
	if err := impl.Head(r, chall).Render(t.Context(), &second); err != nil {
		t.Fatal(err)
	}
	if first.String() != second.String() {
		t.Fatal("reload changed bootstrap")
	}
	if strings.Contains(first.String(), answer) {
		t.Fatal("answer leaked into HTML")
	}
	if next := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), "")); next != answer {
		t.Fatal("reload changed answer")
	}
	other := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	if err := impl.Head(r, other).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if w := request(t, mux, "POST", impl.answerURL(other.ID), answer); w.Code != http.StatusForbidden {
		t.Fatalf("cross-challenge answer status: %d", w.Code)
	}
	if err := validate(impl, other); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("cross-challenge accepted: %v", err)
	}
	for _, id := range []string{uuid.NewString(), "invalid"} {
		for _, endpoint := range []struct{ method, path string }{{"GET", impl.imageURL(id)}, {"POST", impl.answerURL(id)}} {
			if w := request(t, mux, endpoint.method, endpoint.path, answer); w.Code != http.StatusNotFound {
				t.Fatalf("unknown ID status: %d", w.Code)
			}
		}
	}
}

func TestImageAnswerExpiry(t *testing.T) {
	impl, mux, chall := setup(t)
	answer := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
	issued := store.JSON[state]{Underlying: impl.st, Prefix: statePrefix}
	value, err := issued.Get(t.Context(), chall.ID)
	if err != nil {
		t.Fatal(err)
	}
	value.ExpiresAt = time.Now().Add(-time.Second)
	if err := issued.Set(t.Context(), chall.ID, value, time.Minute); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []struct{ method, path string }{{"GET", impl.imageURL(chall.ID)}, {"POST", impl.answerURL(chall.ID)}} {
		if w := request(t, mux, endpoint.method, endpoint.path, answer); w.Code != http.StatusNotFound {
			t.Fatalf("expired state status: %d", w.Code)
		}
	}
	if err := validate(impl, chall); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("expired challenge accepted: %v", err)
	}
}

type failingStore struct {
	store.Interface
	getErr, setErr error
}

func (s *failingStore) Get(ctx context.Context, key string) ([]byte, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.Interface.Get(ctx, key)
}
func (s *failingStore) Set(ctx context.Context, key string, value []byte, expiry time.Duration) error {
	if s.setErr != nil {
		return s.setErr
	}
	return s.Interface.Set(ctx, key, value, expiry)
}

func TestImageAnswerStoreFailures(t *testing.T) {
	for _, operation := range []string{"get", "set"} {
		t.Run(operation, func(t *testing.T) {
			impl := &Impl{}
			st := &failingStore{Interface: memory.New(t.Context())}
			mux := http.NewServeMux()
			if err := impl.Setup(mux, st); err != nil {
				t.Fatal(err)
			}
			chall := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
			sentinel := errors.New("store unavailable")
			if operation == "get" {
				st.getErr = sentinel
			} else {
				st.setErr = sentinel
			}
			if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard); !errors.Is(err, sentinel) {
				t.Fatalf("Head hid store failure: %v", err)
			}
			st.getErr = nil
			st.setErr = nil
			if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard); err != nil {
				t.Fatal(err)
			}
			answer := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
			if operation == "get" {
				st.getErr = sentinel
			} else {
				st.setErr = sentinel
			}
			if w := request(t, mux, "POST", impl.answerURL(chall.ID), answer); w.Code != http.StatusInternalServerError {
				t.Fatalf("store failure returned %d", w.Code)
			}
			if operation == "get" {
				if err := validate(impl, chall); !errors.Is(err, sentinel) {
					t.Fatalf("Validate hid store failure: %v", err)
				}
			}
		})
	}
}

func TestImageAnswerBasePrefixAndEscaping(t *testing.T) {
	previous := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previous })
	anubis.BasePrefix = "/nested"
	impl, mux, chall := setup(t)
	answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
	var out strings.Builder
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `src="/nested/.within.website/x/cmd/anubis/static/js/image-answer.mjs?cacheBuster=`) {
		t.Fatalf("missing prefixed bootstrap: %s", out.String())
	}
	anubis.BasePrefix = `/x"><script>bad</script>`
	out.Reset()
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "<script>bad") {
		t.Fatal("unsafe prefix in HTML")
	}
}

func TestImageAnswerConcurrentReload(t *testing.T) {
	impl, _, chall := setup(t)
	issued := impl.issued()
	before, err := issued.Get(t.Context(), chall.ID)
	if err != nil {
		t.Fatal(err)
	}
	failures := make(chan error, 20)
	for range 20 {
		go func() {
			failures <- impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard)
		}()
	}
	for range 20 {
		if err := <-failures; err != nil {
			t.Fatal(err)
		}
	}
	after, err := issued.Get(t.Context(), chall.ID)
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Fatal("concurrent reload changed answer or expiry")
	}
}

func TestImageAnswerBootstrapVersion(t *testing.T) {
	impl, _, chall := setup(t)
	var out strings.Builder
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "image-answer.mjs?cacheBuster=") {
		t.Fatalf("bootstrap has no version for immutable static caching: %s", out.String())
	}
}

func TestImageAnswerRejectsStaleCompletionAfterStateEviction(t *testing.T) {
	impl, mux, chall := setup(t)
	answer := answerFromImage(t, request(t, mux, "GET", impl.imageURL(chall.ID), ""))
	if w := request(t, mux, "POST", impl.answerURL(chall.ID), answer); w.Code != http.StatusNoContent {
		t.Fatalf("answer status: %d", w.Code)
	}
	if err := validate(impl, chall); err != nil {
		t.Fatal(err)
	}
	issued := impl.issued()
	if err := issued.Delete(t.Context(), chall.ID); err != nil {
		t.Fatal(err)
	}
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := validate(impl, chall); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("stale completion accepted after fresh pixels: %v", err)
	}
}

func TestImageAnswerLifetimeUsesChallengeIssuance(t *testing.T) {
	impl, _, _ := setup(t)
	for _, age := range []time.Duration{10 * time.Minute, 31 * time.Minute} {
		t.Run(age.String(), func(t *testing.T) {
			chall := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now().Add(-age)}
			err := impl.Head(httptest.NewRequest("GET", "/", nil), chall).Render(t.Context(), io.Discard)
			if age > lifetime {
				if err == nil {
					t.Fatal("old challenge issued fresh image state")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			issued := impl.issued()
			value, err := issued.Get(t.Context(), chall.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !value.ExpiresAt.Equal(chall.IssuedAt.Add(lifetime)) {
				t.Fatalf("expiry %v differs from challenge lifetime %v", value.ExpiresAt, chall.IssuedAt.Add(lifetime))
			}
		})
	}
}
