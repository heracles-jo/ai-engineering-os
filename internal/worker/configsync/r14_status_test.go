//go:build darwin || linux

package configsync

import (
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// applicationLeft stops the application of a second revision to sc before it
// is recorded.
func applicationLeft(t *testing.T, sc func(e *env) *Scope) *env {
	t.Helper()
	e := newEnv(t)
	e.plane.scopes = []*Scope{sc(e)}
	e.plane.publish(sc(e), map[string]string{"a.md": "A\n"})
	e.looks(2)
	e.plane.publish(sc(e), map[string]string{"a.md": "A2\n"})
	if !e.crashAt("record", "") {
		t.Fatal("no stop before the revision was recorded")
	}
	e.syncer.fault = nil
	return e
}

// Codex R14-M2: an application did not end, and the status asks whether its
// journal is of the directory given. Whatever of that fails, the status says
// it: at every question of when a thing was made, one after the other, and
// where the journal cannot be read. It said nothing for a question that
// failed after the first ones, and the user saw a scope with nothing left to
// do.
func TestR14TheStatusSaysWhyItCannotTellWhatAnApplicationWaitsFor(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			sc := func(e *env) *Scope {
				if kind == "shared" {
					return e.shared
				}
				return e.personal
			}
			e := applicationLeft(t, sc)
			nth, failed := int64(1), 0
			for ; ; nth++ {
				var asked atomic.Int64
				e.unanswered(kind, func(string) bool { return asked.Add(1) == nth })
				st := e.asked(sc(e))
				bornOther.Delete(e.path(kind))
				if asked.Load() < nth {
					break
				}
				failed++
				if !st.Unasked || !st.UnaskedTime {
					t.Errorf("question %d failed: the status says %+v", nth, st)
				}
			}
			if failed < 2 {
				t.Fatalf("%d questions: the test does not run what it names", failed)
			}
			if st := e.asked(sc(e)); st.Unasked || st.Waiting != leftover {
				t.Errorf("nothing fails: %+v", st)
			}
			log := filepath.Join(e.recordsOf(sc(e)), logFile)
			raw, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			for _, bad := range []string{"no record\n" + string(raw), ""} {
				if bad == "" {
					if err := os.WriteFile(filepath.Join(e.recordsOf(sc(e)), journalFile), []byte("{"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(log, []byte(bad), 0o600); err != nil {
					t.Fatal(err)
				}
				if st := e.asked(sc(e)); !strings.Contains(st.Waiting, wayOut) || strings.Count(st.Waiting, wayOut) != 1 {
					t.Errorf("a journal that cannot be read: the status says %+v", st)
				}
			}
		})
	}
}

// Codex R12-M1 in round 14: a directory has the name of the mark, and the
// application left is of a Worker of before, whose journal this one does not
// take up. To put the former mark back ends nothing then, and the status
// does not say it would.
func TestR14ADirectoryAtTheMarkWithAnApplicationOfAnOlderWorkerLeft(t *testing.T) {
	t.Parallel()
	e := applicationLeft(t, func(e *env) *Scope { return e.personal })
	dir := e.recordsOf(e.personal)
	var j journal
	if _, err := readJSON(filepath.Join(dir, journalFile), &j); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(filepath.Join(dir, journalFile), map[string]any{"Version": 1, "FromCommit": j.FromCommit, "ToCommit": j.ToCommit, "ToRevision": j.ToRevision, "Changes": j.Changes}); err != nil {
		t.Fatal(err)
	}
	mark := e.path("personal/" + markFile)
	e.remove("personal/" + markFile)
	e.write("personal/"+markFile+"/user.md", "mine\n")
	st := e.asked(e.personal)
	if st.Unsupported == nil || !st.Unsupported.Journal {
		t.Fatalf("the test does not run what it names: %+v", st)
	}
	said := st.Unsupported.Error()
	if strings.Contains(said, "put the former mark back") || strings.Contains(said, "goes on at its next look") || strings.Count(said, wayOut) != 1 || !strings.Contains(said, "rename that directory") {
		t.Errorf("the status says: %s", said)
	}
	if err := os.Rename(mark, e.path("personal/mine")); err != nil {
		t.Fatal(err)
	}
	if st := e.asked(e.personal); st.Unsupported != nil || !strings.Contains(st.Waiting, wayOut) {
		t.Errorf("with the directory renamed: %+v", st)
	}
}
