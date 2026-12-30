//go:build darwin || linux

package configsync

import (
	"os"
	"strings"
	"testing"
)

// As it is, and not as it should be (BL-296): H.md is in conflict and is not put here, for a hard
// link of a file that waits is at h.md, on a volume that tells the two names apart. Both sides are
// refused with the advice to let the Worker look, and no look changes that. What ends it is the
// other name: once it is let go, or moved out, the file is put and the conflict is over (RECOVERY.md).
func TestReport25AConflictThatOnlyTheOtherNameEnds(t *testing.T) {
	t.Parallel()
	if insensitive(t) {
		t.Skip("this volume takes the two names for one")
	}
	for _, side := range []string{"mine", "theirs"} {
		for way, end := range map[string]func(r *row23){
			"add":           func(r *row23) { r.cmd("add", "h.md", "x.md") },
			"moved outside": func(r *row23) { must23(r.t, os.Rename(r.path("personal/h.md"), r.path("aside.md"))) },
		} {
			t.Run("--"+side+", "+way, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.held("x.md")
				r.peer("H.md", "BASE\n")
				r.looks(3)
				r.rm("H.md")
				r.peer("H.md", "PEER\n")
				r.looks(2)
				must23(t, os.Symlink("z.md", r.path("personal/H.md")))
				r.looks(1)
				r.peer("H.md", "AGAIN\n")
				r.looks(3)
				must23(t, os.Link(r.path("personal/x.md"), r.path("personal/h.md")))
				r.looks(2)
				r.rm("H.md")
				for range 2 {
					r.looks(3)
					r.errs = nil
					if r.cmd(side, "H.md"); len(r.errs) != 1 || !strings.Contains(r.errs[0], "let the Worker look at it") {
						t.Fatalf("it says %q now: is this over? %s", r.errs, r.statusLines())
					}
				}
				if l := r.ledger(r.personal); len(l.Conflicts) != 1 || !l.Held["h.md"] || !l.Held["x.md"] || r.sentOf() != nil {
					t.Errorf("not the state this is about: %s; sent %v", r.statusLines(), r.sentOf())
				}
				r.errs = nil
				end(r)
				r.looks(3)
				l := r.ledger(r.personal)
				if has, err := os.ReadFile(r.path("personal/H.md")); err != nil || string(has) != "AGAIN\n" || len(l.Conflicts)+len(l.Unplaced) != 0 || r.errs != nil {
					t.Errorf("no end: H.md is %q (%v), %q; %s", has, err, r.errs, r.statusLines())
				}
			})
		}
	}
}
