//go:build darwin || linux

package configsync

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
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
