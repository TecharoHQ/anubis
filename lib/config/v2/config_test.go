package config

import (
	"embed"
	"io/fs"
	"slices"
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
		{"example", nil, "example.hcl", nil},
		{"os simple", nil, "testdata/toplevel/good/simple.hcl", nil},
		{"embed simple", ConfigFiles, "testdata/toplevel/good/simple.hcl", nil},
		{"os simple json", nil, "testdata/toplevel/good/simple.json", nil},
		{"embed simple json", ConfigFiles, "testdata/toplevel/good/simple.json", nil},
		{"no such file", nil, "testdata/toplevel/does-not-exist.hcl", []string{diagReadFile}},
		{"duplicate blocks", nil, "testdata/toplevel/bad/duplicate.hcl", []string{diagDuplicateBlock}},
		{"no version", nil, "testdata/toplevel/bad/no-version.hcl", []string{"Missing required argument"}},
		{"invalid version", nil, "testdata/toplevel/bad/invalid-version.hcl", []string{diagInvalidVersion}},
		{"reject yaml", nil, "testdata/toplevel/bad/invalid.yaml", []string{diagUnsupportedFormat}},
		{"only the version", nil, "testdata/toplevel/bad/just-version.hcl", []string{diagMissingBlock, diagMissingBlock}},
		{"honeypot/bad implementation", nil, "testdata/toplevel/bad/honeypot-bad-implementation.hcl", []string{diagUnknownHoneypotImplementation}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := loadWithFS(tt.fsys, tt.fname)

			var got []string
			for _, d := range result.Diagnostics {
				if d.Severity != hcl.DiagError {
					t.Errorf("unexpected diagnostic severity: %v", d)
				}
				got = append(got, d.Summary)
			}
			if !slices.Equal(got, tt.wantSummaries) {
				t.Errorf("got summaries %q, want %q: %v", got, tt.wantSummaries, result.Diagnostics)
			}
		})
	}
}
