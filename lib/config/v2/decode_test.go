package config

import (
	"net/netip"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
)

func TestDecodeExpression(t *testing.T) {
	t.Parallel()
	file, diags := hclparse.NewParser().ParseHCL([]byte(`prefix = "192.0.2.0/24"
ttl = "bad"
invalid = []
`), "test.hcl")
	if diags.HasErrors() {
		t.Fatal(diags)
	}
	attrs, diags := file.Body.JustAttributes()
	if diags.HasErrors() {
		t.Fatal(diags)
	}
	ctx := &hcl.EvalContext{}
	var prefix netip.Prefix
	if ds := decodeExpression(ctx, attrs["prefix"], &prefix); len(ds) != 0 || prefix.String() != "192.0.2.0/24" {
		t.Fatalf("got %v with %v", prefix, ds)
	}
	for _, tt := range []struct{ name, summary string }{
		{"ttl", "Invalid ttl"},
		{"invalid", "Unsuitable value type"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attr := attrs[tt.name]
			d := Duration(time.Minute)
			ds := decodeExpression(ctx, attr, &d)
			if len(ds) != 1 || ds[0].Summary != tt.summary || d != Duration(time.Minute) {
				t.Fatalf("got %s with %v", d, ds)
			}
			if tt.name == "ttl" && (ds[0].Subject == nil || *ds[0].Subject != attr.Range) {
				t.Errorf("got %v, want %v", ds[0].Subject, attr.Range)
			}
		})
	}
}
