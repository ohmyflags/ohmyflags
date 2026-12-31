package ohmyflags

import (
	"fmt"
	"strings"
)

// SchemaVersion is the only config schema version this build understands.
const SchemaVersion = 1

// FlagKind describes what happens when a custom flag is passed.
type FlagKind string

const (
	// KindFlag rewrites one flag into another: --check -> --fast
	KindFlag FlagKind = "flag"

	// KindCommand runs a shell command before the real exec:
	// --check -> "echo skipping slow tests"
	KindCommand FlagKind = "command"
)

// Flag is one custom-flag definition.
type Flag struct {
	Package string   `yaml:"package"`
	Command string   `yaml:"command"`
	Flag    string   `yaml:"flag"`
	Kind    FlagKind `yaml:"kind"`
	Target  string   `yaml:"target"`
	Secret  bool     `yaml:"secret,omitempty"`
}

// Config is the root of flags.yaml.
type Config struct {
	Version int    `yaml:"version"`
	Flags   []Flag `yaml:"flags"`
}

// Validate checks the whole config and returns every problem it finds.
func (c *Config) Validate() error {
	var errs []error

	if c.Version != SchemaVersion {
		errs = append(errs, &ValidationError{
			Path: "version",
			Got:  fmt.Sprintf("%d", c.Version),
			Want: fmt.Sprintf("exactly %d", SchemaVersion),
		})
	}

	seen := make(map[string]struct{}, len(c.Flags))
	for i, f := range c.Flags {
		prefix := fmt.Sprintf("flags[%d]", i)
		errs = append(errs, f.validate(prefix)...)
		key := f.Package + "\x00" + f.Command + "\x00" + f.Flag
		if _, dup := seen[key]; dup {
			errs = append(errs, &ValidationError{
				Path: prefix,
				Got:  fmt.Sprintf("(%s, %s, %s)", f.Package, f.Command, f.Flag),
				Want: "a unique (package, command, flag) triple",
			})
		}
		seen[key] = struct{}{}
	}

	if len(errs) == 0 {
		return nil
	}
	return ValidationErrors(errs)
}

func (f Flag) validate(prefix string) []error {
	var errs []error

	if f.Package == "" {
		errs = append(errs, &ValidationError{Path: prefix + ".package", Got: "", Want: "a non-empty package name"})
	}
	if f.Command == "" {
		errs = append(errs, &ValidationError{Path: prefix + ".command", Got: "", Want: "a non-empty command name"})
	}
	if !strings.HasPrefix(f.Flag, "-") {
		errs = append(errs, &ValidationError{Path: prefix + ".flag", Got: f.Flag, Want: "a value starting with - or --"})
	}

	switch f.Kind {
	case KindFlag:
		if !strings.HasPrefix(f.Target, "-") {
			errs = append(errs, &ValidationError{Path: prefix + ".target", Got: f.Target, Want: "a value starting with - or --"})
		}
	case KindCommand:
		if strings.TrimSpace(f.Target) == "" {
			errs = append(errs, &ValidationError{Path: prefix + ".target", Got: f.Target, Want: "a non-empty shell command"})
		}
	case "":
		errs = append(errs, &ValidationError{Path: prefix + ".kind", Got: "", Want: `"flag" or "command"`})
	default:
		errs = append(errs, &ValidationError{Path: prefix + ".kind", Got: string(f.Kind), Want: `"flag" or "command"`})
	}
	return errs
}
