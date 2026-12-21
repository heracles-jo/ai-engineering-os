package gitexec

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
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
