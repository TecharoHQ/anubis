package wasm

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

var ErrHashWXInvalidInput = errors.New("wasm: invalid HashWX input")

// HashWXRunner verifies through the portable interpreter. Browser JIT code is never submitted or executed here.
type HashWXRunner struct {
	runtime wazero.Runtime
	code    wazero.CompiledModule
	pool    chan *hashWXInstance
	closed  atomic.Bool
}

// hashWXInstance is one reusable wasm instance. hwx_init allocates the HashWX
// context once; every later hwx_make/hwx_eval pair reuses it.
type hashWXInstance struct {
	mod       api.Module
	seedPtr   api.Function
	resultPtr api.Function
	make      api.Function
	eval      api.Function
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
	return &HashWXRunner{
		runtime: runtime,
		code:    code,
		pool:    make(chan *hashWXInstance, cap(verificationSlots)),
	}, nil
}

func (r *HashWXRunner) Close(ctx context.Context) error {
	if !r.closed.CompareAndSwap(false, true) {
		return nil
	}
	for {
		select {
		case <-r.pool:
		default:
			return r.runtime.Close(ctx)
		}
	}
}

func (r *HashWXRunner) acquireModule(ctx context.Context) (*hashWXInstance, error) {
	select {
	case inst := <-r.pool:
		return inst, nil
	default:
	}
	mod, err := r.runtime.InstantiateModule(ctx, r.code, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return nil, fmt.Errorf("wasm: instantiate HashWX: %w", err)
	}
	inst := &hashWXInstance{
		mod:       mod,
		seedPtr:   mod.ExportedFunction("hwx_seed_ptr"),
		resultPtr: mod.ExportedFunction("hwx_result_ptr"),
		make:      mod.ExportedFunction("hwx_make"),
		eval:      mod.ExportedFunction("hwx_eval"),
	}
	values, err := mod.ExportedFunction("hwx_init").Call(ctx, 0)
	if err != nil {
		inst.close()
		return nil, err
	}
	if len(values) == 0 || values[0] != 1 {
		inst.close()
		return nil, errors.New("wasm: HashWX allocation failed")
	}
	return inst, nil
}

func (r *HashWXRunner) releaseModule(inst *hashWXInstance) {
	if inst == nil {
		return
	}
	if r.closed.Load() {
		inst.close()
		return
	}
	select {
	case r.pool <- inst:
	default:
		inst.close()
	}
}

func (i *hashWXInstance) close() {
	if i.mod != nil {
		_ = i.mod.Close(context.Background())
		i.mod = nil
	}
}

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
	inst, err := r.acquireModule(ctx)
	if err != nil {
		return nil, err
	}
	hash, err := inst.hashSeed(ctx, seed, nonce)
	if err != nil {
		inst.close()
		return nil, err
	}
	r.releaseModule(inst)
	return hash, nil
}

func (i *hashWXInstance) hashSeed(ctx context.Context, seed [32]byte, nonce uint64) ([]byte, error) {
	values, err := i.seedPtr.Call(ctx)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, errors.New("wasm: HashWX seed pointer missing")
	}
	if !i.mod.Memory().Write(uint32(values[0]), seed[:]) {
		return nil, errors.New("wasm: HashWX seed out of bounds")
	}
	if _, err := i.make.Call(ctx); err != nil {
		return nil, err
	}
	if _, err := i.eval.Call(ctx, uint64(uint32(nonce)), uint64(uint32(nonce>>32)), 0); err != nil {
		return nil, err
	}
	values, err = i.resultPtr.Call(ctx)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, errors.New("wasm: HashWX result pointer missing")
	}
	result, ok := i.mod.Memory().Read(uint32(values[0]), 8)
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
