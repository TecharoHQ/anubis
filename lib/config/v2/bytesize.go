package config

import (
	"fmt"
	"math"
	"strconv"

	"github.com/invopop/jsonschema"
)

// ByteSize is a whole number of bytes with an optional decimal or binary suffix.
type ByteSize int64

const (
	KiB ByteSize = 1 << 10
	MiB ByteSize = 1 << 20
	GiB ByteSize = 1 << 30
	TiB ByteSize = 1 << 40
)

// Prefer the largest exact unit when formatting.
var byteSizeUnits = []struct {
	suffix string
	size   ByteSize
}{
	{"Ti", TiB}, {"T", 1_000_000_000_000},
	{"Gi", GiB}, {"G", 1_000_000_000},
	{"Mi", MiB}, {"M", 1_000_000},
	{"Ki", KiB}, {"K", 1_000},
	{"", 1},
}

func (b *ByteSize) UnmarshalText(text []byte) error {
	i := 0
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
	}
	n, err := strconv.ParseUint(string(text[:i]), 10, 63)
	if err != nil {
		return fmt.Errorf("expected a byte count such as 512Ki or 100Mi: %w", err)
	}
	suffix := string(text[i:])
	for _, unit := range byteSizeUnits {
		if suffix != unit.suffix {
			continue
		}
		if ByteSize(n) > math.MaxInt64/unit.size {
			return fmt.Errorf("byte size %q exceeds the maximum supported size", text)
		}
		*b = ByteSize(n) * unit.size
		return nil
	}
	return fmt.Errorf("invalid suffix %q: use whole bytes or K, M, G, T, Ki, Mi, Gi or Ti", suffix)
}

func (b ByteSize) String() string {
	if b != 0 {
		for _, unit := range byteSizeUnits {
			if b%unit.size == 0 {
				return strconv.FormatInt(int64(b/unit.size), 10) + unit.suffix
			}
		}
	}
	return "0"
}

func (b ByteSize) MarshalText() ([]byte, error) { return []byte(b.String()), nil }

func (ByteSize) JSONSchemaExtend(s *jsonschema.Schema) {
	s.Type = "string"
	s.Pattern = "^[0-9]+([KMGT]i?)?$"
}
