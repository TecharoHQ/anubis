package wasm

import (
	"testing"

	"github.com/TecharoHQ/anubis/web"
)

func BenchmarkVerify(b *testing.B) {
	data := make([]byte, 64)
	for _, algorithm := range []string{"sha256", "hashx", "argon2id"} {
		b.Run(algorithm, func(b *testing.B) {
			fin, err := web.Static.Open("static/wasm/simd128/" + algorithm + ".wasm")
			if err != nil {
				b.Fatal(err)
			}
			defer fin.Close() //nolint:errcheck
			runner, err := NewRunner(b.Context(), algorithm+".wasm", fin)
			if err != nil {
				b.Fatal(err)
			}
			nonce, hash, err := runner.Run(b.Context(), data, 1, 0, 1)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				ok, err := runner.Verify(b.Context(), data, hash, nonce, 1)
				if err != nil || !ok {
					b.Fatalf("verify: %v %v", ok, err)
				}
			}
		})
	}
}
