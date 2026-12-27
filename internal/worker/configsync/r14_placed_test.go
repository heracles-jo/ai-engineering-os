//go:build darwin || linux

package configsync

import (
	"context"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// The sweep of round 14, and Codex R14-H4: something stands in the place of
// a file that was put here, or keeps the Worker from reading it, while a
// revision comes in that does not touch the file. The file stays one that
// was put here: gone after that it is one the user removed, and with other
// content one they changed, as where no revision came in between. It was
// taken for one never put here: the removal was not sent and the file
// written again, and an edit was a conflict with nothing both sides
// started from.
func TestR14ARevisionThatDoesNotTouchAFileSaysNothingOfIt(t *testing.T) {
	t.Parallel()
	base := map[string]string{"a.md": "A\n", "b.md": "B\n", "d/k.md": "K\n", "d/l.md": "L\n"}
	remove := func(t *testing.T, p string) {
		t.Helper()
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	chmod := func(t *testing.T, p string, to os.FileMode) {
		t.Helper()
		if err := os.Chmod(p, to); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name   string
		unread bool // it takes a user who cannot read everything
		do     func(t *testing.T, e *env)
		then   func(t *testing.T, e *env)
		// path holds want in what is sent, "" for not in it.
		path, want string
	}{
		{"unreadable, then removed", true,
			func(t *testing.T, e *env) { chmod(t, e.path("personal/a.md"), 0) },
			func(t *testing.T, e *env) { remove(t, e.path("personal/a.md")) }, "a.md", ""},
		{"edited and unreadable, then readable", true,
			func(t *testing.T, e *env) {
				e.write("personal/a.md", "mine\n")
				chmod(t, e.path("personal/a.md"), 0)
			},
			func(t *testing.T, e *env) { chmod(t, e.path("personal/a.md"), 0o644) }, "a.md", "mine\n"},
		{"its directory unreadable, then the file removed", true,
			func(t *testing.T, e *env) { chmod(t, e.path("personal/d"), 0) },
			func(t *testing.T, e *env) {
				chmod(t, e.path("personal/d"), 0o755)
				remove(t, e.path("personal/d/k.md"))
			}, "d/k.md", ""},
		{"a link in its place, then nothing", false,
			func(t *testing.T, e *env) {
				remove(t, e.path("personal/a.md"))
				if err := os.Symlink("b.md", e.path("personal/a.md")); err != nil {
					t.Fatal(err)
				}
			},
			func(t *testing.T, e *env) { remove(t, e.path("personal/a.md")) }, "a.md", ""},
		{"a directory in its place, then another file", false,
			func(t *testing.T, e *env) {
				remove(t, e.path("personal/a.md"))
				if err := os.Mkdir(e.path("personal/a.md"), 0o755); err != nil {
					t.Fatal(err)
				}
			},
			func(t *testing.T, e *env) {
				remove(t, e.path("personal/a.md"))
				e.write("personal/a.md", "mine\n")
			}, "a.md", "mine\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.unread && os.Geteuid() == 0 {
				t.Skip("as root every file can be read")
			}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, base)
			e.looks(2)
			c.do(t, e)
			e.looks(1)
			next := maps.Clone(base)
			next["z.md"] = "z\n"
			e.plane.publish(e.personal, next)
			e.looks(2)
			if n := len(e.plane.published); n != 0 {
				t.Fatalf("published %v while nobody can say what is there", e.plane.sentFiles(t, 0))
			}
			if l := e.ledger(e.personal); len(l.Unplaced) != 0 {
				t.Errorf("taken for not put here: %v", l.Unplaced)
			}
			c.then(t, e)
			e.looks(3)
			want := maps.Clone(next)
			if delete(want, c.path); c.want != "" {
				want[c.path] = c.want
			}
			if n := len(e.plane.published); n != 1 {
				t.Fatalf("%d publications, want one; conflicts %v", n, e.ledger(e.personal).Conflicts)
			}
			if got := e.plane.sentFiles(t, 0); !maps.Equal(got, want) {
				t.Errorf("published %v, want %v", got, want)
			}
			if got := fileHoldsOrNone(e.path("personal"), c.path); got != c.want {
				t.Errorf("%s holds %q here, want %q", c.path, got, c.want)
			}
		})
	}
}

// A revision removes a file that cannot be read here. Read again later, it
// is no new file: it was removed on another PC, and does not come back from
// this one by itself. It is held, as what was here where the platform never
// put its own is.
func TestR14AFileRemovedElsewhereWhileItCannotBeReadIsHeld(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, holds := range []string{"A\n", "mine\n"} {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "k.md": "K\n"})
		e.looks(2)
		e.write("personal/a.md", holds)
		if err := os.Chmod(e.path("personal/a.md"), 0); err != nil {
			t.Fatal(err)
		}
		e.plane.publish(e.personal, map[string]string{"k.md": "K\n"})
		e.looks(2)
		if err := os.Chmod(e.path("personal/a.md"), 0o644); err != nil {
			t.Fatal(err)
		}
		e.looks(3)
		if n := len(e.plane.published); n != 0 {
			t.Errorf("published %v", e.plane.sentFiles(t, 0))
		}
		if l := e.ledger(e.personal); !l.Held["a.md"] || l.Why["a.md"] != whyHeld {
			t.Errorf("not held: %v, %v", l.Held, l.Why)
		}
		if got := fileHoldsOrNone(e.path("personal"), "a.md"); got != holds {
			t.Errorf("a.md holds %q, want %q", got, holds)
		}
	}
}

// caseBase is what both PCs have before the directory is renamed by case.
var caseBase = map[string]string{"dir/k.md": "K\n", "dir/v.md": "V\n"}

// under returns files with those of the directory from in to.
func under(files map[string]string, from, to string) map[string]string {
	out := map[string]string{}
	for p, holds := range files {
		if rest, ok := strings.CutPrefix(p, from+"/"); ok {
			p = to + "/" + rest
		}
		out[p] = holds
	}
	return out
}

// Codex R14-H4 and N1 of the sweep of round 14, every combination: a
// directory is renamed here by case only, with something done to a file in
// it, and before the next look a revision of another PC comes in. Where the
// revision has nothing new in the directory, all of it goes, as with any
// other name. Where it has, the two names cannot be in one revision: a
// change of the same file is a conflict, nothing at all is sent, and the
// other PC keeps every file (what was in the directory went out as removed
// before, with no file under the new name). With no file left here there
// is nothing to keep apart, and the removals go.
func TestR14ADirectoryRenamedByCaseWhileARevisionComesIn(t *testing.T) {
	t.Parallel()
	for _, act := range []string{"nothing", "removes v", "adds n", "renames v", "changes v", "renames v by case", "removes all"} {
		for _, in := range []string{"nothing", "z", "changes k", "changes v", "removes v", "adds r", "removes all"} {
			t.Run(act+", and there "+in, func(t *testing.T) {
				t.Parallel()
				if act == "renames v by case" && !caseBlind(t) {
					t.Skip("an ordinary other name here")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, caseBase)
				e.looks(2)
				d := e.path("personal/Dir")
				if err := os.Rename(e.path("personal/dir"), d); err != nil {
					t.Fatal(err)
				}
				here := under(caseBase, "dir", "Dir")
				do := func(err error) {
					if err != nil {
						t.Fatal(err)
					}
				}
				switch act {
				case "removes v":
					do(os.Remove(d + "/v.md"))
					delete(here, "Dir/v.md")
				case "adds n":
					e.write("personal/Dir/n.md", "N\n")
					here["Dir/n.md"] = "N\n"
				case "renames v":
					do(os.Rename(d+"/v.md", d+"/w.md"))
					delete(here, "Dir/v.md")
					here["Dir/w.md"] = "V\n"
				case "renames v by case":
					do(os.Rename(d+"/v.md", d+"/V.md"))
					delete(here, "Dir/v.md")
					here["Dir/V.md"] = "V\n"
				case "changes v":
					e.write("personal/Dir/v.md", "mine\n")
					here["Dir/v.md"] = "mine\n"
				case "removes all":
					do(os.Remove(d + "/v.md"))
					do(os.Remove(d + "/k.md"))
					here = map[string]string{}
				}
				next, apart, conflict := maps.Clone(caseBase), false, ""
				switch in {
				case "z":
					next["z.md"] = "z\n"
				case "changes k":
					next["dir/k.md"], apart, conflict = "K2\n", true, "dir/k.md"
				case "changes v":
					next["dir/v.md"], apart, conflict = "V2\n", true, "dir/v.md"
				case "removes v":
					delete(next, "dir/v.md")
				case "adds r":
					next["dir/r.md"], apart = "R\n", true
				case "removes all":
					next = map[string]string{"z.md": "z\n"}
				}
				if in != "nothing" {
					e.plane.publish(e.personal, next)
				}
				e.looks(5)
				want := next
				switch {
				case apart && len(here) > 0:
				case apart:
					// Of dir only what is new there stays.
					want = maps.Clone(next)
					for p, holds := range caseBase {
						if next[p] == holds {
							delete(want, p)
						}
					}
				default:
					want = maps.Clone(here)
					if holds, ok := next["z.md"]; ok {
						want["z.md"] = holds
					}
				}
				// What every other PC gets.
				got := next
				if n := len(e.plane.published); n > 0 {
					got = e.plane.sentFiles(t, n-1)
				}
				if !maps.Equal(got, want) {
					t.Errorf("the revision has %v, want %v", got, want)
				}
				for p, holds := range here {
					if got := fileHoldsOrNone(e.path("personal"), p); got != holds {
						t.Errorf("%s holds %q here, want %q", p, got, holds)
					}
				}
				l := e.ledger(e.personal)
				var conflicts []string
				if conflict != "" {
					conflicts = []string{conflict}
				}
				if got := slices.Sorted(maps.Keys(l.Conflicts)); !slices.Equal(got, conflicts) {
					t.Errorf("conflicts %v, want %v", got, conflicts)
				} else if conflict != "" && l.Conflicts[conflict].Base != sha256Hex([]byte(caseBase[conflict])) {
					t.Errorf("the conflict does not say what both started from: %+v", l.Conflicts[conflict])
				}
			})
		}
	}
}

// How that ends (N1), seen from both PCs. While the rename is not sent the
// status names every file of it and why, and a removal in the directory waits
// with it. Once the directory has the revision's name again the other PC's
// file is written into it and the removal goes out; renamed by
// case after that, all of it goes, and the other PC has all of it under the
// new name. At no time does the other PC lose a file nobody removed.
func TestR14ARenameByCaseHeldBackEndsWithEveryFileOnBothPCs(t *testing.T) {
	t.Parallel()
	if !caseBlind(t) {
		t.Skip("names one case apart are two directories here")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, caseBase)
	e.looks(2)
	other := e.peer()
	other.looks(2)
	c := e.clocked(defaultTiming.quiet)
	rename := func(from, to string) {
		t.Helper()
		for _, move := range [][2]string{{from, "between"}, {"between", to}} {
			if err := os.Rename(e.path("personal/"+move[0]), e.path("personal/"+move[1])); err != nil {
				t.Fatal(err)
			}
		}
	}
	look := func() {
		t.Helper()
		for range 5 {
			e.mustOnce()
			c.pass(2 * time.Second)
		}
		other.looks(2)
	}
	has := func(when string, files map[string]string) {
		t.Helper()
		want := slices.Sorted(maps.Keys(files))
		if got := names(t, other.path("personal")); !slices.Equal(got, want) {
			t.Fatalf("%s the other PC has %v, want %v", when, got, want)
		}
	}
	rename("dir", "Dir")
	other.write("personal/dir/r.md", "R\n")
	other.looks(2)
	all := maps.Clone(caseBase)
	all["dir/r.md"] = "R\n"
	look()
	has("while the names differ", all)
	why := map[string]string{"Dir/k.md": "path.case_conflict", "Dir/v.md": "path.case_conflict", "dir/k.md": "path.case_conflict", "dir/v.md": "path.case_conflict", "dir/r.md": whyUnsafe}
	if l := e.ledger(e.personal); !maps.Equal(l.Why, why) {
		t.Fatalf("the status says %v, want %v", l.Why, why)
	}
	// Removed in the renamed directory: it waits with the rename.
	e.remove("personal/Dir/v.md")
	look()
	has("while a removal waits", all)
	rename("Dir", "dir")
	look()
	delete(all, "dir/v.md")
	has("with the revision's name", all)
	if got := fileHoldsOrNone(e.path("personal"), "dir/r.md"); got != "R\n" {
		t.Fatalf("the other PC's file holds %q here", got)
	}
	rename("dir", "Dir")
	look()
	has("at the end", under(all, "dir", "Dir"))
	if l := e.ledger(e.personal); len(l.Why)+len(l.Unplaced)+len(l.Conflicts) != 0 {
		t.Fatalf("left: %v, %v, %v", l.Why, l.Unplaced, l.Conflicts)
	}
}

// The other way out, where the revision changed a file of the directory:
// the conflict is resolved for this PC, and the whole rename goes.
func TestR14ARenameByCaseGoesOnceItsConflictIsResolved(t *testing.T) {
	t.Parallel()
	if !caseBlind(t) {
		t.Skip("names one case apart are two directories here")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, caseBase)
	e.looks(2)
	if err := os.Rename(e.path("personal/dir"), e.path("personal/Dir")); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(e.personal, map[string]string{"dir/k.md": "K2\n", "dir/v.md": "V\n"})
	e.looks(3)
	if n := len(e.plane.published); n != 0 {
		t.Fatalf("published %v", e.plane.sentFiles(t, 0))
	}
	if err := Resolve(context.Background(), e.stateDir, "dir/k.md", true); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), under(caseBase, "dir", "Dir")) {
		t.Fatalf("%d publications", n)
	}
}

// Nobody may read the mark of the directory. The Worker takes the directory
// for one it does not know (tree.mark says why), and nothing is published,
// removed or overwritten for it, then or once the mark can be read again;
// what is saved after that goes out. What was changed before and not yet
// published is treated as in any directory not known.
func TestR14AMarkNobodyMayReadLosesNothing(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"})
	e.looks(2)
	mark := e.path("personal/" + markFile)
	// An edit and a removal nobody has published yet, too.
	e.write("personal/b.md", "mine\n")
	e.remove("personal/c.md")
	if err := os.Chmod(mark, 0); err != nil {
		t.Fatal(err)
	}
	e.looks(3)
	if n := len(e.plane.published); n != 0 {
		t.Errorf("published %v", e.plane.sentFiles(t, 0))
	}
	// The edit waits for its user (a conflict); the removal is not known
	// any more, and the file is there again.
	for p, holds := range map[string]string{"a.md": "A\n", "b.md": "mine\n", "c.md": "C\n"} {
		if got := fileHoldsOrNone(e.path("personal"), p); got != holds {
			t.Errorf("%s holds %q", p, got)
		}
	}
	if err := os.Chmod(mark, 0o600); err != nil {
		t.Fatal(err)
	}
	e.looks(2)
	e.write("personal/a.md", "mine\n")
	e.looks(3)
	l := e.ledger(e.personal)
	if len(l.Conflicts) != 1 || l.Conflicts["b.md"].Mine != sha256Hex([]byte("mine\n")) {
		t.Errorf("conflicts %v", l.Conflicts)
	}
	if n := len(e.plane.published); n != 1 || !maps.Equal(e.plane.sentFiles(t, 0), map[string]string{"a.md": "mine\n", "b.md": "B\n", "c.md": "C\n"}) {
		t.Errorf("%d publications", n)
	}
}

// A removal that waits with a rename by case takes with it what can only
// come in its place: with dir/sub/v.md still there no file dir/sub goes. (Where
// names one case apart are two directories, both can be there at once.) A
// removal elsewhere goes, also beside a file left out for its own name.
func TestR14WhatWaitsWithARenameByCaseHoldsWhatNeedsItsPlace(t *testing.T) {
	t.Parallel()
	changes := map[string]string{
		"dir/sub/v.md": absent, "gone.md": absent, "k/gone.md": absent, // removed
		"Dir/k.md": "1", "dir/sub": "2", "new.md": "3", "k/A.md": "4", // new
	}
	holds := map[string]bool{"dir/r.md": true, "k/a.md": true, "Dir/k.md": true, "dir/sub": true, "new.md": true, "k/A.md": true}
	got := fitting(holds, changes, func(p string) bool { return changes[p] != absent })
	want := map[string]string{"Dir/k.md": whyCase, "dir/sub/v.md": whyCase, "dir/sub": whyCase, "k/A.md": whyCase}
	if !maps.Equal(got, want) {
		t.Errorf("left out %v, want %v", got, want)
	}
}
