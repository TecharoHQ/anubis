package config

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
)

const validImpressum = `impressum {
 footer = "Hosted by Techaro"
 page {
  title = "Test"
  body = "<p>This is a test</p>"
 }
}`

func TestImpressum(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, file, src string
		want            *Impressum
	}{
		{"omitted", "test.hcl", "", nil},
		{"omitted JSON", "test.json", "", nil},
		{"HTML", "test.hcl", validImpressum, &Impressum{Footer: "Hosted by Techaro", Page: ImpressumPage{Title: "Test", Body: "<p>This is a test</p>"}}},
		{"whitespace", "test.json", `"impressum":{"footer":" ","page":{"title":" Notice ","body":"Text"}},`, &Impressum{Footer: " ", Page: ImpressumPage{Title: " Notice ", Body: "Text"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := loadOptionalBlock(tt.file, tt.src)
			if len(r.Diagnostics) != 0 || !reflect.DeepEqual(r.Config.Impressum, tt.want) {
				t.Fatalf("got %+v with %v, want %+v", r.Config.Impressum, r.Diagnostics, tt.want)
			}
		})
	}
}

func TestImpressumDiagnostics(t *testing.T) {
	t.Parallel()
	type diagnostic struct {
		line int
		text string
	}
	for _, tt := range []struct {
		name, file, src string
		want            []diagnostic
	}{
		{"empty", "test.hcl", "impressum {}", []diagnostic{{1, "footer"}, {1, diagMissingBlock}}},
		{"missing footer", "test.json", `"impressum":{"page":{"title":"Test","body":"Text"}},`, []diagnostic{{1, "footer"}}},
		{"empty page", "test.hcl", `impressum {
 footer = "Test"
 page {}
}`, []diagnostic{{3, "title"}, {3, "body"}}},
		{"missing page", "test.hcl", `impressum { footer = "Test" }`, []diagnostic{{1, diagMissingBlock}}},
		{"duplicate", "test.hcl", validImpressum + "\nimpressum {}", []diagnostic{{8, "test.hcl:1,"}}},
		{"duplicate page", "test.hcl", strings.Replace(validImpressum, "\n}", "\n page {}\n}", 1), []diagnostic{{7, "test.hcl:3,"}}},
		{"mixed", "test.hcl", `impressum {
 footer = ""
 page {
  title = []
  body = ""
 }
}`, []diagnostic{{2, "Empty impressum footer"}, {4, "Unsuitable value type"}, {5, "Empty impressum body"}}},
		{"mixed JSON", "test.json", `"impressum":{
 "footer":[],
 "page":{
 "title":"",
 "body":[]
 }},`, []diagnostic{{2, "Unsuitable value type"}, {4, "Empty impressum title"}, {5, "Unsuitable value type"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ds := loadOptionalBlock(tt.file, tt.src).Diagnostics
			if len(ds) != len(tt.want) {
				t.Fatalf("got %d diagnostics, want %d: %v", len(ds), len(tt.want), ds)
			}
			for i, w := range tt.want {
				d := ds[i]
				if d.Severity != hcl.DiagError || d.Subject == nil || d.Subject.Filename != tt.file || d.Subject.Start.Line != w.line || !strings.Contains(d.Summary+" "+d.Detail, w.text) {
					t.Errorf("want %q on line %d, got %v", w.text, w.line, d)
				}
			}
		})
	}
}

func TestImpressumSchema(t *testing.T) {
	data, err := (Toplevel{}).Schema()
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Required   []string
			Properties map[string]struct {
				Description, Type string
				MinLength         int
				Examples          []any
			}
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	top, im, page := schema.Defs["Toplevel"], schema.Defs["Impressum"], schema.Defs["ImpressumPage"]
	if slices.Contains(top.Required, "impressum") || top.Properties["impressum"].Description == "" || !slices.Equal(im.Required, []string{"footer", "page"}) || !slices.Equal(page.Required, []string{"title", "body"}) {
		t.Fatalf("unexpected required fields: %v %v %v", top.Required, im.Required, page.Required)
	}
	for _, name := range []string{"footer", "title", "body"} {
		p := page.Properties[name]
		if name == "footer" {
			p = im.Properties[name]
		}
		if p.Type != "string" || p.MinLength != 1 || p.Description == "" || len(p.Examples) == 0 {
			t.Errorf("unexpected %s schema: %+v", name, p)
		}
	}
}
