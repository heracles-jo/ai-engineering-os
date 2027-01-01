//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"testing"
)

// unreadConflict makes a.md a conflict whose file nobody may read: removed
// here while the other PC changed it, then made again here.
func unreadConflict(t *testing.T) *env {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "z.md": "z\n"})
	e.looks(2)
	e.remove("personal/a.md")
	e.plane.publish(e.personal, map[string]string{"a.md": "X\n", "z.md": "z\n"})
	e.looks(1)
	e.write("personal/a.md", "new\n")
	if err := os.Chmod(e.path("personal/a.md"), 0); err != nil {
		t.Fatal(err)
	}
	return e
}

// Codex R16-H1: while the file of a conflict cannot be read, the other side is
// what the applied revision has all the same (ADR-016 decision 7), and the
// status says that this side is not known. The report names the conflict with
// what was read last, as long as its contract takes that: the two differ. Else
// it counts the path as not sent.
func TestR21AnUnreadConflictHasTheOtherSideOfNow(t *testing.T) {
	t.Parallel()
	for next, said := range map[string]int{"Y\n": 1, "": 0} {
		t.Run("then "+quote(next), func(t *testing.T) {
			t.Parallel()
			e := unreadConflict(t)
			files, theirs := map[string]string{"z.md": "z\n"}, absent
			if next != "" {
				files["a.md"], theirs = next, sha256Hex([]byte(next))
			}
			e.plane.publish(e.personal, files)
			e.looks(2)
			base := sha256Hex([]byte("A\n"))
			l := e.ledger(e.personal)
			if want := map[string]conflict{"a.md": {Base: base, Theirs: theirs}}; !reflect.DeepEqual(l.Conflicts, want) || l.Why["a.md"] != reason(whyUnsafe) {
				t.Errorf("the record says %v, %v; want %v", l.Conflicts, l.Why, want)
			}
			if r := e.last(e.personal); len(r.Conflicts) != said || r.Unsynced != 1 || said == 1 && r.Conflicts[0].Theirs != theirs {
				t.Errorf("reported %+v", r)
			}
			if err := os.Chmod(e.path("personal/a.md"), 0o644); err != nil {
				t.Fatal(err)
			}
			e.looks(2)
			l = e.ledger(e.personal)
			if want := map[string]conflict{"a.md": {Base: base, Mine: sha256Hex([]byte("new\n")), Theirs: theirs}}; !reflect.DeepEqual(l.Conflicts, want) || len(l.Why) != 0 {
				t.Errorf("once it is read the record says %v, %v; want %v", l.Conflicts, l.Why, want)
			}
			if r := e.last(e.personal); len(r.Conflicts) != 1 || r.Unsynced != 0 {
				t.Errorf("then reported %+v", r)
			}
			e.nothingPublished()
		})
	}
}

// The record of a revision says what that revision has, also of a conflict the
// plan could not judge, and before any look comes to it: the look that follows
// can fail on another file, or be stopped, and 'config status' and 'config
// resolve' go by the record (Codex R16-H1 in round 17: it said that the other
// PC has a file, and --theirs removed the one here).
func TestR22ARevisionIsRecordedWithTheOtherSideOfItsConflicts(t *testing.T) {
	t.Parallel()
	for next, theirs := range map[string]string{"Y\n": sha256Hex([]byte("Y\n")), "": absent} {
		for _, stop := range []bool{false, true} {
			t.Run(fmt.Sprintf("then %s, stopped %v", quote(next), stop), func(t *testing.T) {
				t.Parallel()
				if os.Geteuid() == 0 {
					t.Skip("as root every file can be read")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base := map[string]string{"a.md": "A\n", "b.md": "B\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.write("personal/a.md", "mine\n")
				e.plane.publish(e.personal, with(base, "a.md", "X\n"))
				e.looks(1)
				e.conflicting(e.personal, "a.md")
				if err := os.Chmod(e.path("personal/a.md"), 0); err != nil {
					t.Fatal(err)
				}
				e.write("personal/b.md", "read by the look, to be sent\n")
				files := map[string]string{"b.md": "B\n", "c.md": "c\n"}
				if next != "" {
					files["a.md"] = next
				}
				two, hit := e.plane.publish(e.personal, files), false
				func() {
					defer func() {
						if r := recover(); r != nil && r != (crash{}) {
							panic(r)
						}
					}()
					e.syncer.fault = func(step, p string) error {
						if step != "read" || p != "b.md" || e.ledger(e.personal).RevisionID != two.ID {
							return nil
						}
						if hit = true; stop {
							panic(crash{})
						}
						return errors.New("the disk said no")
					}
					_ = e.once()
				}()
				if e.syncer.fault = nil; !hit {
					t.Fatal("no look failed after the revision was recorded: the test does not run what it names")
				}
				if c := e.ledger(e.personal).Conflicts["a.md"]; c.Theirs != theirs || c.Mine != sha256Hex([]byte("mine\n")) {
					t.Errorf("the record says %+v; the revision has %q", c, theirs)
				}
				scopes, err := ReadStatus(e.stateDir)
				if err != nil || len(scopes) != 1 || len(scopes[0].Conflicts) != 1 || scopes[0].Conflicts[0].Theirs != theirs {
					t.Errorf("the status says %+v, %v", scopes, err)
				}
				if err := os.Chmod(e.path("personal/a.md"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := Resolve(context.Background(), e.stateDir, "a.md", false); err != nil {
					t.Fatal(err)
				}
				if next != "" {
					e.holds("personal/a.md", next)
				} else if _, err := os.Lstat(e.path("personal/a.md")); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("the other side is that there is no file; here: %v", err)
				} else if got := asideWith(t, e.path("personal"), "mine\n"); len(got) != 1 {
					t.Errorf("what the command removed is at %v", got)
				}
			})
		}
	}
}
