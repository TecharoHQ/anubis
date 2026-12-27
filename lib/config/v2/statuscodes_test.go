package config

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

func TestValidateStatusCodes(t *testing.T) {
	for _, tt := range []struct {
		statusCode int
		wantError  bool
	}{
		{http.StatusOK, false},
		{http.StatusResetContent, true},
		{700, true},
	} {
		t.Run(fmt.Sprintf("%d -> wantError:%v", tt.statusCode, tt.wantError), func(t *testing.T) {
			d := validateStatusCode(tt.statusCode, nil)

			if (d != nil) != tt.wantError {
				t.Errorf("validateStatusCodes(%d): %v", tt.statusCode, d)
			}

			if d != nil && d.Summary != diagInvalidStatusCode {
				t.Errorf("unexpected diagnostic summary %q", d.Summary)
			}
		})
	}
}

func TestDecodeStatusCodes(t *testing.T) {
	defaults := StatusCodes{200, 200, 200}
	for _, tt := range []struct {
		name   string
		body   string
		want   StatusCodes
		errors int
	}{
		{"defaults", "deny = 0", defaults, 0},
		{"overrides", "challenge = 200\ndeny = 403\nhoneypot = 201", StatusCodes{200, 403, 201}, 0},
		{"no body", "challenge = 204\ndeny = 205", defaults, 2},
		{"unknown", "deny = 499", defaults, 1},
		{"bad type", "deny = false\nhoneypot = 404", StatusCodes{200, 200, 404}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file, diags := hclsyntax.ParseConfig([]byte(tt.body), "test.hcl", hcl.InitialPos)
			if diags.HasErrors() {
				t.Fatal(diags)
			}
			got, diags := decodeStatusCodes(nil, &hcl.Block{Body: file.Body})
			if got != tt.want || len(diags.Errs()) != tt.errors {
				t.Errorf("got %+v with %v, want %+v with %d errors", got, diags, tt.want, tt.errors)
			}
		})
	}
}
