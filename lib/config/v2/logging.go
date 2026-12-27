package config

import (
	"fmt"
	"log/slog"

	"github.com/hashicorp/hcl/v2"
)

type LogSink string

const (
	LogSinkStdio LogSink = "stdio"
	LogSinkFile  LogSink = "file"
)

func (s *LogSink) UnmarshalText(text []byte) error {
	switch sink := LogSink(text); sink {
	case LogSinkStdio, LogSinkFile:
		*s = sink
		return nil
	default:
		return fmt.Errorf("choose %q or %q, got %q", LogSinkStdio, LogSinkFile, text)
	}
}

type Logging struct {
	Sink       LogSink            `json:"sink,omitempty" jsonschema:"title=Log destination,description=Write to standard error or a rotating file.,enum=stdio,enum=file,default=stdio"`
	Level      slog.Level         `json:"level,omitzero" jsonschema:"type=string,title=Log level,description=Minimum slog level (DEBUG through ERROR with optional numeric offset).,default=INFO,example=WARN"`
	LogASN     bool               `json:"asn,omitempty" jsonschema:"title=Log ASN,description=Include autonomous system information when an ASN database is configured.,default=false"`
	Parameters *LoggingFileConfig `json:"parameters,omitempty" jsonschema:"title=File settings,description=Required for the file sink. Ignored for stdio."`
}

func (Logging) Default() Logging {
	return Logging{Sink: LogSinkStdio, Level: slog.LevelInfo}
}

type LoggingFileConfig struct {
	Filename     string   `json:"file,omitempty" jsonschema:"title=Log file,description=Nonempty path required for the file sink.,example=./var/anubis.log"`
	MaxBackups   int      `json:"max_backups,omitempty" jsonschema:"title=Backup count,description=Maximum number of old log files to keep.,minimum=0,default=0,example=3"`
	MaxSize      ByteSize `json:"max_size,omitempty" jsonschema:"title=File size,description=Rotate after this many bytes. Use decimal units like M or binary units like Mi.,default=100Mi,example=512Mi"`
	MaxAge       int      `json:"max_age,omitempty" jsonschema:"title=Backup age,description=Maximum age of old log files in days.,minimum=0,default=0,example=7"`
	Compress     bool     `json:"compress,omitempty" jsonschema:"title=Compression,description=Compress rotated log files.,default=false"`
	UseLocalTime bool     `json:"use_local_time,omitempty" jsonschema:"title=Local time,description=Use local time instead of UTC in rotated filenames.,default=false"`
}

var loggingSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "sink"}, {Name: "level"}, {Name: "asn"}},
	Blocks:     []hcl.BlockHeaderSchema{{Type: "parameters"}},
}

var loggingFileSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{
		{Name: "file"}, {Name: "max_backups"}, {Name: "max_size"},
		{Name: "max_age"}, {Name: "compress"}, {Name: "use_local_time"},
	},
}

func decodeLogging(ctx *hcl.EvalContext, block *hcl.Block) (*Logging, hcl.Diagnostics) {
	l := (Logging{}).Default()
	content, diags := block.Body.Content(loggingSchema)
	decode := func(attr *hcl.Attribute, dst any) bool {
		if attr == nil {
			return false
		}
		d := decodeExpression(ctx, attr, dst)
		diags = append(diags, d...)
		return !d.HasErrors()
	}
	report := func(subject hcl.Range, detail string) {
		diags = append(diags, &hcl.Diagnostic{
			Severity: hcl.DiagError, Summary: "Invalid logging configuration", Detail: detail, Subject: subject.Ptr(),
		})
	}

	decode(content.Attributes["sink"], &l.Sink)
	decode(content.Attributes["level"], &l.Level)
	decode(content.Attributes["asn"], &l.LogASN)
	if l.Sink == LogSinkFile && len(content.Blocks) == 0 {
		report(block.DefRange, "Define a parameters block for the file sink.")
	}
	seen := make(singletons)
	for _, child := range content.Blocks {
		if !seen.accept(child, &diags) {
			continue
		}
		params, d := child.Body.Content(loggingFileSchema)
		diags = append(diags, d...)
		p := &LoggingFileConfig{MaxSize: 100 * MiB}
		l.Parameters = p
		attrs := params.Attributes
		file := attrs["file"]
		fileOK := decode(file, &p.Filename)
		backupsOK := decode(attrs["max_backups"], &p.MaxBackups)
		ageOK := decode(attrs["max_age"], &p.MaxAge)
		decode(attrs["max_size"], &p.MaxSize)
		decode(attrs["compress"], &p.Compress)
		decode(attrs["use_local_time"], &p.UseLocalTime)

		if l.Sink != LogSinkFile {
			continue
		}
		if file == nil {
			report(child.DefRange, "Set file to the log file path.")
		} else if fileOK && p.Filename == "" {
			report(file.Range, "The file path must not be empty.")
		}
		if backupsOK && p.MaxBackups < 0 {
			report(attrs["max_backups"].Range, "Set max_backups to zero or more.")
		}
		if ageOK && p.MaxAge < 0 {
			report(attrs["max_age"].Range, "Set max_age to zero or more days.")
		}
	}
	return &l, diags
}
