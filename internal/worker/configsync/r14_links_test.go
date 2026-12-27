//go:build darwin || linux

package configsync

import (
	"maps"
	"os"
	"testing"
)

// Codex R14-H2: the Worker stopped right before it takes a file out of its
// path, that move on the record, and the very same file has a second name
// at the end of the move when it starts again (a hard link). The name in
// the staging directory is no proof that the path was emptied: the path is
// looked at too, and it still holds the file. The move was not made, and is
// made then: the half of a revision is not left at the path, to be
// published, and a removal is not taken for done.
func TestR14TwoNamesOfOneFileAreNoProofThatThePathWasEmptied(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, move := range []string{"a file taken back", "a removal", "a removal, then undone"} {
			t.Run(kind+", "+move, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				with := map[string]string{"a.md": "A\n", "k.md": "K\n"}
				without := map[string]string{"k.md": "K\n"}
				first, next := without, with
				if move != "a file taken back" {
					first, next = with, without
				}
				e.plane.publish(sc, first)
				e.looks(2)
				e.plane.publish(sc, next)
				if move == "a file taken back" {
					if !e.crashAt("record", "") {
						t.Fatal("no stop before the revision was recorded")
					}
					e.restart()
				}
				if !e.crashAt("rename", "a.md") {
					t.Fatal("no stop right before the file is taken out")
				}
				st := e.journalOf(sc).Steps["a.md"]
				if st == nil || st.To == "" {
					t.Fatalf("no name is recorded for the move: %+v", st)
				}
				if err := os.Link(e.path(kind+"/a.md"), e.path(kind+"/"+tmpDir+"/"+st.To)); err != nil {
					t.Fatal(err)
				}
				want := maps.Clone(first)
				if move == "a removal" {
					want = next
				} else {
					e.plane.publish(sc, first)
				}
				e.restart()
				e.syncer.fault = nil
				e.someLooks(8)
				if n := len(e.plane.published); n != 0 {
					t.Errorf("published %v", e.plane.sentFiles(t, 0))
				}
				if e.journalLeft(sc) {
					t.Error("the journal is left")
				}
				if u := e.unsure(sc); len(u) != 0 {
					t.Errorf("marked %v", u)
				}
				got := fileHoldsOrNone(e.path(kind), "a.md")
				held, there := want["a.md"]
				if !there {
					held = ""
				}
				if got != held {
					t.Errorf("a.md holds %q, want %q", got, held)
				}
			})
		}
	}
}
