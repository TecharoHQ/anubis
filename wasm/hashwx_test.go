package wasm

// cspell:ignore amet

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/TecharoHQ/anubis/web"
	"github.com/tetratelabs/wazero"
)

func newHashWXTestRunner(t *testing.T) *HashWXRunner {
	t.Helper()
	data, err := web.Static.ReadFile("static/hashwx/hashwx.wasm")
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewHashWXRunner(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return r
}

func TestHashWXVectors(t *testing.T) {
	r := newHashWXTestRunner(t)
	for _, tt := range []struct {
		seed  string
		nonce uint64
		hash  string
	}{
		{"This is a test seed for hashwx", 0, "62e38e6f17843697"},
		{"This is a test seed for hashwx", 123456, "079bd607bb831940"},
		{"Lorem ipsum dolor sit amet", 123456, "3d8d9a4a838df34a"},
		{"Lorem ipsum dolor sit amet", 987654321123456789, "a3172e4314558a6a"},
	} {
		t.Run(strconv.FormatUint(tt.nonce, 10)+tt.seed, func(t *testing.T) {
			var seed [32]byte
			copy(seed[:], tt.seed)
			got, err := r.hashSeed(t.Context(), seed, tt.nonce)
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(got) != tt.hash {
				t.Fatalf("got %x, want %s", got, tt.hash)
			}
		})
	}
}

func TestHashWXProtocol(t *testing.T) {
	r := newHashWXTestRunner(t)
	data, err := os.ReadFile("hashwx/testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Data, Nonce, Seed, Hash string }
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	for _, v := range vectors {
		t.Run(v.Nonce, func(t *testing.T) {
			data, _ := hex.DecodeString(v.Data)
			nonce, _ := strconv.ParseUint(v.Nonce, 10, 64)
			seed := hashWXSeed(data, nonce)
			if hex.EncodeToString(seed[:]) != v.Seed {
				t.Fatalf("wrong seed: %x", seed)
			}
			got, err := r.hashSeed(t.Context(), seed, nonce)
			if err != nil {
				t.Fatal(err)
			}
			if hex.EncodeToString(got) != v.Hash {
				t.Fatalf("got %x want %s", got, v.Hash)
			}
		})
	}
}

func TestHashWXVerify(t *testing.T) {
	r := newHashWXTestRunner(t)
	data := make([]byte, 64)
	// This independently generated native vector starts with a zero high bit.
	nonce := uint64(65536)
	seed := hashWXSeed(data, nonce)
	proof, err := r.hashSeed(t.Context(), seed, nonce)
	if err != nil {
		t.Fatal(err)
	}
	// Find a low-difficulty valid proof without relying on the browser solver.
	for proof[7] >= 128 {
		nonce++
		proof, err = r.hashSeed(t.Context(), hashWXSeed(data, nonce), nonce)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, tt := range []struct {
		name        string
		data, proof []byte
		nonce       uint64
		bits        int
		want        bool
		wantErr     bool
	}{
		{"valid", data, proof, nonce, 1, true, false},
		{"wrong nonce", data, proof, nonce + 1, 1, false, false},
		{"wrong challenge", append([]byte{1}, data[1:]...), proof, nonce, 1, false, false},
		{"short challenge", data[:63], proof, nonce, 1, false, true},
		{"short response", data, proof[:7], nonce, 1, false, true},
		{"negative difficulty", data, proof, nonce, -1, false, true},
		{"zero difficulty", data, proof, nonce, 0, false, true},
		{"too high difficulty", data, proof, nonce, 65, false, true},
		{"64 bits", data, proof, nonce, 64, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := r.Verify(t.Context(), tt.data, tt.proof, tt.nonce, tt.bits)
			if (err != nil) != tt.wantErr || ok != tt.want {
				t.Fatalf("ok=%v err=%v", ok, err)
			}
		})
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			ok, err := r.Verify(t.Context(), data, proof, nonce, 1)
			if err != nil || !ok {
				t.Errorf("concurrent verify: %v %v", ok, err)
			}
		})
	}
	wg.Wait()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Verify(ctx, data, proof, nonce, 1); err == nil {
		t.Fatal("canceled verification succeeded")
	}
}

func TestHashWX_MVP(t *testing.T) {
	data, err := web.Static.ReadFile("static/hashwx/hashwx.wasm")
	if err != nil {
		t.Fatal(err)
	}
	r := wazero.NewRuntimeWithConfig(t.Context(), wazero.NewRuntimeConfig().WithCoreFeatures(0))
	t.Cleanup(func() { _ = r.Close(t.Context()) })
	if _, err := r.CompileModule(t.Context(), data); err != nil {
		t.Fatalf("HashWX requires WASM extensions: %v", err)
	}
}
