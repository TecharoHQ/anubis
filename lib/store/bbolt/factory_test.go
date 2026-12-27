package bbolt

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFactoryValid(t *testing.T) {
	f := Factory{}

	t.Run("bad config", func(t *testing.T) {
		if err := f.Valid(json.RawMessage(`}`)); err == nil {
			t.Error("wanted parsing failure but got a successful result")
		}
	})

	t.Run("invalid config", func(t *testing.T) {
		for _, tt := range []struct {
			err  error
			name string
			cfg  Config
		}{
			{
				name: "missing path",
				cfg:  Config{},
				err:  ErrMissingPath,
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				data, err := json.Marshal(tt.cfg)
				if err != nil {
					t.Fatal(err)
				}

				if err := f.Valid(json.RawMessage(data)); !errors.Is(err, tt.err) {
					t.Error(err)
				}
			})
		}
	})
}

func TestValidationDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, ".test-file")
	if err := os.WriteFile(marker, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"store.db", "missing/store.db"} {
		cfg := Config{Path: filepath.Join(dir, name)}
		if err := cfg.Valid(); err != nil {
			t.Fatal(err)
		}
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "existing" {
		t.Fatalf("marker changed: %q, %v", data, err)
	}
	if _, err := New(t.Context(), Config{Path: filepath.Join(dir, "missing/store.db")}); err == nil {
		t.Fatal("opened database in missing directory")
	}
}
