package config

import (
	"encoding"
	"fmt"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
)

// decodeExpression evaluates text values in the same context as ordinary HCL values.
func decodeExpression(ctx *hcl.EvalContext, attr *hcl.Attribute, dst any) hcl.Diagnostics {
	u, ok := dst.(encoding.TextUnmarshaler)
	if !ok {
		return gohcl.DecodeExpression(attr.Expr, ctx, dst)
	}

	var raw string
	diags := gohcl.DecodeExpression(attr.Expr, ctx, &raw)
	if diags.HasErrors() {
		return diags
	}
	if err := u.UnmarshalText([]byte(raw)); err != nil {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  fmt.Sprintf("Invalid %s", attr.Name),
			Detail:   err.Error(),
			Subject:  attr.Range.Ptr(),
		})
	}
	return diags
}

// decodeOptional gives text decoders a *T and preserves explicit zero values.
func decodeOptional[T any](ctx *hcl.EvalContext, attr *hcl.Attribute, diags *hcl.Diagnostics) *T {
	if attr == nil {
		return nil
	}
	var value T
	d := decodeExpression(ctx, attr, &value)
	*diags = append(*diags, d...)
	if d.HasErrors() {
		return nil
	}
	return &value
}
