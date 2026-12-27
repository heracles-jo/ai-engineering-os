//go:build darwin || linux

package configsync

import (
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
			if want := map[string]conflict{"a.md": {Base: base, Theirs: theirs}}; !reflect.DeepEqual(l.Conflicts, want) || l.Why["a.md"] != whyUnsafe {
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
