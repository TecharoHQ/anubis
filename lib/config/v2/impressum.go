package config

import (
	"fmt"

	"github.com/hashicorp/hcl/v2"
)

type Impressum struct {
	Footer string        `json:"footer" jsonschema:"title=Footer,description=HTML displayed in the page footer.,minLength=1,example=<p>Hosted by Techaro</p>,required"`
	Page   ImpressumPage `json:"page" jsonschema:"title=Legal notice,description=Contents of the impressum page.,required"`
}

type ImpressumPage struct {
	Title string `json:"title" jsonschema:"title=Page title,description=Title of the impressum page.,minLength=1,example=Legal notice,required"`
	Body  string `json:"body" jsonschema:"title=Page body,description=HTML displayed on the impressum page.,minLength=1,example=<p>Contact us</p>,required"`
}

var impressumSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "footer", Required: true}},
	Blocks:     []hcl.BlockHeaderSchema{{Type: "page"}},
}

var impressumPageSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "title", Required: true},
		{Name: "body", Required: true},
	},
}

func decodeImpressum(ctx *hcl.EvalContext, block *hcl.Block) (*Impressum, hcl.Diagnostics) {
	result := new(Impressum)
	content, diags := block.Body.Content(impressumSchema)
	decode := func(attr *hcl.Attribute, dst *string) {
		if attr == nil {
			return
		}
		d := decodeExpression(ctx, attr, dst)
		diags = append(diags, d...)
		if !d.HasErrors() && *dst == "" {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  "Empty impressum " + attr.Name,
				Detail:   fmt.Sprintf("Set %q to a nonempty string.", attr.Name),
				Subject:  attr.Range.Ptr(),
			})
		}
	}
	decode(content.Attributes["footer"], &result.Footer)
	if len(content.Blocks) == 0 {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  diagMissingBlock,
			Detail:   "Define a page block with title and body inside impressum.",
			Subject:  block.DefRange.Ptr(),
		})
	}
	seen := make(singletons)
	for _, child := range content.Blocks {
		if !seen.accept(child, &diags) {
			continue
		}
		page, d := child.Body.Content(impressumPageSchema)
		diags = append(diags, d...)
		decode(page.Attributes["title"], &result.Page.Title)
		decode(page.Attributes["body"], &result.Page.Body)
	}
	return result, diags
}
