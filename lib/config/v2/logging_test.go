package config

import (
	"encoding/json"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
)

func TestLogging(t *testing.T) {
	defaults := Logging{Sink: "stdio", Level: slog.LevelInfo}
	for _, tt := range []struct {
		name, file, src string
		want            Logging
	}{
		{"omitted", "test.hcl", "", defaults},
		{"empty", "test.hcl", "logging {}", defaults},
		{"omitted JSON", "test.json", "", defaults},
		{"empty JSON", "test.json", `"logging":{},`, defaults},
		{"level", "test.hcl", `logging { level = "debug+1" }`, Logging{Sink: "stdio", Level: slog.LevelDebug + 1}},
		{"file", "test.hcl", `logging {
 sink = "file"
 level = "WARN"
 asn = true
 parameters {
  file = "anubis.log"
  max_backups = 3
  max_age = 7
  max_size = "5Gi"
  compress = true
  use_local_time = true
 }
}`, Logging{Sink: "file", Level: slog.LevelWarn, LogASN: true, Parameters: &LoggingFileConfig{
			Filename: "anubis.log", MaxBackups: 3, MaxAge: 7, MaxSize: 5 << 30, Compress: true, UseLocalTime: true,
		}}},
		{"default size", "test.json", `"logging":{"sink":"file","parameters":{"file":"out"}},`, Logging{Sink: "file", Parameters: &LoggingFileConfig{Filename: "out", MaxSize: 100 << 20}}},
		{"decimal size", "test.json", `"logging":{"sink":"file","parameters":{"file":"out","max_size":"10M"}},`, Logging{Sink: "file", Parameters: &LoggingFileConfig{Filename: "out", MaxSize: 10000000}}},
		{"zero values", "test.json", `"logging":{"sink":"file","level":"ERROR","parameters":{"file":"out","max_size":"0","max_age":0,"max_backups":0,"compress":false}},`, Logging{Sink: "file", Level: slog.LevelError, Parameters: &LoggingFileConfig{Filename: "out"}}},
		{"stdio ignores file settings", "test.json", `"logging":{"parameters":{}},`, Logging{Sink: "stdio", Parameters: &LoggingFileConfig{MaxSize: 100 * MiB}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := loadOptionalBlock(tt.file, tt.src)
			if len(r.Diagnostics) != 0 || !reflect.DeepEqual(r.Config.Logging, &tt.want) {
				t.Fatalf("got %+v with %v, want %+v", r.Config.Logging, r.Diagnostics, tt.want)
			}
		})
	}
}

func TestLoggingDiagnostics(t *testing.T) {
	type diagnostic struct {
		line int
		text string
	}
	for _, tt := range []struct {
		name, file, src string
		want            []diagnostic
	}{
		{"sink", "test.hcl", `logging { sink = "nope" }`, []diagnostic{{1, "Invalid sink"}}},
		{"missing parameters", "test.json", `"logging":{"sink":"file"},`, []diagnostic{{1, "parameters"}}},
		{"empty parameters", "test.hcl", `logging {
 sink = "file"
 parameters {}
}`, []diagnostic{{3, "file"}}},
		{"mixed", "test.json", `"logging":{
 "sink":"file",
 "level":"verbose",
 "asn":[],
 "parameters":{
 "file":"",
 "max_backups":-1,
 "max_age":-2
 }
},`, []diagnostic{{3, "Invalid level"}, {4, "Unsuitable value type"}, {6, "file"}, {7, "max_backups"}, {8, "max_age"}}},
		{"old name", "test.hcl", `logging {
 parameters { max_bytes = 100 }
}`, []diagnostic{{2, "Unsupported argument"}}},
		{"bad size", "test.json", `"logging":{"sink":"file","parameters":{
 "max_size":"1.5Gi",
 "file":""}},`, []diagnostic{{2, "Invalid max_size"}, {3, "file"}}},
		{"bad expression", "test.hcl", `logging {
 sink = "file"
 parameters {
 file = []
 max_age = -1
 }
}`, []diagnostic{{4, "Unsuitable value type"}, {5, "max_age"}}},
		{"duplicates", "test.hcl", `logging {
 parameters {}
 parameters {}
}
logging {}`, []diagnostic{{3, "test.hcl:2,"}, {5, "test.hcl:1,"}}},
		{"duplicates JSON", "test.json", `"logging":[
 {"parameters":[
 {},
 {}]},
 {}],`, []diagnostic{{2, "test.json:2,"}, {1, "test.json:1,"}}},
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

func TestLoggingSchema(t *testing.T) {
	data, err := (Toplevel{}).Schema()
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Required   []string
			Properties map[string]struct {
				Type, Description, Pattern string
				Default                    any
				Enum                       []any
				Minimum                    *int
			}
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	top := schema.Defs["Toplevel"]
	l := schema.Defs["Logging"]
	p := l.Properties
	if slices.Contains(top.Required, "logging") || top.Properties["logging"].Description == "" || len(l.Required) != 0 ||
		p["sink"].Default != "stdio" || !slices.Equal(p["sink"].Enum, []any{"stdio", "file"}) ||
		p["level"].Type != "string" || p["level"].Default != "INFO" || p["asn"].Default != false {
		t.Errorf("unexpected logging schema: %+v", l)
	}
	size := schema.Defs["LoggingFileConfig"].Properties["max_size"]
	if size.Type != "string" || size.Default != "100Mi" || size.Pattern != "^[0-9]+([KMGT]i?)?$" {
		t.Errorf("unexpected max_size schema: %+v", size)
	}
	for _, name := range []string{"max_backups", "max_age"} {
		prop := schema.Defs["LoggingFileConfig"].Properties[name]
		if prop.Minimum == nil || *prop.Minimum != 0 {
			t.Errorf("missing zero minimum for %s", name)
		}
	}
}
