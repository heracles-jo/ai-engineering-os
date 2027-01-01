package configsync

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/testprogram"
)

// faultyGitOnce makes the next git command of the Worker whose arguments
// hold args end with status 128 and git's way of saying a fault, without
// running git: a fault of this PC (a directory git cannot read, an index
// it cannot parse) as git ends on it. Every other command, and every one
// after, is git. It returns the flag file, which is gone once the fault
// was given.
func (e *env) faultyGitOnce(args string) (flag string) {
	e.t.Helper()
	if runtime.GOOS == "windows" {
		e.t.Skip("the stand-in for git is a shell script")
	}
	git, err := gitexec.Find()
	if err != nil {
		e.t.Fatal(err)
	}
	dir := e.t.TempDir()
	flag = filepath.Join(dir, "fault")
	script := fmt.Sprintf(`#!/bin/sh
if [ -e %q ]; then
  case " $* " in
    *%q*)
      rm -f %q
      echo "fatal: unable to read the object directory" >&2
      exit 128
      ;;
  esac
fi
exec %q "$@"
`, flag, " "+args+" ", flag, git.Path)
	wrapper := filepath.Join(dir, "git")
	testprogram.Write(e.t, wrapper, script)
	if err := os.WriteFile(flag, nil, 0o600); err != nil {
		e.t.Fatal(err)
	}
	e.syncer.git.Path = wrapper
	return flag
}

// Codex R5-M4 (TestZZ128): a git that ran to its end and exited 128 once,
// at each command whose failure the Worker read as "the revision is
// missing", "incomplete" or "invalid", is no verdict on the revision: no
// refusal is remembered, and the next look applies it. (At a47726a each
// became a refusal of the head, kept for refusalRetry.) What git is asked
// is the command of this build; at a47726a the commit was asked with
// cat-file -t.
func TestR6S7AFaultOfGitIsNoVerdictOnARevision(t *testing.T) {
	t.Parallel()
	for _, args := range []string{"cat-file --batch-check", "ls-tree -r -z -l", "rev-list --objects", "index-pack --stdin"} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			first := e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
			e.looks(2)
			second := e.plane.publish(e.shared, map[string]string{"a.md": "B\n"})
			flag := e.faultyGitOnce(args)
			_ = e.once()
			if _, err := os.Stat(flag); !os.IsNotExist(err) {
				t.Fatalf("git was not asked %q: the test does not come to what it asks about", args)
			}
			if l := e.ledger(e.shared); l.Refused != nil {
				t.Fatalf("a fault of git became a refusal of the head for an hour: %s", l.Refused.Reason)
			}
			e.wantReport(e.shared, Report{AppliedRevisionID: first.ID, Failed: true, FailedRevisionID: second.ID, Reason: "apply.failed"})
			e.someLooks(2)
			e.holds("shared/a.md", "B\n")
			if l := e.ledger(e.shared); l.RevisionID != second.ID {
				t.Fatalf("the record names %s after git answered again", l.RevisionID)
			}
		})
	}
}

// Real faults of this PC, not a stand-in: git says "missing", with exit
// status 0, of an object it cannot read because the directory of the
// packs cannot be read, or because a pack's index is damaged (tried on
// git 2.56: cat-file --batch-check and rev-list --missing=print). What the
// repository holds is read apart from git (unheld), and so the answer is
// an error and not "missing": no refusal is made of it.
func TestR6S7GitSaysMissingOfWhatItCannotRead(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("the fault is made by taking away the right to read a directory")
	}
	for name, fault := range map[string]func(t *testing.T, packs string) (restore func()){
		"the directory of the packs cannot be read": func(t *testing.T, packs string) func() {
			if err := os.Chmod(packs, 0); err != nil {
				t.Fatal(err)
			}
			return func() { _ = os.Chmod(packs, 0o755) }
		},
		"an index is damaged": func(t *testing.T, packs string) func() {
			idx, err := filepath.Glob(filepath.Join(packs, "*.idx"))
			if err != nil || len(idx) != 1 {
				t.Fatalf("indexes %v, %v", idx, err)
			}
			kept, err := os.ReadFile(idx[0])
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(idx[0], 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(idx[0], []byte("damaged"), 0o644); err != nil {
				t.Fatal(err)
			}
			return func() { _ = os.WriteFile(idx[0], kept, 0o644) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
			e.looks(2)
			l := e.ledger(e.shared)
			git, err := gitexec.Find()
			if err != nil {
				t.Fatal(err)
			}
			r := repo{git: git, dir: filepath.Join(e.stateDir, ledgerDir, e.shared.ID, repoDir)}
			restore := fault(t, filepath.Join(r.dir, "objects", "pack"))
			defer restore()
			if missing, _, err := r.absent(context.Background(), l.GitCommit); err == nil || missing {
				t.Fatalf("absent: missing %v, %v", missing, err)
			}
			if _, err := r.files(context.Background(), l.GitCommit, [32]byte{}, configspec.PolicyVersion); err == nil || ruleOf(err) != "" {
				t.Fatalf("files: %v (rule %q)", err, ruleOf(err))
			}
			if whole, err := r.whole(context.Background(), l.GitCommit, l.Pack); err == nil || whole {
				t.Fatalf("whole: %v, %v", whole, err)
			}
			restore()
			if missing, kind, err := r.absent(context.Background(), l.GitCommit); err != nil || missing || kind != "commit" {
				t.Fatalf("after: missing %v, kind %q, %v", missing, kind, err)
			}
		})
	}
}
