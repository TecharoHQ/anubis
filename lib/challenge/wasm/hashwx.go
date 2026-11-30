package wasm

import (
	"context"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	chall "github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/localization"
	"github.com/TecharoHQ/anubis/wasm"
	"github.com/TecharoHQ/anubis/web"
	"github.com/a-h/templ"
)

func init() { chall.Register("hashwx", &hashWXImpl{}) }

type hashWXImpl struct{ runner *wasm.HashWXRunner }

func (i *hashWXImpl) Setup(_ *http.ServeMux) error {
	data, err := web.Static.ReadFile("static/hashwx/hashwx.wasm")
	if err != nil {
		return err
	}
	i.runner, err = wasm.NewHashWXRunner(context.Background(), data)
	return err
}

func (i *hashWXImpl) Issue(_ http.ResponseWriter, r *http.Request, _ *slog.Logger, in *chall.IssueInput) (templ.Component, error) {
	if err := in.Valid(); err != nil {
		return nil, err
	}
	return page(localization.GetLocalizer(r)), nil
}

func (i *hashWXImpl) Validate(r *http.Request, lg *slog.Logger, in *chall.ValidateInput) error {
	if err := in.Valid(); err != nil {
		return err
	}
	invalid := func(err error) error { return chall.NewError("validate", "invalid response", err) }
	nonceText := r.FormValue("nonce")
	if nonceText == "" {
		return invalid(fmt.Errorf("%w: nonce", chall.ErrMissingField))
	}
	nonce, err := strconv.ParseUint(nonceText, 10, 64)
	if err != nil || strconv.FormatUint(nonce, 10) != nonceText {
		return invalid(fmt.Errorf("%w: nonce", chall.ErrInvalidFormat))
	}
	elapsed, err := chall.ParseElapsedTime(r.FormValue("elapsedTime"))
	if err != nil {
		return invalid(fmt.Errorf("%w: elapsedTime", chall.ErrInvalidFormat))
	}
	response := r.FormValue("response")
	if len(response) != 16 {
		return invalid(fmt.Errorf("%w: response", chall.ErrInvalidFormat))
	}
	proof, err := hex.DecodeString(response)
	if err != nil {
		return invalid(fmt.Errorf("%w: response", chall.ErrInvalidFormat))
	}
	data, err := hex.DecodeString(in.Challenge.RandomData)
	if err != nil || len(data) != 64 {
		return invalid(fmt.Errorf("%w: challenge", chall.ErrInvalidFormat))
	}
	ok, err := i.runner.Verify(r.Context(), data, proof, nonce, in.Rule.Challenge.Difficulty)
	if err != nil {
		return invalid(err)
	}
	if !ok {
		return invalid(chall.ErrFailed)
	}
	chall.TimeTaken.WithLabelValues("hashwx").Observe(elapsed)
	lg.DebugContext(r.Context(), "challenge took", "elapsedTime", elapsed)
	return nil
}
