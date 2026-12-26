//go:build darwin || linux

package configsync

import (
	"fmt"
	"os"
	"testing"
)

// Item 3: the one correction is not made a second time, and not made at
// all where the path or the save changed right before it. A save written
// in place came out of the Worker's exchange (the object the Worker read,
// with other content) and is to go back; the record of that move is
// written, and right then
//
//   - the user saves the file again, by a rename: the Worker's last look
//     finds another object at the path and moves nothing. The later save
//     is at its path and stays; the earlier one is kept, and since it is
//     not proven a save (it may have been written through its name in the
//     staging directory: Codex R9-H1), the path is marked for it;
//   - the save is gone from the staging directory (nothing the user does
//     removes it there): the exchange fails, the path is as the Worker
//     left it, and nobody can tell what became of the save. The path
//     waits for the user, and the Worker's own file there is not taken
//     for a change of this PC.
func TestD29ACorrectionThatCannotBeMadeIsNotMadeAgain(t *testing.T) {
	t.Parallel()
	const first, second = "the first save\n", "the second save\n"
	for _, c := range []struct {
		name   string
		act    func(e *env)
		holds  string
		kept   string
		marked string
	}{
		{"saved again before the correction", func(e *env) { saveByRename(e.t, e.path("personal/a.md"), second) }, second, "[{a.md " + first + "}]", "[a.md]"},
		{"the save is gone from staging", func(e *env) {
			names := e.stagedHolding("personal", first)
			if len(names) != 1 {
				e.t.Fatalf("the save is at %v in staging", names)
			}
			if err := os.Remove(names[0]); err != nil {
				e.t.Fatal(err)
			}
		}, "B\n", "[]", "[a.md]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e, _, _ := atFirstOwn(t, map[string]string{"a.md": "A\n", "b.md": "b1\n"}, map[string]string{"a.md": "B\n", "b.md": "b2\n"})
			moves, held, acted := 0, false, false
			e.syncer.fault = func(step, p string) error {
				if p != "a.md" {
					return nil
				}
				switch {
				case step == "rename":
					if moves++; moves == 1 {
						writeInPlace(t, e.path("personal/a.md"), first)
					}
				case step == "held":
					held = true
				case step == "journal" && held && !acted:
					// The record of the move that gives the save its
					// place back.
					acted = true
					c.act(e)
				}
				return nil
			}
			_ = e.once()
			if !acted {
				t.Fatal("no correction was recorded: the test does not run what it names")
			}
			check := func(when string) {
				t.Helper()
				if got := fileHolds(t, e.path("personal/a.md")); got != c.holds {
					t.Fatalf("%s: a.md holds %q, want %q", when, got, c.holds)
				}
				if got := fmt.Sprint(e.keptOf("personal")); got != c.kept {
					t.Fatalf("%s: kept %s, want %s", when, got, c.kept)
				}
				if got := fmt.Sprint(e.unsure(e.personal)); got != c.marked {
					t.Fatalf("%s: marked %s, want %s", when, got, c.marked)
				}
			}
			check("after the look")
			if moves > 2 {
				t.Fatalf("%d moves of the path: the correction was made again", moves)
			}
			e.syncer.fault = nil
			e.someLooks(4)
			check("after four more looks")
			e.neverPublished("a.md", "B\n")
			e.neverPublished("a.md", first)
		})
	}
}
