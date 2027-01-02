package gitexec

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

var oldest = Version{Major: 2, Minor: 38}

func TestParseVersion(t *testing.T) {
	for said, want := range map[string]Version{
		"git version 2.47.3\n":                      {Major: 2, Minor: 47, Patch: 3},
		"git version 2.47.3":                        {Major: 2, Minor: 47, Patch: 3},
		"git version 2.47.3\r\n":                    {Major: 2, Minor: 47, Patch: 3},
		"git version 2.39.5 (Apple Git-154)\n":      {Major: 2, Minor: 39, Patch: 5},
		"git version 2.45.1.windows.1\n":            {Major: 2, Minor: 45, Patch: 1},
		"git version 2.47.0.vfs.0.3\n":              {Major: 2, Minor: 47},
		"git version 2.48.0.rc1\n":                  {Major: 2, Minor: 48, Pre: true},
		"git version 2.48.0-rc1\n":                  {Major: 2, Minor: 48, Pre: true},
		"git version 2.38.0.rc2.windows.1\n":        {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.rc0.12.gabcdef0\n":      {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.RC1\n":                  {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0-Rc2\n":                  {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.rc\n":                   {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.vendor.rc1\n":           {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0.windows.1.RC2\n":        {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0-1-rc0\n":                {Major: 2, Minor: 38, Pre: true},
		"git version 2.38.0\n":                      {Major: 2, Minor: 38},
		"git version 2.38.0.5.g1234abc\n":           {Major: 2, Minor: 38},
		"git version 2.38.0.5.g1234abc.dirty\n":     {Major: 2, Minor: 38},
		"git version 2.38.0.source\n":               {Major: 2, Minor: 38},
		"git version 2.34.1\n":                      {Major: 2, Minor: 34, Patch: 1},
		"git version 1.8.3.1\n":                     {Major: 1, Minor: 8, Patch: 3},
		"git version 2.9.5\n":                       {Major: 2, Minor: 9, Patch: 5},
		"git version 10.0.0\n":                      {Major: 10},
		"git version 2.47.3\ngit version 1.0.0\n":   {Major: 2, Minor: 47, Patch: 3},
		"git version 2.47.3 (a note (of any) kind)": {Major: 2, Minor: 47, Patch: 3},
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
		"git version 99999999999999999999.1.1\n",
		"git: 'version' is not a git command\n",
		// A tail with a part that is empty.
		"git version 2.47.3.\n",
		"git version 2.47.3-\n",
		"git version 2.38.0..\n",
		"git version 2.38.0---\n",
		"git version 2.38.0.windows.\n",
		"git version 2.38.0..windows.1\n",
		"git version 2.38.0.-rc1\n",
		"git version 2.38.0.rc1.\n",
		"git version 2.38.0.rc1. (Apple Git-154)\n",
		// A tail with something that is neither a letter nor a digit.
		"git version 2.38.0_1\n",
		"git version 2.38.0+b1\n",
		"git version 2.38.0~rc1\n",
		"git version 2.38.0.win dows\n",
		"git version 2.38.0.\x1b[31m\n",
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
		"git version 2.38.0.RC1":        true,
		"git version 2.38.0.vendor.rc1": true,
		"git version 2.37.7":            true,
		"git version 2.37.3":            true,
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

// standIn is a git that does what the script says, whatever it is asked.
func standIn(t *testing.T, script string) Git {
	t.Helper()
	return standInAt(t, filepath.Join(t.TempDir(), "git"), script)
}

func standInAt(t *testing.T, path, script string) Git {
	t.Helper()
	testprogram.Write(t, path, "#!/bin/sh\n"+script+"\n")
	return Git{Path: path}
}

// refusal is the whole of what Require says of g: the version it needs,
// the executable, and one of a fixed set of endings. Tests compare with
// it exactly, so nothing else can be in the error on any platform.
func refusal(g Git, ending string) string {
	return fmt.Sprintf("git is too old or its version cannot be read: git 2.38.0 or newer is required, and %q %s", g.Path, ending)
}

func TestRequire(t *testing.T) {
	ctx := context.Background()
	const (
		unread = "said no version that can be read"
		failed = "failed when asked for its version"
	)
	for name, tt := range map[string]struct {
		script string
		// How the refusal ends; "" when the git is accepted.
		want string
	}{
		"the oldest":                   {"echo 'git version 2.38.0'", ""},
		"newer":                        {"echo 'git version 2.47.3'", ""},
		"of Apple":                     {"echo 'git version 2.39.5 (Apple Git-154)'", ""},
		"for Windows":                  {"echo 'git version 2.45.1.windows.1'", ""},
		"a build between releases":     {"echo 'git version 2.47.0.123.g1234abc'", ""},
		"a later release candidate":    {"echo 'git version 2.48.0.rc1'", ""},
		"older":                        {"echo 'git version 2.34.1'", "is git 2.34.1"},
		"one minor older":              {"echo 'git version 2.37.7'", "is git 2.37.7"},
		"a candidate of the oldest":    {"echo 'git version 2.38.0.rc0'", "is git 2.38.0 (release candidate)"},
		"a candidate in capitals":      {"echo 'git version 2.38.0.RC1'", "is git 2.38.0 (release candidate)"},
		"a candidate after a name":     {"echo 'git version 2.38.0.vendor.RC1'", "is git 2.38.0 (release candidate)"},
		"no numbers":                   {"echo 'git version unknown'", unread},
		"two numbers":                  {"echo 'git version 2.47.GIT'", unread},
		"nothing":                      {"exit 0", unread},
		"something else":               {"echo 'usage: git [--version]'", unread},
		"a version on the second line": {"echo 'warning: x'; echo 'git version 2.47.3'", unread},
		"an empty part at the end":     {"echo 'git version 2.38.0..'", unread},
		"hyphens at the end":           {"echo 'git version 2.38.0---'", unread},
		"a name and nothing after it":  {"echo 'git version 2.38.0.windows.'", unread},
		"a version and a failure":      {"echo 'git version 2.47.3'; exit 1", failed},
		"a failure":                    {"echo 'boom' >&2; exit 2", failed},
		"killed":                       {"kill -9 $$", failed},
		// More than a line can be: the first line is a version all the
		// same, and is not believed.
		"a version and much more": {"i=0; while [ $i -lt 400 ]; do echo 'git version 2.47.3 and more and more'; i=$((i+1)); done", "wrote more than a version"},
		// The same with a first line that is a version to the letter:
		// what follows it is too much, and the line is not believed.
		"a good version, then much more": {"echo 'git version 2.47.3'; i=0; while [ $i -lt 400 ]; do echo 'and more and more and more'; i=$((i+1)); done", "wrote more than a version"},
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
			if want := refusal(g, tt.want); err.Error() != want {
				t.Fatalf("the refusal is\n%s\nwant\n%s", err, want)
			}
		})
	}
	t.Run("not there", func(t *testing.T) {
		g := Git{Path: filepath.Join(t.TempDir(), "git")}
		if err := g.Require(ctx, oldest); !errors.Is(err, ErrVersion) || err.Error() != refusal(g, "could not be run") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("not a program", func(t *testing.T) {
		g := standIn(t, "echo 'git version 2.47.3'")
		if err := os.Chmod(g.Path, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := g.Require(ctx, oldest); !errors.Is(err, ErrVersion) || err.Error() != refusal(g, "could not be run") {
			t.Fatalf("got %v", err)
		}
	})
	// A git that does not answer is not waited for longer than it is
	// given, and is refused. exec, so that the one process is the one
	// that is killed.
	t.Run("does not answer", func(t *testing.T) {
		g := standIn(t, "exec sleep 60")
		g.Timeout = 200 * time.Millisecond
		start := time.Now()
		err := g.Require(ctx, oldest)
		if !errors.Is(err, ErrVersion) || err.Error() != refusal(g, "did not say its version in time") {
			t.Fatalf("got %v", err)
		}
		if took := time.Since(start); took > 10*time.Second {
			t.Fatalf("waited %v for a git that was given 200ms", took)
		}
	})
	t.Run("asked by a caller that has gone", func(t *testing.T) {
		g := standIn(t, "echo 'git version 2.47.3'")
		gone, cancel := context.WithCancel(ctx)
		cancel()
		if err := g.Require(gone, oldest); !errors.Is(err, ErrVersion) || err.Error() != refusal(g, "was not asked to its end") {
			t.Fatalf("got %v", err)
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

// What an executable in PATH writes reaches no error: not on its standard
// output, not on its standard error, not in the note or the tail of a
// version that is read, and not through its own name.
func TestRequireRepeatsNothingGitWrote(t *testing.T) {
	ctx := context.Background()
	const marker = "SYNTHETIC-MARKER-7f3a"
	// printf with octal escapes: an escape sequence of a terminal, a
	// second line, and a line of 4000 digits.
	noise := `printf '\033[31m` + marker + `\033[0m\nsecond line ` + marker + `\n%04000d\n' 0`
	clean := func(t *testing.T, g Git, err error, ending string) {
		t.Helper()
		if !errors.Is(err, ErrVersion) {
			t.Fatalf("got %v, want a refusal", err)
		}
		said := err.Error()
		if strings.Contains(said, marker) {
			t.Fatalf("the refusal repeats what git wrote:\n%q", said)
		}
		for i := 0; i < len(said); i++ {
			if said[i] < 0x20 || said[i] == 0x7f {
				t.Fatalf("the refusal holds a control character at byte %d:\n%q", i, said)
			}
		}
		if want := refusal(g, ending); said != want {
			t.Fatalf("the refusal is\n%q\nwant\n%q", said, want)
		}
	}
	for name, tt := range map[string]struct{ script, ending string }{
		"on its standard output":                 {noise, "said no version that can be read"},
		"on its standard output, and fails":      {noise + "; exit 1", "failed when asked for its version"},
		"on its standard error, and fails":       {noise + " >&2; exit 1", "failed when asked for its version"},
		"on its standard error, with no version": {noise + " >&2", "said no version that can be read"},
		"on both, and is too old":                {"echo 'git version 2.34.1'; " + noise + " >&2", "is git 2.34.1"},
		"after a version that is too old":        {"echo 'git version 2.34.1'; " + noise, "is git 2.34.1"},
		"in the note of a version":               {"echo 'git version 2.34.1 (" + marker + ")'", "is git 2.34.1"},
		"in the tail of a version":               {"echo 'git version 2.34.1." + strings.ReplaceAll(marker, "-", "") + ".1'", "is git 2.34.1"},
		"in a version that is not one":           {"echo 'git version 2.34.x-" + marker + "'", "said no version that can be read"},
		"before a version":                       {"echo '" + marker + "'; echo 'git version 2.47.3'", "said no version that can be read"},
	} {
		t.Run(name, func(t *testing.T) {
			g := standIn(t, tt.script)
			clean(t, g, g.Require(ctx, oldest), tt.ending)
		})
	}
	// A note that holds the marker does not keep a good git out, and
	// there is no error to hold it.
	t.Run("in the note of a version that is new enough", func(t *testing.T) {
		g := standIn(t, "echo 'git version 2.47.3 ("+marker+")'; "+noise+" >&2")
		if err := g.Require(ctx, oldest); err != nil {
			t.Fatalf("refused: %v", err)
		}
	})
	// The path is the one thing of the executable's that is said, and it
	// is quoted.
	t.Run("in the name of its directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "a\x1b[31m"+marker+"\nb")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Skipf("no such directory name here: %v", err)
		}
		g := standInAt(t, filepath.Join(dir, "git"), "echo 'git version 2.34.1'")
		err := g.Require(ctx, oldest)
		if !errors.Is(err, ErrVersion) {
			t.Fatalf("got %v, want a refusal", err)
		}
		for i, said := 0, err.Error(); i < len(said); i++ {
			if said[i] < 0x20 || said[i] == 0x7f {
				t.Fatalf("the refusal holds a control character at byte %d:\n%q", i, said)
			}
		}
		if want := refusal(g, "is git 2.34.1"); err.Error() != want {
			t.Fatalf("the refusal is\n%q\nwant\n%q", err.Error(), want)
		}
	})
}
