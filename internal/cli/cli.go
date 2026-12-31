package cli

import (
	"fmt"
	"io"

	"github.com/ohmyflags/ohmyflags/internal/cli/init"
	"github.com/ohmyflags/ohmyflags/internal/version"
)

const usage = `ohmyflags — custom CLI flags for any command

Usage:
  ohmyflags init [--force]            create an empty flags.yaml
  ohmyflags --set <pkg> <cmd> --<flag> <target>
  ohmyflags check [--json]            validate flags.yaml
  ohmyflags run <pkg> <cmd> ...       run a command with custom flags applied
  ohmyflags --help
  ohmyflags --version

Config file: ./flags.yaml
`

// Run executes the CLI with args (excluding argv[0]) and returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if args[0] == "-v" || args[0] == "--version" {
		fmt.Fprintf(stdout, "ohmyflags %s\n", version.Version)
		return 0
	}

	switch args[0] {
	case "init":
		if err := initcmd.Run(args[1:], stdout); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
