package workerhandshake

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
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
	statePrefix    = "ext:worker-handshake:issued:"
	completePrefix = "ext:worker-handshake:complete:"
	lifetime       = 30 * time.Minute
	answerLength   = 65
)

type issued struct {
	Token     string    `json:"token"`
	Nonce     string    `json:"nonce"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s issued) answer() string { return s.Token + ":" + s.Nonce }

type Impl struct {
	st         store.Interface
	issueLocks [256]sync.Mutex
}

func init() { extension.Register("worker-handshake", &Impl{}) }

func (*Impl) RequiresJavaScript() bool { return true }

func (i *Impl) folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/worker-handshake"
}

func (i *Impl) states() *store.JSON[issued] {
	return &store.JSON[issued]{Underlying: i.st, Prefix: statePrefix}
}

func (i *Impl) completed() *store.JSON[string] {
	return &store.JSON[string]{Underlying: i.st, Prefix: completePrefix}
}

func (i *Impl) Setup(mux *http.ServeMux, st store.Interface) error {
	i.st = st
	mux.HandleFunc("GET "+i.folder()+"/{challengeID}/worker.js", i.worker)
	mux.HandleFunc("GET "+i.folder()+"/{challengeID}/helper.js", i.helper)
	mux.HandleFunc("POST "+i.folder()+"/{challengeID}/answer", i.answer)
	return nil
}

func canonicalID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

func validSecret(value string) bool {
	if len(value) != 32 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func (i *Impl) state(ctx context.Context, id string) (issued, error) {
	if !canonicalID(id) {
		return issued{}, store.ErrNotFound
	}
	state, err := i.states().Get(ctx, id)
	if err != nil {
		return issued{}, err
	}
	if !time.Now().Before(state.ExpiresAt) {
		return issued{}, store.ErrNotFound
	}
	if !validSecret(state.Token) || !validSecret(state.Nonce) {
		return issued{}, store.ErrCantDecode
	}
	return state, nil
}

func (i *Impl) issue(ctx context.Context, ch *challenge.Challenge) (issued, error) {
	if !canonicalID(ch.ID) {
		return issued{}, store.ErrNotFound
	}
	expires := ch.IssuedAt.Add(lifetime)
	if !time.Now().Before(expires) {
		return issued{}, store.ErrNotFound
	}
	index := sha256.Sum256([]byte(ch.ID))
	lock := &i.issueLocks[index[0]]
	lock.Lock()
	defer lock.Unlock()
	if value, err := i.states().Get(ctx, ch.ID); err == nil {
		if !time.Now().Before(value.ExpiresAt) {
			return issued{}, store.ErrNotFound
		}
		if !validSecret(value.Token) || !validSecret(value.Nonce) {
			return issued{}, store.ErrCantDecode
		}
		return value, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return issued{}, err
	}
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return issued{}, err
	}
	value := issued{Token: hex.EncodeToString(random[:16]), Nonce: hex.EncodeToString(random[16:]), ExpiresAt: expires}
	if err := i.states().Set(ctx, ch.ID, value, time.Until(expires)); err != nil {
		return issued{}, err
	}
	return value, nil
}

func (i *Impl) Head(r *http.Request, ch *challenge.Challenge) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		state, err := i.issue(ctx, ch)
		if err != nil {
			return err
		}
		escape := func(path string) string { return html.EscapeString((&url.URL{Path: path}).EscapedPath()) }
		asset := strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/js/worker-handshake.mjs"
		base := i.folder() + "/" + ch.ID
		_, err = fmt.Fprintf(w, `<script src="%s?cacheBuster=%s" data-worker-url="%s" data-answer-url="%s" data-nonce="%s"></script>`, escape(asset), html.EscapeString(url.QueryEscape(anubis.Version)), escape(base+"/worker.js"), escape(base+"/answer"), state.Nonce)
		return err
	})
}

func (i *Impl) resourceState(w http.ResponseWriter, r *http.Request) (issued, bool) {
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	state, err := i.state(r.Context(), r.PathValue("challengeID"))
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)
		return issued{}, false
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return issued{}, false
	}
	return state, true
}

func (i *Impl) worker(w http.ResponseWriter, r *http.Request) {
	if _, ok := i.resourceState(w, r); !ok {
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	io.WriteString(w, `importScripts("./helper.js");
self.onmessage = function (event) {
  const nonce = event.data && event.data.nonce;
  if (typeof nonce !== "string") return;
  self.postMessage({ nonce: nonce, answer: self.__anubisWorkerHandshakeToken + ":" + nonce });
};
`) //nolint:errcheck
}

func (i *Impl) helper(w http.ResponseWriter, r *http.Request) {
	state, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	token, _ := json.Marshal(state.Token)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	fmt.Fprintf(w, "self.__anubisWorkerHandshakeToken = %s;\n", token) //nolint:errcheck
}

func (i *Impl) answer(w http.ResponseWriter, r *http.Request) {
	state, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, answerLength))
	if err != nil || len(body) != answerLength {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare(body, []byte(state.answer())) != 1 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err := i.completed().Set(r.Context(), r.PathValue("challengeID"), state.answer(), time.Until(state.ExpiresAt)); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (i *Impl) Validate(r *http.Request, lg *slog.Logger, in *challenge.ValidateInput) error {
	state, err := i.state(r.Context(), in.Challenge.ID)
	if err == nil {
		var answer string
		answer, err = i.completed().Get(r.Context(), in.Challenge.ID)
		if err == nil && subtle.ConstantTimeCompare([]byte(answer), []byte(state.answer())) != 1 {
			err = store.ErrNotFound
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return challenge.NewError("worker-handshake", "Please ensure your browser has modern web standards enabled", fmt.Errorf("%w: worker handshake answer missing", challenge.ErrFailed))
	}
	if err != nil {
		lg.DebugContext(r.Context(), "store unavailable", "err", err)
	}
	return err
}
