package configsync

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Codex R5-H7B (TestZZSharedRebind): a path waits for the user in the
// shared directory. The Worker is started again with the same state
// directory and another directory to apply configuration to, and before it
// looks there, the new shared/a.md holds a file of the user's. 'config
// resolve --theirs' of the path must not put the revision's file over it:
// the record says what the Worker found in the other directory. (At
// a47726a the command answered with success, the file in the new
// directory was replaced, and the mark ended.)
func TestR6S4TheSharedRecordIsOfTheDirectoryLookedAt(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "unknown\n")
	before := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.syncer = e.newSyncer()
	if err := os.MkdirAll(e.path("shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.write("shared/a.md", "precious\n")
	for _, scope := range []string{ScopeShared, ""} {
		if in, err := ResolveIn(context.Background(), e.stateDir, scope, "a.md", false); err == nil {
			t.Fatalf("scope %q: the revision's file was put in %q over a file the Worker never looked at", scope, in)
		}
		e.holds("shared/a.md", "precious\n")
		e.waits(e.shared, "a.md")
	}
	if raw, err := os.ReadFile(filepath.Join(before, "shared", "a.md")); err != nil || string(raw) != "unknown\n" {
		t.Fatalf("the directory of before: %q, %v", raw, err)
	}
	// Once the Worker looked at the directory it follows now, the record
	// says what is there, the status shows it, and the command does what
	// it is asked.
	e.mustOnce()
	e.waits(e.shared, "a.md")
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "A\n")
}

// The same check in one directory: the file was saved again after the
// Worker's last look. What the status showed is not what is there, and
// --theirs does not put the revision's file over what nobody was shown.
func TestR6S4TheirsReplacesOnlyWhatTheLastLookFound(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "unknown\n")
	e.write("shared/a.md", "saved since\n")
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err == nil {
		t.Fatal("the revision's file was put over a save made after the last look")
	}
	e.holds("shared/a.md", "saved since\n")
	// --mine changes no file: it is not refused.
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "saved since\n")
}
