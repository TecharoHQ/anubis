package svganswer

import (
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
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
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	impl, ok := extension.Get("svg-answer")
	if !ok {
		t.Fatal("svg-answer is not registered")
	}
	f := fixture{impl: impl, mux: http.NewServeMux(), st: memory.New(t.Context()), chall: &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}}
	if err := impl.Setup(f.mux, f.st); err != nil {
		t.Fatal(err)
	}
	if err := f.head(t, f.chall, io.Discard); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f fixture) head(t *testing.T, ch *challenge.Challenge, w io.Writer) error {
	t.Helper()
	return f.impl.Head(httptest.NewRequest("GET", "/", nil), ch).Render(t.Context(), w)
}

func (f fixture) request(t *testing.T, method, resource, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	path := strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/svg-answer/" + f.chall.ID + "/" + resource
	f.mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
		t.Error("missing no-store header")
	}
	return w
}

func (f fixture) validate() error {
	return f.impl.Validate(httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.ValidateInput{Challenge: f.chall})
}

// Recover geometry from the SVG resource independently of the stored answer.
func geometryAnswer(t *testing.T, body string) string {
	t.Helper()
	type transform struct{ sx, sy, tx, ty int }
	stack := []transform{{sx: 1, sy: 1}}
	decoder := xml.NewDecoder(strings.NewReader(body))
	var answers []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		switch element := token.(type) {
		case xml.StartElement:
			attrs := make(map[string]string)
			for _, attr := range element.Attr {
				attrs[attr.Name.Local] = attr.Value
			}
			switch element.Name.Local {
			case "svg":
				if element.Name.Space != "http://www.w3.org/2000/svg" || attrs["viewBox"] != "0 0 256 256" {
					t.Fatal("invalid SVG root")
				}
			case "g":
				var tx, ty, sx, sy int
				if _, err := fmt.Sscanf(attrs["transform"], "translate(%d %d) scale(%d %d)", &tx, &ty, &sx, &sy); err != nil {
					t.Fatal(err)
				}
				p := stack[len(stack)-1]
				stack = append(stack, transform{sx: p.sx * sx, sy: p.sy * sy, tx: p.tx + p.sx*tx, ty: p.ty + p.sy*ty})
			case "rect":
				var x, y, w, h int
				if _, err := fmt.Sscan(attrs["x"], &x); err != nil {
					t.Fatal(err)
				}
				if _, err := fmt.Sscan(attrs["y"], &y); err != nil {
					t.Fatal(err)
				}
				if _, err := fmt.Sscan(attrs["width"], &w); err != nil {
					t.Fatal(err)
				}
				if _, err := fmt.Sscan(attrs["height"], &h); err != nil {
					t.Fatal(err)
				}
				p := stack[len(stack)-1]
				answers = append(answers, fmt.Sprintf("%d,%d,%d,%d", p.tx+p.sx*x, p.ty+p.sy*y, p.sx*w, p.sy*h))
			default:
				t.Fatalf("unexpected SVG element %s", element.Name.Local)
			}
		case xml.EndElement:
			if element.Name.Local == "g" {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(answers) != 8 {
		t.Fatalf("wanted 8 rectangles, got %d", len(answers))
	}
	return strings.Join(answers, ";")
}

func TestSVGAnswerRequiresGeometry(t *testing.T) {
	f := newFixture(t)
	if err := f.validate(); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("missing answer accepted: %v", err)
	}
	w := f.request(t, "GET", "scene.svg", "")
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml; charset=utf-8" {
		t.Fatalf("invalid scene: %d %v", w.Code, w.Header())
	}
	answer := geometryAnswer(t, w.Body.String())
	if err := f.validate(); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("scene request accepted: %v", err)
	}
	for _, body := range []string{"", "wrong", strings.Repeat("a", 513)} {
		if w := f.request(t, "POST", "answer", body); w.Code < 400 {
			t.Fatalf("invalid answer accepted: %q", body)
		}
	}
	if w := f.request(t, "POST", "answer", answer); w.Code != http.StatusNoContent {
		t.Fatalf("geometry rejected: %d", w.Code)
	}
	if err := f.validate(); err != nil {
		t.Fatal(err)
	}
}

func TestSVGAnswerReloadIsolationAndStaleCompletion(t *testing.T) {
	f := newFixture(t)
	first := f.request(t, "GET", "scene.svg", "").Body.String()
	answer := geometryAnswer(t, first)
	var html strings.Builder
	if err := f.head(t, f.chall, &html); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html.String(), answer) || !strings.Contains(html.String(), "?cacheBuster=") {
		t.Fatal("invalid bootstrap")
	}
	if next := f.request(t, "GET", "scene.svg", "").Body.String(); next != first {
		t.Fatal("reload changed scene")
	}
	other := f
	other.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	if err := other.head(t, other.chall, io.Discard); err != nil {
		t.Fatal(err)
	}
	if w := other.request(t, "POST", "answer", answer); w.Code != http.StatusForbidden {
		t.Fatal("cross-challenge answer accepted")
	}
	if w := f.request(t, "POST", "answer", answer); w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	if err := f.st.Delete(t.Context(), "ext:svg-answer:issued:"+f.chall.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.head(t, f.chall, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := f.validate(); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("stale completion accepted: %v", err)
	}
}

func TestSVGAnswerMissingExpiredAndMalformedState(t *testing.T) {
	for _, mode := range []string{"missing", "expired", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			switch mode {
			case "missing":
				if err := f.st.Delete(t.Context(), "ext:svg-answer:issued:"+f.chall.ID); err != nil {
					t.Fatal(err)
				}
			case "expired":
				states := store.JSON[map[string]any]{Underlying: f.st, Prefix: "ext:svg-answer:issued:"}
				state, err := states.Get(t.Context(), f.chall.ID)
				if err != nil {
					t.Fatal(err)
				}
				state["expiresAt"] = time.Now().Add(-time.Second)
				if err := states.Set(t.Context(), f.chall.ID, state, time.Minute); err != nil {
					t.Fatal(err)
				}
			case "malformed":
				f.chall.ID = "invalid"
			}
			if w := f.request(t, "GET", "scene.svg", ""); w.Code != http.StatusNotFound {
				t.Fatal(w.Code)
			}
			if w := f.request(t, "POST", "answer", "wrong"); w.Code != http.StatusNotFound {
				t.Fatal(w.Code)
			}
			if err := f.validate(); !errors.Is(err, challenge.ErrFailed) {
				t.Fatalf("invalid state accepted: %v", err)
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

func TestSVGAnswerStoreFailures(t *testing.T) {
	for _, mode := range []string{"get", "set"} {
		t.Run(mode, func(t *testing.T) {
			f := newFixture(t)
			answer := geometryAnswer(t, f.request(t, "GET", "scene.svg", "").Body.String())
			broken := failingStore{Interface: f.st, get: mode == "get", set: mode == "set"}
			if err := f.impl.Setup(http.NewServeMux(), broken); err != nil {
				t.Fatal(err)
			}
			if w := f.request(t, "POST", "answer", answer); w.Code != http.StatusInternalServerError {
				t.Fatal(w.Code)
			}
			if err := f.validate(); err == nil {
				t.Fatal("store failure accepted")
			}
			ch := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
			if err := f.head(t, ch, io.Discard); err == nil {
				t.Fatal("head hid store failure")
			}
		})
	}
}

func TestSVGAnswerPrefixEscapingAndConcurrentReload(t *testing.T) {
	previous := anubis.BasePrefix
	t.Cleanup(func() { anubis.BasePrefix = previous })
	anubis.BasePrefix = "/nested"
	f := newFixture(t)
	first := f.request(t, "GET", "scene.svg", "").Body.String()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if err := f.head(t, f.chall, io.Discard); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if next := f.request(t, "GET", "scene.svg", "").Body.String(); next != first {
		t.Fatal("concurrent reload changed scene")
	}
	anubis.BasePrefix = `/x"><script>bad</script>`
	var html strings.Builder
	if err := f.head(t, f.chall, &html); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(html.String(), "<script>bad") {
		t.Fatal("unsafe prefix in bootstrap")
	}
}

func TestSVGAnswerRejectsExpiredIssuance(t *testing.T) {
	f := newFixture(t)
	f.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now().Add(-31 * time.Minute)}
	if err := f.head(t, f.chall, io.Discard); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired challenge created fresh geometry: %v", err)
	}
}

func TestSVGAnswerConcurrentInitialIssuance(t *testing.T) {
	f := newFixture(t)
	f.chall = &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	var wg sync.WaitGroup
	scenes := make(chan string, 20)
	for range 20 {
		wg.Go(func() {
			if err := f.head(t, f.chall, io.Discard); err != nil {
				t.Error(err)
				return
			}
			scenes <- f.request(t, "GET", "scene.svg", "").Body.String()
		})
	}
	wg.Wait()
	close(scenes)
	first := ""
	for scene := range scenes {
		if first == "" {
			first = scene
		}
		if scene != first {
			t.Fatal("concurrent initial issuance changed geometry")
		}
	}
}

type blockedIssuanceStore struct {
	store.Interface
	key     string
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (s *blockedIssuanceStore) Get(ctx context.Context, key string) ([]byte, error) {
	if key == s.key {
		s.once.Do(func() { close(s.entered) })
		select {
		case <-s.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return s.Interface.Get(ctx, key)
}

func TestSVGAnswerUnrelatedIssuanceDoesNotBlock(t *testing.T) {
	f := newFixture(t)
	first := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	second := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	for sha256.Sum256([]byte(first.ID))[0] == sha256.Sum256([]byte(second.ID))[0] {
		second.ID = uuid.NewString()
	}
	st := &blockedIssuanceStore{Interface: f.st, key: "ext:svg-answer:issued:" + first.ID, entered: make(chan struct{}), release: make(chan struct{})}
	if err := f.impl.Setup(http.NewServeMux(), st); err != nil {
		t.Fatal(err)
	}
	firstDone := make(chan error, 1)
	go func() { firstDone <- f.head(t, first, io.Discard) }()
	defer func() {
		close(st.release)
		if err := <-firstDone; err != nil {
			t.Error(err)
		}
	}()
	<-st.entered
	secondDone := make(chan error, 1)
	go func() { secondDone <- f.head(t, second, io.Discard) }()
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("unrelated challenge blocked behind store operation")
	}
}
