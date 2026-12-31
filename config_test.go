package ohmyflags

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does-not-exist.yaml")
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "does-not-exist.yaml") {
		t.Fatalf("error should name the file, got: %v", err)
	}
	if !strings.Contains(err.Error(), "ohmyflags init") {
		t.Fatalf("error should hint at init, got: %v", err)
	}
}

func TestLoadBadVersion(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	writeFile(t, path, "version: 2\nflags: []\n")
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "2") || !strings.Contains(msg, "1") {
		t.Fatalf("error should name found and supported versions, got: %v", err)
	}
}

func TestLoadBadYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	writeFile(t, path, "version: 1\nflags: [this is not valid\n")
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "YAML") {
		t.Fatalf("error should mention YAML, got: %v", err)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")

	orig := &Config{
		Flags: []Flag{
			{Package: "cargo", Command: "build", Flag: "--check", Kind: KindFlag, Target: "--fast"},
			{Package: "cargo", Command: "build", Flag: "--dry", Kind: KindCommand, Target: "echo dry"},
		},
	}
	if err := Save(path, orig); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Version != SchemaVersion {
		t.Fatalf("version = %d, want %d", loaded.Version, SchemaVersion)
	}
	if len(loaded.Flags) != 2 {
		t.Fatalf("flags = %d, want 2", len(loaded.Flags))
	}
}

func TestSaveIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	cfg := &Config{
		Version: SchemaVersion,
		Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}},
	}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatalf("second save differs from first:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

func TestSavePermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	cfg := &Config{
		Version: SchemaVersion,
		Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}},
	}
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("perms = %o, want 0600", perm)
	}
}

func TestSaveRefusesInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flags.yaml")
	cfg := &Config{
		Version: SchemaVersion,
		Flags:   []Flag{{Package: "", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}},
	}
	err := Save(path, cfg)
	if err == nil {
		t.Fatal("expected error")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError in chain, got %T", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("invalid save should not create a file")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
