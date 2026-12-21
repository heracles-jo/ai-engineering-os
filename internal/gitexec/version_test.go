package gitexec

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var oldest = Version{Major: 2, Minor: 38}

func TestParseVersion(t *testing.T) {
	for said, want := range map[string]Version{
		"git version 2.47.3\n":                    {Major: 2, Minor: 47, Patch: 3},
		"git version 2.47.3":                      {Major: 2, Minor: 47, Patch: 3},
		"git version 2.47.3\r\n":                  {Major: 2, Minor: 47, Patch: 3},
		"git version 2.39.5 (Apple Git-154)\n":    {Major: 2, Minor: 39, Patch: 5},
		"git version 2.45.1.windows.1\n":          {Major: 2, Minor: 45, Patch: 1},
		"git version 2.48.0.rc1\n":                {Major: 2, Minor: 48, Pre: true},
		"git version 2.48.0-rc1\n":                {Major: 2, Minor: 48, Pre: true},
		"git version 2.38.0.rc2.windows.1\n":      {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.rc0.12.gabcdef0\n":    {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0\n":                    {Major: 2, Minor: 38},
		"git version 2.38.0.5.g1234abc\n":         {Major: 2, Minor: 38},
		"git version 2.34.1\n":                    {Major: 2, Minor: 34, Patch: 1},
		"git version 1.8.3.1\n":                   {Major: 1, Minor: 8, Patch: 3},
		"git version 2.9.5\n":                     {Major: 2, Minor: 9, Patch: 5},
		"git version 10.0.0\n":                    {Major: 10},
		"git version 2.47.3\ngit version 1.0.0\n": {Major: 2, Minor: 47, Patch: 3},
	} {
		if got, ok := ParseVersion(said); !ok || got != want {
			t.Errorf("%q: %+v, %v, want %+v", said, got, ok, want)
		}
	}
	for _, said := range []string{
		"",
		"\n",
		"git version",
		"git version \n",
		"git version 2.47\n",
		"git version 2.47.GIT\n",
		"git version 2.47.3x\n",
		"git version 2.47.3 extra\n",
		"git version 2.47.3 \n",
		"git version v2.47.3\n",
		"git version -2.47.3\n",
		"git version 2.-47.3\n",
		"git version two\n",
		" git version 2.47.3\n",
		"\ngit version 2.47.3\n",
		"version 2.47.3\n",
		"2.47.3\n",
		"hg version 2.47.3\n",
		"git version 2.47.3.\n",
		"git version 99999999999999999999.1.1\n",
		"git: 'version' is not a git command\n",
	} {
		if got, ok := ParseVersion(said); ok {
			t.Errorf("%q was read as %+v", said, got)
		}
	}
}

func TestVersionBefore(t *testing.T) {
	for said, before := range map[string]bool{
		"git version 2.38.0":            false,
		"git version 2.38.1":            false,
		"git version 2.39.5":            false,
		"git version 2.47.3":            false,
		"git version 2.100.0":           false,
		"git version 3.0.0":             false,
		"git version 10.1.0":            false,
		"git version 2.48.0.rc1":        false,
		"git version 2.38.1.rc0":        false,
		"git version 2.45.1.windows.1":  false,
		"git version 2.38.0.rc0":        true,
		"git version 2.38.0-rc2":        true,
		"git version 2.37.7":            true,
		"git version 2.37.99":           true,
		"git version 2.36.6":            true,
		"git version 2.34.1":            true,
		"git version 2.9.5":             true,
		"git version 1.99.99":           true,
		"git version 1.8.3.1":           true,
		"git version 0.99.0":            true,
		"git version 2.37.0.windows.38": true,
	} {
		v, ok := ParseVersion(said)
		if !ok {
			t.Errorf("%q was not read", said)
		} else if v.Before(oldest) != before {
			t.Errorf("%q before %s: %v, want %v", said, oldest, !before, before)
		}
	}
	if (Version{Major: 2, Minor: 38, Pre: true}).Before(Version{Major: 2, Minor: 38, Pre: true}) {
		t.Error("a version is before itself")
	}
}

// standIn is a git that says what the script says, whatever it is asked.
func standIn(t *testing.T, script string) Git {
	t.Helper()
	path := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return Git{Path: path}
}

func TestRequire(t *testing.T) {
	ctx := context.Background()
	for name, tt := range map[string]struct {
		script string
		// What the refusal must say besides what was required; "" when
		// the git is accepted.
		want string
	}{
		"the oldest":                   {"echo 'git version 2.38.0'", ""},
		"newer":                        {"echo 'git version 2.47.3'", ""},
		"of Apple":                     {"echo 'git version 2.39.5 (Apple Git-154)'", ""},
		"for Windows":                  {"echo 'git version 2.45.1.windows.1'", ""},
		"a later release candidate":    {"echo 'git version 2.48.0.rc1'", ""},
		"older":                        {"echo 'git version 2.34.1'", "is git 2.34.1"},
		"one minor older":              {"echo 'git version 2.37.7'", "is git 2.37.7"},
		"a candidate of the oldest":    {"echo 'git version 2.38.0.rc0'", "is git 2.38.0 (release candidate)"},
		"no numbers":                   {"echo 'git version unknown'", `no version can be read from what`},
		"nothing":                      {"exit 0", `no version can be read from what`},
		"something else":               {"echo 'usage: git [--version]'", `"usage: git [--version]"`},
		"a version on the second line": {"echo 'warning: x'; echo 'git version 2.47.3'", `"warning: x"`},
		"a version and a failure":      {"echo 'git version 2.47.3'; exit 1", "did not say its version"},
		"a failure":                    {"echo 'boom' >&2; exit 2", "did not say its version"},
		"very long":                    {"printf 'git version 2.47.3%0200d\\n' 0", `no version can be read from what`},
	} {
		t.Run(name, func(t *testing.T) {
			g := standIn(t, tt.script)
			err := g.Require(ctx, oldest)
			if tt.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if !errors.Is(err, ErrVersion) {
				t.Fatalf("got %v, want a refusal", err)
			}
			for _, part := range []string{"git 2.38.0 or newer is required", g.Path, tt.want} {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("the refusal %q lacks %q", err, part)
				}
			}
			if len(err.Error()) > 400 {
				t.Errorf("the refusal repeats too much: %d bytes", len(err.Error()))
			}
		})
	}
	t.Run("not there", func(t *testing.T) {
		g := Git{Path: filepath.Join(t.TempDir(), "git")}
		if err := g.Require(ctx, oldest); !errors.Is(err, ErrVersion) {
			t.Fatalf("got %v, want a refusal", err)
		}
	})
	// The git these tests run with is one the configuration store accepts
	// (scripts/ci-preflight.sh requires the same of a runner).
	t.Run("the git of this host", func(t *testing.T) {
		g, err := Find()
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Require(ctx, oldest); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("no git in PATH", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())
		if _, err := Find(); !errors.Is(err, ErrNotInstalled) {
			t.Fatalf("got %v", err)
		}
	})
}
