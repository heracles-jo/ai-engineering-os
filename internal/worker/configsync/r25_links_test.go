//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

// Two paths of the revision may be one file here (a hard link the user made). A
// revision that changes or removes one of them, or both, is applied, in either scope,
// as where they are two files: moving one name changes the file under the other, and
// that is no change the user made meanwhile.
func TestR25ARevisionOfTwoNamesOfOneFileIsApplied(t *testing.T) {
	t.Parallel()
	first := map[string]string{"a.md": "S\n", "b.md": "S\n", "c.md": "S\n", "d.md": "D\n", "zz/a.md": "a\n"}
	for name, next := range map[string]map[string]string{
		"all changed":          {"a.md": "A2\n", "b.md": "B2\n", "c.md": "C2\n", "d.md": "D2\n", "zz/a.md": "a\n"},
		"all removed":          {"zz/a.md": "a\n"},
		"one changed":          {"a.md": "S\n", "b.md": "B2\n", "c.md": "S\n", "d.md": "D\n", "zz/a.md": "a\n"},
		"one of each":          {"a.md": "A2\n", "c.md": "S\n", "d.md": "D\n", "zz/a.md": "a\n"},
		"changed to the other": {"a.md": "D\n", "b.md": "D\n", "c.md": "D\n", "d.md": "S\n", "zz/a.md": "a\n"},
	} {
		for _, kind := range []string{"personal", "shared"} {
			for _, undone := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, %s, undone first %v", name, kind, undone), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.scopeOf(kind)
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, first)
					e.looks(2)
					for _, p := range []string{"b.md", "c.md"} {
						if err := errors.Join(os.Remove(e.path(kind+"/"+p)), os.Link(e.path(kind+"/a.md"), e.path(kind+"/"+p))); err != nil {
							t.Fatal(err)
						}
					}
					e.looks(2)
					e.plane.publish(sc, next)
					if undone {
						end := e.failing(kind)
						e.plane.publish(sc, with(next, "zz/new.md", "n\n"))
						_ = e.once()
						end()
						e.someLooks(2)
						e.plane.publish(sc, next)
					}
					e.someLooks(2)
					want := map[string]string{}
					for p, text := range next {
						want[kind+"/"+p] = text
					}
					e.wantFilesButKept(want)
					if n := len(e.plane.published); n != 0 || len(e.unsure(sc)) != 0 || e.journalLeft(sc) {
						t.Errorf("%d revisions, marked %v, a journal %v", n, e.unsure(sc), e.journalLeft(sc))
					}
				})
			}
		}
	}
}
