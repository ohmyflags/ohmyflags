package ohmyflags

import (
	"errors"
	"strings"
	"testing"
)

func TestConfigValidateValid(t *testing.T) {
	cfg := &Config{
		Version: SchemaVersion,
		Flags: []Flag{
			{Package: "cargo", Command: "build", Flag: "--check", Kind: KindFlag, Target: "--fast"},
			{Package: "cargo", Command: "build", Flag: "--dry", Kind: KindCommand, Target: "echo dry run"},
			{Package: "git", Command: "log", Flag: "--pretty", Kind: KindFlag, Target: "--oneline"},
		},
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid, got: %v", err)
	}
}

func TestConfigValidateInvalid(t *testing.T) {
	cases := []struct {
		name     string
		cfg      Config
		wantPath string
	}{
		{
			name:     "missing version",
			cfg:      Config{Flags: []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}}},
			wantPath: "version",
		},
		{
			name: "wrong version",
			cfg: Config{
				Version: 2,
				Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}},
			},
			wantPath: "version",
		},
		{
			name: "empty package",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"}},
			},
			wantPath: "flags[0].package",
		},
		{
			name: "empty command",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "p", Command: "", Flag: "--f", Kind: KindFlag, Target: "--g"}},
			},
			wantPath: "flags[0].command",
		},
		{
			name: "flag without dash",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "p", Command: "c", Flag: "fast", Kind: KindFlag, Target: "--g"}},
			},
			wantPath: "flags[0].flag",
		},
		{
			name: "flag kind with non-flag target",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "not-a-flag"}},
			},
			wantPath: "flags[0].target",
		},
		{
			name: "command kind with blank target",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: KindCommand, Target: "   "}},
			},
			wantPath: "flags[0].target",
		},
		{
			name: "unknown kind",
			cfg: Config{
				Version: SchemaVersion,
				Flags:   []Flag{{Package: "p", Command: "c", Flag: "--f", Kind: FlagKind("weird"), Target: "--g"}},
			},
			wantPath: "flags[0].kind",
		},
		{
			name: "duplicate triple",
			cfg: Config{
				Version: SchemaVersion,
				Flags: []Flag{
					{Package: "p", Command: "c", Flag: "--f", Kind: KindFlag, Target: "--g"},
					{Package: "p", Command: "c", Flag: "--f", Kind: KindCommand, Target: "echo hi"},
				},
			},
			wantPath: "flags[1]",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), tc.wantPath) {
				t.Fatalf("error should mention %q, got: %v", tc.wantPath, err)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError in chain, got %T", err)
			}
		})
	}
}
