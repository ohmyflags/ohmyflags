package ohmyflags

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ConfigError carries the file path (and line, when available) so the CLI
// can tell the user exactly which file failed.
type ConfigError struct {
	Path string
	Line int // 0 = unknown
	Msg  string
	Err  error
}

func (e *ConfigError) Error() string {
	loc := e.Path
	if e.Line > 0 {
		loc = fmt.Sprintf("%s:%d", e.Path, e.Line)
	}
	if e.Msg != "" {
		return fmt.Sprintf("%s: %s", loc, e.Msg)
	}
	return fmt.Sprintf("%s: %v", loc, e.Err)
}

func (e *ConfigError) Unwrap() error { return e.Err }

// Load reads flags.yaml from path and validates it.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			abs, _ := filepath.Abs(path)
			return nil, &ConfigError{
				Path: abs,
				Msg:  "flags file not found — run `ohmyflags init` to create one",
				Err:  err,
			}
		}
		return nil, &ConfigError{Path: path, Msg: "cannot read file", Err: err}
	}

	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // unknown keys are an error, not silently ignored
	if err := dec.Decode(&cfg); err != nil {
		return nil, &ConfigError{Path: path, Msg: "invalid YAML: " + err.Error(), Err: err}
	}
	if err := cfg.Validate(); err != nil {
		return nil, &ConfigError{Path: path, Msg: "invalid configuration", Err: err}
	}
	return &cfg, nil
}

// Save writes cfg to path atomically (temp file + rename) with 0600 perms.
// Version 0 means "use the current schema version".
func Save(path string, cfg *Config) error {
	if cfg.Version == 0 {
		cfg.Version = SchemaVersion
	}
	if err := cfg.Validate(); err != nil {
		return &ConfigError{Path: path, Msg: "refusing to write invalid configuration", Err: err}
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return &ConfigError{Path: path, Msg: "cannot encode YAML", Err: err}
	}
	if err := enc.Close(); err != nil {
		return &ConfigError{Path: path, Msg: "cannot finalize YAML", Err: err}
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return &ConfigError{Path: path, Msg: "cannot create directory", Err: err}
	}

	tmp, err := os.CreateTemp(dir, ".flags-*.yaml")
	if err != nil {
		return &ConfigError{Path: path, Msg: "cannot create temporary file", Err: err}
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return &ConfigError{Path: path, Msg: "cannot set file permissions", Err: err}
	}
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return &ConfigError{Path: path, Msg: "cannot write temporary file", Err: err}
	}
	if err := tmp.Close(); err != nil {
		return &ConfigError{Path: path, Msg: "cannot close temporary file", Err: err}
	}
	if err := os.Rename(tmpName, path); err != nil {
		return &ConfigError{Path: path, Msg: "cannot move file into place", Err: err}
	}
	cleanup = false
	return nil
}
