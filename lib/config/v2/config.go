package config

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclparse"
	"github.com/invopop/jsonschema"
)

const (
	InternalParsingError = "Internal parsing error"

	diagInvalidVersion    = "Invalid configuration version"
	diagUnsupportedFormat = "Unsupported configuration file format"
	diagReadFile          = "Failed to read file"
	diagMissingBlock      = "Missing required block"
	diagDuplicateBlock    = "Duplicate block"
)

type Toplevel struct {
	Version int `json:"version" jsonschema:"title=Configuration version,description=Configuration file version. Must be set to 2 for HCL configuration.,enum=2,required"`

	GeoIP       *GeoIPDatabases `json:"geoip,omitempty" jsonschema:"title=GeoIP databases,description=MaxMind databases for IP lookups. Configure at least one of asn or country."`
	Honeypot    Honeypot        `json:"honeypot" jsonschema:"title=Honeypot configuration,description=Honeypot subsystem configuration. See https://anubis.techaro.lol/docs/admin/honeypot/overview for more information.,required"`
	Impressum   *Impressum      `json:"impressum,omitempty" jsonschema:"title=Impressum,description=Display a legal notice and footer. Disabled by default."`
	Logging     *Logging        `json:"logging,omitempty" jsonschema:"title=Logging,description=Write logs to standard error at INFO level by default."`
	Metrics     *Metrics        `json:"metrics,omitempty" jsonschema:"title=Metrics server,description=Serve Prometheus metrics on TCP port 9090 by default."`
	OpenGraph   *OpenGraph      `json:"opengraph,omitempty" jsonschema:"title=Open Graph,description=Configure Open Graph metadata on challenge pages. Disabled by default."`
	StatusCodes StatusCodes     `json:"status_codes" jsonschema:"title=Status Codes,description=Status codes that Anubis returns when doing normal operation.,required"`
	Store       *Store          `json:"store,omitempty" jsonschema:"title=Storage,description=Choose one storage backend. Defaults to memory."`
}

func (Toplevel) Schema() ([]byte, error) {
	return json.Marshal(jsonschema.Reflect(new(Toplevel)))
}

var toplevelSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "version", Required: true},
	},
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "status_codes"},
		{Type: "store", LabelNames: []string{"backend"}},
		{Type: "geoip"},
		{Type: "honeypot"},
		{Type: "impressum"},
		{Type: "logging"},
		{Type: "metrics"},
		{Type: "opengraph"},
	},
}

type snapshotDecoder struct {
	config      Toplevel
	mainDecoded bool
	seen        singletons
}

func (s *snapshotDecoder) decodeToplevel(ctx *hcl.EvalContext, body hcl.Body) hcl.Diagnostics {
	content, diags := body.Content(toplevelSchema)

	if attr := content.Attributes["version"]; attr != nil {
		d := decodeExpression(ctx, attr, &s.config.Version)
		diags = append(diags, d...)

		if !d.HasErrors() && s.config.Version != 2 {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  diagInvalidVersion,
				Detail:   "Configuration version must be set to 2.",
				Subject:  attr.Range.Ptr(),
			})
		}
	}

	for _, block := range content.Blocks {
		if slices.Contains(singletonBlocks, block.Type) && !s.seen.accept(block, &diags) {
			continue
		}

		switch block.Type {
		case "geoip":
			geoip, d := decodeGeoIP(ctx, block)
			diags = append(diags, d...)
			s.config.GeoIP = geoip
		case "honeypot":
			hp, d := decodeHoneypot(ctx, block)
			diags = append(diags, d...)
			s.config.Honeypot = hp
		case "impressum":
			impressum, d := decodeImpressum(ctx, block)
			diags = append(diags, d...)
			s.config.Impressum = impressum
		case "logging":
			logging, d := decodeLogging(ctx, block)
			diags = append(diags, d...)
			s.config.Logging = logging
		case "metrics":
			metrics, d := decodeMetrics(ctx, block)
			diags = append(diags, d...)
			s.config.Metrics = metrics
		case "opengraph":
			og, d := decodeOpenGraph(ctx, block)
			diags = append(diags, d...)
			s.config.OpenGraph = og
		case "store":
			st, d := decodeStore(ctx, block)
			diags = append(diags, d...)
			s.config.Store = st
		case "status_codes":
			sc, d := decodeStatusCodes(ctx, block)
			diags = append(diags, d...)
			s.config.StatusCodes = sc
		}
	}

	return diags
}

func (s *snapshotDecoder) decode(ctx *hcl.EvalContext, body hcl.Body, main bool) hcl.Diagnostics {
	if main {
		s.mainDecoded = true
	}

	diags := s.decodeToplevel(ctx, body)
	return diags
}

func (s *snapshotDecoder) seenRequired() hcl.Diagnostics {
	var diags hcl.Diagnostics
	for _, name := range requiredBlocks {
		if _, ok := s.seen[name]; !ok {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  diagMissingBlock,
				Detail:   fmt.Sprintf("A %q block is required.", name),
			})
		}
	}

	return diags
}

var singletonBlocks = []string{"store", "status_codes", "honeypot", "geoip", "impressum", "logging", "metrics", "opengraph"}
var requiredBlocks = []string{"status_codes", "honeypot"}

type singletons map[string]hcl.Range

func (seen singletons) accept(block *hcl.Block, diags *hcl.Diagnostics) bool {
	typ := block.Type
	if first, ok := seen[typ]; ok {
		*diags = append(*diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  diagDuplicateBlock,
			Detail:   fmt.Sprintf("Only one %q block is allowed. The first was defined at %s.", typ, first),
			Subject:  block.DefRange.Ptr(),
		})
		return false
	}

	seen[typ] = block.DefRange
	return true
}

type Result struct {
	Config      Toplevel
	Files       map[string]*hcl.File
	Diagnostics hcl.Diagnostics
}

func loadWithFS(fsys fs.FS, fname string) Result {
	parser := hclparse.NewParser()
	decoder := &snapshotDecoder{
		seen: make(singletons),
	}
	var diags hcl.Diagnostics

	readFile := os.ReadFile
	if fsys != nil {
		readFile = func(fname string) ([]byte, error) {
			return fs.ReadFile(fsys, fname)
		}
	}

	ctx := &hcl.EvalContext{}

	loadFile := func(path string, main bool) {
		ext := strings.ToLower(filepath.Ext(path))
		switch ext {
		case ".hcl", ".json":
		default:
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  diagUnsupportedFormat,
				Detail:   fmt.Sprintf("Expected a .hcl or .json file, got %q", path),
			})
			return
		}

		// Read contents once and retain the OS error
		src, err := readFile(path)
		if err != nil {
			diags = append(diags, &hcl.Diagnostic{
				Severity: hcl.DiagError,
				Summary:  diagReadFile,
				Detail:   err.Error(),
			})
			return
		}

		parse := parser.ParseHCL
		if ext == ".json" {
			parse = parser.ParseJSON
		}
		file, d := parse(src, path)
		diags = append(diags, d...)
		if !d.HasErrors() {
			diags = append(diags, decoder.decode(ctx, file.Body, main)...)
		}
	}

	loadFile(fname, true)
	if decoder.mainDecoded {
		diags = append(diags, decoder.seenRequired()...)
	}

	result := Result{Files: parser.Files(), Diagnostics: diags}
	if !diags.HasErrors() {
		result.Config = decoder.config
		if result.Config.Logging == nil {
			result.Config.Logging = new((Logging{}).Default())
		}
		if result.Config.Store == nil {
			result.Config.Store = new((Store{}).Default())
		}
		if result.Config.Metrics == nil {
			result.Config.Metrics = new((Metrics{}).Default())
		}
	}

	return result
}

func Load(fname string) Result {
	return loadWithFS(nil, fname)
}
