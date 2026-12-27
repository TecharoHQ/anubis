package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/hashicorp/hcl/v2"
)

func TestStoreMemory(t *testing.T) {
	for _, tt := range []struct{ name, file, src string }{
		{"default", "test.hcl", ""}, {"default JSON", "test.json", ""},
		{"explicit", "test.hcl", `store "memory" {}`}, {"explicit JSON", "test.json", `"store":{"memory":{}},`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := loadStore(t, tt.file, tt.src)
			backend, err := s.Build(t.Context())
			if err != nil || backend.IsPersistent() || s.Backend() != "memory" {
				t.Fatalf("unexpected memory store: %+v, %v", s, err)
			}
		})
	}
	if _, err := (Store{}).Build(t.Context()); !errors.Is(err, store.ErrBadConfig) {
		t.Fatalf("empty union: %v", err)
	}
}

func loadStore(t *testing.T, file, src string) *Store {
	t.Helper()
	r := loadOptionalBlock(file, src)
	if len(r.Diagnostics) != 0 || r.Config.Store == nil {
		t.Fatalf("load store: %v", r.Diagnostics)
	}
	data, err := json.Marshal(r.Config.Store)
	if err != nil {
		t.Fatal(err)
	}
	again := loadOptionalBlock("roundtrip.json", `"store":`+string(data)+",")
	if len(again.Diagnostics) != 0 || !reflect.DeepEqual(again.Config.Store, r.Config.Store) {
		t.Fatalf("store round trip failed: %v", again.Diagnostics)
	}
	return r.Config.Store
}

type storeDiag struct {
	line int
	text string
}

func checkStoreErrors(t *testing.T, file, src string, want ...storeDiag) {
	t.Helper()
	ds := loadOptionalBlock(file, src).Diagnostics
	if len(ds) != len(want) {
		t.Fatalf("got %d diagnostics, want %d: %v", len(ds), len(want), ds)
	}
	for _, w := range want {
		i := slices.IndexFunc(ds, func(d *hcl.Diagnostic) bool {
			return d.Severity == hcl.DiagError && d.Subject != nil && d.Subject.Filename == file && d.Subject.Start.Line == w.line && strings.Contains(d.Summary+" "+d.Detail, w.text)
		})
		if i < 0 {
			t.Fatalf("missing %q on line %d: %v", w.text, w.line, ds)
		}
		ds = slices.Delete(ds, i, i+1)
	}
}

func TestStoreDiagnostics(t *testing.T) {
	checkStoreErrors(t, "test.hcl", "store {}", storeDiag{1, "Missing backend"})
	checkStoreErrors(t, "test.json", `"store":{},`, storeDiag{1, "Missing block label"})
	checkStoreErrors(t, "test.hcl", `store "memory" { capacity = 1 }`, storeDiag{1, "Unsupported argument"})
	checkStoreErrors(t, "test.hcl", `store "memory" {}
store "memory" {}`, storeDiag{2, "test.hcl:1,"})
	r := loadOptionalBlock("test.hcl", `store "unknown" {}`)
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Summary != "Unknown storage backend" || r.Diagnostics[0].Subject.Start.Column != 7 {
		t.Fatalf("backend label: %v", r.Diagnostics)
	}
}

func TestStoreSchema(t *testing.T) {
	data, err := (Toplevel{}).Schema()
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Required                     []string
			MinProperties, MaxProperties int
			OneOf                        []json.RawMessage
			Properties                   map[string]json.RawMessage
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	top := schema.Defs["Toplevel"]
	st := schema.Defs["Store"]
	if slices.Contains(top.Required, "store") || top.Properties["store"] == nil || len(st.Required) != 0 || st.MinProperties != 1 || st.MaxProperties != 1 || st.Properties["memory"] == nil {
		t.Fatalf("unexpected store schema: %+v", st)
	}
	sentinel := schema.Defs["ValkeySentinel"]
	if st.Properties["valkey"] == nil || len(schema.Defs["ValkeyStore"].OneOf) != 2 || !slices.Equal(sentinel.Required, []string{"master_name", "addr"}) || !strings.Contains(string(sentinel.Properties["addr"]), "oneOf") {
		t.Error("missing Valkey schema")
	}
	if st.Properties["s3api"] == nil || !slices.Equal(schema.Defs["S3APIStore"].Required, []string{"bucket_name"}) {
		t.Error("missing S3 schema")
	}
	if st.Properties["bbolt"] == nil || !slices.Equal(schema.Defs["BboltStore"].Required, []string{"path"}) {
		t.Error("missing bbolt schema")
	}
}

func TestBboltStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.db")
	s := loadStore(t, "test.hcl", fmt.Sprintf(`store "bbolt" { path = %q }`, path))
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected file before Build: %v", err)
	}
	backend, err := s.Build(t.Context())
	if err != nil || !backend.IsPersistent() {
		t.Fatalf("build bbolt: %v", err)
	}
	s.Memory = &MemoryStore{}
	if _, err := s.Build(t.Context()); !errors.Is(err, store.ErrBadConfig) {
		t.Fatalf("ambiguous union: %v", err)
	}
	checkStoreErrors(t, "test.hcl", `store "bbolt" {}`, storeDiag{1, "Missing required argument"})
	checkStoreErrors(t, "test.json", `"store":{"bbolt":{"path":""}},`, storeDiag{1, "path"})
	checkStoreErrors(t, "test.json", `"store":{"memory":{},
 "bbolt":{"path":"out"}},`, storeDiag{2, "test.json:1,"})
}

func TestS3Store(t *testing.T) {
	s := loadStore(t, "test.json", `"store":{"s3api":{"bucket_name":"state","path_style":true}},`)
	if s.Backend() != "s3api" || !s.S3API.PathStyle || s.S3API.BucketName != "state" {
		t.Fatal("incorrect S3 settings")
	}
	s = loadStore(t, "test.hcl", `store "s3api" { bucket_name = "state" }`)
	if s.S3API.PathStyle {
		t.Fatal("expected path style disabled")
	}
	checkStoreErrors(t, "test.hcl", `store "s3api" {
 bucket_name = ""
 path_style = []
}`, storeDiag{2, "bucket_name"}, storeDiag{3, "Unsuitable value type"})
	checkStoreErrors(t, "test.json", `"store":{"s3api":{}},`, storeDiag{1, "bucket_name"})
}
