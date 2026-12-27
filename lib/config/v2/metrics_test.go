package config

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/hashicorp/hcl/v2"
)

func loadOptionalBlock(filename, src string) Result {
	if strings.HasSuffix(filename, ".json") {
		src = "{" + src + `"version":2,"honeypot":{"enabled":true,"implementation":"naive"},"status_codes":{}}`
	} else {
		src += `
version = 2
honeypot {
 enabled = true
 implementation = "naive"
}
status_codes {}
`
	}
	return loadWithFS(fstest.MapFS{filename: {Data: []byte(src)}}, filename)
}

func TestMetrics(t *testing.T) {
	defaults := Metrics{Bind: ":9090", Network: "tcp"}
	for _, tt := range []struct {
		name, file, src string
		want            Metrics
	}{
		{"omitted", "test.hcl", "", defaults},
		{"empty", "test.hcl", "metrics {}", defaults},
		{"omitted JSON", "test.json", "", defaults},
		{"empty JSON", "test.json", `"metrics":{},`, defaults},
		{"bind", "test.hcl", `metrics { bind = "localhost:9191" }`, Metrics{Bind: "localhost:9191", Network: "tcp"}},
		{"tcp4", "test.json", `"metrics":{"network":"tcp4"},`, Metrics{Bind: ":9090", Network: "tcp4"}},
		{"tcp6", "test.hcl", `metrics { network = "tcp6" }`, Metrics{Bind: ":9090", Network: "tcp6"}},
		{"unix", "test.hcl", `metrics {
 network = "unix"
 bind = "/tmp/anubis.sock"
 socket_mode = "0770"
 debug = true
}`, Metrics{Network: "unix", Bind: "/tmp/anubis.sock", SocketMode: "0770", Debug: true}},
		{"auth and mutual TLS", "test.json", `"metrics":{
 "basic_auth":{"username":"test","password":"example"},
 "tls":{"certificate":"../testdata/tls/selfsigned.crt","key":"../testdata/tls/selfsigned.key","ca":"../testdata/tls/minica.pem"}
 },`, Metrics{Bind: ":9090", Network: "tcp", BasicAuth: &MetricsBasicAuth{Username: "test", Password: "example"}, TLS: &MetricsTLS{Certificate: "../testdata/tls/selfsigned.crt", Key: "../testdata/tls/selfsigned.key", CA: "../testdata/tls/minica.pem"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := loadOptionalBlock(tt.file, tt.src)
			if len(r.Diagnostics) != 0 || !reflect.DeepEqual(r.Config.Metrics, &tt.want) {
				t.Fatalf("got %+v with %v, want %+v", r.Config.Metrics, r.Diagnostics, tt.want)
			}
		})
	}
}

func TestMetricsDiagnostics(t *testing.T) {
	type diagnostic struct {
		line int
		text string
	}
	for _, tt := range []struct {
		name, file, src string
		want            []diagnostic
	}{
		{"empty values", "test.hcl", `metrics {
 bind = ""
 network = ""
 basic_auth {
 username = ""
 password = ""
 }
 }`, []diagnostic{{2, "bind"}, {3, "network"}, {5, "username"}, {6, "password"}}},
		{"mixed", "test.json", `"metrics":{
 "bind":[],
 "network":"udp",
 "basic_auth":{
 "username":[],
 "password":""
 }
 },`, []diagnostic{{2, "Unsuitable value type"}, {3, "network"}, {5, "Unsuitable value type"}, {6, "password"}}},
		{"missing mode", "test.hcl", `metrics { network = "unix" }`, []diagnostic{{1, "socket_mode"}}},
		{"invalid mode", "test.hcl", `metrics {
 network = "unix"
 socket_mode = "0888"
 }`, []diagnostic{{3, "octal"}}},
		{"mode expression", "test.hcl", `metrics {
 network = "unix"
 socket_mode = []
 }`, []diagnostic{{3, "Unsuitable value type"}}},
		{"required", "test.hcl", `metrics {
 basic_auth {}
 tls {}
 }`, []diagnostic{{2, "username"}, {2, "password"}, {3, "certificate"}, {3, "key"}}},
		{"duplicates", "test.hcl", `metrics {
 basic_auth {
 username = "test"
 password = "example"
 }
 basic_auth {}
 tls {
 certificate = "../testdata/tls/selfsigned.crt"
 key = "../testdata/tls/selfsigned.key"
 }
 tls {}
 }
 metrics {}`, []diagnostic{{6, "test.hcl:2,"}, {11, "test.hcl:7,"}, {13, "test.hcl:1,"}}},
		{"invalid PEM", "test.hcl", `metrics {
 tls {
 certificate = "../testdata/tls/invalid.crt"
 key = "../testdata/tls/invalid.key"
 ca = "../testdata/tls/invalid.crt"
 }
 }`, []diagnostic{{2, "key pair"}, {5, "PEM certificate"}}},
		{"missing files", "test.hcl", `metrics {
 tls {
 certificate = "missing.crt"
 key = "missing.key"
 ca = "missing.ca"
 }
 }`, []diagnostic{{3, "Cannot read"}, {4, "Cannot read"}, {5, "Cannot read"}}},
		{"bad TLS fields", "test.hcl", `metrics {
 tls {
 certificate = []
 key = ""
 ca = "missing.ca"
 }
 }`, []diagnostic{{3, "Unsuitable value type"}, {4, "key"}, {5, "Cannot read"}}},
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

func TestMetricsSchema(t *testing.T) {
	data, err := (Toplevel{}).Schema()
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs map[string]struct {
			Required   []string
			Properties map[string]struct {
				Default     any
				Enum        []any
				Description string
				MinLength   int
			}
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	top := schema.Defs["Toplevel"]
	m := schema.Defs["Metrics"]
	p := m.Properties
	if slices.Contains(top.Required, "metrics") || top.Properties["metrics"].Description == "" || len(m.Required) != 0 ||
		p["bind"].Default != ":9090" || p["bind"].MinLength != 1 || p["network"].Default != "tcp" || p["debug"].Default != false ||
		!slices.Equal(p["network"].Enum, []any{"tcp", "tcp4", "tcp6", "unix"}) ||
		!slices.Equal(schema.Defs["MetricsTLS"].Required, []string{"certificate", "key"}) ||
		!slices.Equal(schema.Defs["MetricsBasicAuth"].Required, []string{"username", "password"}) {
		t.Errorf("unexpected metrics schema: %+v", schema.Defs["Metrics"])
	}
}
