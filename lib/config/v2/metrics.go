package config

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strconv"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/gohcl"
)

type Metrics struct {
	Bind       string            `json:"bind,omitempty" jsonschema:"title=Listen address,description=TCP address or Unix socket path.,default=:9090,example=127.0.0.1:9090,minLength=1"`
	Network    string            `json:"network,omitempty" jsonschema:"title=Network,description=Network for the metrics listener.,enum=tcp,enum=tcp4,enum=tcp6,enum=unix,default=tcp"`
	SocketMode string            `json:"socket_mode,omitempty" jsonschema:"title=Socket mode,description=Octal permissions required for Unix sockets. Ignored for TCP.,example=0770"`
	Debug      bool              `json:"debug,omitempty" jsonschema:"title=Debug endpoints,description=Expose Go profiling endpoints on the metrics server.,default=false"`
	TLS        *MetricsTLS       `json:"tls,omitempty" jsonschema:"title=TLS,description=Serve metrics over HTTPS."`
	BasicAuth  *MetricsBasicAuth `json:"basic_auth,omitempty" jsonschema:"title=Basic authentication,description=Require HTTP basic authentication for metrics."`
}

type MetricsTLS struct {
	Certificate string `json:"certificate" jsonschema:"title=Server certificate,description=Path to the PEM certificate chain.,example=/path/to/tls.crt,minLength=1,required"`
	Key         string `json:"key" jsonschema:"title=Private key,description=Path to the matching PEM private key.,example=/path/to/tls.key,minLength=1,required"`
	CA          string `json:"ca,omitempty" jsonschema:"title=Client CA,description=Path to a PEM CA bundle for mutual TLS. Empty disables client authentication.,example=/path/to/ca.crt"`
}

type MetricsBasicAuth struct {
	Username string `json:"username" jsonschema:"title=Username,description=HTTP basic authentication username.,minLength=1,required"`
	Password string `json:"password" jsonschema:"title=Password,description=HTTP basic authentication password.,minLength=1,required"`
}

func (Metrics) Default() Metrics {
	return Metrics{Bind: ":9090", Network: "tcp"}
}

var metricsSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "bind"}, {Name: "network"}, {Name: "socket_mode"}, {Name: "debug"}},
	Blocks:     []hcl.BlockHeaderSchema{{Type: "tls"}, {Type: "basic_auth"}},
}

var metricsTLSSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "certificate", Required: true}, {Name: "key", Required: true}, {Name: "ca"}},
}

var metricsBasicAuthSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "username", Required: true}, {Name: "password", Required: true}},
}

func (m *Metrics) decode(ctx *hcl.EvalContext, block *hcl.Block) hcl.Diagnostics {
	content, diags := block.Body.Content(metricsSchema)
	report := func(subject hcl.Range, detail string) {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Invalid metrics configuration",
			Detail:   detail,
			Subject:  subject.Ptr(),
		})
	}
	decode := func(attr *hcl.Attribute, dst any) bool {
		if attr == nil {
			return false
		}
		d := gohcl.DecodeExpression(attr.Expr, ctx, dst)
		diags = append(diags, d...)
		return !d.HasErrors()
	}
	nonempty := func(attr *hcl.Attribute, dst *string) bool {
		if !decode(attr, dst) {
			return false
		}
		if *dst == "" {
			report(attr.Range, fmt.Sprintf("The %s argument must not be empty.", attr.Name))
			return false
		}
		return true
	}

	attrs := content.Attributes
	nonempty(attrs["bind"], &m.Bind)
	decode(attrs["debug"], &m.Debug)
	mode := attrs["socket_mode"]
	modeOK := decode(mode, &m.SocketMode)
	if network := attrs["network"]; decode(network, &m.Network) {
		switch m.Network {
		case "tcp", "tcp4", "tcp6":
		case "unix":
			if mode == nil {
				report(block.DefRange, "Set socket_mode to octal permissions when using a Unix socket.")
			} else if modeOK {
				if _, err := strconv.ParseUint(m.SocketMode, 8, 0); err != nil {
					report(mode.Range, "The socket_mode must be an octal value such as 0770.")
				}
			}
		default:
			report(network.Range, "Choose tcp, tcp4, tcp6 or unix for network.")
		}
	}

	seen := make(singletons)
	for _, child := range content.Blocks {
		if !seen.accept(child, &diags) {
			continue
		}
		switch child.Type {
		case "basic_auth":
			auth, d := child.Body.Content(metricsBasicAuthSchema)
			diags = append(diags, d...)
			m.BasicAuth = new(MetricsBasicAuth)
			nonempty(auth.Attributes["username"], &m.BasicAuth.Username)
			nonempty(auth.Attributes["password"], &m.BasicAuth.Password)
		case "tls":
			files, d := child.Body.Content(metricsTLSSchema)
			diags = append(diags, d...)
			m.TLS = new(MetricsTLS)
			attrs := files.Attributes
			nonempty(attrs["certificate"], &m.TLS.Certificate)
			nonempty(attrs["key"], &m.TLS.Key)
			decode(attrs["ca"], &m.TLS.CA)
			m.TLS.validate(child, attrs, report)
		}
	}
	return diags
}

func (mt *MetricsTLS) validate(block *hcl.Block, attrs hcl.Attributes, report func(hcl.Range, string)) {
	read := func(name, path string) []byte {
		if path == "" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			report(attrs[name].Range, fmt.Sprintf("Cannot read TLS %s: %v", name, err))
			return nil
		}
		return data
	}

	cert := read("certificate", mt.Certificate)
	key := read("key", mt.Key)
	if cert != nil && key != nil {
		if _, err := tls.X509KeyPair(cert, key); err != nil {
			report(block.DefRange, fmt.Sprintf("Invalid TLS certificate and key pair: %v", err))
		}
	}

	if ca := read("ca", mt.CA); ca != nil && !x509.NewCertPool().AppendCertsFromPEM(ca) {
		report(attrs["ca"].Range, "The ca file must contain a PEM certificate.")
	}
}
