package config

import (
	"fmt"
	"time"

	"github.com/invopop/jsonschema"
)

// Duration is a Go duration encoded as a string in configuration files.
type Duration time.Duration

func (d *Duration) UnmarshalText(text []byte) error {
	v, err := time.ParseDuration(string(text))
	if err != nil {
		return fmt.Errorf("expected a Go duration such as 5m or 1h: %w", err)
	}
	*d = Duration(v)
	return nil
}

func (d Duration) String() string { return time.Duration(d).String() }

func (d Duration) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// JSONSchemaExtend keeps field-specific string defaults and examples in the schema.
func (Duration) JSONSchemaExtend(s *jsonschema.Schema) {
	s.Type = "string"
	s.Description = "A Go duration."
}
