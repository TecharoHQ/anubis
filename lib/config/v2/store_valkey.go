package config

import (
	"slices"

	"github.com/TecharoHQ/anubis/lib/store/valkey"
	"github.com/hashicorp/hcl/v2"
	"github.com/invopop/jsonschema"
	"github.com/redis/go-redis/v9"
)

type ValkeyStore struct {
	URL      string          `json:"url,omitempty" jsonschema:"title=Connection URL,description=Valkey URL required unless Sentinel is configured.,minLength=1,example=redis://localhost:6379/0"`
	Cluster  bool            `json:"cluster,omitempty" jsonschema:"title=Cluster,description=Use the URL as a cluster seed. Incompatible with Sentinel.,default=false"`
	Sentinel *ValkeySentinel `json:"sentinel,omitempty" jsonschema:"title=Sentinel,description=Discover the primary through Sentinel instead of a URL."`
}

type ValkeySentinel struct {
	MasterName string   `json:"master_name" jsonschema:"title=Master name,description=Name of the monitored primary.,minLength=1,example=primary,required"`
	Addr       []string `json:"addr" jsonschema:"title=Sentinel addresses,description=One address or a list of addresses including ports.,required"`
	ClientName string   `json:"client_name,omitempty" jsonschema:"title=Client name,description=Name sent to the server.,example=anubis"`
	Username   string   `json:"username,omitempty" jsonschema:"title=Username,description=Username for Sentinel and data nodes."`
	Password   string   `json:"password,omitempty" jsonschema:"title=Password,description=Password for Sentinel and data nodes."`
}

func (ValkeyStore) JSONSchemaExtend(s *jsonschema.Schema) {
	s.OneOf = []*jsonschema.Schema{{Required: []string{"url"}}, {Required: []string{"sentinel"}}}
	s.If = &jsonschema.Schema{Required: []string{"sentinel"}}
	s.Then = &jsonschema.Schema{Properties: jsonschema.NewProperties()}
	s.Then.Properties.Set("cluster", &jsonschema.Schema{Const: false})
}

func (ValkeySentinel) JSONSchemaExtend(s *jsonschema.Schema) {
	addr, _ := s.Properties.Get("addr")
	nonempty := &jsonschema.Schema{Type: "string", MinLength: new(uint64(1))}
	addr.OneOf = []*jsonschema.Schema{nonempty, {Type: "array", Items: addr.Items, Contains: nonempty}}
	addr.Type = ""
	addr.Items = nil
}

func (v ValkeyStore) config() valkey.Config {
	cfg := valkey.Config{URL: v.URL, Cluster: v.Cluster}
	if s := v.Sentinel; s != nil {
		cfg.Sentinel = &valkey.Sentinel{MasterName: s.MasterName, Addr: s.Addr, ClientName: s.ClientName, Username: s.Username, Password: s.Password}
	}
	return cfg
}

var valkeySchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "url"}, {Name: "cluster"}},
	Blocks:     []hcl.BlockHeaderSchema{{Type: "sentinel"}},
}
var sentinelSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "master_name", Required: true},
		{Name: "addr", Required: true},
		{Name: "client_name"},
		{Name: "username"},
		{Name: "password"},
	},
}

func decodeValkeyStore(ctx *hcl.EvalContext, block *hcl.Block) (*Store, hcl.Diagnostics) {
	content, diags := block.Body.Content(valkeySchema)
	cfg := new(ValkeyStore)
	report := func(subject hcl.Range, detail string) {
		diags = append(diags, &hcl.Diagnostic{Severity: hcl.DiagError, Summary: "Invalid Valkey configuration", Detail: detail, Subject: subject.Ptr()})
	}
	decode := func(attr *hcl.Attribute, dst any) bool {
		if attr == nil {
			return false
		}
		d := decodeExpression(ctx, attr, dst)
		diags = append(diags, d...)
		return !d.HasErrors()
	}
	cluster := content.Attributes["cluster"]
	clusterOK := decode(cluster, &cfg.Cluster)
	url := content.Attributes["url"]
	urlOK := decode(url, &cfg.URL)
	if len(content.Blocks) == 0 {
		if url == nil {
			report(block.DefRange, "Set url or define a sentinel block.")
		} else if urlOK {
			var err error
			if cfg.Cluster {
				_, err = redis.ParseClusterURL(cfg.URL)
			} else {
				_, err = redis.ParseURL(cfg.URL)
				// If the mode is unknown, only reject URLs invalid in both modes.
				if err != nil && cluster != nil && !clusterOK {
					_, err = redis.ParseClusterURL(cfg.URL)
				}
			}
			if err != nil {
				report(url.Range, "Set url to a valid Valkey URL such as redis://localhost:6379.")
			}
		}
	} else {
		if urlOK {
			report(url.Range, "Remove url when using Sentinel.")
		}
		if clusterOK && cfg.Cluster {
			report(cluster.Range, "Disable cluster when using Sentinel.")
		}
	}
	seen := make(singletons)
	for _, child := range content.Blocks {
		if !seen.accept(child, &diags) {
			continue
		}
		body, d := child.Body.Content(sentinelSchema)
		diags = append(diags, d...)
		attrs := body.Attributes
		s := new(ValkeySentinel)
		cfg.Sentinel = s
		decodeStoreString(ctx, attrs["master_name"], &s.MasterName, &diags)
		decode(attrs["client_name"], &s.ClientName)
		decode(attrs["username"], &s.Username)
		decode(attrs["password"], &s.Password)
		if attr := attrs["addr"]; attr != nil {
			d := decodeSentinelAddresses(ctx, attr, &s.Addr)
			diags = append(diags, d...)
			if !d.HasErrors() && !slices.ContainsFunc(s.Addr, func(a string) bool { return a != "" }) {
				report(attr.Range, "Set addr to at least one nonempty Sentinel address.")
			}
		}
	}
	return &Store{Valkey: cfg}, diags
}

func decodeSentinelAddresses(ctx *hcl.EvalContext, attr *hcl.Attribute, dst *[]string) hcl.Diagnostics {
	value, diags := attr.Expr.Value(ctx)
	if diags.HasErrors() {
		return diags
	}
	// Decode the evaluated value once for both scalar and list syntax.
	a := *attr
	a.Expr = hcl.StaticExpr(value, attr.Expr.Range())
	if value.Type().IsTupleType() || value.Type().IsListType() {
		return append(diags, decodeExpression(ctx, &a, dst)...)
	}
	var addr string
	diags = append(diags, decodeExpression(ctx, &a, &addr)...)
	if !diags.HasErrors() {
		*dst = []string{addr}
	}
	return diags
}
