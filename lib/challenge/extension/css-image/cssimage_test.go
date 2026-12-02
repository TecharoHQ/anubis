package cssimage

import (
	"context"
	"errors"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/challenge/extension"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/google/uuid"
)

func setup(t *testing.T) (extension.Impl, *http.ServeMux, store.Interface, *challenge.Challenge, string) {
	t.Helper()
	impl, ok := extension.Get("css-image")
	if !ok {
		t.Fatal("css-image extension is not registered")
	}
	st := memory.New(t.Context())
	mux := http.NewServeMux()
	if err := impl.Setup(mux, st); err != nil {
		t.Fatal(err)
	}
	ch := &challenge.Challenge{ID: uuid.NewString()}
	var out strings.Builder
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), ch).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	return impl, mux, st, ch, out.String()
}

func request(t *testing.T, mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rw := httptest.NewRecorder()
	mux.ServeHTTP(rw, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rw
}

func validate(impl extension.Impl, ch *challenge.Challenge) error {
	return impl.Validate(httptest.NewRequest("GET", "/", nil), slog.Default(), &challenge.ValidateInput{Challenge: ch})
}

func cssURL(ch *challenge.Challenge) string {
	return anubis.BasePrefix + "/.within.website/x/cmd/anubis/ext/css-image/" + ch.ID + "/style.css"
}
func completeURL(ch *challenge.Challenge) string {
	return anubis.BasePrefix + "/.within.website/x/cmd/anubis/ext/css-image/" + ch.ID + "/complete"
}

func imageURL(t *testing.T, rw *httptest.ResponseRecorder) string {
	t.Helper()
	match := regexp.MustCompile(`url\("([^"]+)"\)`).FindStringSubmatch(rw.Body.String())
	if len(match) != 2 {
		t.Fatalf("image URL missing in CSS: %s", rw.Body.String())
	}
	return match[1]
}

func TestCSSImage(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		css, image, complete, pass bool
	}{
		{name: "nothing"}, {name: "css only", css: true}, {name: "css and image", css: true, image: true}, {name: "complete chain", css: true, image: true, complete: true, pass: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			impl, mux, _, ch, head := setup(t)
			if strings.Contains(head, "static/img/") {
				t.Fatal("image URL leaked into head")
			}
			if !strings.Contains(head, `data-css-url="`+cssURL(ch)+`"`) {
				t.Fatalf("head missing CSS URL: %s", head)
			}
			if tc.css {
				css := request(t, mux, "GET", cssURL(ch), "")
				if css.Code != 200 || css.Header().Get("Content-Type") != "text/css; charset=utf-8" {
					t.Fatalf("bad CSS response: %d %v", css.Code, css.Header())
				}
				if !strings.Contains(css.Header().Get("Cache-Control"), "no-store") {
					t.Fatal("CSS is cacheable")
				}
				imgURL := imageURL(t, css)
				if tc.image {
					img := request(t, mux, "GET", imgURL, "")
					if img.Code != 200 || img.Header().Get("Content-Type") != "image/png" {
						t.Fatalf("bad image response: %d %v", img.Code, img.Header())
					}
					if !strings.Contains(img.Header().Get("Cache-Control"), "no-store") {
						t.Fatal("image is cacheable")
					}
					if _, err := png.Decode(strings.NewReader(img.Body.String())); err != nil {
						t.Fatal(err)
					}
					if tc.complete {
						token := strings.TrimSuffix(imgURL[strings.LastIndex(imgURL, "/")+1:], ".png")
						done := request(t, mux, "POST", completeURL(ch), token)
						if done.Code != http.StatusNoContent {
							t.Fatalf("completion failed: %d %s", done.Code, done.Body.String())
						}
					}
				}
			}
			if err := validate(impl, ch); (err == nil) != tc.pass {
				t.Fatalf("pass=%v, validation=%v", tc.pass, err)
			}
		})
	}
}

func TestCSSImageReloadAndIsolation(t *testing.T) {
	impl, mux, _, ch, _ := setup(t)
	first := imageURL(t, request(t, mux, "GET", cssURL(ch), ""))
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), ch).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	second := imageURL(t, request(t, mux, "GET", cssURL(ch), ""))
	if first != second {
		t.Fatal("reload changed image URL")
	}
	other := &challenge.Challenge{ID: uuid.NewString()}
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), other).Render(t.Context(), io.Discard); err != nil {
		t.Fatal(err)
	}
	token := strings.TrimSuffix(first[strings.LastIndex(first, "/")+1:], ".png")
	for _, tc := range []struct {
		method, path, body string
		status             int
	}{
		{"GET", strings.Replace(first, ch.ID, other.ID, 1), "", 404},
		{"POST", completeURL(other), token, 403},
		{"POST", completeURL(ch), token, 403},
		{"GET", strings.Replace(cssURL(ch), ch.ID, "invalid", 1), "", 404},
		{"GET", strings.Replace(cssURL(ch), ch.ID, uuid.NewString(), 1), "", 404},
		{"POST", completeURL(ch), strings.Repeat("x", 10000), 413},
	} {
		rw := request(t, mux, tc.method, tc.path, tc.body)
		if rw.Code != tc.status {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, rw.Code, tc.status)
		}
	}
}

type failingStore struct {
	store.Interface
	getErr, setErr error
}

func (s failingStore) Get(ctx context.Context, key string) ([]byte, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	return s.Interface.Get(ctx, key)
}
func (s failingStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if s.setErr != nil {
		return s.setErr
	}
	return s.Interface.Set(ctx, key, value, ttl)
}

func TestCSSImageStoreFailures(t *testing.T) {
	for _, tc := range []struct {
		name           string
		getErr, setErr error
	}{
		{"read", store.ErrCantDecode, nil}, {"write", nil, store.ErrCantEncode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			impl, ok := extension.Get("css-image")
			if !ok {
				t.Fatal("css-image extension is not registered")
			}
			st := failingStore{Interface: memory.New(t.Context()), getErr: tc.getErr, setErr: tc.setErr}
			if err := impl.Setup(http.NewServeMux(), st); err != nil {
				t.Fatal(err)
			}
			err := impl.Head(httptest.NewRequest("GET", "/", nil), &challenge.Challenge{ID: uuid.NewString()}).Render(t.Context(), io.Discard)
			wanted := tc.getErr
			if wanted == nil {
				wanted = tc.setErr
			}
			if !errors.Is(err, wanted) {
				t.Fatalf("got %v want %v", err, wanted)
			}
		})
	}
}

func TestCSSImagePrefix(t *testing.T) {
	old := anubis.BasePrefix
	anubis.BasePrefix = "/test"
	t.Cleanup(func() { anubis.BasePrefix = old })
	_, mux, _, ch, head := setup(t)
	if !strings.Contains(head, `src="/test/.within.website/x/cmd/anubis/static/js/css-image.mjs?cacheBuster=`) {
		t.Fatalf("missing prefix: %s", head)
	}
	css := request(t, mux, "GET", cssURL(ch), "")
	img := imageURL(t, css)
	if !strings.HasPrefix(img, "/test/.within.website/x/cmd/anubis/static/img/") {
		t.Fatal(img)
	}
	if got := request(t, mux, "GET", img, ""); got.Code != 200 {
		t.Fatalf("prefixed image: %d", got.Code)
	}
}

func TestCSSImageExpiredState(t *testing.T) {
	impl, mux, st, ch, _ := setup(t)
	states := store.JSON[map[string]any]{Underlying: st, Prefix: "ext:css-image:issued:"}
	value, err := states.Get(t.Context(), ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	value["expiresAt"] = time.Now().Add(-time.Second)
	if err := states.Set(t.Context(), ch.ID, value, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := validate(impl, ch); !errors.Is(err, challenge.ErrFailed) {
		t.Fatalf("expired state accepted: %v", err)
	}
	if got := request(t, mux, "GET", cssURL(ch), ""); got.Code != 404 {
		t.Fatalf("expired CSS request got %d", got.Code)
	}
	if err := impl.Head(httptest.NewRequest("GET", "/", nil), ch).Render(t.Context(), io.Discard); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired state refreshed: %v", err)
	}
}

func TestCSSImageStoreErrorsRejectResourcesAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name           string
		getErr, setErr error
	}{
		{"read", store.ErrCantDecode, nil}, {"write", nil, store.ErrCantEncode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			impl, mux, st, ch, _ := setup(t)
			image := imageURL(t, request(t, mux, "GET", cssURL(ch), ""))
			if rw := request(t, mux, "GET", image, ""); rw.Code != 200 {
				t.Fatal(rw.Code)
			}
			if err := impl.Setup(http.NewServeMux(), failingStore{Interface: st, getErr: tc.getErr, setErr: tc.setErr}); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{cssURL(ch), image} {
				if rw := request(t, mux, "GET", path, ""); rw.Code != 500 {
					t.Errorf("failed store accepted %s: %d", path, rw.Code)
				}
			}
			token := strings.TrimSuffix(image[strings.LastIndex(image, "/")+1:], ".png")
			if rw := request(t, mux, "POST", completeURL(ch), token); rw.Code != 500 {
				t.Fatalf("failed completion write accepted: %d", rw.Code)
			}
			if err := validate(impl, ch); err == nil {
				t.Fatal("failed state validation passed")
			}
		})
	}
}

func TestCSSImageImageAloneIsInsufficient(t *testing.T) {
	impl, mux, st, ch, _ := setup(t)
	states := store.JSON[map[string]any]{Underlying: st, Prefix: "ext:css-image:issued:"}
	value, err := states.Get(t.Context(), ch.ID)
	if err != nil {
		t.Fatal(err)
	}
	token := value["token"].(string)
	path := anubis.BasePrefix + "/.within.website/x/cmd/anubis/static/img/css-image/" + ch.ID + "/" + token + ".png"
	if rw := request(t, mux, "GET", path, ""); rw.Code != 200 {
		t.Fatal(rw.Code)
	}
	if rw := request(t, mux, "POST", completeURL(ch), token); rw.Code != 403 {
		t.Fatal(rw.Code)
	}
	if err := validate(impl, ch); err == nil {
		t.Fatal("image alone accepted")
	}
}
