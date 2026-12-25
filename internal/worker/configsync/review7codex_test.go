//go:build darwin || linux

package configsync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// The reproductions of Codex's seventh review that are the engine's
// (R7-M1, and R5-M2, R5-M1, R5-M5 continued), written from the steps the
// review gives.

// dirIno is the inode number of the directory or file at name, 0 where
// there is none.
func dirIno(t *testing.T, name string) uint64 {
	t.Helper()
	fi, err := os.Lstat(name)
	if err != nil {
		return 0
	}
	return fi.Sys().(*syscall.Stat_t).Ino
}

// replaceDir moves the directory at name away (to name+"-away") and makes
// an empty one in its place, returning the inode of the new one.
func replaceDir(t *testing.T, name string) uint64 {
	t.Helper()
	if err := os.Rename(name, name+"-away"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(name, 0o755); err != nil {
		t.Fatal(err)
	}
	return dirIno(t, name)
}

// Codex R7-M1. A revision whose removal of the last file empties two
// directories (d/a and d), and whose new files fill both again (d/a/y.md
// and d/b.md): the Worker's own rebuilding of the directories is no
// change of anybody else, at either level, and the revision is applied.
func TestR7CodexM1ANestedDirectoryEmptiedAndFilledAgainIsApplied(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t,
		map[string]string{"d/a/x.md": "x\n"},
		map[string]string{"d/a/y.md": "y\n", "d/b.md": "b\n"})
	e.looks(4)
	if l := e.onDisk(e.personal); l.RevisionID != two.ID {
		t.Fatalf("not applied: %+v", e.last(e.personal))
	}
	e.holds("personal/d/a/y.md", "y\n")
	e.holds("personal/d/b.md", "b\n")
}

// Codex R5-M2, continued in the seventh review: a directory on the way
// replaced by the user at a later moment than the move, or the Worker's
// own new directory moved away. In each, the directory that is there
// after is not the Worker's: it is not removed, no file of the revision is
// put in it, the Worker does not make one again in its place, and the
// revision is not recorded as applied. Since the eighth review (ADR-037
// W4) an undoing puts nothing in such a directory either: the file taken
// out waits in the staging directory, the journal stays and the path is
// marked, until the directory the Worker knows is back; then the file is.
func TestR7CodexM2ALaterParentSubstitutionIsNoActOfTheWorker(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name          string
		first, second map[string]string
		at            string
		// moved: the user moves the directory away and makes none.
		moved bool
	}{
		{"a new file, at place", map[string]string{"d/b.md": "b\n"}, map[string]string{"d/b.md": "b\n", "d/a.md": "A\n"}, "place", false},
		{"a removal, after the move", map[string]string{"d/a.md": "A\n"}, map[string]string{"x.md": "x\n"}, "after", false},
		{"a removal, once read", map[string]string{"d/a.md": "A\n"}, map[string]string{"x.md": "x\n"}, "held", false},
		{"a creation, at the exchange", map[string]string{"x.md": "x\n"}, map[string]string{"x.md": "x\n", "d/a.md": "A\n"}, "exchange", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, one, _ := atFirstOwn(t, c.first, c.second)
			var replacement uint64
			done := false
			e.syncer.fault = func(step, p string) error {
				if step == c.at && p == "d/a.md" && !done {
					done = true
					if c.moved {
						if err := os.Rename(e.path("personal/d"), e.path("personal/d-away")); err != nil {
							t.Fatal(err)
						}
						return nil
					}
					replacement = replaceDir(t, e.path("personal/d"))
				}
				return nil
			}
			_ = e.once()
			e.syncer.fault = nil
			if !done {
				t.Fatalf("the step %s of d/a.md was not reached: the test does not run what it names", c.at)
			}
			if l := e.onDisk(e.personal); l.RevisionID != one.ID {
				t.Fatalf("the revision was recorded as applied (record %s)", l.RevisionID)
			}
			if c.moved {
				if _, err := os.Lstat(e.path("personal/d")); err == nil {
					t.Fatal("the Worker made again the directory the user moved away")
				}
				return
			}
			if got := dirIno(t, e.path("personal/d")); got != replacement {
				t.Fatalf("the directory the user made is gone or another (inode %d, the user's %d)", got, replacement)
			}
			ents, err := os.ReadDir(e.path("personal/d"))
			if err != nil {
				t.Fatal(err)
			}
			if c.first["d/a.md"] == "" {
				if len(ents) != 0 {
					t.Fatalf("the revision's file was put in the user's directory: %v", ents)
				}
				return
			}
			// Nothing is put in the user's directory, and nothing is
			// concluded: the path waits (each look says so).
			for range 2 {
				_ = e.once()
			}
			if len(ents) != 0 {
				t.Fatalf("something was put in the user's directory: %v", ents)
			}
			if !e.journalLeft(e.personal) {
				t.Fatal("the journal is gone, with the file taken out not back")
			}
			e.waits(e.personal, "d/a.md")
			if !holdsAnywhere(t, e.path("personal/"+tmpDir), "A\n") {
				t.Fatal("the file taken out is not in the staging directory")
			}
			if len(e.plane.published) != 0 {
				t.Fatal("something was published while the path waits")
			}
			// The directory the Worker knows is back: so is the file.
			if err := os.Remove(e.path("personal/d")); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(e.path("personal/d-away"), e.path("personal/d")); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				_ = e.once()
			}
			e.holds("personal/d/a.md", "A\n")
			if e.journalLeft(e.personal) {
				t.Fatalf("the directory is back, and the journal stays: %+v", e.last(e.personal))
			}
		})
	}
}

// Codex R5-M1, continued in the seventh review (TestZZV1Kept): a journal
// of version 1 (no staging directory recorded) is taken up with the staged
// file of that application left at .aeos-tmp/0. The staging directory is
// kept whole under .aeos-kept, and the directories that kept it are
// flushed before the journal goes, whatever the journal's version.
func TestR7CodexM1AVersionOneJournalFlushesWhatItKept(t *testing.T) {
	t.Parallel()
	dir, state := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, tmpDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, tmpDir, "0"), []byte("B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := ledger{Version: ledgerVersion, ScopeID: "s", Kind: "user", RevisionID: "r-from", GitCommit: matrixFrom}
	if err := l.save(state); err != nil {
		t.Fatal(err)
	}
	head := map[string]any{"version": 1, "fromCommit": matrixFrom, "toCommit": matrixTo,
		"changes": []change{{Path: "a.md", Before: sha256Hex([]byte("A\n")), After: sha256Hex([]byte("B\n"))}}}
	raw, _ := json.Marshal(head)
	if err := os.WriteFile(filepath.Join(state, journalFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	j, err := loadJournal(state)
	if err != nil || j == nil {
		t.Fatalf("journal: %v", err)
	}
	var flushed []string
	tr := tree{root: root, fault: func(step, p string) error {
		if step == "flushdir" {
			if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
				flushed = append(flushed, p)
			}
		}
		return nil
	}}
	a := application{dir: state, l: &l, undo: func(p *placer) error { return p.undo() }}
	if err := tr.recover(a, j, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(state, journalFile)); err == nil {
		t.Fatal("the journal stays")
	}
	if k := keptAside(t, dir); len(k) != 1 {
		t.Fatalf("kept: %q", k)
	}
	keptDir := false
	for _, p := range flushed {
		keptDir = keptDir || strings.HasPrefix(p, asideDir+"/")
	}
	if !keptDir {
		t.Fatalf("the directory that kept the staging directory was not flushed before the journal went: %q", flushed)
	}
}

// The same rule where no journal is: a staging directory left without one
// is kept whole, and the keeping is flushed there and then (sweep).
func TestR7AStagingDirectoryKeptWithoutAJournalIsFlushed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, tmpDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, tmpDir, "0"), []byte("B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	var flushed []string
	tr := tree{root: root, fault: func(step, p string) error {
		if step == "flushdir" {
			flushed = append(flushed, p)
		}
		return nil
	}}
	if err := tr.sweep(); err != nil {
		t.Fatal(err)
	}
	keptDir := false
	for _, p := range flushed {
		keptDir = keptDir || strings.HasPrefix(p, asideDir+"/")
	}
	if !keptDir {
		t.Fatalf("the directory that kept the staging directory was not flushed: %q", flushed)
	}
}
