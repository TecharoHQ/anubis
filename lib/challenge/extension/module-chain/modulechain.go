package modulechain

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
	statePrefix    = "ext:module-chain:issued:"
	completePrefix = "ext:module-chain:complete:"
	lifetime       = 30 * time.Minute
)

func init() { extension.Register("module-chain", &Impl{}) }

func (*Impl) RequiresJavaScript() bool { return true }

type issued struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type Impl struct {
	st         store.Interface
	issueLocks [256]sync.Mutex
}

func (i *Impl) folder() string {
	return strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/ext/module-chain"
}

func (i *Impl) states() *store.JSON[issued] {
	return &store.JSON[issued]{Underlying: i.st, Prefix: statePrefix}
}

func (i *Impl) completed() *store.JSON[string] {
	return &store.JSON[string]{Underlying: i.st, Prefix: completePrefix}
}

func (i *Impl) Setup(mux *http.ServeMux, st store.Interface) error {
	i.st = st
	mux.HandleFunc("GET "+i.folder()+"/{challengeID}/root.mjs", i.root)
	mux.HandleFunc("GET "+i.folder()+"/{challengeID}/dependency.mjs", i.dependency)
	mux.HandleFunc("POST "+i.folder()+"/{challengeID}/answer", i.answer)
	return nil
}

func (i *Impl) state(ctx context.Context, id string) (issued, error) {
	parsed, err := uuid.Parse(id)
	if err != nil || parsed.String() != id {
		return issued{}, store.ErrNotFound
	}
	state, err := i.states().Get(ctx, id)
	if err != nil {
		return issued{}, err
	}
	if len(state.Token) != 32 || !time.Now().Before(state.ExpiresAt) {
		return issued{}, store.ErrNotFound
	}
	return state, nil
}

func (i *Impl) issue(ctx context.Context, chall *challenge.Challenge) error {
	lockIndex := sha256.Sum256([]byte(chall.ID))
	lock := &i.issueLocks[lockIndex[0]]
	lock.Lock()
	defer lock.Unlock()
	parsed, err := uuid.Parse(chall.ID)
	if err != nil || parsed.String() != chall.ID {
		return store.ErrNotFound
	}
	if state, err := i.states().Get(ctx, chall.ID); err == nil {
		if len(state.Token) != 32 || !time.Now().Before(state.ExpiresAt) {
			return store.ErrNotFound
		}
		return nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	now := time.Now()
	expires := now.Add(lifetime)
	if !chall.IssuedAt.IsZero() {
		expires = chall.IssuedAt.Add(lifetime)
	}
	if !now.Before(expires) {
		return store.ErrNotFound
	}
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return err
	}
	return i.states().Set(ctx, chall.ID, issued{Token: hex.EncodeToString(token[:]), ExpiresAt: expires}, time.Until(expires))
}

func (i *Impl) Head(r *http.Request, chall *challenge.Challenge) templ.Component {
	err := i.issue(r.Context(), chall)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err != nil {
			return err
		}
		path := i.folder() + "/" + chall.ID
		asset := strings.TrimSuffix(anubis.BasePrefix, "/") + "/.within.website/x/cmd/anubis/static/js/module-chain.mjs"
		escape := func(path string) string { return html.EscapeString((&url.URL{Path: path}).EscapedPath()) }
		_, err := fmt.Fprintf(w, `<script src="%s?cacheBuster=%s" data-challenge-id="%s" data-root-url="%s" data-answer-url="%s"></script>`, escape(asset), html.EscapeString(url.QueryEscape(anubis.Version)), html.EscapeString(chall.ID), escape(path+"/root.mjs"), escape(path+"/answer"))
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

func (i *Impl) root(w http.ResponseWriter, r *http.Request) {
	if _, ok := i.resourceState(w, r); !ok {
		return
	}
	id, _ := json.Marshal(r.PathValue("challengeID"))
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	fmt.Fprintf(w, "import { token } from \"./dependency.mjs\";\nwindow.__anubisModuleChainCallbacks[%s](token);\n", id) //nolint:errcheck
}

func (i *Impl) dependency(w http.ResponseWriter, r *http.Request) {
	state, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	token, _ := json.Marshal(state.Token)
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	fmt.Fprintf(w, "export const token = %s;\n", token) //nolint:errcheck
}

func (i *Impl) answer(w http.ResponseWriter, r *http.Request) {
	state, ok := i.resourceState(w, r)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32))
	if err != nil || len(body) != 32 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if subtle.ConstantTimeCompare(body, []byte(state.Token)) != 1 {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err := i.completed().Set(r.Context(), r.PathValue("challengeID"), state.Token, time.Until(state.ExpiresAt)); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (i *Impl) Validate(r *http.Request, lg *slog.Logger, in *challenge.ValidateInput) error {
	state, err := i.state(r.Context(), in.Challenge.ID)
	if err == nil {
		var token string
		token, err = i.completed().Get(r.Context(), in.Challenge.ID)
		if err == nil && subtle.ConstantTimeCompare([]byte(token), []byte(state.Token)) != 1 {
			err = store.ErrNotFound
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		return challenge.NewError("module-chain", "Please ensure your browser has modern web standards enabled", fmt.Errorf("%w: module dependency answer missing", challenge.ErrFailed))
	}
	if err != nil {
		lg.DebugContext(r.Context(), "store unavailable", "err", err)
	}
	return err
}
