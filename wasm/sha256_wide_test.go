package wasm

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/TecharoHQ/anubis/web"
)

// TestSHA256WideMatchesNarrow makes the simd128 (four-lane) SHA-256 module
// agree with the baseline (sha2 crate) module. The server issues 64-byte
// challenges, so that length is the important case: it needs two compressions
// per candidate and must not silently fall back to a one-block path.
func TestSHA256WideMatchesNarrow(t *testing.T) {
	ctx := t.Context()
	runners := map[string]*Runner{}
	for _, tier := range []string{"simd128", "baseline"} {
		fin, err := web.Static.Open("static/wasm/" + tier + "/sha256.wasm")
		if err != nil {
			t.Fatal(err)
		}
		runner, err := NewRunner(ctx, tier, fin)
		_ = fin.Close()
		if err != nil {
			t.Fatalf("can't load the %s module: %v", tier, err)
		}
		t.Cleanup(func() { _ = runner.r.Close(ctx) })
		runners[tier] = runner
	}

	for _, length := range []int{32, 64} {
		for _, last := range []byte{0, 255} {
			for _, difficulty := range []uint32{1, 8, 12} {
				t.Run(fmt.Sprintf("length=%d/last=%d/difficulty=%d", length, last, difficulty), func(t *testing.T) {
					data := bytes.Repeat([]byte{42}, length)
					data[length-1] = last

					wideNonce, wideHash, err := runners["simd128"].Run(ctx, data, difficulty, 0, 1)
					if err != nil {
						t.Fatalf("simd128 run failed: %v", err)
					}
					narrowNonce, narrowHash, err := runners["baseline"].Run(ctx, data, difficulty, 0, 1)
					if err != nil {
						t.Fatalf("baseline run failed: %v", err)
					}
					if wideNonce != narrowNonce || !bytes.Equal(wideHash, narrowHash) {
						t.Fatalf("simd128 returned nonce %d/hash %x, baseline returned %d/%x", wideNonce, wideHash, narrowNonce, narrowHash)
					}

					ok, err := runners["baseline"].Verify(ctx, data, wideHash, wideNonce, difficulty)
					if err != nil {
						t.Fatalf("baseline verification failed: %v", err)
					}
					if !ok {
						t.Fatal("baseline module rejected the simd128 proof")
					}
				})
			}
		}
	}
}
