package config

import (
	"context"
	"fmt"

	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/bbolt"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/TecharoHQ/anubis/lib/store/s3api"
	"github.com/TecharoHQ/anubis/lib/store/valkey"
	"github.com/hashicorp/hcl/v2"
	"github.com/invopop/jsonschema"
)

// Store selects exactly one backend.
type Store struct {
	Valkey *ValkeyStore `json:"valkey,omitempty" jsonschema:"title=Valkey,description=Connect to Valkey using a URL or Sentinel."`
	S3API  *S3APIStore  `json:"s3api,omitempty" jsonschema:"title=S3,description=Use an S3-compatible bucket with AWS SDK credentials."`
	Bbolt  *BboltStore  `json:"bbolt,omitempty" jsonschema:"title=bbolt,description=Persist entries in a local bbolt database."`
	Memory *MemoryStore `json:"memory,omitempty" jsonschema:"title=Memory,description=Keep up to 10000 entries in process memory."`
}

type MemoryStore struct{}

func (Store) Default() Store { return Store{Memory: &MemoryStore{}} }

func (Store) JSONSchemaExtend(s *jsonschema.Schema) {
	s.MinProperties = new(uint64(1))
	s.MaxProperties = new(uint64(1))
}

// Backend returns the selected backend or an empty string for an invalid selection.
func (s Store) Backend() string {
	var name string
	for _, backend := range []struct {
		name     string
		selected bool
	}{
		{"memory", s.Memory != nil},
		{"bbolt", s.Bbolt != nil},
		{"s3api", s.S3API != nil},
		{"valkey", s.Valkey != nil},
	} {
		if !backend.selected {
			continue
		}
		if name != "" {
			return ""
		}
		name = backend.name
	}
	return name
}

// Build opens the configured store for the lifetime of ctx.
func (s Store) Build(ctx context.Context) (store.Interface, error) {
	switch s.Backend() {
	case "valkey":
		return valkey.New(ctx, s.Valkey.config())
	case "s3api":
		return s3api.New(ctx, s3api.Config{BucketName: s.S3API.BucketName, PathStyle: s.S3API.PathStyle})
	case "bbolt":
		return bbolt.New(ctx, bbolt.Config{Path: s.Bbolt.Path})
	case "memory":
		return memory.New(ctx), nil
	default:
		return nil, fmt.Errorf("%w: select exactly one storage backend", store.ErrBadConfig)
	}
}

func decodeStore(ctx *hcl.EvalContext, block *hcl.Block) (*Store, hcl.Diagnostics) {
	switch block.Labels[0] {
	case "valkey":
		return decodeValkeyStore(ctx, block)
	case "s3api":
		content, diags := block.Body.Content(s3StoreSchema)
		cfg := new(S3APIStore)
		decodeStoreString(ctx, content.Attributes["bucket_name"], &cfg.BucketName, &diags)
		if attr := content.Attributes["path_style"]; attr != nil {
			diags = append(diags, decodeExpression(ctx, attr, &cfg.PathStyle)...)
		}
		return &Store{S3API: cfg}, diags
	case "bbolt":
		content, diags := block.Body.Content(bboltStoreSchema)
		cfg := new(BboltStore)
		decodeStoreString(ctx, content.Attributes["path"], &cfg.Path, &diags)
		return &Store{Bbolt: cfg}, diags
	case "memory":
		_, diags := block.Body.Content(&hcl.BodySchema{})
		return new((Store{}).Default()), diags
	default:
		return nil, hcl.Diagnostics{&hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Unknown storage backend",
			Detail:   "Choose memory, bbolt, s3api or valkey.",
			Subject:  block.LabelRanges[0].Ptr(),
		}}
	}
}

type BboltStore struct {
	Path string `json:"path" jsonschema:"title=Database path,description=Path to the bbolt database file.,minLength=1,example=/var/lib/anubis/store.db,required"`
}

var bboltStoreSchema = &hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "path", Required: true}}}

func decodeStoreString(ctx *hcl.EvalContext, attr *hcl.Attribute, dst *string, diags *hcl.Diagnostics) {
	if attr == nil {
		return
	}
	d := decodeExpression(ctx, attr, dst)
	*diags = append(*diags, d...)
	if !d.HasErrors() && *dst == "" {
		*diags = append(*diags, &hcl.Diagnostic{
			Severity: hcl.DiagError,
			Summary:  "Invalid store argument",
			Detail:   fmt.Sprintf("Set %s to a nonempty string.", attr.Name),
			Subject:  attr.Range.Ptr(),
		})
	}
}

type S3APIStore struct {
	BucketName string `json:"bucket_name" jsonschema:"title=Bucket name,description=Bucket for Anubis state.,minLength=1,example=anubis-state,required"`
	PathStyle  bool   `json:"path_style,omitempty" jsonschema:"title=Path style,description=Put the bucket name in the request path.,default=false"`
}

var s3StoreSchema = &hcl.BodySchema{Attributes: []hcl.AttributeSchema{{Name: "bucket_name", Required: true}, {Name: "path_style"}}}
