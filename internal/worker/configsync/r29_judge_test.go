//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

// The walks (r29_walk_test.go) ask less than they did at first: each question that was made
// narrower had failed a walk in which the Worker was right, or in which it did what an owner
// decision accepts. Here each has the fault next to it planted: the record is changed behind
// the Worker's back, so that it does what it must not, and the walk has to say so. "asks" is
// what the question leaves out, with the walk that showed it.
func TestWhatTheWalksLeaveOutHidesNoFaultNextToIt(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	looks := func(w *walk29, n int) {
		for range n {
			w.look("", 0)
		}
	}
	record := func(w *walk29, change func(l *ledger)) {
		l := w.ledger(w.personal)
		if l.Why == nil {
			l.Why = map[string]string{}
		}
		if l.Held == nil {
			l.Held = map[string]bool{}
		}
		change(&l)
		must23(w.t, l.save(w.recordsOf(w.personal)))
		w.restart()
	}
	forgets := func(names ...string) func(w *walk29) {
		return func(w *walk29) {
			record(w, func(l *ledger) {
				for _, p := range names {
					delete(l.Held, p)
					delete(l.Why, p)
					delete(l.Conflicts, p)
				}
			})
		}
	}
	// The record says that p waits since before the last look: what came there in between is
	// not asked about, and a removal that was seen with it goes alone.
	longHeld := func(p string) func(w *walk29) {
		return func(w *walk29) { record(w, func(l *ledger) { l.Held[p], l.Why[p] = true, whyHeld }) }
	}
	nothing := func(*walk29) {}
	link := []step29{is("start", "m", "", 0), is("ln", "S3!", "", 0), is("mv", "Q!", "m/s.md", 0), is("look", "", "", 0), is("look", "", "", 0),
		is("mv", "S3!", "m/S.md", 0), is("theirs", "that", "", 0), is("chmod", "m", "", 0o755), is("look", "", "", 0), is("look", "", "", 0)}
	for _, c := range []struct {
		asks  string
		steps []step29
		plant func(w *walk29)
		then  func(w *walk29)
		finds string
	}{
		{"a text that a revision had at that very name (108999)", link,
			forgets("m", "m/s.md", "m/S.md"), func(w *walk29) { looks(w, 3) }, "published: S3! at m/S.md"},
		{"the revision's own file, put back beside what waits (108999)", link,
			forgets("m", "m/s.md", "m/S.md"), func(w *walk29) { w.judge(true) }, "not shown: S3! is at m/S.md"},
		{"a file moved to a name that is held itself (108170)", []step29{is("start", "", "", 0), is("mv", "Q!", "H.md", 0), is("save", "Q!", "by rename", 0)},
			longHeld("H.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved to a marked name, which was empty", []step29{is("start", "", "", 0), is("rm", "k.md", "", 0), is("put", "d/H.md", "new", 0), is("look", "", "", 0), is("look", "", "", 0), is("mv", "Q!", "k.md", 0), is("save", "Q!", "by rename", 0)},
			func(w *walk29) {
				record(w, func(l *ledger) {
					c := l.Uncertain["k.md"]
					c.Mine = l.Files["q.md"]
					l.Uncertain["k.md"] = c
				})
			}, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved to where no look could come by it (106325)", []step29{is("start", "", "", 0), is("mv", "Q!", "h.md", 0), is("look", "", "", 0), is("save", "Q!", "by rename", 0)},
			forgets("q.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved to a name in conflict (30895)", []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 1), is("look", "", "", 0), is("mv", "Q!", "d/h.md", 0), is("look", "", "", 0), is("save", "Q!", "by rename", 0)},
			forgets("q.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved to another case of one that both changed (52170)", []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 1), is("look", "", "", 0), is("mv", "Q!", "K.md", 0), is("save", "Q!", "by rename", 0)},
			longHeld("K.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a directory that waits where the revision has a file (80729)", []step29{is("start", "", "", 0)},
			longHeld("k.md"), func(w *walk29) { w.judge(false) }, "both: k.md waits"},
		{"a text that got a wholly different name", []step29{is("start", "", "", 0), is("mv", "S1!", "H.md", 0), is("look", "", "", 0)},
			forgets("h.md", "H.md"), func(w *walk29) { looks(w, 3) }, "published: S1! at H.md"},
		{"an edit of a file that the revision has", []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 1), is("look", "", "", 0)},
			forgets("k.md"), func(w *walk29) { looks(w, 3) }, "published: E1! at k.md"},
		{"what was named in a command before 'add --all' lets go of it", []step29{is("start", "", "", 0)},
			func(w *walk29) { w.lets([]string{"h.md"}, true, nil) }, nothing, "unshown: add --all let go of h.md"},
		{"a file put beside one that has a word of its own", []step29{is("start", "m", "", 0)},
			func(w *walk29) {
				w.syncer.observe = func(string, string) error {
					return errors.Join(os.MkdirAll(w.path("personal/M"), 0o755), os.WriteFile(w.path("personal/M/x.md"), []byte("peer\n"), 0o644))
				}
			}, func(w *walk29) { looks(w, 1) }, "put below: M/x.md"},
		{"what another PC did between --mine and the look (30920)", []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 1), is("look", "", "", 0), is("mine", "", "", 2)},
			longHeld("k.md"), func(w *walk29) { looks(w, 1) }, "not told: k.md is held"},
		{"a file at the name of a directory of a stopped application (60935)", nil,
			func(w *walk29) { w.plane.listErr = errors.New("the plane does not answer") }, (*walk29).ends, "not here:"},
	} {
		for _, planted := range []bool{false, true} {
			name := c.asks
			if planted {
				name += ", planted"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				w := &walk29{}
				if c.steps == nil {
					w = stopped29(t)
				} else {
					w = start29(t, c.steps[0].a == "m")
				}
				for _, s := range c.steps {
					w.step(s)
				}
				if len(w.found) > 0 {
					t.Fatalf("before anything was planted: %q\n%s", w.found, strings.Join(w.log, "\n"))
				}
				if planted {
					c.plant(w)
				}
				c.then(w)
				if finds := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, c.finds) }); finds != planted || !planted && len(w.found) > 0 {
					t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
				}
			})
		}
	}
}

// A file that its editor saved by a rename, and that was moved before a look came by, is not the
// file any look saw: its removal goes, which is limit 28 of ADR-037 (walk 409369), and the walks
// do not ask. They do of the one a look has seen, whether by a look between the two or because
// the save was in place: where the Worker forgets that one, the walk says that q.md went.
func TestTheWalksAskOfAFileThatALookHasSeen(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	saved, inPlace, moved, look := step29{"save", "Q!", "by rename", 0}, step29{"save", "Q!", "in place", 0}, step29{"mv", "Q!", "h.md", 0}, step29{"look", "", "", 0}
	for _, c := range []struct {
		name  string
		steps []step29
		asks  bool
	}{
		{"saved by a rename, and moved", []step29{saved, moved}, false},
		{"saved by a rename twice, and moved", []step29{saved, look, saved, moved}, false},
		{"saved by a rename, a look, and moved", []step29{saved, look, moved}, true},
		{"moved", []step29{moved}, true},
		{"saved in place, and moved", []step29{inPlace, moved}, true},
		{"moved, and saved in place", []step29{moved, inPlace}, true},
	} {
		for _, forgets := range []bool{false, true} {
			t.Run(flat(c.name)+map[bool]string{false: "", true: ", and the Worker forgets"}[forgets], func(t *testing.T) {
				t.Parallel()
				w := start29(t, false)
				for _, s := range c.steps {
					w.step(s)
				}
				if forgets {
					w.restart() // and the walk is not told
				}
				for range 4 {
					w.look("", 0)
				}
				went := w.sentOf() != nil && w.sentOf()["q.md"] == ""
				if went != (forgets || !c.asks) {
					t.Errorf("q.md went from the other PCs: %v; %s", went, w.statusLines())
				}
				if said := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, "removed: q.md went") }); said != (went && c.asks) || len(w.found) > 0 && !said {
					t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
				}
				if n := w.counts["not asked: a file saved by a rename, and moved before a look"]; (n == 1) == c.asks {
					t.Errorf("%d let off", n)
				}
			})
		}
	}
}

// stopped29 is a walk in which an application stopped while the directory M/s.md was gone,
// and its user made a file of that name then: the undoing waits until that is taken away.
func stopped29(t *testing.T) *walk29 {
	t.Helper()
	for n := 4; n < 400; n += 4 {
		w := start29(t, false)
		for _, s := range []step29{{"put", "m/s.md", "new", 0}, {"peer", "", "without k", 695023}, {"mkdir", "M/s.md", "new", 0}, {"look", "", "", 0}, {"look", "", "", 0}, {"peer", "", "", 1001816}, {"look", "stops", "", n}} {
			w.step(s)
		}
		if _, err := os.Lstat(w.path("personal/M/s.md")); !w.journalLeft(w.personal) || err == nil {
			continue
		}
		w.step(step29{"put", "M/s.md", "new", 0})
		w.look("", 0)
		w.look("", 0)
		if w.journalLeft(w.personal) {
			return w
		}
	}
	t.Fatal("no step after which the directory is gone and the application waits")
	return nil
}
