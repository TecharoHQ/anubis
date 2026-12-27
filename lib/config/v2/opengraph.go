package config

import (
	"time"

	"github.com/hashicorp/hcl/v2"
)

type OpenGraph struct {
	Enabled      bool              `json:"enabled" jsonschema:"title=Enable Open Graph,description=Include Open Graph metadata on challenge pages.,required"`
	ConsiderHost bool              `json:"consider_host,omitempty" jsonschema:"title=Consider host,description=Include the request host in the cache key.,default=false"`
	TimeToLive   *Duration         `json:"ttl,omitempty" jsonschema:"title=Cache lifetime,description=Go duration for cached metadata. Required when enabled.,example=1h"`
	Override     map[string]string `json:"override,omitempty" jsonschema:"title=Open Graph overrides,description=Map of metadata properties to strings. A nonempty map must include og:title when enabled."`
}

func (og OpenGraph) GetTimeToLive() time.Duration {
	if og.TimeToLive == nil {
		return 0
	}
	return time.Duration(*og.TimeToLive)
}

var openGraphSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "enabled", Required: true},
		{Name: "consider_host"},
		{Name: "ttl"},
		{Name: "override"},
	},
}

func decodeOpenGraph(ctx *hcl.EvalContext, block *hcl.Block) (*OpenGraph, hcl.Diagnostics) {
	og := new(OpenGraph)
	content, diags := block.Body.Content(openGraphSchema)
	decode := func(name string, dst any) bool {
		attr := content.Attributes[name]
		if attr == nil {
			return false
		}
		d := decodeExpression(ctx, attr, dst)
		diags = append(diags, d...)
		return !d.HasErrors()
	}
	decode("enabled", &og.Enabled)
	decode("consider_host", &og.ConsiderHost)
	if og.Enabled {
		og.TimeToLive = decodeOptional[Duration](ctx, content.Attributes["ttl"], &diags)
	} else {
		// Disabled configurations accept malformed durations but still require a string expression.
		var raw string
		if decode("ttl", &raw) {
			var ttl Duration
			if ttl.UnmarshalText([]byte(raw)) == nil {
				og.TimeToLive = &ttl
			}
		}
	}
	overrideOK := decode("override", &og.Override)
	if !og.Enabled {
		return og, diags
	}

	if attr := content.Attributes["ttl"]; attr == nil {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Missing Open Graph ttl",
			Detail:   "Set ttl to a Go duration such as \"1h\" when opengraph is enabled.",
			Subject:  block.DefRange.Ptr(),
		})
	}

	if _, ok := og.Override["og:title"]; overrideOK && len(og.Override) > 0 && !ok {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Missing Open Graph title",
			Detail:   "Include \"og:title\" in override or leave the map empty.",
			Subject:  content.Attributes["override"].Range.Ptr(),
		})
	}
	return og, diags
}
