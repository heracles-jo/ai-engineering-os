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
			t.Fatalf("scope %q: the revision's file was put in %q over a file the Worker never looked at", scope, in.Scope)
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
	// Nor does --mine end the mark on what the status did not show.
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", true); err == nil {
		t.Fatal("--mine was taken for a file saved after the last look")
	}
	e.waits(e.shared, "a.md")
	e.mustOnce()
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "saved since\n")
}

// Codex round 6, R5-H7B continued (TestZZShared): the same case, but the
// file in the other directory holds the very bytes the Worker found in the
// directory it looked at. Equal content is no proof of the same
// directory: what the record says was found is bound to the directory it
// was found in (its identity, conflict.In), and a command in another
// directory changes nothing and keeps the mark, --theirs and --mine alike
// (--mine would end the mark of the directory of before). (At 0e55baf
// --theirs answered with success, put "A\n" over the new file and ended
// the mark.)
func TestR6RSharedEqualBytesInAnotherDirectoryAreNotTheFileFound(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "same\n")
	before := e.syncDir
	e.syncDir = filepath.Join(t.TempDir(), "sync")
	e.syncer = e.newSyncer()
	if err := os.MkdirAll(e.path("shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.write("shared/a.md", "same\n")
	for _, mine := range []bool{false, true} {
		for _, scope := range []string{ScopeShared, ""} {
			if in, err := ResolveIn(context.Background(), e.stateDir, scope, "a.md", mine); err == nil {
				t.Fatalf("mine %v, scope %q: resolved in %q in a directory the Worker never looked at", mine, scope, in.Scope)
			}
			e.holds("shared/a.md", "same\n")
			e.waits(e.shared, "a.md")
		}
	}
	if raw, err := os.ReadFile(filepath.Join(before, "shared", "a.md")); err != nil || string(raw) != "same\n" {
		t.Fatalf("the directory of before: %q, %v", raw, err)
	}
	e.mustOnce()
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("shared/a.md", "A\n")
}

// The directory is bound by what it is, not by its name: the shared
// directory moved aside and another made under the same name is another.
func TestR6RSharedDirectoryMadeAnewUnderTheSameNameIsAnother(t *testing.T) {
	t.Parallel()
	e := r5Both(t)
	e.uncertainAt(e.shared, "a.md", "same\n")
	if err := os.Rename(e.path("shared"), e.path("shared-before")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.path("shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	e.write("shared/a.md", "same\n")
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopeShared, "a.md", false); err == nil {
		t.Fatal("resolved in a shared directory made anew that the Worker never looked at")
	}
	e.holds("shared/a.md", "same\n")
	e.waits(e.shared, "a.md")
}
