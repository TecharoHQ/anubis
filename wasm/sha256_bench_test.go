package wasm

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/TecharoHQ/anubis/web"
)

func BenchmarkSHA256Dispatch(b *testing.B) {
	const difficulty = 18
	for _, order := range []struct {
		name string
		last byte
	}{
		{name: "big-endian", last: 127},
		{name: "little-endian", last: 128},
	} {
		data := bytes.Repeat([]byte{42}, 64)
		data[len(data)-1] = order.last

		// Find the first valid proof independently, outside the timed search.
		var wantNonce uint32
		var wantHash [32]byte
		for {
			wantHash = sha256OracleHash(data, wantNonce)
			if powOracleValid(data, wantHash, wantNonce, difficulty) {
				break
			}
			wantNonce++
			if wantNonce == 1<<24 {
				b.Fatal("benchmark fixture exceeded bounded oracle search")
			}
		}

		for _, backend := range []struct {
			name string
			tier string
		}{
			{name: "sha2", tier: "baseline"},
			{name: "simd", tier: "simd128"},
		} {
			b.Run(fmt.Sprintf("%s/%s", order.name, backend.name), func(b *testing.B) {
				ctx := b.Context()
				module, err := web.Static.Open("static/wasm/" + backend.tier + "/sha256.wasm")
				if err != nil {
					b.Fatal(err)
				}
				runner, err := NewRunner(ctx, "sha256.wasm", module)
				_ = module.Close()
				if err != nil {
					b.Fatal(err)
				}
				b.Cleanup(func() { _ = runner.r.Close(ctx) })
				_, _, instance, err := runner.run(ctx, data, 0, 0, 1)
				if err != nil {
					b.Fatal(err)
				}

				// Each timed operation searches the same nonce range through anubis_work.
				for b.Loop() {
					nonce, err := runner.anubisWork(ctx, instance, difficulty, 0, 1)
					if err != nil {
						b.Fatal(err)
					}
					if nonce != wantNonce {
						b.Fatalf("nonce=%d, want %d", nonce, wantNonce)
					}
				}

				hash, err := runner.readResult(ctx, instance)
				if err != nil {
					b.Fatal(err)
				}
				if !bytes.Equal(hash, wantHash[:]) {
					b.Fatalf("hash=%x, want %x", hash, wantHash)
				}
				hashes := uint64(wantNonce) + 1
				if backend.name == "simd" {
					// The final SIMD batch hashes all four lanes, even on an early hit.
					hashes = (hashes + 3) &^ 3
				}
				b.ReportMetric(float64(hashes), "hashes/op")
				b.ReportMetric(float64(hashes)*float64(b.N)/b.Elapsed().Seconds()/1e6, "Mhash/s")
			})
		}
	}
}
