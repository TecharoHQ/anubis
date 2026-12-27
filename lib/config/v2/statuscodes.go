package config

import (
	"cmp"
	"fmt"
	"net/http"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
)

func InRange[T cmp.Ordered](x, min, max T) bool {
	return min <= x && x <= max
}

const (
	InvalidHTTPStatusCode = "Invalid HTTP status code"
)

type StatusCodes struct {
	Challenge int `json:"challenge" jsonschema:"title=Challenge pages,description=The HTTP status code returned for challenge pages.,example=200,default=200,minimum=200,maximum=599"`
	Deny      int `json:"deny" jsonschema:"title=Deny pages,description=The HTTP status code returned for deny pages.,example=200,default=200,minimum=200,maximum=599"`
	Honeypot  int `json:"honeypot" jsonschema:"title=Honeypot pages,description=The HTTP status code returned for honeypot pages.,example=200,default=200,minimum=200,maximum=599"`
}

func (StatusCodes) Default() StatusCodes {
	return StatusCodes{
		Challenge: http.StatusOK,
		Deny:      http.StatusOK,
		Honeypot:  http.StatusOK,
	}
}

var statusCodesSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "challenge"},
		{Name: "deny"},
		{Name: "honeypot"},
	},
}

func validateStatusCode(v int, subject *hcl.Range) *hcl.Diagnostic {
	var detail string

	switch {
	case http.StatusText(v) == "":
		detail = fmt.Sprintf("Unknown HTTP status code %d.", v)
	case v < 200 || v > 599:
		detail = fmt.Sprintf("Status code %d must be between 200 and 599.", v)
	case v == http.StatusNoContent || v == http.StatusResetContent || v == http.StatusNotModified:
		detail = fmt.Sprintf("Status code %d cannot have a response body.", v)
	default:
		return nil
	}

	return &hcl.Diagnostic{
		Severity: hcl.DiagError,
		Summary:  InvalidHTTPStatusCode,
		Detail:   detail,
		Subject:  subject,
	}
}

func decodeStatusCodes(ctx *hcl.EvalContext, block *hcl.Block) (StatusCodes, hcl.Diagnostics) {
	result := (StatusCodes{}).Default()
	content, diags := block.Body.Content(statusCodesSchema)

	decodeStatusCode := func(name string, dst *int) {
		attr := content.Attributes[name]
		if attr == nil {
			return
		}

		var v int
		decodeDiags := gohcl.DecodeExpression(attr.Expr, ctx, &v)
		diags = append(diags, decodeDiags...)

		if decodeDiags.HasErrors() || v == 0 {
			return
		}

		vd := validateStatusCode(v, attr.Range.Ptr())
		if vd != nil {
			diags = append(diags, vd)
			return
		}

		*dst = v
	}

	decodeStatusCode("challenge", &result.Challenge)
	decodeStatusCode("deny", &result.Deny)
	decodeStatusCode("honeypot", &result.Honeypot)

	return result, diags
}
