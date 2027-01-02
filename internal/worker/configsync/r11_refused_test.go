//go:build darwin || linux

package configsync

import (
	"path/filepath"
	"testing"
)

// Codex R11-M3: a scope was followed, and the file system of its
// directory does not do any more what the Worker's moves rest on. From
// then on nothing the Worker keeps of the scope changes, the counts of
// what differs included: a look that would write any of it asks first,
// as one that would act in the directory does, and is refused. (A look
// that found nothing to act on counted what differs and wrote the count
// without asking.)
func TestR11NothingStoredOfAScopeChangesOnceItIsRefused(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, what := range []string{"a file is changed", "a file is added", "a file is removed"} {
			t.Run(kind+", "+what, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				sc := e.shared
				if kind == "personal" {
					sc = e.personal
				}
				e.plane.scopes = []*Scope{sc}
				e.plane.publish(sc, map[string]string{"a.md": "A\n", "b.md": "B\n"})
				e.looks(3)
				countsQuestions(t, e.path(kind), func() error { return errNoSwap })
				state := filepath.Join(e.stateDir, ledgerDir, sc.ID)
				was := storedTree(t, state)
				switch what {
				case "a file is changed":
					e.write(kind+"/a.md", "changed here\n")
				case "a file is added":
					e.write(kind+"/new.md", "new\n")
				default:
					e.remove(kind + "/a.md")
				}
				files := everything(t, e.path(kind))
				e.someLooks(3)
				if d := storedDiff(was, storedTree(t, state)); len(d) != 0 {
					t.Errorf("what is stored of the scope changed: %q", d)
				}
				if d := sameEverything(files, everything(t, e.path(kind))); d != "" {
					t.Errorf("the directory changed: %s", d)
				}
				e.nothingPublished()
			})
		}
	}
}
