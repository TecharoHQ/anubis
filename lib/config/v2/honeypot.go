package config

import (
	"fmt"
	"slices"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
)

type Honeypot struct {
	Enabled        bool   `json:"enabled" jsonschema:"title=Enable the honeypot subsystem,description=If true, enable the honeypot subsystem on challenge and error pages.,default=true,required"`
	Implementation string `json:"implementation" jsonschema:"title=Honeypot implementation,description=The honeypot page generation algorithm,enum=naive,default=naive,example=naive,required"`
	IPLogFile      string `json:"ip_log_file,omitempty" jsonschema:"title=IP log file,description=The log file that IP addresses tripping the honeypot will be logged to. This file is truncated every so often to avoid infinite growth. If not set, IP addresses will be stored in ram temporarily to influence weight calculations."`
}

var honeypotSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "enabled", Required: true},
		{Name: "implementation", Required: true},
		{Name: "ip_log_file"},
	},
}

const (
	honeypotNaive                     = "naive"
	diagUnknownHoneypotImplementation = "Unknown honeypot implementation"
)

var honeypotImplementations = []string{honeypotNaive}

func decodeHoneypot(ctx *hcl.EvalContext, block *hcl.Block) (Honeypot, hcl.Diagnostics) {
	result := Honeypot{}
	content, diags := block.Body.Content(honeypotSchema)

	if attr, ok := content.Attributes["enabled"]; ok {
		d := gohcl.DecodeExpression(attr.Expr, ctx, &result.Enabled)
		diags = append(diags, d...)
	}

	if attr, ok := content.Attributes["implementation"]; ok {
		d := gohcl.DecodeExpression(attr.Expr, ctx, &result.Implementation)
		diags = append(diags, d...)

		if !slices.Contains(honeypotImplementations, result.Implementation) {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  diagUnknownHoneypotImplementation,
				Detail:   fmt.Sprintf("Honeypot implementation %s is unknown to me, try %s", result.Implementation, honeypotNaive),
			})
		}
	}

	if attr, ok := content.Attributes["ip_log_file"]; ok {
		d := gohcl.DecodeExpression(attr.Expr, ctx, &result.IPLogFile)
		diags = append(diags, d...)
	}

	return result, diags
}
