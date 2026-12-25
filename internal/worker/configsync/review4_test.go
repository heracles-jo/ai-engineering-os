package configsync

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// The reproductions of the fourth review of P1-003J that are of the
// journal as a file and of the clean-up, on the placement itself.

// r4Tree is a scope directory and a directory of records, with a tree on
// the first whose seam is fault. Nothing is flushed to the disk.
func r4Tree(t *testing.T, fault func(step, p string) error) (tr tree, dir, state string) {
	t.Helper()
	dir, state = t.TempDir(), t.TempDir()
	unsyncedDirs.Store(state, true)
	t.Cleanup(func() { unsyncedDirs.Delete(state) })
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return tree{root: root, fault: fault, unsynced: true}, dir, state
}

// r4Journal starts a journal of two changes under state and records a
// step of a.md in it, as an application does; it returns the journal.
func r4Journal(t *testing.T, tr tree, state, to string) *journal {
	t.Helper()
	j := &journal{Version: journalVersion, FromCommit: "from", ToCommit: to, Changes: []change{
		{Path: "a.md", After: sha256Hex([]byte("a\n"))},
		{Path: "b.md", After: sha256Hex([]byte("b\n"))},
	}}
	p, log, err := tr.started(state, j, false)
	if err != nil {
		t.Fatal(err)
	}
	defer log.close()
	defer p.close()
	st := p.step(j.Changes[0], 0)
	st.Placed = &object{Name: "0", ID: "1:2", Sum: j.Changes[0].After}
	if err := p.rec("a.md", true); err != nil {
		t.Fatal(err)
	}
	return j
}

func r4Append(t *testing.T, path string, raw []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.Write(raw); err != nil {
		t.Fatal(err)
	}
}

// Codex R4-H10, first observation. A record of the log is cut short by a
// stop. The Worker that starts next adds to the log what it does: those
// records are read by the start after that, not hidden behind the line
// that was cut.
func TestR4CodexH10ARecordAfterATornLineIsRead(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, torn string }{
		{"a line cut short", `{"path":"b.md","step":{"i":1,"unc`},
		{"bytes that are no record", "\x00\x00\x00\x00"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			tr, _, state := r4Tree(t, nil)
			r4Journal(t, tr, state, "to")
			r4Append(t, filepath.Join(state, logFile), []byte(c.torn))
			log, err := openLog(state)
			if err != nil {
				t.Fatal(err)
			}
			if err := log.add(record{Path: "b.md", Step: &step{I: 1, Uncertain: true, Mine: "x"}}); err != nil {
				t.Fatal(err)
			}
			if err := log.sync(); err != nil {
				t.Fatal(err)
			}
			log.close()
			j, err := loadJournal(state)
			if err != nil {
				t.Fatal(err)
			}
			if st := j.Steps["a.md"]; st == nil || st.Placed == nil {
				t.Fatalf("the record written before the stop is not read: %+v", j.Steps)
			}
			if st := j.Steps["b.md"]; st == nil || !st.Uncertain {
				t.Fatalf("the record added after the start is not read: %+v", j.Steps)
			}
		})
	}
}

// Codex R4-H10, second observation (Claude R4-L3). The head of a journal
// was removed and a stop left its log; the next application wrote its
// head and stopped before it started its log anew. The log is of another
// journal: nothing of it is read under the new head.
func TestR4CodexH10TheLogOfAnotherJournalIsNotRead(t *testing.T) {
	t.Parallel()
	tr, _, state := r4Tree(t, nil)
	r4Journal(t, tr, state, "to")
	if err := os.Remove(filepath.Join(state, journalFile)); err != nil {
		t.Fatal(err)
	}
	next := journal{Version: journalVersion, FromCommit: "to", ToCommit: "next", Changes: []change{{Path: "a.md", Before: sha256Hex([]byte("a\n"))}}}
	if err := next.save(state); err != nil {
		t.Fatal(err)
	}
	j, err := loadJournal(state)
	if err != nil {
		t.Fatal(err)
	}
	if len(j.Steps) != 0 || j.Stage != "" {
		t.Fatalf("the log of the journal before is read under the new head: stage %q, steps %+v", j.Stage, j.Steps)
	}
	// And the Worker that takes the new journal up adds to a log that is
	// its own: what it records is read, what was there is not.
	log, err := openLog(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := log.add(record{Path: "a.md", Step: &step{Uncertain: true}}); err != nil {
		t.Fatal(err)
	}
	log.close()
	if j, err = loadJournal(state); err != nil {
		t.Fatal(err)
	}
	if st := j.Steps["a.md"]; st == nil || !st.Uncertain || st.Placed != nil || j.Stage != "" {
		t.Fatalf("after the start: stage %q, steps %+v", j.Stage, j.Steps["a.md"])
	}
}

// Codex R4-H10. A line in the middle of the log that is no record, with
// records after it: the log is damaged, not cut short by a stop. It is not
// read as if it ended there (the records after it say what was moved):
// the journal is refused.
func TestR4CodexH10ALogDamagedInTheMiddleIsRefused(t *testing.T) {
	t.Parallel()
	tr, _, state := r4Tree(t, nil)
	r4Journal(t, tr, state, "to")
	path := filepath.Join(state, logFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(strings.TrimSuffix(string(raw), "\n"), "\n")
	last := lines[len(lines)-1] + "\n"
	r4Append(t, path, []byte("no record\n"+last))
	if j, err := loadJournal(state); err == nil {
		t.Fatalf("read as %+v", j.Steps)
	}
	if _, err := openLog(state); err == nil {
		t.Fatal("the damaged log is added to")
	}
}

// What a start reads at each point where the writing or the removal of a
// journal can be cut (ADR-037 A 10).
func TestR4WhatAStartReadsOfAJournalCutAnywhere(t *testing.T) {
	t.Parallel()
	t.Run("the head written, no log yet", func(t *testing.T) {
		t.Parallel()
		_, _, state := r4Tree(t, nil)
		head := journal{Version: journalVersion, FromCommit: "from", ToCommit: "to", Changes: []change{{Path: "a.md"}}}
		if err := head.save(state); err != nil {
			t.Fatal(err)
		}
		j, err := loadJournal(state)
		if err != nil || j == nil || len(j.Steps) != 0 || j.Stage != "" {
			t.Fatalf("%+v, %v", j, err)
		}
	})
	t.Run("the head removed, the log left", func(t *testing.T) {
		t.Parallel()
		tr, _, state := r4Tree(t, nil)
		r4Journal(t, tr, state, "to")
		if err := os.Remove(filepath.Join(state, journalFile)); err != nil {
			t.Fatal(err)
		}
		if j, err := loadJournal(state); err != nil || j != nil {
			t.Fatalf("a log without its head is read as a journal: %+v, %v", j, err)
		}
		// The next journal starts its log anew.
		j := r4Journal(t, tr, state, "next")
		got, err := loadJournal(state)
		if err != nil || got == nil || got.ToCommit != "next" || len(got.Steps) != 1 || got.Stage != j.Stage {
			t.Fatalf("%+v, %v", got, err)
		}
	})
	t.Run("removed", func(t *testing.T) {
		t.Parallel()
		tr, _, state := r4Tree(t, nil)
		r4Journal(t, tr, state, "to")
		if err := removeJournal(state); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{journalFile, logFile} {
			if _, err := os.Lstat(filepath.Join(state, name)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("%s is left: %v", name, err)
			}
		}
	})
}

// Codex R4-H8, the copy. Where nothing is renamed without replacing and no
// hard link is made, what is left in the staging directory is kept by a
// copy. An object nobody knows can be larger than a file of a revision
// may be: it is kept whole, or it stays where it is. It is never deleted
// after a copy of its beginning was made.
func TestR4CodexH8WhatIsKeptByACopyIsWhole(t *testing.T) {
	t.Parallel()
	tr, dir, _ := r4Tree(t, func(step, _ string) error {
		switch step {
		case "rename":
			return errNoSwap
		case "link":
			return errors.ErrUnsupported
		}
		return nil
	})
	p, err := tr.begin(&journal{Version: journalVersion}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	big := bytes.Repeat([]byte("0123456789abcdef"), configspec.MaxFileBytes/16+512)
	if err := os.WriteFile(filepath.Join(dir, tmpDir, "stranger"), big, 0o644); err != nil {
		t.Fatal(err)
	}
	_, _ = p.clean()
	whole := 0
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil && bytes.Equal(data, big) {
			whole++
		}
		return nil
	})
	if whole == 0 {
		t.Fatalf("an object of %d bytes left in the staging directory is nowhere whole", len(big))
	}
}

// r4Contents are the contents of the regular files under dir, anywhere.
func r4Contents(t *testing.T, dir string) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil {
			out[string(data)] = true
		}
		return nil
	})
	return out
}

// Codex R4-H8, the link. Where nothing is renamed without replacing, what
// is left in the staging directory is kept by a hard link, and its name in
// the staging directory is removed then. Another object is put at that
// name between the two: it is not the one that was kept, and it is not
// deleted.
func TestR4CodexH8ANameIsRemovedOnlyWhileItHoldsWhatWasKept(t *testing.T) {
	t.Parallel()
	var dir string
	swapped := false
	tr, dir, _ := r4Tree(t, func(step, _ string) error {
		switch step {
		case "rename":
			return errNoSwap
		case "kept":
			if !swapped {
				swapped = true
				saveByRename(t, filepath.Join(dir, tmpDir, "stranger"), "another\n")
			}
		}
		return nil
	})
	p, err := tr.begin(&journal{Version: journalVersion}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	if err := os.WriteFile(filepath.Join(dir, tmpDir, "stranger"), []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _ = p.clean()
	if !swapped {
		t.Fatal("no boundary between the keeping and the removal of the name was passed")
	}
	got := r4Contents(t, dir)
	if !got["first\n"] || !got["another\n"] {
		t.Fatalf("left: %v", got)
	}
}

// Codex R4-H8, the staging directory's place. A file is where the staging
// directory goes, on a file system with no rename that replaces nothing;
// it is kept under the kept directory. Somebody makes a file at the very
// name it is kept as, right before it is moved there: neither is lost.
func TestR4CodexH8WhatIsKeptReplacesNothing(t *testing.T) {
	t.Parallel()
	var dir string
	hit := false
	tr, dir, _ := r4Tree(t, func(step, p string) error {
		switch step {
		case "rename":
			return errNoSwap
		case "aside":
			if !hit {
				hit = true
				if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(p)), []byte("somebody's\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
		return nil
	})
	if err := os.WriteFile(filepath.Join(dir, tmpDir), []byte("left\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = tr.sweep()
	if !hit {
		t.Fatal("no boundary before the move to the kept directory was passed")
	}
	got := r4Contents(t, dir)
	if !got["left\n"] || !got["somebody's\n"] {
		t.Fatalf("left: %v", got)
	}
}
