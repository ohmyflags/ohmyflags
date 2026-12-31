package initcmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohmyflags/ohmyflags"
)

func TestWriteEmptyCreatesValidFile(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer

	if err := writeEmpty(dir, false, &out); err != nil {
		t.Fatalf("writeEmpty: %v", err)
	}

	path := filepath.Join(dir, DefaultFile)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stat: %v", err)
	}
	cfg, err := ohmyflags.Load(path)
	if err != nil {
		t.Fatalf("Load on freshly created file: %v", err)
	}
	if cfg.Version != ohmyflags.SchemaVersion {
		t.Fatalf("version = %d, want %d", cfg.Version, ohmyflags.SchemaVersion)
	}
	if len(cfg.Flags) != 0 {
		t.Fatalf("flags = %d, want 0", len(cfg.Flags))
	}
	if !strings.Contains(out.String(), path) {
		t.Fatalf("output should name the created file, got: %q", out.String())
	}
}

func TestWriteEmptyRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer

	if err := writeEmpty(dir, false, &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()

	err := writeEmpty(dir, false, &out)
	if err == nil {
		t.Fatal("expected error when file exists without --force")
	}
	if !strings.Contains(err.Error(), "--force") {
		t.Fatalf("error should suggest --force, got: %v", err)
	}
}

func TestWriteEmptyForceOverwrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, DefaultFile)

	// Pre-existing garbage that would fail Load.
	if err := os.WriteFile(path, []byte("not: [valid"), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := writeEmpty(dir, true, &out); err != nil {
		t.Fatalf("writeEmpty --force: %v", err)
	}
	if _, err := ohmyflags.Load(path); err != nil {
		t.Fatalf("Load after --force: %v", err)
	}
}

func TestRunRejectsExtraArgs(t *testing.T) {
	var out bytes.Buffer
	err := Run([]string{"extra"}, &out)
	if err == nil {
		t.Fatal("expected error for unexpected argument")
	}
	if !strings.Contains(err.Error(), "unexpected argument") {
		t.Fatalf("got: %v", err)
	}
}

func TestRunRejectsUnknownFlag(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"--nope"}, &out); err == nil {
		t.Fatal("expected error for unknown flag")
	}
}
