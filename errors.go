package ohmyflags

import (
	"fmt"
	"strings"
)

// ValidationError is one specific schema problem.
// Path is a dotted location, e.g. "flags[2].target".
type ValidationError struct {
	Path string
	Got  string
	Want string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: got %q, want %s", e.Path, e.Got, e.Want)
}

// ValidationErrors is a list of every problem Validate found.
// Unwrap returns []error so errors.Is/As and errors.Join semantics work.
type ValidationErrors []error

func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return "no validation errors"
	}
	lines := make([]string, len(v))
	for i, e := range v {
		lines[i] = "  " + e.Error()
	}
	return fmt.Sprintf("%d problem(s):\n%s", len(v), strings.Join(lines, "\n"))
}

func (v ValidationErrors) Unwrap() []error { return v }
