package config

import (
	"context"
	"fmt"

	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/hashicorp/hcl/v2"
	"github.com/invopop/jsonschema"
)

// Store selects exactly one backend.
type Store struct {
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
	if s.Memory != nil {
		name = "memory"
	}
	return name
}

// Build opens the configured store for the lifetime of ctx.
func (s Store) Build(ctx context.Context) (store.Interface, error) {
	switch s.Backend() {
	case "memory":
		return memory.New(ctx), nil
	default:
		return nil, fmt.Errorf("%w: select exactly one storage backend", store.ErrBadConfig)
	}
}

func decodeStore(ctx *hcl.EvalContext, block *hcl.Block) (*Store, hcl.Diagnostics) {
	switch block.Labels[0] {
	case "memory":
		_, diags := block.Body.Content(&hcl.BodySchema{})
		return new((Store{}).Default()), diags
	default:
		return nil, hcl.Diagnostics{&hcl.Diagnostic{
			Severity: hcl.DiagError, Summary: "Unknown storage backend",
			Detail: "Choose memory.", Subject: block.LabelRanges[0].Ptr(),
		}}
	}
}
