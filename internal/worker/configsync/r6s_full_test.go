//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
)

// fullDiskGit makes git index-pack end as git ends on a fault of this PC
// for as long as the returned flag file exists: it reads the pack, writes
// "fatal: <what> : <the system's reason>" and ends with 128, without
// running git. inCheck limits that to the repository takenElsewhere makes
// (a sibling ".check-" directory); the Worker's own repository then gets
// first, which git writes when it does not take the bytes. Every other
// command is git.
func (e *env) fullDiskGit(first, inCheck string) (flag string) {
	e.t.Helper()
	git, err := gitexec.Find()
	if err != nil {
		e.t.Fatal(err)
	}
	dir := e.t.TempDir()
	flag = filepath.Join(dir, "full")
	script := fmt.Sprintf(`#!/bin/sh
if [ -e %q ]; then
  case " $* " in
    *" index-pack --stdin "*)
      cat >/dev/null
      case "$GIT_DIR" in
        */.check-*) printf '%%b\n' %q >&2 ;;
        *) printf '%%b\n' %q >&2 ;;
      esac
      exit 128
      ;;
  esac
fi
exec %q "$@"
`, flag, inCheck, first, git.Path)
	wrapper := filepath.Join(dir, "git")
	if err := os.WriteFile(wrapper, []byte(script), 0o700); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(flag, nil, 0o600); err != nil {
		e.t.Fatal(err)
	}
	e.syncer.git.Path = wrapper
	return flag
}

// Pre-review S7-ENOSPC: a disk with room for 4096 bytes and for git init
// but not for the pack fails git index-pack in the Worker's repository and
// in the one beside it alike. git says why in what it writes: the
// system's reason ends the line (die_errno; LC_ALL=C, so it is the C
// locale's text). That is a fault of this PC, not git's judgement of the
// bytes: an error of the look, never pack.invalid, and once there is room
// the next look applies the revision. (At d6e3586 each case is a refusal
// kept for refusalRetry, and the head waits an hour after space returns.)
func TestR6S7AFullDiskIsNoRefusalOfARevision(t *testing.T) {
	bad := "fatal: pack has bad object at offset 12: inflate returned -3"
	for _, c := range []struct{ name, first, inCheck string }{
		{"no space in either repository",
			"fatal: write error: No space left on device",
			"fatal: write error: No space left on device"},
		{"over quota",
			"fatal: cannot store pack file: Disc quota exceeded",
			"fatal: cannot store pack file: Disk quota exceeded"},
		{"read-only file system",
			"fatal: Unable to create temporary file '/x/objects/pack/tmp_pack_XXXXXX': Read-only file system",
			"fatal: Unable to create temporary file '/x/objects/pack/tmp_pack_XXXXXX': Read-only file system"},
		{"input/output error",
			"fatal: read error: Input/output error",
			"fatal: read error: Input/output error"},
		{"the check beside cannot itself complete",
			bad,
			"fatal: write error: No space left on device"},
		// Codex round 6, R5-M4 continued: a fault whose message names no
		// reason of the list, in both repositories. The rule, not the
		// message: what git writes is not known to be about the bytes,
		// so it is no refusal.
		{"no thread could be made",
			"fatal: unable to create thread: Resource temporarily unavailable",
			"fatal: unable to create thread: Resource temporarily unavailable"},
		{"a message nobody listed",
			"fatal: something this Worker has never heard of",
			"fatal: something this Worker has never heard of"},
		{"no message at all", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
			e.looks(2)
			second := e.plane.publish(e.shared, map[string]string{"a.md": "B\n"})
			flag := e.fullDiskGit(c.first, c.inCheck)
			_ = e.once()
			if l := e.ledger(e.shared); l.Refused != nil {
				t.Fatalf("a fault of this PC became a remembered refusal: %+v", *l.Refused)
			}
			if err := os.Remove(flag); err != nil { // room again
				t.Fatal(err)
			}
			e.someLooks(3)
			if l := e.ledger(e.shared); l.RevisionID != second.ID || l.Refused != nil {
				t.Fatalf("after the fault ended: revision %s, want %s; refused %v", l.RevisionID, second.ID, l.Refused)
			}
			if got, err := os.ReadFile(e.path("shared/a.md")); err != nil || string(got) != "B\n" {
				t.Fatalf("shared/a.md = %q, %v", got, err)
			}
		})
	}
}

// What git writes when it does not take the bytes, in both repositories,
// is still git's judgement of the pack: the refusal stands (ADR-037 known
// limit 14 as before).
func TestR6S7ABytesGitDoesNotTakeAreStillRefused(t *testing.T) {
	for _, bad := range []string{
		"error: inflate: data stream error (invalid code lengths set)\nfatal: pack has bad object at offset 12: inflate returned -3",
		"fatal: early EOF",
		"fatal: pack signature mismatch",
		"fatal: premature end of pack file, 7 bytes missing",
		"error: object 0123456789abcdef0123456789abcdef01234567: badTree: invalid tree\nfatal: fsck error in packed object",
		"fatal: pack is corrupted (SHA1 mismatch)",
	} {
		t.Run(bad, func(t *testing.T) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.shared}
			e.plane.publish(e.shared, map[string]string{"a.md": "A\n"})
			e.looks(2)
			e.plane.publish(e.shared, map[string]string{"a.md": "B\n"})
			e.fullDiskGit(bad, bad)
			_ = e.once()
			l := e.ledger(e.shared)
			if l.Refused == nil || l.Refused.Reason != "pack.invalid" {
				t.Fatalf("refused = %+v, want pack.invalid", l.Refused)
			}
		})
	}
}
