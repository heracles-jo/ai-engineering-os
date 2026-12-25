//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"testing"
)

// Codex R5-H8 (TestZZRealMine, TestZZDeleteMine): a file of the revision
// is not yet in the directory the record was bound to anew (the record
// says so: Unplaced). The Worker puts it there, and right after it is
// moved the user saves another file at the path, or removes it: the path
// waits for the user. 'config resolve --personal --mine' says the path is
// the user's as it is now. The looks after must take it so: the save is
// published, the removal is published as a removal, and nothing of the
// revision comes back at the path. (At a47726a the save came back as a
// conflict, and the removed file was written again.)
func TestR6S5MineIsTheUsersAsItIsNow(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		user func(e *env)
		want string // what the next revision has at a.md, "" for none
	}{
		"a save": {func(e *env) { saveByRename(e.t, e.path("personal/a.md"), "the user's\n") }, "the user's\n"},
		"a removal": {func(e *env) {
			if err := os.Remove(e.path("personal/a.md")); err != nil {
				e.t.Fatal(err)
			}
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "b\n"})
			e.looks(2)
			// Bound anew: the directory is not the one of the record, and
			// the files of the revision are still to be written there.
			if err := os.RemoveAll(e.path("personal")); err != nil {
				t.Fatal(err)
			}
			hit := false
			e.syncer.fault = func(step, p string) error {
				if step == justMoved && p == "a.md" && !hit {
					hit = true
					c.user(e)
				}
				return nil
			}
			for look := 0; look < 4 && !hit; look++ {
				_ = e.once()
			}
			e.syncer.fault = nil
			if !hit {
				t.Fatal("the Worker put nothing at a.md")
			}
			e.waits(e.personal, "a.md")
			if !e.ledger(e.personal).Unplaced["a.md"] {
				t.Fatal("a.md is not still to be written in the record: the test does not come to what it asks about")
			}
			if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", true); err != nil {
				t.Fatal(err)
			}
			published := len(e.plane.published)
			e.someLooks(4)
			if l := e.ledger(e.personal); len(l.Conflicts) != 0 || l.waits("a.md") || l.Unplaced["a.md"] {
				t.Fatalf("after --mine: conflicts %v, uncertain %v, still to be written %v", l.Conflicts, l.Uncertain, l.Unplaced)
			}
			got := e.sentAt(published, "a.md")
			if len(got) == 0 || got[len(got)-1] != c.want {
				t.Fatalf("published at a.md after --mine: %q, want %q last", got, c.want)
			}
			if c.want == "" {
				if _, err := os.Lstat(e.path("personal/a.md")); !os.IsNotExist(err) {
					t.Fatalf("the file the user removed is there again: %v", err)
				}
			} else {
				e.holds("personal/a.md", c.want)
			}
		})
	}
}
