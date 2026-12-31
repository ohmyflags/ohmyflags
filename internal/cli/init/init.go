package initcmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/ohmyflags/ohmyflags"
)

// DefaultFile is the config filename init creates in the current directory.
const DefaultFile = "flags.yaml"

// Run is the CLI entry point for `ohmyflags init`.
func Run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	force := fs.Bool("force", false, "overwrite an existing flags.yaml")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("init: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("init: unexpected argument %q", fs.Arg(0))
	}
	return writeEmpty(".", *force, stdout)
}

// writeEmpty creates an empty, schema-v1 flags.yaml in dir.
func writeEmpty(dir string, force bool, stdout io.Writer) error {
	path := filepath.Join(dir, DefaultFile)

	if !force {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists — pass --force to overwrite", path)
		} else if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("cannot inspect %s: %w", path, err)
		}
	}

	cfg := &ohmyflags.Config{Version: ohmyflags.SchemaVersion}
	if err := ohmyflags.Save(path, cfg); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "created %s\n", path)
	return nil
}
