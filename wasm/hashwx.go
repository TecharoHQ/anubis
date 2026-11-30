package wasm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/tetratelabs/wazero"
)

var ErrHashWXInvalidInput = errors.New("wasm: invalid HashWX input")

// HashWXRunner verifies through the portable interpreter. Browser JIT code is never submitted or executed here.
type HashWXRunner struct {
	runtime wazero.Runtime
	code    wazero.CompiledModule
}

func NewHashWXRunner(ctx context.Context, data []byte) (*HashWXRunner, error) {
	cfg := wazero.NewRuntimeConfig().WithMemoryLimitPages(512).WithCloseOnContextDone(true)
	runtime := wazero.NewRuntimeWithConfig(ctx, cfg)
	code, err := runtime.CompileModule(ctx, data)
	if err != nil {
		_ = runtime.Close(ctx)
		return nil, fmt.Errorf("wasm: compile HashWX: %w", err)
	}
	if len(code.ImportedFunctions()) != 0 || len(code.ImportedMemories()) != 0 {
		_ = runtime.Close(ctx)
		return nil, fmt.Errorf("%w: HashWX module has imports", ErrHashWXInvalidInput)
	}
	for _, name := range []string{"_initialize", "hwx_init", "hwx_seed_ptr", "hwx_result_ptr", "hwx_make", "hwx_eval"} {
		if _, ok := code.ExportedFunctions()[name]; !ok {
			_ = runtime.Close(ctx)
			return nil, fmt.Errorf("%w: missing %s", ErrHashWXInvalidInput, name)
		}
	}
	return &HashWXRunner{runtime: runtime, code: code}, nil
}

func (r *HashWXRunner) Close(ctx context.Context) error { return r.runtime.Close(ctx) }

// The domain and LE64 epoch encoding are part of the version-1 wire protocol.
func hashWXSeed(data []byte, nonce uint64) [32]byte {
	var epoch [8]byte
	binary.LittleEndian.PutUint64(epoch[:], nonce>>16)
	h := sha256.New()
	h.Write([]byte("anubis/hashwx/v1\x00"))
	h.Write(data)
	h.Write(epoch[:])
	var seed [32]byte
	copy(seed[:], h.Sum(nil))
	return seed
}

func (r *HashWXRunner) hashSeed(ctx context.Context, seed [32]byte, nonce uint64) ([]byte, error) {
	mod, err := r.runtime.InstantiateModule(ctx, r.code, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return nil, fmt.Errorf("wasm: instantiate HashWX: %w", err)
	}
	defer mod.Close(ctx) //nolint:errcheck
	call := func(name string, args ...uint64) (uint64, error) {
		values, err := mod.ExportedFunction(name).Call(ctx, args...)
		if err != nil {
			return 0, err
		}
		if len(values) == 0 {
			return 0, nil
		}
		return values[0], nil
	}
	initialized, err := call("hwx_init", 0)
	if err != nil {
		return nil, err
	}
	if initialized != 1 {
		return nil, errors.New("wasm: HashWX allocation failed")
	}
	ptr, err := call("hwx_seed_ptr")
	if err != nil {
		return nil, err
	}
	if !mod.Memory().Write(uint32(ptr), seed[:]) {
		return nil, errors.New("wasm: HashWX seed out of bounds")
	}
	if _, err := call("hwx_make"); err != nil {
		return nil, err
	}
	if _, err := call("hwx_eval", uint64(uint32(nonce)), uint64(uint32(nonce>>32)), 0); err != nil {
		return nil, err
	}
	ptr, err = call("hwx_result_ptr")
	if err != nil {
		return nil, err
	}
	result, ok := mod.Memory().Read(uint32(ptr), 8)
	if !ok {
		return nil, errors.New("wasm: HashWX result out of bounds")
	}
	return bytes.Clone(result), nil
}

func (r *HashWXRunner) Verify(ctx context.Context, data, proof []byte, nonce uint64, difficulty int) (bool, error) {
	if len(data) != 64 || len(proof) != 8 || difficulty < 1 || difficulty > 64 {
		return false, ErrHashWXInvalidInput
	}
	release, err := acquireVerification(ctx)
	if err != nil {
		return false, err
	}
	defer release()
	start := time.Now()
	hash, err := r.hashSeed(ctx, hashWXSeed(data, nonce), nonce)
	ok := false
	if err == nil {
		value := binary.LittleEndian.Uint64(hash)
		ok = bytes.Equal(hash, proof) && (value>>(64-uint(difficulty))) == 0
	}
	validationTime.WithLabelValues("hashwx.wasm").Observe(float64(time.Since(start)))
	validationCount.WithLabelValues("hashwx.wasm", strconv.FormatBool(ok)).Inc()
	return ok, err
}
