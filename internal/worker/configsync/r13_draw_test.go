//go:build darwin || linux

package configsync

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Codex R13-H1: the application of a new file is undone after a stop, and
// the Worker stops again right before it takes the file back, with that
// move on the record. While it is down the file is touched with an early
// time (which on macOS is its time of making then), or is made anew under
// its number, or nothing says when it was made any more. It may be the
// Worker's or the user's: it stays and is marked. It is not published as
// the user's, which half a revision would be.
func TestR13AFileToBeTakenBackThatMayBeAnotherIsMarked(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, how := range []string{"left as it is", "touched", "made anew", "no time told"} {
			t.Run(kind+", "+how, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				first := map[string]string{"k.md": "K\n"}
				e.plane.publish(sc, first)
				e.looks(2)
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "k.md": "K\n"})
				if !e.crashAt("record", "") {
					t.Fatal("no stop before the revision was recorded")
				}
				e.restart()
				if !e.crashAt("rename", "a.md") {
					t.Fatal("no stop right before the file is taken back")
				}
				a := e.path(kind + "/a.md")
				was, err := bornNamed(a)
				if err != nil {
					t.Fatalf("the file is not there: %v", err)
				}
				switch how {
				case "touched":
					if err := os.Chtimes(a, time.Unix(1234, 0), time.Unix(1234, 0)); err != nil {
						t.Fatal(err)
					}
				case "made anew":
					id := trueID(t, a)
					if err := os.Rename(a, filepath.Join(t.TempDir(), "old")); err != nil {
						t.Fatal(err)
					}
					time.Sleep(20 * time.Millisecond)
					if err := os.WriteFile(a, []byte("A\n"), 0o644); err != nil {
						t.Fatal(err)
					}
					readAs(t, a, id)
				}
				now, err := bornNamed(a)
				if err != nil {
					t.Fatal(err)
				}
				if how == "no time told" {
					e.untold(kind, a)
					now = ""
				}
				e.plane.publish(sc, first)
				e.restart()
				e.syncer.fault = nil
				e.someLooks(8)
				if n := len(e.plane.published); n != 0 {
					t.Errorf("published %v", e.plane.sentFiles(t, 0))
				}
				if e.journalLeft(sc) {
					t.Error("the journal is left")
				}
				// (On Linux no program sets the time of making: the file
				// touched there is the Worker's as ever, and is taken back.)
				marked, held := 0, ""
				if now != was {
					marked, held = 1, "A\n"
				}
				if u := e.unsure(sc); len(u) != marked || marked == 1 && u[0] != "a.md" {
					t.Errorf("marked %v, want %d", u, marked)
				}
				if got := fileHoldsOrNone(e.path(kind), "a.md"); got != held {
					t.Errorf("a.md holds %q, want %q", got, held)
				}
				e.holds(kind+"/k.md", "K\n")
			})
		}
	}
}
