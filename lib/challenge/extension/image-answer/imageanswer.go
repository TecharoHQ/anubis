package imageanswer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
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
	statePrefix    = "ext:image-answer:issued:"
	completePrefix = "ext:image-answer:complete:"
	lifetime       = 30 * time.Minute
	answerBits     = 128
)

type state struct {
	Answer    string    `json:"answer"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Impl struct {
	st         store.Interface
	issueLocks [256]sync.Mutex
}

func init() { extension.Register("image-answer", &Impl{}) }

func (*Impl) RequiresJavaScript() bool { return true }

func (i *Impl) folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/image-answer"
}

func (i *Impl) imageFolder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/img/image-answer"
}

func (i *Impl) imageURL(id string) string  { return i.imageFolder() + "/" + id + ".png" }
func (i *Impl) answerURL(id string) string { return i.folder() + "/" + id + "/answer" }

func (i *Impl) Setup(mux *http.ServeMux, st store.Interface) error {
	i.st = st
	mux.HandleFunc("GET "+i.imageFolder()+"/{image}", i.renderImage)
	mux.HandleFunc("POST "+i.folder()+"/{challengeID}/answer", i.receiveAnswer)
	return nil
}

func (i *Impl) issued() store.JSON[state] {
	return store.JSON[state]{Underlying: i.st, Prefix: statePrefix}
}

func canonicalID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

func (i *Impl) getState(ctx context.Context, id string) (state, error) {
	if !canonicalID(id) {
		return state{}, store.ErrNotFound
	}
	issued := i.issued()
	value, err := issued.Get(ctx, id)
	if err != nil {
		return state{}, err
	}
	if !time.Now().Before(value.ExpiresAt) {
		return state{}, store.ErrNotFound
	}
	if len(value.Answer) != answerBits || strings.Trim(value.Answer, "01") != "" {
		return state{}, store.ErrCantDecode
	}
	return value, nil
}

func (i *Impl) ensureState(ctx context.Context, chall *challenge.Challenge) error {
	id := chall.ID
	expiresAt := chall.IssuedAt.Add(lifetime)
	if !time.Now().Before(expiresAt) {
		return store.ErrNotFound
	}
	if !canonicalID(id) {
		return challenge.ErrInvalidFormat
	}
	lockIndex := sha256.Sum256([]byte(id))
	lock := &i.issueLocks[lockIndex[0]]
	lock.Lock()
	defer lock.Unlock()
	issued := i.issued()
	if _, err := issued.Get(ctx, id); err == nil {
		_, err = i.getState(ctx, id)
		return err
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	random := make([]byte, answerBits/8)
	if _, err := rand.Read(random); err != nil {
		return err
	}
	answer := make([]byte, answerBits)
	for n := range answer {
		answer[n] = '0' + ((random[n/8] >> uint(7-n%8)) & 1)
	}
	return issued.Set(ctx, id, state{Answer: string(answer), ExpiresAt: expiresAt}, time.Until(expiresAt))
}

func escapedPath(path string) string { return html.EscapeString((&url.URL{Path: path}).EscapedPath()) }

func (i *Impl) Head(r *http.Request, chall *challenge.Challenge) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := i.ensureState(ctx, chall); err != nil {
			return err
		}
		script := (&url.URL{Path: strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/js/image-answer.mjs", RawQuery: url.Values{"cacheBuster": {anubis.Version}}.Encode()}).String()
		_, err := fmt.Fprintf(w, `<script src="%s" data-image-url="%s" data-answer-url="%s"></script>`, html.EscapeString(script), escapedPath(i.imageURL(chall.ID)), escapedPath(i.answerURL(chall.ID)))
		return err
	})
}

func resourceHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}

func stateError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusInternalServerError)
}

func (i *Impl) renderImage(w http.ResponseWriter, r *http.Request) {
	resourceHeaders(w)
	name := r.PathValue("image")
	if !strings.HasSuffix(name, ".png") {
		http.NotFound(w, r)
		return
	}
	value, err := i.getState(r.Context(), strings.TrimSuffix(name, ".png"))
	if err != nil {
		stateError(w, r, err)
		return
	}
	img := image.NewGray(image.Rect(0, 0, answerBits, 1))
	for x, bit := range value.Answer {
		var pixel uint8
		if bit == '1' {
			pixel = 255
		}
		img.SetGray(x, 0, color.Gray{Y: pixel})
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", fmt.Sprint(encoded.Len()))
	w.Write(encoded.Bytes()) //nolint:errcheck
}

func (i *Impl) receiveAnswer(w http.ResponseWriter, r *http.Request) {
	resourceHeaders(w)
	id := r.PathValue("challengeID")
	value, err := i.getState(r.Context(), id)
	if err != nil {
		stateError(w, r, err)
		return
	}
	answer, err := io.ReadAll(io.LimitReader(r.Body, answerBits+1))
	if err != nil || len(answer) != answerBits {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare(answer, []byte(value.Answer)) != 1 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	complete := store.JSON[string]{Underlying: i.st, Prefix: completePrefix}
	if err := complete.Set(r.Context(), id, value.Answer, time.Until(value.ExpiresAt)); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (i *Impl) Validate(r *http.Request, lg *slog.Logger, in *challenge.ValidateInput) error {
	value, err := i.getState(r.Context(), in.Challenge.ID)
	if err == nil {
		complete := store.JSON[string]{Underlying: i.st, Prefix: completePrefix}
		var answer string
		answer, err = complete.Get(r.Context(), in.Challenge.ID)
		if err == nil && subtle.ConstantTimeCompare([]byte(answer), []byte(value.Answer)) != 1 {
			err = store.ErrNotFound
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return challenge.NewError("image-answer", "Please ensure your browser has modern web standards enabled", fmt.Errorf("%w: image answer is missing or expired", challenge.ErrFailed))
	}
	if err != nil {
		lg.DebugContext(r.Context(), "store unavailable", "err", err)
	}
	return err
}
