package config

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/hcl/v2"
)

func TestOpenGraph(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, file, src string
		want            *OpenGraph
	}{
		{"omitted", "test.hcl", "", nil},
		{"disabled JSON", "test.json", `"opengraph":{"enabled":false},`, &OpenGraph{}},
		{"disabled with valid ttl", "test.json", `"opengraph":{"enabled":false,"ttl":"30s"},`, &OpenGraph{TimeToLive: new(Duration(30 * time.Second))}},
		{"disabled", "test.hcl", `opengraph {
 enabled = false
 ttl = "taco"
 override = {description = "sample"}
}`, &OpenGraph{Override: map[string]string{"description": "sample"}}},
		{"zero", "test.hcl", `opengraph {
 enabled = true
 ttl = "0"
 override = {}
}`, &OpenGraph{Enabled: true, TimeToLive: new(Duration(0)), Override: map[string]string{}}},
		{"negative", "test.json", `"opengraph":{"enabled":true,"ttl":"-1m"},`, &OpenGraph{Enabled: true, TimeToLive: new(Duration(-time.Minute))}},
		{"override", "test.hcl", `opengraph {
 enabled = true
 consider_host = true
 ttl = "1h"
 override = {"og:title" = "", "og:description" = "sample"}
}`, &OpenGraph{Enabled: true, ConsiderHost: true, TimeToLive: new(Duration(time.Hour)), Override: map[string]string{"og:title": "", "og:description": "sample"}}},
		{"JSON", "test.json", `"opengraph":{"enabled":true,"ttl":"5m","consider_host":true,"override":{"og:title":"sample"}},`, &OpenGraph{Enabled: true, TimeToLive: new(Duration(5 * time.Minute)), ConsiderHost: true, Override: map[string]string{"og:title": "sample"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := loadOptionalBlock(tt.file, tt.src)
			og := r.Config.OpenGraph
			if len(r.Diagnostics) != 0 || !reflect.DeepEqual(og, tt.want) {
				t.Fatalf("got %+v with %v, want %+v", og, r.Diagnostics, tt.want)
			}
		})
	}
}

func TestOpenGraphDiagnostics(t *testing.T) {
	t.Parallel()
	type diagnostic struct {
		line int
		text string
	}
	for _, tt := range []struct {
		name, file, src string
		want            []diagnostic
	}{
		{"empty", "test.json", `"opengraph":{},`, []diagnostic{{1, "enabled"}}},
		{"disabled type error", "test.hcl", `opengraph {
 enabled = false
 ttl = []
}`, []diagnostic{{3, "Unsuitable value type"}}},
		{"duplicate", "test.hcl", "opengraph { enabled = false }\nopengraph {}", []diagnostic{{2, "test.hcl:1,"}}},
		{"missing", "test.hcl", `opengraph { enabled = true }`, []diagnostic{{1, "Missing Open Graph ttl"}}},
		{"mixed", "test.hcl", `opengraph {
 enabled = true
 consider_host = []
 ttl = "taco"
 override = {description = "sample"}
}`, []diagnostic{{3, "Unsuitable value type"}, {4, "Invalid ttl"}, {5, "og:title"}}},
		{"invalid expression", "test.json", `"opengraph":{
 "enabled":true,
 "ttl":[],
 "override":{"description":"sample"}
 },`, []diagnostic{{3, "Unsuitable value type"}, {4, "og:title"}}},
		{"empty ttl", "test.hcl", `opengraph {
 enabled = true
 ttl = ""
}`, []diagnostic{{3, "Invalid ttl"}}},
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

func TestOpenGraphSchema(t *testing.T) {
	data, err := (Toplevel{}).Schema()
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Required   []string
			Properties map[string]struct {
				Default     any
				Description string
				Examples    []any
				Type        string
			}
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	interval := schema.Defs["GeoIPAutoUpdate"].Properties["interval"]
	if interval.Type != "string" || interval.Default != "24h" || !slices.Contains(interval.Examples, any("72h")) {
		t.Errorf("unexpected GeoIP interval schema: %+v", interval)
	}
	top := schema.Defs["Toplevel"]
	og := schema.Defs["OpenGraph"]
	p := og.Properties
	if slices.Contains(top.Required, "opengraph") || top.Properties["opengraph"].Description == "" || !slices.Equal(og.Required, []string{"enabled"}) ||
		p["enabled"].Type != "boolean" || p["consider_host"].Default != false || p["ttl"].Type != "string" ||
		!slices.Contains(p["ttl"].Examples, any("1h")) || !strings.Contains(p["override"].Description, "og:title") {
		t.Errorf("unexpected Open Graph schema: %+v", og)
	}
}
func TestOpenGraphDurationJSON(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		value time.Duration
		want  string
	}{
		{"zero", 0, `"0s"`},
		{"compound", 90 * time.Minute, `"1h30m0s"`},
		{"fractional", -1500 * time.Millisecond, `"-1.5s"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			og := OpenGraph{Enabled: true, TimeToLive: new(Duration(tt.value))}
			data, err := json.Marshal(og)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != `{"enabled":true,"ttl":`+tt.want+"}" {
				t.Fatalf("unexpected JSON %s", data)
			}
			r := loadOptionalBlock("test.json", `"opengraph":`+string(data)+",")
			if len(r.Diagnostics) != 0 || r.Config.OpenGraph == nil || r.Config.OpenGraph.GetTimeToLive() != tt.value {
				t.Fatalf("got %+v with %v", r.Config.OpenGraph, r.Diagnostics)
			}
		})
	}
}
