package wasm

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/policy"
)

func TestHashWXRegistered(t *testing.T) {
	if _, ok := challenge.Get("hashwx"); !ok {
		t.Fatal("hashwx challenge is not registered")
	}
}

func TestHashWXValidate(t *testing.T) {
	i := &hashWXImpl{}
	if err := i.Setup(http.NewServeMux()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = i.runner.Close(t.Context()) })
	for _, tt := range []struct {
		name, key, value string
		difficulty       int
		want             error
	}{
		{"valid", "", "", 1, nil},
		{"high nonce", "nonce", "18446744073709551615", 1, nil},
		{"negative nonce", "nonce", "-1", 1, challenge.ErrInvalidFormat},
		{"overflow nonce", "nonce", "18446744073709551616", 1, challenge.ErrInvalidFormat},
		{"missing nonce", "nonce", "", 1, challenge.ErrMissingField},
		{"non-canonical nonce", "nonce", "065536", 1, challenge.ErrInvalidFormat},
		{"wrong nonce", "nonce", "65537", 1, challenge.ErrFailed},
		{"wrong response", "response", "0000000000000000", 1, challenge.ErrFailed},
		{"short response", "response", "00", 1, challenge.ErrInvalidFormat},
		{"bad hex", "response", "zzzzzzzzzzzzzzzz", 1, challenge.ErrInvalidFormat},
		{"missing elapsed", "elapsedTime", "", 1, challenge.ErrInvalidFormat},
		{"non-finite elapsed", "elapsedTime", "NaN", 1, challenge.ErrInvalidFormat},
		{"negative elapsed", "elapsedTime", "-1", 1, challenge.ErrInvalidFormat},
		{"higher difficulty", "", "", 64, challenge.ErrFailed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			values := map[string]string{"nonce": "65536", "response": "5632bf6224222c20", "elapsedTime": "1"}
			if tt.key != "" {
				values[tt.key] = tt.value
			}
			if tt.name == "high nonce" {
				values["response"] = "39e92bd1b938320d"
			}
			in := &challenge.ValidateInput{Rule: &policy.Bot{Challenge: &config.ChallengeRules{Algorithm: "hashwx", Difficulty: tt.difficulty}}, Challenge: &challenge.Challenge{RandomData: strings.Repeat("00", 64)}}
			err := i.Validate(mkRequest(t, values), slog.New(slog.DiscardHandler), in)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
	for _, in := range []*challenge.ValidateInput{nil, {}, {Rule: &policy.Bot{}}, {Rule: &policy.Bot{Challenge: &config.ChallengeRules{}}}} {
		if err := i.Validate(mkRequest(t, nil), slog.New(slog.DiscardHandler), in); err == nil {
			t.Fatal("nil input accepted")
		}
	}
}
