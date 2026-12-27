//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Codex R9-M1: two saves by a rename, as editors make them, that fell
// outside the instant of the Worker's move at their path and ended marked
// all the same; and what a mark covers (Codex R9-H1, R9-H2).

// A: a revision removes a.md and b.md. The Worker stops right after its
// move of a.md: it had not come to b.md. While it is down b.md is saved.
// At the next start the save is an ordinary change: nothing is marked, and
// in the owner's own scope it is published.
func TestR9ASaveWhileTheWorkerWasDownAtAPathItHadNotComeToIsOrdinary(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			sc := e.personal
			if kind == "shared" {
				sc = e.shared
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"c.md": "c\n"})
			stopped := e.stopAt(func(step, p string) error {
				if step == justMoved && p == "a.md" {
					panic(crash{})
				}
				return nil
			})
			if !stopped {
				t.Fatal("the Worker did not stop after its move of a.md: the test does not run what it names")
			}
			e.holds(kind+"/b.md", "b1\n")
			saveByRename(t, e.path(kind+"/b.md"), "mine\n")
			// A head that leaves b.md as it was.
			e.plane.publish(sc, map[string]string{"b.md": "b1\n", "c.md": "c\n"})
			e.restart()
			e.someLooks(5)
			e.holds(kind+"/b.md", "mine\n")
			if u := e.unsure(sc); len(u) != 0 {
				t.Fatalf("marked %v: the Worker had not come to b.md when it stopped", u)
			}
			if got := e.keptOf(kind); len(got) != 0 {
				t.Fatalf("kept %+v: the save never left its path", got)
			}
			if kind == "personal" {
				e.publishedLast("b.md", "mine\n")
			}
		})
	}
}

// B: the name the Worker chose in its staging directory for the file it
// takes out of a.md is taken (by something that is not the Worker's). The
// move fails, another name is recorded, durably, and during that write
// a.md is saved. The Worker looks at the path again before the second
// attempt: the save stays where it is, and nothing is marked.
func TestR9TheLastLookIsMadeBeforeEveryAttemptOfARemoval(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b1\n"})
	attempts, occupied, saved := 0, false, false
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "rename" && p == "a.md":
			if attempts++; attempts == 1 {
				// Every name the Worker may have chosen for this move.
				for n := range 4 {
					name := e.path(fmt.Sprintf("personal/%s/held-0-%d", tmpDir, n))
					if _, err := os.Lstat(name); os.IsNotExist(err) {
						if err := os.WriteFile(name, []byte("somebody's\n"), 0o644); err != nil {
							t.Fatal(err)
						}
						occupied = true
					}
				}
			}
		case step == "journal" && p == "a.md" && occupied && !saved:
			saved = true
			saveByRename(t, e.path("personal/a.md"), "mine\n")
		}
		return nil
	}
	_ = e.once()
	if !occupied || !saved {
		t.Fatalf("occupied %v, saved %v (%d attempts): the test does not run what it names", occupied, saved, attempts)
	}
	e.holds("personal/a.md", "mine\n")
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("marked %v: the save was made before the Worker's last look of that attempt", u)
	}
	e.syncer.fault = nil
	e.someLooks(4)
	e.holds("personal/a.md", "mine\n")
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("after four more looks: marked %v", u)
	}
	if got := holdsUnder(t, e.path("personal"), "somebody's\n"); len(got) == 0 {
		t.Errorf("what took the name in the staging directory was deleted")
	}
}

// What a mark covers. a.md is marked and holds a directory with a file
// (somebody put the directory where the Worker's staged file was: the
// second path of Codex R9-H1). Nothing below it is published, no revision
// puts a file below it, and the commands leave the directory as it is:
// --theirs does not remove it, a path below it is not resolved by itself.
// Neither is --mine taken for a directory. Moved away, the path is resolved
// after the next look; moved back, what is in it is an ordinary change, and is
// published.
func TestR9AMarkCoversWhatIsBelowThePath(t *testing.T) {
	t.Parallel()
	e, _, _ := atFirstOwn(t, map[string]string{"top.md": "t\n"}, map[string]string{"top.md": "t\n", "a.md": "A\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "rename" && p == "a.md" && !hit {
			for _, name := range e.stagedHolding("personal", "A\n") {
				if err := os.Rename(name, name+".x"); err != nil {
					t.Fatal(err)
				}
				if err := os.Mkdir(name, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(name, "child.md"), []byte("foreign\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				hit = true
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("nothing was substituted: the test does not run what it names")
	}
	e.syncer.fault = nil
	e.someLooks(3)
	e.waits(e.personal, "a.md")
	e.holds("personal/a.md/child.md", "foreign\n")
	// A revision with files below the marked path: none is put there.
	e.plane.publish(e.personal, map[string]string{"top.md": "t2\n", "a.md/other.md": "o\n"})
	e.someLooks(4)
	e.holds("personal/a.md/child.md", "foreign\n")
	if _, err := os.Lstat(e.path("personal/a.md/other.md")); err == nil {
		t.Errorf("a file of the revision was put below a path that waits")
	}
	e.nonePublishedUnder("a.md/")
	ctx := context.Background()
	if err := Resolve(ctx, e.stateDir, "a.md/child.md", false); err == nil || !strings.Contains(err.Error(), "below a path that waits") {
		t.Errorf("--theirs of a path below the marked one: %v", err)
	}
	if err := Resolve(ctx, e.stateDir, "a.md/child.md", true); err == nil || !strings.Contains(err.Error(), "below a path that waits") {
		t.Errorf("--mine of a path below the marked one: %v", err)
	}
	if err := Resolve(ctx, e.stateDir, "a.md", false); err == nil {
		t.Errorf("--theirs of the marked path was made, and a directory with a file stands there")
	}
	e.holds("personal/a.md/child.md", "foreign\n")
	e.waits(e.personal, "a.md")
	// The user's word.
	if err := Resolve(ctx, e.stateDir, "a.md", true); err != nil {
		t.Fatal(err)
	}
	e.someLooks(6)
	if u := e.unsure(e.personal); len(u) != 0 {
		t.Fatalf("after --mine: marked %v", u)
	}
	e.holds("personal/a.md/child.md", "foreign\n")
	found := false
	for i := range e.plane.published {
		found = found || e.plane.sentFiles(t, i)["a.md/child.md"] == "foreign\n"
	}
	if !found {
		t.Errorf("after --mine what is below the path is the user's, and it was not published: %d publications, conflicts %+v, last %+v", len(e.plane.published), e.ledger(e.personal).Conflicts, e.last(e.personal))
	}
	// And the revision's file is put there now.
	e.holds("personal/a.md/other.md", "o\n")
}
