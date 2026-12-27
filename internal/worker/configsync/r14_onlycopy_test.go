//go:build darwin || linux

package configsync

import (
	"os"
	"path/filepath"
	"testing"
)

// Codex R14-H3: a file changed here and not yet published is joined with
// what a revision changed in it, and the application does not end as it was
// meant: right after the exchange another program puts its own file over
// the name the user's came out at. The path holds that file and is marked,
// and the user's edit was nowhere any more: the copy the Worker had written
// down to undo the merge with went with the journal. It is kept now, once,
// also over a stop. Where the application is undone and the edit stands at
// its path again, or its user saved it there again, nothing is kept.
func TestR14TheOnlyCopyOfAnEditIsNotDropped(t *testing.T) {
	t.Parallel()
	text := func(first, last string) string { return first + "\n2\n3\n4\n5\n6\n" + last + "\n" }
	mine := text("1", "SEVEN")
	for _, c := range []struct {
		name          string
		foreign, stop bool
		again         string // a second stop, at this step of the ending
		saved         bool   // while it is stopped the user saves the edit at its path again
	}{
		{"another file over the name", true, false, "", false},
		{"and a stop right after it", true, true, "", false},
		{"and a stop while that is ended", true, true, "note", false},
		{"and a stop once the path is marked", true, true, "marked", false},
		{"and the edit saved again", true, true, "", true},
		{"undone, nothing in the way", false, true, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"m.md": text("1", "7")})
			e.looks(2)
			e.write("personal/m.md", mine)
			e.plane.publish(e.personal, map[string]string{"m.md": text("ONE", "7")})
			came := false
			stopped := e.stopAt(func(step, p string) error {
				if step != "after" || p != "m.md" || came {
					return nil
				}
				came = true
				if c.foreign {
					x := filepath.Join(t.TempDir(), "x")
					if err := os.WriteFile(x, []byte("x"), 0o644); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(x, e.path("personal/"+tmpDir+"/0")); err != nil {
						t.Fatal(err)
					}
				}
				if c.stop {
					panic(crash{})
				}
				return nil
			})
			if !came || stopped != c.stop {
				t.Fatalf("the merge was not put in place (%v) or not stopped (%v)", came, stopped)
			}
			if c.saved {
				e.write("personal/m.md", mine)
			}
			if c.stop {
				e.restart()
			}
			if c.again != "" {
				if !e.stopAt(func(step, _ string) error {
					if step == c.again {
						panic(crash{})
					}
					return nil
				}) {
					t.Fatalf("no second stop at %s", c.again)
				}
				e.restart()
			}
			e.syncer.fault = nil
			e.plane.scopes = nil
			e.someLooks(1)
			e.plane.scopes = []*Scope{e.personal}
			e.someLooks(3)
			copies := 0
			for _, k := range e.keptOf("personal") {
				if k.content == mine {
					copies++
				}
			}
			marked := len(e.unsure(e.personal)) == 1
			if got := fileHoldsOrNone(e.path("personal"), "m.md"); c.saved && got != mine {
				t.Errorf("the path holds %q", got)
			}
			if marked != c.foreign {
				t.Errorf("marked: %v", e.unsure(e.personal))
			}
			if c.foreign && !c.saved && copies != 1 {
				t.Errorf("the edit is kept %d times: %v; the path holds %q", copies, e.keptOf("personal"), fileHoldsOrNone(e.path("personal"), "m.md"))
			}
			if (!c.foreign || c.saved) && copies != 0 {
				t.Errorf("kept though it is at its path: %v", e.keptOf("personal"))
			}
		})
	}
}

// A write into the file that is about to be deleted is kept, as the path the
// file is of: under the name the Worker gives it for the deletion nobody
// would find it.
func TestR14WhatWasWrittenIntoAFileToBeDeletedIsKeptAsItsPath(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"d/a.md": "A\n"})
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"d/a.md": "B\n"})
	wrote := false
	e.syncer.fault = func(step, p string) error {
		if step == "unlink" && !wrote {
			wrote = true
			return os.WriteFile(e.path("personal/"+tmpDir+"/"+p), []byte("late\n"), 0o644)
		}
		return nil
	}
	e.mustOnce()
	if got := e.keptOf("personal"); !wrote || len(got) != 1 || got[0].path != "d/a.md" || got[0].content != "late\n" {
		t.Errorf("wrote %v, kept %v", wrote, got)
	}
}
