package config

import (
	"embed"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
)

func TestToplevelSchema(t *testing.T) {
	_, err := new(Toplevel).Schema()
	if err != nil {
		t.Fatal(err)
	}
}

//go:embed all:testdata/*
var ConfigFiles embed.FS

func TestLoad(t *testing.T) {
	for _, tt := range []struct {
		name          string
		fsys          fs.FS
		fname         string
		wantSummaries []string
	}{
		{"os simple", nil, "testdata/toplevel/good/simple.hcl", nil},
		{"embed simple", ConfigFiles, "testdata/toplevel/good/simple.hcl", nil},
		{"os simple json", nil, "testdata/toplevel/good/simple.json", nil},
		{"embed simple json", ConfigFiles, "testdata/toplevel/good/simple.json", nil},
		{"no such file", nil, "testdata/toplevel/does-not-exist.hcl", []string{"Failed to read file"}},
		{"duplicate fields", nil, "testdata/toplevel/bad/duplicate.hcl", []string{"Duplicate status_codes block"}},
		{"no version", nil, "testdata/toplevel/bad/no-version.hcl", []string{"Missing required argument"}},
		{"invalid version", nil, "testdata/toplevel/bad/invalid-version.hcl", []string{"Invalid configuration version"}},
		{"reject yaml", nil, "testdata/toplevel/bad/invalid.yaml", []string{"Unsupported configuration file format"}},
		{"only the version", nil, "testdata/toplevel/bad/just-version.hcl", []string{"Missing"}},
		{"honeypot/bad implementation", nil, "testdata/toplevel/bad/honeypot-bad-implementation.hcl", []string{"Unknown honeypot implementation"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := loadWithFS(tt.fsys, tt.fname)

			if len(tt.wantSummaries) > 0 && len(result.Diagnostics) == 0 {
				t.Fatalf("want %d diagnostics, got %d: %v",
					len(tt.wantSummaries), len(result.Diagnostics), result.Diagnostics)
			}

			for _, want := range tt.wantSummaries {
				if !slices.ContainsFunc(result.Diagnostics, func(d *hcl.Diagnostic) bool {
					return strings.Contains(d.Summary, want)
				}) {
					t.Errorf("missing diagnostic containing %q: %v", want, result.Diagnostics)
				}
			}
		})
	}
}
