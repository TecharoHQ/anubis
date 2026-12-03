package wasm

import (
	"context"
	"encoding/hex"
	"testing"

	"github.com/TecharoHQ/anubis/web"
)

func BenchmarkHashWXAndSHA256Verify(b *testing.B) {
	data := make([]byte, 64)
	b.Run("sha256", func(b *testing.B) {
		ctx := b.Context()
		module, err := web.Static.Open("static/wasm/simd128/sha256.wasm")
		if err != nil {
			b.Fatal(err)
		}
		runner, err := NewRunner(ctx, "sha256.wasm", module)
		_ = module.Close()
		if err != nil {
			b.Fatal(err)
		}
		b.Cleanup(func() { _ = runner.r.Close(context.Background()) })
		nonce, proof, err := runner.Run(ctx, data, 1, 0, 1)
		if err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			ok, err := runner.Verify(ctx, data, proof, nonce, 1)
			if err != nil || !ok {
				b.Fatalf("verify: %v %v", ok, err)
			}
		}
	})
	b.Run("hashwx", func(b *testing.B) {
		ctx := b.Context()
		module, err := web.Static.ReadFile("static/hashwx/hashwx.wasm")
		if err != nil {
			b.Fatal(err)
		}
		runner, err := NewHashWXRunner(ctx, module)
		if err != nil {
			b.Fatal(err)
		}
		b.Cleanup(func() { _ = runner.Close(context.Background()) })
		proof, err := hex.DecodeString("5632bf6224222c20")
		if err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			ok, err := runner.Verify(ctx, data, proof, 65536, 1)
			if err != nil || !ok {
				b.Fatalf("verify: %v %v", ok, err)
			}
		}
	})
}
