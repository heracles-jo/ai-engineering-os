package gitexec

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// A git command that fails repeats what git wrote, and git repeats what it
// was given. A log says the code (ADR-024, docs/runbooks/RECOVERY.md).
func TestAFailureHasACauseForTheLog(t *testing.T) {
	g, err := Find()
	if err != nil {
		t.Skip("git is not installed")
	}
	const private = "private-fixture"
	_, err = g.Run(context.Background(), View{GitDir: t.TempDir()}, nil, "rev-parse", "--verify", private)
	var failed *Error
	if !errors.As(err, &failed) || !strings.Contains(err.Error(), "rev-parse") {
		t.Fatalf("got %v, want a failure of git", err)
	}
	if got := telemetry.Class(err); got != telemetry.CodeGitFailed || failed.LogCode() != telemetry.CodeGitFailed {
		t.Fatalf("the log would say %q, want %q", got, telemetry.CodeGitFailed)
	}
	// Out of time is told as that, not as a failure of git.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := g.Run(ctx, View{GitDir: t.TempDir()}, nil, "rev-parse", "--verify", private); telemetry.Class(err) != "cancelled" {
		t.Fatalf("a cancelled command: the log would say %q", telemetry.Class(err))
	}
}

// fails runs a script in the place of git, and returns its failure.
func fails(t *testing.T, script string) (*Error, bool, error) {
	t.Helper()
	g := Git{Path: filepath.Join(t.TempDir(), "git")}
	testprogram.Write(t, g.Path, "#!/bin/sh\n"+script+"\n")
	if err := exec.Command(g.Path).Run(); err != nil && !errors.As(err, new(*exec.ExitError)) {
		t.Skip("this system runs no script")
	}
	_, err := g.Run(context.Background(), View{}, nil, "x")
	var failed *Error
	if !errors.As(err, &failed) {
		t.Fatalf("got %v, want a failure of git", err)
	}
	ok, asked := g.OK(context.Background(), View{}, "x")
	return failed, ok, asked
}

// Git said no only when it ended by itself; one that was killed was not asked
// to its end. What it said, and how much of it, makes no difference.
func TestHowGitFailed(t *testing.T) {
	for name, c := range map[string]struct {
		script      string
		refused, no bool
	}{
		"it says why and ends":           {`echo no >&2; exit 128`, true, true},
		"it says nothing and ends":       {`exit 128`, true, true},
		"it ends another way":            {`echo no >&2; exit 1`, false, true},
		"it is killed":                   {`echo no >&2; kill -9 $$`, false, false},
		"it is told to end":              {`echo no >&2; kill -15 $$`, false, false},
		"as much as is kept":             {`head -c 4096 /dev/zero | tr '\0' x >&2; exit 128`, true, true},
		"more than is kept":              {`head -c 4097 /dev/zero | tr '\0' x >&2; exit 128`, true, true},
		"what it started says the rest":  {`(sleep 2; echo more >&2) & echo no >&2; exit 128`, true, true},
		"what it started keeps it quiet": {`(sleep 2 >/dev/null 2>&1) & echo no >&2; exit 128`, true, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			failed, ok, asked := fails(t, c.script)
			if failed.Refused() != c.refused {
				t.Errorf("refused %v: %v", failed.Refused(), failed.Err)
			}
			if ok || (asked == nil) != c.no {
				t.Errorf("asked for a yes or a no: %v, %v", ok, asked)
			}
		})
	}
	t.Run("it does not start", func(t *testing.T) {
		g := Git{Path: filepath.Join(t.TempDir(), "not here")}
		_, err := g.Run(context.Background(), View{}, nil, "x")
		var failed *Error
		if errors.As(err, &failed) && failed.Refused() {
			t.Errorf("it refused: %v", err)
		}
		if ok, err := g.OK(context.Background(), View{}, "x"); ok || err == nil {
			t.Errorf("asked for a yes or a no: %v, %v", ok, err)
		}
	})
}
