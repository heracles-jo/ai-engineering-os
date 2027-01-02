//go:build darwin || linux

package configsync

import (
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The mark of the directory, or the directory itself, is there and nobody
// may read it: that says nothing of whose directory it is. The scope waits,
// whether a revision comes in meanwhile or the Worker starts again: every
// look ends with an error, the log says the cause, and the directory and the
// record stay as they are. Read again, what was changed here before goes
// out as if nothing had been. (The Worker took the directory for a new one:
// the file removed was written again with nothing said, the edit was a
// conflict with nobody's change, and the new file was held.)
func TestR14AScopeWaitsForWhatNobodyMayRead(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, c := range []struct {
		name, at          string
		incoming, restart bool
	}{
		{"the mark", markFile, false, false},
		{"the mark, and a revision comes in", markFile, true, false},
		{"the mark, and the Worker starts again", markFile, true, true},
		{"the directory", ".", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"})
			e.looks(2)
			e.write("personal/a.md", "mine\n")
			e.remove("personal/b.md")
			e.write("personal/n.md", "new\n")
			want := map[string]string{"a.md": "mine\n", "c.md": "C\n", "n.md": "new\n"}
			at := e.path("personal/" + c.at)
			info, err := os.Stat(at)
			if err != nil {
				t.Fatal(err)
			}
			state := func() map[string]string {
				if err := os.Chmod(at, info.Mode().Perm()); err != nil {
					t.Fatal(err)
				}
				all := everything(t, e.path("personal"))
				maps.Copy(all, everything(t, e.recordsOf(e.personal)))
				return all
			}
			before := state()
			if err := os.Chmod(at, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(at, info.Mode().Perm()) })
			if c.incoming {
				e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C2\n"})
				want["c.md"] = "C2\n"
			}
			if c.restart {
				e.restart()
			}
			sink := &logSink{}
			e.syncer.log = slog.New(sink)
			for range 3 {
				if err := e.once(); err == nil {
					t.Fatal("a look had nothing to say")
				}
			}
			if c.at == markFile {
				for _, cause := range sink.said("a scope was not followed this time", "cause") {
					if cause != "mark.unreadable" {
						t.Errorf("the log names the cause %q", cause)
					}
				}
			}
			if c.at == markFile {
				if st := e.asked(e.personal); !strings.Contains(st.MarkUnread, markFile) || st.Unasked || st.Waiting != "" || st.Unsupported != nil {
					t.Errorf("the status says %+v", st)
				}
				if _, err := Add(t.Context(), e.stateDir, nil, true); !errors.Is(err, errMarkUnread) {
					t.Errorf("a command: %v", err)
				}
			}
			if after := state(); !maps.Equal(after, before) {
				t.Errorf("the directory and the record were\n%q, and are\n%q", before, after)
			}
			e.nothingPublished()
			e.looks(4)
			if n := len(e.plane.published); n == 0 {
				t.Fatalf("nothing was published; the record says %v, conflicts %v", e.ledger(e.personal).Why, e.ledger(e.personal).Conflicts)
			} else if got := e.plane.sentFiles(t, n-1); !maps.Equal(got, want) {
				t.Errorf("published %v, want %v", got, want)
			}
			if l := e.ledger(e.personal); len(l.Conflicts)+len(l.Held)+len(l.Why) != 0 {
				t.Errorf("left: conflicts %v, held %v, %v", l.Conflicts, l.Held, l.Why)
			}
		})
	}
}

// The first start of a Worker in a directory with a mark nobody may read:
// it begins nothing, and moves nothing aside, until the mark can be read.
func TestR14AFirstStartWaitsForAMarkNobodyMayRead(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	mark := e.path("personal/" + markFile)
	e.write("personal/u.md", "mine\n")
	e.write("personal/"+markFile, strings.Repeat("a", 32)+"\n")
	e.write("personal/"+tmpDir+"/x", "left\n")
	if err := os.Chmod(mark, 0); err != nil {
		t.Fatal(err)
	}
	then := time.Unix(1000, 0)
	if err := os.Chtimes(e.path("personal"), then, then); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := e.once(); err == nil {
			t.Fatal("a look had nothing to say")
		}
	}
	// Not even the question to the file system was written there.
	if info, err := os.Stat(e.path("personal")); err != nil || !info.ModTime().Equal(then) {
		t.Errorf("something was written in the directory: %v, %v", info, err)
	}
	if st := e.asked(e.personal); st.MarkUnread == "" {
		t.Errorf("the status says %+v", st)
	}
	if got := names(t, e.path("personal")); len(got) != 2 { // u.md, and x in the staging directory
		t.Errorf("the directory holds %v", got)
	}
	if _, found, err := readLedger(e.recordsOf(e.personal), e.personal.ID); found || err != nil {
		t.Errorf("a record was begun: %v, %v", found, err)
	}
	if err := os.Chmod(mark, 0o600); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	e.nothingPublished()
	if l := e.ledger(e.personal); !l.Held["u.md"] || fileHoldsOrNone(e.path("personal"), "a.md") != "A\n" {
		t.Errorf("held %v, a.md holds %q", l.Held, fileHoldsOrNone(e.path("personal"), "a.md"))
	}
}

// With an application left that did not end: it is taken up once the mark
// can be read, and not before.
func TestR14AnApplicationLeftWaitsForAMarkNobodyMayRead(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	e := applicationLeft(t, func(e *env) *Scope { return e.personal })
	mark := e.path("personal/" + markFile)
	if err := os.Chmod(mark, 0); err != nil {
		t.Fatal(err)
	}
	e.restart()
	before := names(t, e.recordsOf(e.personal))
	for range 2 {
		if err := e.once(); err == nil {
			t.Fatal("a look had nothing to say")
		}
	}
	if after := names(t, e.recordsOf(e.personal)); !e.journalLeft(e.personal) || strings.Join(after, " ") != strings.Join(before, " ") {
		t.Errorf("the records were %v, and are %v", before, after)
	}
	if err := os.Chmod(mark, 0o600); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	if e.journalLeft(e.personal) || fileHoldsOrNone(e.path("personal"), "a.md") != "A2\n" || e.ledger(e.personal).Seq != 2 {
		t.Errorf("journal left %v, a.md holds %q", e.journalLeft(e.personal), fileHoldsOrNone(e.path("personal"), "a.md"))
	}
	e.nothingPublished()
}

// The directory of a scope may no longer be listed while a look is on its
// way in it: that is no empty directory, of which every file was removed.
func TestR14ADirectoryThatCannotBeListedIsNotEmpty(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("A\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	if err := os.Chmod(dir, 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if found, err := (tree{root: root}).scan(); err == nil {
		t.Errorf("found %v and no error", found)
	}
}
