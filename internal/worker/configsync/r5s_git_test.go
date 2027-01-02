package configsync

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// The reproductions of the fourth review of P1-003J (of d02c806) on the
// Syncer's side: a git that could not be heard is no answer of git about
// a revision (Codex R4-M9, Claude R4-L5).

// unheardGit makes the Syncer of e run git through a script that, while
// the file it returns the name of exists, lets the git commands whose
// arguments hold args end well and keeps their output open after them:
// the one second gitexec waits for the output passes, and the command is
// an error though git succeeded (exec.ErrWaitDelay).
func (e *env) unheardGit(args string) (flag string) {
	e.t.Helper()
	if runtime.GOOS == "windows" {
		e.t.Skip("the stand-in for git is a shell script")
	}
	git, err := gitexec.Find()
	if err != nil {
		e.t.Fatal(err)
	}
	dir := e.t.TempDir()
	flag = filepath.Join(dir, "unheard")
	script := fmt.Sprintf(`#!/bin/sh
if [ -e %q ]; then
  case " $* " in
    *%q*)
      %q "$@"
      rc=$?
      sleep 3 &
      exit $rc
      ;;
  esac
fi
exec %q "$@"
`, flag, " "+args+" ", git.Path, git.Path)
	wrapper := filepath.Join(dir, "git")
	testprogram.Write(e.t, wrapper, script)
	if err := os.WriteFile(flag, nil, 0o600); err != nil {
		e.t.Fatal(err)
	}
	e.syncer.git.Path = wrapper
	return flag
}

// Codex R4-M9: git ends well and its output is not read to the end in
// gitexec's time, at each command whose failure the Worker read as "the
// revision is missing or incomplete". That is a failure of this look, tried
// again at the ordinary time: no refusal of the head is remembered, and
// the look after it, with git heard again, applies the revision.
func TestR5S5AGitThatCouldNotBeHeardIsNoVerdictOnARevision(t *testing.T) {
	t.Parallel()
	// (The revision's commit is asked about with cat-file --batch-check
	// since Codex R5-M4; it was cat-file -t.)
	for _, args := range []string{"cat-file --batch-check", "ls-tree -r -z -l", "rev-list --objects"} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			first := e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
			e.looks(2)
			second := e.plane.publish(e.shared, map[string]string{"a.md": "B\n"})
			flag := e.unheardGit(args)
			_ = e.once()
			if l := e.ledger(e.shared); l.Refused != nil {
				t.Fatalf("a git that could not be heard became a refusal of the head for an hour: %s", l.Refused.Reason)
			}
			e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.failed"})
			e.holds("shared/a.md", "A\n")
			if err := os.Remove(flag); err != nil {
				t.Fatal(err)
			}
			e.someLooks(2)
			e.holds("shared/a.md", "B\n")
			if l := e.ledger(e.shared); l.RevisionID != second.ID {
				t.Fatalf("the record names %s after git was heard again", l.RevisionID)
			}
		})
	}
}
