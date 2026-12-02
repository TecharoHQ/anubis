package cssimage

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/TecharoHQ/anubis"
	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/challenge/extension"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/a-h/templ"
	"github.com/google/uuid"
)

const (
	statePrefix    = "ext:css-image:issued:"
	cssPrefix      = "ext:css-image:css:"
	imagePrefix    = "ext:css-image:image:"
	completePrefix = "ext:css-image:complete:"
	lifetime       = 30 * time.Minute
)

type issuance struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Impl struct {
	st         store.Interface
	issueLocks [256]sync.Mutex
}

func init() { extension.Register("css-image", &Impl{}) }

func (*Impl) RequiresJavaScript() bool { return true }

func folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/css-image"
}
func imageFolder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/img/css-image"
}
func escapedPath(path string) string { return (&url.URL{Path: path}).EscapedPath() }

func (i *Impl) Setup(mux *http.ServeMux, st store.Interface) error {
	i.st = st
	mux.HandleFunc("GET "+folder()+"/{challengeID}/style.css", i.renderCSS)
	mux.HandleFunc("GET "+imageFolder()+"/{challengeID}/{image}", i.renderImage)
	mux.HandleFunc("POST "+folder()+"/{challengeID}/complete", i.complete)
	return nil
}

func (i *Impl) states() store.JSON[issuance] {
	return store.JSON[issuance]{Underlying: i.st, Prefix: statePrefix}
}

func (i *Impl) issue(ctx context.Context, ch *challenge.Challenge) (issuance, error) {
	lockIndex := sha256.Sum256([]byte(ch.ID))
	lock := &i.issueLocks[lockIndex[0]]
	lock.Lock()
	defer lock.Unlock()
	id, err := uuid.Parse(ch.ID)
	if err != nil || id.String() != ch.ID {
		return issuance{}, fmt.Errorf("%w: invalid challenge ID", challenge.ErrFailed)
	}
	states := i.states()
	state, err := states.Get(ctx, ch.ID)
	if err == nil {
		if !time.Now().Before(state.ExpiresAt) {
			return issuance{}, store.ErrNotFound
		}
		return state, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return issuance{}, err
	}
	expires := time.Now().Add(lifetime)
	if !ch.IssuedAt.IsZero() {
		expires = ch.IssuedAt.Add(lifetime)
	}
	if !time.Now().Before(expires) {
		return issuance{}, store.ErrNotFound
	}
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return issuance{}, err
	}
	state = issuance{Token: hex.EncodeToString(token), ExpiresAt: expires}
	if err := states.Set(ctx, ch.ID, state, time.Until(expires)); err != nil {
		return issuance{}, err
	}
	return state, nil
}

func (i *Impl) Head(r *http.Request, ch *challenge.Challenge) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := i.issue(ctx, ch); err != nil {
			return err
		}
		script := escapedPath(strings.TrimSuffix(anubis.BasePrefix, "/")+"/.within.website/x/cmd/anubis/static/js/css-image.mjs") + "?cacheBuster=" + url.QueryEscape(anubis.Version)
		css := escapedPath(folder() + "/" + ch.ID + "/style.css")
		complete := escapedPath(folder() + "/" + ch.ID + "/complete")
		_, err := fmt.Fprintf(w, `<script src="%s" data-css-url="%s" data-complete-url="%s" data-probe-id="anubis-css-image-%s"></script>`, html.EscapeString(script), html.EscapeString(css), html.EscapeString(complete), ch.ID)
		return err
	})
}

func (i *Impl) issued(ctx context.Context, id string) (issuance, error) {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.String() != id {
		return issuance{}, store.ErrNotFound
	}
	states := i.states()
	state, err := states.Get(ctx, id)
	if err != nil {
		return issuance{}, err
	}
	if !time.Now().Before(state.ExpiresAt) || len(state.Token) != 32 {
		return issuance{}, store.ErrNotFound
	}
	return state, nil
}

func (i *Impl) readIssued(w http.ResponseWriter, r *http.Request) (issuance, bool) {
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	state, err := i.issued(r.Context(), r.PathValue("challengeID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return issuance{}, false
	}
	return state, true
}

func (i *Impl) record(ctx context.Context, prefix, id string, state issuance) error {
	seen := store.JSON[string]{Underlying: i.st, Prefix: prefix}
	return seen.Set(ctx, id, state.Token, time.Until(state.ExpiresAt))
}

func (i *Impl) seen(ctx context.Context, prefix, id string, state issuance) error {
	seen := store.JSON[string]{Underlying: i.st, Prefix: prefix}
	token, err := seen.Get(ctx, id)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(token), []byte(state.Token)) != 1 {
		return store.ErrNotFound
	}
	return nil
}

func (i *Impl) renderCSS(w http.ResponseWriter, r *http.Request) {
	state, ok := i.readIssued(w, r)
	if !ok {
		return
	}
	id := r.PathValue("challengeID")
	if err := i.record(r.Context(), cssPrefix, id, state); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	imageURL := escapedPath(imageFolder() + "/" + id + "/" + state.Token + ".png")
	fmt.Fprintf(w, `#anubis-css-image-%s{background-image:url("%s")}`, id, imageURL) //nolint:errcheck
}

func (i *Impl) renderImage(w http.ResponseWriter, r *http.Request) {
	state, ok := i.readIssued(w, r)
	if !ok {
		return
	}
	if subtle.ConstantTimeCompare([]byte(r.PathValue("image")), []byte(state.Token+".png")) != 1 {
		http.NotFound(w, r)
		return
	}
	var data bytes.Buffer
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.SetRGBA(0, 0, color.RGBA{A: 255})
	if err := png.Encode(&data, pixel); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err := i.record(r.Context(), imagePrefix, r.PathValue("challengeID"), state); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(data.Bytes()) //nolint:errcheck
}

func (i *Impl) complete(w http.ResponseWriter, r *http.Request) {
	state, ok := i.readIssued(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32))
	if err != nil {
		w.WriteHeader(http.StatusRequestEntityTooLarge)
		return
	}
	if subtle.ConstantTimeCompare(body, []byte(state.Token)) != 1 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	id := r.PathValue("challengeID")
	for _, prefix := range []string{cssPrefix, imagePrefix} {
		if err := i.seen(r.Context(), prefix, id, state); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				w.WriteHeader(http.StatusForbidden)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
			return
		}
	}
	if err := i.record(r.Context(), completePrefix, id, state); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (i *Impl) Validate(r *http.Request, lg *slog.Logger, in *challenge.ValidateInput) error {
	state, err := i.issued(r.Context(), in.Challenge.ID)
	if err == nil {
		for _, prefix := range []string{cssPrefix, imagePrefix, completePrefix} {
			if err = i.seen(r.Context(), prefix, in.Challenge.ID, state); err != nil {
				break
			}
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return challenge.NewError("css-image", "Please ensure your browser can load stylesheets and images", fmt.Errorf("%w: CSS image chain is incomplete", challenge.ErrFailed))
	}
	if err != nil {
		lg.DebugContext(r.Context(), "store unavailable", "err", err)
	}
	return err
}
