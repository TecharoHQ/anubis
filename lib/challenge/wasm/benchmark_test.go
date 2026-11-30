package wasm

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/challenge/proofofwork"
	"github.com/TecharoHQ/anubis/lib/config"
	"github.com/TecharoHQ/anubis/lib/policy"
)

// BenchmarkProofOfWorkVerify compares the same Validate adapter for every method.
// Runtime setup, proof generation, and form parsing are outside the timer.
// The timed calls include digest checks, input validation, and metrics, but not
// the surrounding HTTP handler, policy checks, or challenge storage.
func BenchmarkProofOfWorkVerify(b *testing.B) {
	data := make([]byte, 64)
	text := hex.EncodeToString(data)
	lg := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, algorithm := range []string{"fast", "sha256", "hashx", "argon2id", "hashwx"} {
		b.Run(algorithm, func(b *testing.B) {
			var impl challenge.Impl
			var nonce, proof string
			switch algorithm {
			case "fast":
				impl = &proofofwork.Impl{Algorithm: "fast"}
				for n := 0; ; n++ {
					nonce = strconv.Itoa(n)
					hash := sha256.Sum256([]byte(text + nonce))
					proof = hex.EncodeToString(hash[:])
					if strings.HasPrefix(proof, "0") {
						break
					}
				}
			case "hashwx":
				i := &hashWXImpl{}
				if err := i.Setup(http.NewServeMux()); err != nil {
					b.Fatal(err)
				}
				b.Cleanup(func() { _ = i.runner.Close(context.Background()) })
				impl, nonce, proof = i, "65536", "5632bf6224222c20"
			default:
				i := &Impl{algorithm: algorithm}
				if err := i.Setup(http.NewServeMux()); err != nil {
					b.Fatal(err)
				}
				n, hash, err := i.runner.Run(b.Context(), data, 1, 0, 1)
				if err != nil {
					b.Fatal(err)
				}
				impl, nonce, proof = i, strconv.FormatUint(uint64(n), 10), hex.EncodeToString(hash)
			}
			req := httptest.NewRequest("GET", "/", nil).WithContext(b.Context())
			req.Form = url.Values{"nonce": {nonce}, "response": {proof}, "elapsedTime": {"1"}}
			input := &challenge.ValidateInput{
				Challenge: &challenge.Challenge{RandomData: text},
				Rule:      &policy.Bot{Challenge: &config.ChallengeRules{Algorithm: algorithm, Difficulty: 1}},
			}
			if err := impl.Validate(req, lg, input); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := impl.Validate(req, lg, input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
