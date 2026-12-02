package wasm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis/web"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type sha256Module struct {
	runner   *Runner
	module   api.Module
	progress []uint32
}

func newSHA256Module(t *testing.T, ctx context.Context, tier string) *sha256Module {
	t.Helper()
	code, err := web.Static.ReadFile("static/wasm/" + tier + "/sha256.wasm")
	if err != nil {
		t.Fatal(err)
	}
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithCloseOnContextDone(true))
	t.Cleanup(func() { _ = runtime.Close(ctx) })
	fixture := &sha256Module{}
	_, err = runtime.NewHostModuleBuilder("anubis").NewFunctionBuilder().
		WithFunc(func(nonce uint32) { fixture.progress = append(fixture.progress, nonce) }).
		Export("anubis_update_nonce").Instantiate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := runtime.CompileModule(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	fixture.runner = &Runner{r: runtime, code: compiled}
	fixture.module, err = runtime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := fixture.runner.checkExports(fixture.module); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func sha256OracleHash(data []byte, nonce uint32) [32]byte {
	nonce ^= 1
	message := make([]byte, len(data)+4)
	copy(message, data)
	if len(data) > 0 && data[len(data)-1] >= 128 {
		binary.LittleEndian.PutUint32(message[len(data):], nonce)
	} else {
		binary.BigEndian.PutUint32(message[len(data):], nonce)
	}
	return sha256.Sum256(message)
}

func sha256OracleWork(t *testing.T, data []byte, difficulty, initial, stride uint32) (uint32, [32]byte, []uint32, int) {
	t.Helper()
	nonce := initial
	var progress []uint32
	for index := 0; index < 65536; index++ {
		hash := sha256OracleHash(data, nonce)
		if powOracleValid(data, hash, nonce, difficulty) {
			return nonce, hash, progress, index
		}
		next := nonce + stride
		if next>>10 != nonce>>10 {
			progress = append(progress, next)
		}
		nonce = next
	}
	t.Fatal("oracle fixture exceeded bounded search")
	return 0, [32]byte{}, nil, 0
}

func (fixture *sha256Module) check(t *testing.T, ctx context.Context, data []byte, difficulty, initial, stride uint32) {
	t.Helper()
	wantNonce, wantHash, wantProgress, _ := sha256OracleWork(t, data, difficulty, initial, stride)
	r, module := fixture.runner, fixture.module
	ptr, err := r.dataPtr(ctx, module)
	if err != nil {
		t.Fatal(err)
	}
	if !module.Memory().Write(ptr, data) {
		t.Fatal("could not write challenge")
	}
	// Raw ABI permits empty input; Runner.writeData deliberately rejects it.
	if err := r.setDataLength(ctx, module, uint32(len(data))); err != nil {
		t.Fatal(err)
	}
	fixture.progress = nil
	nonce, err := r.anubisWork(ctx, module, difficulty, initial, stride)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := r.readResult(ctx, module)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != wantNonce || !bytes.Equal(hash, wantHash[:]) {
		t.Fatalf("proof differs: nonce=%d want=%d hash=%x want=%x", nonce, wantNonce, hash, wantHash)
	}
	if !slices.Equal(fixture.progress, wantProgress) {
		t.Fatalf("progress=%v, want %v", fixture.progress, wantProgress)
	}
	if err := r.writeVerification(ctx, module, hash); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.anubisValidate(ctx, module, nonce, difficulty); err != nil || !ok {
		t.Fatalf("valid proof rejected: ok=%t err=%v", ok, err)
	}
	if ok, err := r.anubisValidate(ctx, module, nonce+1, difficulty); err != nil || ok {
		t.Fatalf("wrong nonce accepted: ok=%t err=%v", ok, err)
	}
	corrupt := bytes.Clone(wantHash[:])
	corrupt[0] ^= 1
	if err := r.writeVerification(ctx, module, corrupt); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.anubisValidate(ctx, module, nonce, difficulty); err != nil || ok {
		t.Fatalf("corrupt proof accepted: ok=%t err=%v", ok, err)
	}
}

func TestSHA256SIMDProofCompatibility(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	t.Cleanup(cancel)
	lengths := make([]int, 131)
	for i := range lengths {
		lengths[i] = i
	}
	lengths = append(lengths, 255, 256, 257, 4095, 4096)
	for _, tier := range []string{"simd128", "baseline", "mvp"} {
		t.Run(tier, func(t *testing.T) {
			fixture := newSHA256Module(t, ctx, tier)
			for _, length := range lengths {
				for _, last := range []byte{127, 128} {
					t.Run(fmt.Sprintf("length=%d/last=%d", length, last), func(t *testing.T) {
						data := make([]byte, length)
						for i := range data {
							data[i] = byte(i * 37)
						}
						if length > 0 {
							data[length-1] = last
						}
						stride := []uint32{1, 3, 7, 1025}[length%4]
						fixture.check(t, ctx, data, 4, ^uint32(0)-2, stride)
						fixture.check(t, ctx, data, 0, 0x12345678, 0)
					})
				}
			}
		})
	}
}

func TestSHA256SIMDLaneOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	fixture := newSHA256Module(t, ctx, "simd128")
	for _, last := range []byte{0, 255} {
		for _, stride := range []uint32{1, 2, 3, 4, 7, 1025, 0x80000001} {
			data := bytes.Repeat([]byte{42}, 64)
			data[63] = last
			var seen [4]bool
			for initial := uint32(0); !seen[0] || !seen[1] || !seen[2] || !seen[3]; initial++ {
				if initial > 1024 {
					t.Fatal("could not find fixtures for all lanes")
				}
				_, _, _, index := sha256OracleWork(t, data, 4, initial, stride)
				lane := index % 4
				if !seen[lane] {
					fixture.check(t, ctx, data, 4, initial, stride)
					seen[lane] = true
				}
			}
		}
	}
	// Every lane passes: retain the first candidate even across wrapping arithmetic.
	fixture.check(t, ctx, bytes.Repeat([]byte{42}, 64), 0, ^uint32(0), 3)
	// A zero stride must return the starting nonce if it satisfies the difficulty.
	data := bytes.Repeat([]byte{42}, 64)
	nonce, _, _, _ := sha256OracleWork(t, data, 4, 0, 1)
	fixture.check(t, ctx, data, 4, nonce, 0)
}

func TestSHA256SIMDFeatureGate(t *testing.T) {
	ctx := t.Context()
	runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().
		WithCoreFeatures(api.CoreFeaturesV2&^api.CoreFeatureSIMD))
	t.Cleanup(func() { _ = runtime.Close(ctx) })
	for _, tier := range []string{"simd128", "baseline", "mvp"} {
		code, err := web.Static.ReadFile("static/wasm/" + tier + "/sha256.wasm")
		if err != nil {
			t.Fatal(err)
		}
		_, err = runtime.CompileModule(ctx, code)
		if (err != nil) != (tier == "simd128") {
			t.Fatalf("tier %s: unexpected SIMD requirement: %v", tier, err)
		}
	}
}

func TestSHA256ComparisonBehaviors(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	for _, tier := range []string{"simd128", "baseline", "mvp"} {
		t.Run(tier, func(t *testing.T) {
			fixture := newSHA256Module(t, ctx, tier)
			for selector := byte(0); selector < 16; selector++ {
				t.Run(fmt.Sprintf("selector=%x", selector), func(t *testing.T) {
					data := bytes.Repeat([]byte{selector<<4 | selector}, 64)
					fixture.check(t, ctx, data, 5, ^uint32(0)-2, 3)
				})
			}
		})
	}
}
