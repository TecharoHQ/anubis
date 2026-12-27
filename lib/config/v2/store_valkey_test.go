package config

import (
	"slices"
	"strings"
	"testing"
)

func TestValkeyStore(t *testing.T) {
	s := loadStore(t, "test.hcl", `store "valkey" { url = "redis://localhost:6379/0" }`)
	if s.Backend() != "valkey" || s.Valkey.URL != "redis://localhost:6379/0" || s.Valkey.Cluster {
		t.Fatal("incorrect standalone settings")
	}
	s = loadStore(t, "test.json", `"store":{"valkey":{"cluster":true,"url":"rediss://localhost:6379?addr=other:6379"}},`)
	if cfg := s.Valkey.config(); !cfg.Cluster || cfg.URL != "rediss://localhost:6379?addr=other:6379" {
		t.Fatal("incorrect cluster settings")
	}
	s = loadStore(t, "test.hcl", `store "valkey" {
 sentinel {
 master_name = "primary"
 addr = "localhost:26379"
 username = "user"
 password = "example"
 client_name = "anubis"
 }
}`)
	cfg := s.Valkey.config().Sentinel
	if cfg == nil || cfg.MasterName != "primary" || cfg.ClientName != "anubis" || cfg.Username != "user" || cfg.Password != "example" || !slices.Equal(cfg.Addr, []string{"localhost:26379"}) {
		t.Fatal("incorrect Sentinel settings")
	}
	s = loadStore(t, "test.json", `"store":{"valkey":{"sentinel":{"master_name":"primary","addr":["a:26379","","b:26379"]}}},`)
	if !slices.Equal(s.Valkey.Sentinel.Addr, []string{"a:26379", "", "b:26379"}) {
		t.Fatal("incorrect Sentinel addresses")
	}
}

func TestValkeyDiagnostics(t *testing.T) {
	checkStoreErrors(t, "test.hcl", `store "valkey" {
 cluster = []
 url = "invalid"
}`, storeDiag{2, "Unsuitable value type"}, storeDiag{3, "valid Valkey URL"})
	checkStoreErrors(t, "test.hcl", `store "valkey" {}`, storeDiag{1, "Set url"})
	checkStoreErrors(t, "test.hcl", `store "valkey" {
 url = "redis://localhost"
 cluster = true
 sentinel {
 master_name = ""
 addr = []
 username = []
 }
}`, storeDiag{2, "Remove url"}, storeDiag{3, "Disable cluster"}, storeDiag{5, "master_name"}, storeDiag{6, "addr"}, storeDiag{7, "Unsuitable value type"})
	checkStoreErrors(t, "test.json", `"store":{"valkey":{"sentinel":{}}},`, storeDiag{1, "master_name"}, storeDiag{1, "addr"})
	checkStoreErrors(t, "test.hcl", `store "valkey" {
 sentinel {
 master_name = []
 addr = [""]
 }
 sentinel {}
}`, storeDiag{3, "Unsuitable value type"}, storeDiag{4, "addr"}, storeDiag{6, "test.hcl:2,"})
	checkStoreErrors(t, "test.json", `"store":{"valkey":{"url":[]}},`, storeDiag{1, "Unsuitable value type"})
	for _, src := range []string{
		`"store":{"valkey":{"url":"redis://user:example@host:bad"}},`,
		`"store":{"valkey":{"url":"rediss://user:example@host:bad","cluster":true}},`,
	} {
		ds := loadOptionalBlock("test.json", src).Diagnostics
		if len(ds) != 1 || !strings.Contains(ds[0].Detail, "valid Valkey URL") || strings.Contains(ds.Error(), "example") {
			t.Fatal("expected a single redacted URL diagnostic")
		}
	}
}
