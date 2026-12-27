package config

import (
	"math"
	"testing"
)

func TestByteSize(t *testing.T) {
	for _, tt := range []struct {
		input     string
		want      ByteSize
		formatted string
	}{
		{"0", 0, "0"}, {"42", 42, "42"}, {"1024", 1024, "1Ki"},
		{"512Ki", 512 << 10, "512Ki"}, {"100Mi", 100 << 20, "100Mi"},
		{"5Gi", 5 << 30, "5Gi"}, {"1Ti", 1 << 40, "1Ti"},
		{"1K", 1000, "1K"}, {"1M", 1000000, "1M"}, {"1G", 1000000000, "1G"}, {"1T", 1000000000000, "1T"},
		{"9223372036854775807", math.MaxInt64, "9223372036854775807"},
		{"8388607Ti", 8388607 << 40, "8388607Ti"},
	} {
		t.Run(tt.input, func(t *testing.T) {
			var b ByteSize
			if err := b.UnmarshalText([]byte(tt.input)); err != nil || b != tt.want {
				t.Fatalf("got %d with %v, want %d", b, err, tt.want)
			}
			text, err := b.MarshalText()
			if err != nil || string(text) != tt.formatted {
				t.Fatalf("got %q with %v, want %q", text, err, tt.formatted)
			}
		})
	}
}

func TestByteSizeInvalid(t *testing.T) {
	for _, input := range []string{"", "Ki", "-1", "+1", "1.5Gi", "100MB", "1ki", "1 Mi", "1Mi ", "1e6", "9223372036854775808", "8388608Ti", "9223372036854776K"} {
		t.Run(input, func(t *testing.T) {
			b := MiB
			if err := b.UnmarshalText([]byte(input)); err == nil || b != MiB {
				t.Fatalf("got %d with %v, want error and unchanged value", b, err)
			}
		})
	}
}
