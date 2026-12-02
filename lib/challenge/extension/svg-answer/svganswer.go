package svganswer

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"html"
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
	statePrefix    = "ext:svg-answer:issued:"
	completePrefix = "ext:svg-answer:complete:"
	lifetime       = 30 * time.Minute
	answerLimit    = 512
	rectangleCount = 8
)

type state struct {
	Scene     string    `json:"scene"`
	Answer    string    `json:"answer"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Impl struct {
	st         store.Interface
	issueLocks [256]sync.Mutex
}

func init() { extension.Register("svg-answer", &Impl{}) }

func (*Impl) RequiresJavaScript() bool { return true }

func folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/svg-answer"
}

func (i *Impl) Setup(mux *http.ServeMux, st store.Interface) error {
	i.st = st
	mux.HandleFunc("GET "+folder()+"/{challengeID}/scene.svg", i.scene)
	mux.HandleFunc("POST "+folder()+"/{challengeID}/answer", i.answer)
	return nil
}

func (i *Impl) states() store.JSON[state] {
	return store.JSON[state]{Underlying: i.st, Prefix: statePrefix}
}
func (i *Impl) completed() store.JSON[string] {
	return store.JSON[string]{Underlying: i.st, Prefix: completePrefix}
}

func canonicalID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

func (i *Impl) getState(ctx context.Context, id string) (state, error) {
	if !canonicalID(id) {
		return state{}, store.ErrNotFound
	}
	states := i.states()
	value, err := states.Get(ctx, id)
	if err != nil {
		return state{}, err
	}
	if !time.Now().Before(value.ExpiresAt) {
		return state{}, store.ErrNotFound
	}
	if value.Scene == "" || value.Answer == "" || len(value.Answer) > answerLimit {
		return state{}, store.ErrCantDecode
	}
	return value, nil
}

func generateScene() (string, string, error) {
	var random [rectangleCount * 12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", "", err
	}
	var scene strings.Builder
	scene.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">`)
	answers := make([]string, rectangleCount)
	for index := range rectangleCount {
		v := random[index*12 : (index+1)*12]
		// Each rectangle has four independent 8-bit geometry values before transforms.
		x, y, w, h := int(v[0])-128, int(v[1])-128, int(v[2])+1, int(v[3])+1
		tx1, ty1, sx1, sy1 := int(v[4])-128, int(v[5])-128, int(v[6]%4)+1, int(v[7]%4)+1
		tx2, ty2, sx2, sy2 := int(v[8])-128, int(v[9])-128, int(v[10]%4)+1, int(v[11]%4)+1
		scene.WriteString(fmt.Sprintf(`<g transform="translate(%d %d) scale(%d %d)"><g transform="translate(%d %d) scale(%d %d)"><rect id="rect-%d" x="%d" y="%d" width="%d" height="%d"/></g></g>`, tx1, ty1, sx1, sy1, tx2, ty2, sx2, sy2, index, x, y, w, h))
		answers[index] = fmt.Sprintf("%d,%d,%d,%d", tx1+sx1*(tx2+sx2*x), ty1+sy1*(ty2+sy2*y), sx1*sx2*w, sy1*sy2*h)
	}
	scene.WriteString("</svg>")
	return scene.String(), strings.Join(answers, ";"), nil
}

func (i *Impl) issue(ctx context.Context, ch *challenge.Challenge) error {
	if !canonicalID(ch.ID) {
		return challenge.ErrInvalidFormat
	}
	expires := ch.IssuedAt.Add(lifetime)
	if !time.Now().Before(expires) {
		return store.ErrNotFound
	}
	index := sha256.Sum256([]byte(ch.ID))
	lock := &i.issueLocks[index[0]]
	lock.Lock()
	defer lock.Unlock()
	states := i.states()
	if _, err := states.Get(ctx, ch.ID); err == nil {
		_, err = i.getState(ctx, ch.ID)
		return err
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	scene, answer, err := generateScene()
	if err != nil {
		return err
	}
	return states.Set(ctx, ch.ID, state{Scene: scene, Answer: answer, ExpiresAt: expires}, time.Until(expires))
}

func (i *Impl) Head(r *http.Request, ch *challenge.Challenge) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := i.issue(ctx, ch); err != nil {
			return err
		}
		asset := (&url.URL{Path: strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/js/svg-answer.mjs", RawQuery: url.Values{"cacheBuster": {anubis.Version}}.Encode()}).String()
		escape := func(path string) string { return html.EscapeString((&url.URL{Path: path}).EscapedPath()) }
		path := folder() + "/" + ch.ID
		_, err := fmt.Fprintf(w, `<script src="%s" data-scene-url="%s" data-answer-url="%s"></script>`, html.EscapeString(asset), escape(path+"/scene.svg"), escape(path+"/answer"))
		return err
	})
}

func (i *Impl) resourceState(w http.ResponseWriter, r *http.Request) (state, bool) {
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	value, err := i.getState(r.Context(), r.PathValue("challengeID"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			http.NotFound(w, r)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		return state{}, false
	}
	return value, true
}

func (i *Impl) scene(w http.ResponseWriter, r *http.Request) {
	value, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	io.WriteString(w, value.Scene) //nolint:errcheck
}

func (i *Impl) answer(w http.ResponseWriter, r *http.Request) {
	value, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, answerLimit))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare(body, []byte(value.Answer)) != 1 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	complete := i.completed()
	if err := complete.Set(r.Context(), r.PathValue("challengeID"), value.Answer, time.Until(value.ExpiresAt)); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (i *Impl) Validate(r *http.Request, lg *slog.Logger, in *challenge.ValidateInput) error {
	value, err := i.getState(r.Context(), in.Challenge.ID)
	if err == nil {
		complete := i.completed()
		var answer string
		answer, err = complete.Get(r.Context(), in.Challenge.ID)
		if err == nil && subtle.ConstantTimeCompare([]byte(answer), []byte(value.Answer)) != 1 {
			err = store.ErrNotFound
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return challenge.NewError("svg-answer", "Please ensure your browser has modern web standards enabled", fmt.Errorf("%w: SVG geometry answer is missing or expired", challenge.ErrFailed))
	}
	if err != nil {
		lg.DebugContext(r.Context(), "store unavailable", "err", err)
	}
	return err
}
