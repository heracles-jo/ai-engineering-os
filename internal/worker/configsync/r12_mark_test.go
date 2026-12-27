//go:build darwin || linux

package configsync

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// Codex R12-H2: a directory of the user's stands at the name of the mark
// of the owner's own directory. It is not moved: the scope is refused, with
// nothing written in the directory or in what is stored of it, whatever
// the record is. The status, the commands and the log say it; the other
// scope is followed. Renamed by the user, the scope is followed at the
// next look, without a start.
func TestR12ADirectoryAtTheNameOfTheMarkRefusesTheScope(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"the first look", "a record of main's", "a record of this build"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
			e.plane.publish(e.shared, map[string]string{"s.md": "S\n"})
			if what != "the first look" {
				e.looks(2)
				e.remove("personal/" + markFile)
				if what == "a record of main's" {
					e.editRecord(e.personal, func(m map[string]any) { m["version"] = 2 })
				}
				e.plane.publish(e.personal, map[string]string{"a.md": "A2\n"})
				e.plane.publish(e.shared, map[string]string{"s.md": "S2\n"})
			}
			e.write("personal/"+markFile+"/user.md", "the user's\n")
			state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
			was, record, published := everything(t, e.path("personal")), map[string]string{}, len(e.plane.published)
			if what != "the first look" {
				record = everything(t, state)
			}
			e.restart()
			sink := &logSink{}
			e.syncer.log = slog.New(sink)
			for i := range 3 {
				if err := e.once(); err != nil {
					t.Fatalf("look %d failed: %v (a refused scope is no failure of the look)", i, err)
				}
			}
			if diff := sameEverything(was, everything(t, e.path("personal"))); diff != "" {
				t.Fatalf("the refused directory changed: %s", diff)
			}
			if what != "the first look" {
				if diff := sameEverything(record, everything(t, state)); diff != "" {
					t.Fatalf("what is stored of the refused scope changed: %s", diff)
				}
			} else if _, err := os.Lstat(filepath.Join(state, ledgerFile)); err == nil {
				t.Fatal("a record was written of a scope that is refused")
			}
			if n := len(e.plane.published); n != published {
				t.Fatalf("%d publications from a refused scope", n-published)
			}
			if want := map[bool]string{true: "S\n", false: "S2\n"}[what == "the first look"]; fileHolds(t, e.path("shared/s.md")) != want {
				t.Fatal("the other scope is not followed")
			}
			if got, want := sink.refusals(), "WARN scope="+e.personal.ID+" dir=personal code=scope.mark_is_directory journalLeft=false stagingLeft=false"; len(got) != 1 || got[0] != want {
				t.Fatalf("logged %q; want once %q", got, want)
			}
			const text = " is not synced (scope.mark_is_directory): a directory stands there at the name .aeos-dir, which the Worker's mark of the directory needs. The Worker does not move a directory of yours, so it does nothing in this directory: nothing is applied, published or removed, and everything in it is left as it is. To sync it, rename that directory; the Worker goes on at its next look."
			st := e.asked(e.personal)
			if st.Unsupported == nil || st.Unsupported.Error() != e.path("personal")+text {
				t.Fatalf("the status says: %+v", st.Unsupported)
			}
			if what == "a record of this build" {
				if _, err := Diff(t.Context(), e.stateDir, "a.md"); err == nil || err.Error() != e.path("personal")+text {
					t.Fatalf("a command says: %v", err)
				}
			}

			if err := os.Rename(e.path("personal/"+markFile), e.path("personal/mine")); err != nil {
				t.Fatal(err)
			}
			e.someLooks(3)
			if st := e.asked(e.personal); st.Unsupported != nil {
				t.Fatalf("still refused after the directory was renamed: %+v", st.Unsupported)
			}
			e.holds("personal/mine/user.md", "the user's\n")
			if want := map[bool]string{true: "A\n", false: "A2\n"}[what == "the first look"]; fileHolds(t, e.path("personal/a.md")) != want {
				t.Fatal("the scope is not followed after the directory was renamed")
			}
		})
	}
}

// A directory put at the name of the mark after the look asked for one: the
// Worker looks once more right before it would move what stands there, and
// moves no directory it sees (Claude L13-3).
func TestR13TheMarkIsNotSetOverADirectory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	ino := putDirAt(t, filepath.Join(dir, markFile), "the user's\n")
	moved := false
	tr := tree{root: root, unsynced: true, fault: func(step, _ string) error {
		moved = moved || step == "rename"
		return nil
	}}
	if err := tr.setMark("00000000000000000000000000000000"); err == nil {
		t.Error("the mark was set")
	}
	if moved {
		t.Error("the directory was moved")
	}
	if got := dirIno(t, filepath.Join(dir, markFile)); got != ino {
		t.Errorf("another directory is at the name (inode %d, was %d)", got, ino)
	}
	if _, err := os.Lstat(filepath.Join(dir, asideDir)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a kept directory was made: %v", err)
	}
}

// Codex R9-H2, the name of the mark: what stands there is moved aside, and
// in the instant before the move a directory of the user's took its place.
// It goes back to its name, once, replacing nothing, and the scope is
// refused as wherever a directory stands there. Where the name is taken
// again in that instant the directory stays in the kept directory, whole.
func TestR13ADirectoryPutAtTheNameOfTheMarkInTheInstantGoesBack(t *testing.T) {
	t.Parallel()
	for _, again := range []string{"", "a file", "a directory"} {
		name := "its name is free"
		if again != "" {
			name = again + " took its name"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
			e.looks(2)
			mark := e.path("personal/" + markFile)
			if err := os.WriteFile(mark, []byte("another\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			e.restart()
			logs := &lockedBuffer{}
			e.syncer.log = slog.New(slog.NewTextHandler(logs, nil))
			ino, back := uint64(0), false
			e.syncer.fault = func(step, p string) error {
				switch {
				case step == "rename" && ino == 0 && strings.HasPrefix(p, asideDir+"/") && path.Base(p) == markFile:
					ino = putDirAt(t, mark, "mine\n")
				case step == "rename" && p == markFile && !back:
					back = true
					if again == "a file" {
						e.write("personal/"+markFile, "later\n")
					} else if again == "a directory" {
						e.write("personal/"+markFile+"/later.md", "later\n")
					}
				}
				return nil
			}
			if err := e.once(); err == nil {
				t.Error("the look did not fail")
			}
			if ino == 0 {
				t.Fatal("the name was not come to: the test does not run what it names")
			}
			e.syncer.fault = nil
			e.someLooks(3)
			kept, err := filepath.Glob(e.path("personal/" + asideDir + "/*/" + markFile))
			if err != nil {
				t.Fatal(err)
			}
			inKept := 0
			for _, k := range kept {
				if dirIno(t, k) == ino {
					inKept++
				}
			}
			if got := holdsUnder(t, e.path("personal"), "mine\n"); len(got) != 1 {
				t.Errorf("what the directory holds is at %v, want once", got)
			}
			// The log is all that says of the directory that stays there;
			// the file that took the name is kept, and counted, later.
			if got, want := logs.count("are kept in "+asideDir), map[string]int{"a file": 2, "a directory": 1}[again]; got != want {
				t.Errorf("the log says %d times that something is kept, want %d", got, want)
			}
			st := e.asked(e.personal)
			refused := st.Unsupported != nil && st.Unsupported.Code == MarkIsDirectory
			if again == "" {
				if got := dirIno(t, mark); got != ino || inKept != 0 {
					t.Errorf("the directory is not at its name (inode %d, was %d; kept %d)", got, ino, inKept)
				}
			} else if inKept != 1 {
				t.Errorf("the directory is not in the kept directory: %v", kept)
			}
			if refused != (again != "a file") {
				t.Errorf("refused %v: %+v", refused, st.Unsupported)
			}
			if again != "" {
				if got := holdsUnder(t, e.path("personal"), "later\n"); len(got) != 1 {
					t.Errorf("what took the name is at %v, want once", got)
				}
			}
			e.nothingPublished()
		})
	}
}

// A directory took the name of the mark while an application waits to be
// taken up (Codex R12-M1). The status does not promise that renaming it is
// enough: the application goes on under the mark it was begun with, and
// under no other. With that mark back it does.
func TestR13WhatTheStatusSaysOfADirectoryAtTheMarkWithAnApplicationLeft(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n"})
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"a.md": "A2\n", "b.md": "B2\n"})
	if !e.crashAt("record", "") {
		t.Fatal("no stop before the revision was recorded")
	}
	mark := e.path("personal/" + markFile)
	former, err := os.ReadFile(mark)
	if err != nil {
		t.Fatal(err)
	}
	e.remove("personal/" + markFile)
	e.write("personal/"+markFile+"/user.md", "mine\n")
	e.restart()
	e.syncer.fault = nil
	e.someLooks(2)
	st := e.asked(e.personal)
	if st.Unsupported == nil || !st.Unsupported.Journal {
		t.Fatalf("the test does not run what it names: %+v", st.Unsupported)
	}
	if said := st.Unsupported.Error(); strings.Contains(said, "goes on at its next look") || !strings.Contains(said, "the mark it was begun under") || !strings.Contains(said, wayOut) {
		t.Errorf("the status says: %s", said)
	}
	// The directory renamed, and nothing else.
	if err := os.Rename(mark, e.path("personal/mine")); err != nil {
		t.Fatal(err)
	}
	e.someLooks(2)
	if !e.journalLeft(e.personal) {
		t.Fatal("the application was taken up without its mark")
	}
	// The former mark back, as the journal names it.
	if err := os.WriteFile(mark, former, 0o644); err != nil {
		t.Fatal(err)
	}
	e.restart()
	e.someLooks(4)
	e.holds("personal/a.md", "A2\n")
	if e.journalLeft(e.personal) {
		t.Error("the journal is left with its mark back")
	}
}
