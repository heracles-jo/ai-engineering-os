//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The walks (r29_walk_test.go) ask less than they did at first: each question that was made
// narrower had failed a walk in which the Worker was right, or in which it did what an owner
// decision accepts. Here each has the fault next to it planted: the record is changed behind
// the Worker's back, so that it does what it must not, and the walk has to say so. "asks" is
// what the question leaves out, with the walk that showed it.
func TestWhatTheWalksLeaveOutHidesNoFaultNextToIt(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	looks := func(w *walk29, n int) {
		for range n {
			w.look("", 0)
		}
	}
	record := func(w *walk29, change func(l *ledger)) {
		l := w.ledger(w.personal)
		if l.Why == nil {
			l.Why = map[string]reason{}
		}
		if l.Held == nil {
			l.Held = map[string]bool{}
		}
		change(&l)
		must23(w.t, l.forged(w.recordsOf(w.personal)))
		w.forgets(w.personal) // or the Worker would hold back by the change times what the record does not tell of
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
		return func(w *walk29) { record(w, func(l *ledger) { l.Held[p], l.Why[p] = true, reason(whyHeld) }) }
	}
	// What these histories begin with is that a name waits by another case of it.
	apart := []string{"another case of one", "marked name", "a word of its own", "held itself", "(1145)", "(1778)", "(5256)", "(60935)", "(108999)"}
	nothing := func(*walk29) {}
	// h.md waits, its file has the name d/l.md too, another PC publishes, and 'add --all' lets go of both before a look.
	second938358 := func(peer int) []step29 {
		steps := []step29{is("start", "", "", 0), is("ln", "S1!", "d/l.md", 0), is("look", "", "", 0)}
		if peer != 0 {
			steps = append(steps, is("peer", "q none", "without k", peer)) // an h.md of its own
		}
		return append(steps, is("add", "all", "", 0))
	}
	forgetsAll := func(w *walk29) { w.forgets(w.personal) } // and the walk is not told
	second := []step29{is("start", "m", "", 0), is("chmod", "m", "", 0o755), is("look", "", "", 0), is("ln", "S3!", "m/l.md", 0), is("add", "all", "", 0)}
	link := []step29{is("start", "m", "", 0), is("ln", "S3!", "", 0), is("mv", "Q!", "m/s.md", 0), is("look", "", "", 0), is("look", "", "", 0),
		is("mv", "S3!", "m/S.md", 0), is("theirs", "that", "", 0), is("chmod", "m", "", 0o755), is("look", "", "", 0), is("look", "", "", 0)}
	shutD, opened := []step29{is("start", "", "", 0), is("add", "all", "", 0), is("look", "", "", 0), is("look", "", "", 0), is("chmod", "d", "", 0o300)}, is("chmod", "d", "", 0o755)
	respelled, into := is("peer", "", "", 478994), is("mv", "Q!", "d/q.md", 0) // D/k.md
	// The removal goes, and the file is at its new name again when the judge comes by.
	aloneNext := func(w *walk29) {
		looks(w, 1)
		w.step(is("chmod", "d", "", 0o755))
		away := w.t.TempDir() + "/away"
		must23(w.t, os.Rename(w.path("personal/d/q.md"), away))
		for range 3 {
			_ = w.once()
		}
		must23(w.t, os.Rename(away, w.path("personal/d/q.md")))
		w.judge(true)
	}
	forgetsAsked := func(w *walk29) {
		record(w, func(l *ledger) {
			delete(l.Uncertain, "q.md")
			delete(l.Why, "q.md")
			for p := range l.Held { // and nothing came since that may be it
				l.Why[p] = reason(whyHeld)
			}
		})
	}
	taken, over := is("peer", "", "", 709292), is("mv", "Q!", "d/h.md", 0) // d/H.md, and q.md as it was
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
		{"a file moved to a name that a command has let go of, and that another PC has in another case (762280)", []step29{is("start", "", "", 0), is("add", "all", "", 0), taken, over},
			func(w *walk29) { w.moved = true }, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved into a directory that nobody could list, and that can be listed before a look (762280)", []step29{is("start", "", "", 0), is("add", "all", "", 0), is("chmod", "d", "", 0o300), taken, over, is("chmod", "d", "", 0o755)},
			func(w *walk29) { w.dim = false }, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved into a directory that nobody could list, that the revision has in another case, and a look that wrote nothing before it can be listed again (936607)", slices.Concat(shutD, []step29{respelled, into, is("look", "cannot write", "", 1), opened}),
			func(w *walk29) { w.dim, w.plain = false, false }, func(w *walk29) { looks(w, 3) }, "removed: q.md went from the other PCs, and is at"},
		{"the same, and its removal goes alone though nothing keeps the file from going out", slices.Concat(shutD, []step29{into, is("look", "cannot write", "", 1), opened}),
			aloneNext, nothing, "removed: q.md went from the other PCs, and nothing keeps"},
		{"the same, and no look came by", slices.Concat(shutD, []step29{into, opened}),
			aloneNext, nothing, "removed: q.md went from the other PCs, and nothing keeps"},
		{"the same as the first, and that look wrote its record", slices.Concat(shutD, []step29{respelled, into, is("look", "", "", 0), opened}),
			forgetsAsked, func(w *walk29) { looks(w, 3) }, "removed: q.md went from the other PCs, and is at"},
		{"the same as the first, and that look failed after it had written its record", slices.Concat(shutD, []step29{respelled, into, is("look", "fails", "", 40), opened}),
			forgetsAsked, func(w *walk29) { looks(w, 3) }, "removed: q.md went from the other PCs, and is at"},
		{"the same, where no command has let go of it", []step29{is("start", "", "", 0), taken, over},
			forgets("d/h.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a directory that waits where the revision has a file (80729)", []step29{is("start", "", "", 0)},
			longHeld("k.md"), func(w *walk29) { w.judge(false) }, "both: k.md waits"},
		{"a text that got a wholly different name", []step29{is("start", "", "", 0), is("mv", "S1!", "H.md", 0), is("look", "", "", 0)},
			forgets("h.md", "H.md"), func(w *walk29) { looks(w, 3) }, "published: S1! at H.md"},
		{"a text that waited in a directory of its own name, and moved out of it (5256)", []step29{is("start", "m", "", 0), is("mv", "S3!", "m/s.md/s.md", 0), is("chmod", "m", "", 0o755), is("look", "", "", 0)},
			forgets("m/s.md/s.md"), func(w *walk29) { w.step(is("mv", "S3!", "m/S.md", 0)); looks(w, 3) }, "published: S3! at m/S.md"},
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
		{"a name of whose class another is to be decided since the command (1778)", []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 536879), is("look", "", "", 0), is("mkdir", "H.md", "new", 0), is("mine", "conflict", "", 25), is("look", "", "", 0), is("ln", "S1!", "D/h.md", 0), is("add", "class", "", 6)},
			func(w *walk29) { w.told = append(w.told, "d/h.md") }, func(w *walk29) { looks(w, 1) }, "not told: d/h.md is held"},
		{"a second name of a file that is in conflict since the command, where another PC changed another file only (938358)", second938358(0),
			longHeld("d/l.md"), func(w *walk29) { looks(w, 1) }, "not told: d/l.md is held"},
		{"the same, another PC has a file at the first name, and the second is a copy", second938358(741895),
			func(w *walk29) {
				must23(w.t, os.Remove(w.path("personal/d/l.md")))
				w.write("personal/d/l.md", "S1!\n")
				longHeld("d/l.md")(w)
			}, func(w *walk29) { looks(w, 1) }, "not told: d/l.md is held"},
		{"the same, and the first name waited still when the command had ended", second938358(741895),
			func(w *walk29) { w.then["h.md"] = true }, func(w *walk29) { looks(w, 1) }, "not told: d/l.md is held"},
		{"a file put beside another name of what waits in a directory that nobody listed (1145)", []step29{is("start", "m", "", 0), is("ln", "S3!", "d/l.md", 0), is("peer", "q other", "", 45571)},
			func(w *walk29) {
				w.syncer.observe = func(string, string) error {
					return errors.Join(os.MkdirAll(w.path("personal/M"), 0o755), os.WriteFile(w.path("personal/M/x.md"), []byte("peer\n"), 0o644))
				}
			}, func(w *walk29) { looks(w, 1) }, "put below: M/x.md"},
		{"a name in another case than the command has it, where the volume takes the two for one (183)", []step29{is("start", "", "", 0), is("peer", "", "without k", 195429), is("look", "", "", 0), is("mv", "S1!", "H.md", 0), is("mine", "conflict", "", 34)},
			func(w *walk29) { clear(w.free) }, func(w *walk29) { looks(w, 3) }, "published"},
		{"what is new in a directory that a look has listed, and 'add --all' of that (216)", []step29{is("start", "", "", 0), is("mv", "S1!", "h.md/s.md", 0), is("look", "", "", 0), is("mv", "Q!", "h.md/q.md", 0), is("add", "all", "", 0)},
			func(w *walk29) {
				w.listed = nil
				w.lets([]string{"h.md"}, true, nil)
			}, nothing, "unshown: add --all let go of h.md, and h.md/q.md is there"},
		{"the same, a look saw it there, and a command held it that no look has shown", []step29{is("start", "", "", 0), is("mv", "S1!", "h.md/s.md", 0), is("look", "", "", 0), is("mv", "Q!", "h.md/q.md", 0), is("look", "", "", 0), is("add", "all", "", 0)},
			func(w *walk29) {
				w.before = record29{Held: map[string]bool{"H.md/q.md": true}}
				w.lets([]string{"h.md"}, true, nil)
			}, nothing, "unshown: add --all let go of h.md, and h.md/q.md is there"},
		{"a second name in a directory that a look has listed, and 'add --all' of that (873975, 880527)", second,
			func(w *walk29) {
				clear(w.free)
				w.had["m/l.md"] = true // it was there as the look came by, and nothing showed it
				w.lets([]string{"m"}, true, nil)
			}, nothing, "unshown: add --all let go of m, and m/l.md is there"},
		{"the same, and no look has listed the directory", second,
			func(w *walk29) {
				clear(w.free)
				w.listed = nil
				w.lets([]string{"m"}, true, nil)
			}, nothing, "unshown: add --all let go of m, and m/l.md is there"},
		{"the same, and nobody let go of what it is a second name of", second,
			func(w *walk29) { clear(w.free) }, func(w *walk29) { looks(w, 3) }, "published: S3! at m/l.md"},
		{"a file that cannot be read, where nothing waits", []step29{is("start", "", "", 0), is("mv", "Q!", "h.md", 0), is("look", "", "", 0), is("dark", "Q!", "", 0)},
			forgets("q.md"), func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved below a marked name, where the look before saw nothing", []step29{is("start", "", "", 0), is("rm", "k.md", "", 0), is("put", "d/H.md", "new", 0), is("look", "", "", 0), is("look", "", "", 0), is("put", "k.md/n.md", "new", 0), is("look", "", "", 0), is("mv", "Q!", "k.md/q.md", 0), is("save", "Q!", "by rename", 0)},
			forgetsAll, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file moved into a directory that can be listed again", []step29{is("start", "m", "", 0), is("chmod", "m", "", 0o755), is("mv", "Q!", "m/q.md", 0), is("save", "Q!", "by rename", 0)},
			func(w *walk29) { longHeld("m/q.md")(w); longHeld("m/s.md")(w) }, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a file resolved and moved before a look", []step29{is("start", "", "", 0), is("save", "Q!", "in place", 0), is("peer", "q other", "", 7), is("look", "", "", 0), is("mine", "q.md", "", 0), is("mv", "Q!", "h.md", 0)},
			forgetsAll, func(w *walk29) { looks(w, 3) }, "removed: q.md went"},
		{"a command that failed, and changed nothing", []step29{is("start", "", "", 0), is("ln", "S1!", "d/l.md", 0), is("look", "", "", 0), is("add", "", "fails", 301), is("look", "", "", 0)},
			func(w *walk29) {
				was := w.record()
				forgets("d/h.md")(w)
				w.after([]string{"h.md"}, nil, errors.New("the disk said no"), was, nil, "")
			}, nothing, "failed: the command failed"},
		{"a command that is done", []step29{is("start", "", "", 0), is("add", "class", "", 0)},
			func(w *walk29) { w.after([]string{"h.md"}, []string{"h.md"}, nil, w.record(), nil, "") }, nothing, "said done: h.md"},
		{"two names of a file, and a command that failed", []step29{is("start", "", "", 0), is("ln", "S1!", "d/l.md", 0), is("look", "", "", 0), is("add", "", "fails", 301)},
			func(w *walk29) {
				linked := w.linked()
				saveByRename(w.t, w.path("personal/d/l.md"), "S1!\n")
				w.split(linked, "")
			}, nothing, "split: d/l.md waits"},
		{"the path of a --theirs that failed", []step29{is("start", "", "", 0), is("ln", "S1!", "d/l.md", 0), is("look", "", "", 0)},
			func(w *walk29) {
				linked := w.linked()
				saveByRename(w.t, w.path("personal/h.md"), "S1!\n")
				if w.split(linked, "h.md"); len(w.found) > 0 {
					w.t.Errorf("it was told: %q", w.found)
				}
				w.split(linked, "d/l.md")
			}, nothing, "split: h.md waits"},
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
				if one := strings.Contains(c.asks, "takes the two for one"); one != insensitive(t) && (one || slices.ContainsFunc(apart, func(says string) bool { return strings.Contains(c.asks, says) })) {
					t.Skip("the history needs the other kind of volume")
				}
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

// A file that was moved over one that waits, whether a look has seen it since it was saved, or its editor
// saved it by a rename and it was moved before a look came by (walk 409369: until 2026-12-31 that was
// limit 28 (c) of ADR-037, and the walks did not ask): its removal does not go alone, also where another Worker
// looks first (until owner decision 44 that was 28 (a) and (b)), and where that one takes no file for newer than
// its record, the walk says that q.md went.
func TestTheWalksAskOfAFileThatALookHasSeen(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	saved, inPlace, moved, look := step29{"save", "Q!", "by rename", 0}, step29{"save", "Q!", "in place", 0}, step29{"mv", "Q!", "h.md", 0}, step29{"look", "", "", 0}
	for _, c := range []struct {
		name  string
		steps []step29
	}{
		{"saved by a rename, and moved", []step29{saved, moved}},
		{"saved by a rename twice, and moved", []step29{saved, look, saved, moved}},
		{"saved by a rename, a look, and moved", []step29{saved, look, moved}},
		{"moved", []step29{moved}},
		{"saved in place, and moved", []step29{inPlace, moved}},
		{"moved, and saved in place", []step29{moved, inPlace}},
	} {
		for _, then := range []string{"", ", and another Worker", ", and the Worker forgets"} {
			t.Run(flat(c.name)+then, func(t *testing.T) {
				t.Parallel()
				forgets := strings.HasSuffix(then, "forgets")
				w := start29(t, false)
				for _, s := range c.steps {
					// The files that a save replaces stay open, so that none gets the number of one
					// before it: a removal then waits for the file with that number.
					if f, err := os.Open(w.path("personal/q.md")); err == nil {
						defer func() { _ = f.Close() }()
					}
					w.step(s)
				}
				if forgets {
					w.forgets(w.personal) // and the walk is not told
				} else if then != "" {
					w.step(step29{"restart", "", "", 0})
				}
				for range 4 {
					w.look("", 0)
				}
				went := w.sentOf() != nil && w.sentOf()["q.md"] == ""
				if went != forgets {
					t.Errorf("q.md went from the other PCs: %v; %s", went, w.statusLines())
				}
				if said := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, "removed: q.md went") }); said != went || len(w.found) > 0 && !said {
					t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
				}
			})
		}
	}
}

// Whatever stands for a while where Q! was moved from, and wherever it went that it waits or nobody
// can see it: the walks demand that its removal does not go alone, and where the Worker forgets that it
// asked they say that q.md went (owner decision 39, rows 1 and 4: before, limit 28 (d), (h) and
// (i) of ADR-037, which they left out). So where nothing stands there, and it was saved by a rename before a
// look saw it: also over what waited in a directory that no look could list, or that somebody shut and
// opened between two looks (850823, 841903: the walks let one off that was saved first, and not the other).
func TestTheWalksAskWhereSomethingElseStoodAtTheOldName(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	moved, look := step29{"mv", "Q!", "h.md", 0}, step29{"look", "", "", 0}
	file, dir, gone := step29{"put", "q.md", "new", 0}, step29{"mkdir", "q.md", "", 0}, step29{"rm", "q.md", "", 0}
	saved, again := step29{"save", "Q!", "by rename", 0}, step29{"restart", "", "", 0}
	shut, into := step29{"chmod", "d", "", 0o300}, step29{"mv", "Q!", "d/q.md", 0}
	opened, over := step29{"chmod", "d", "", 0o755}, step29{"mv", "Q!", "d/h.md", 0}
	for _, c := range []struct {
		name  string
		steps []step29
	}{
		{"saved by a rename, and nothing", []step29{moved, saved}},
		{"saved by a rename before, and nothing", []step29{saved, moved}},
		{"saved by a rename, another file, and no look", []step29{moved, saved, file, gone}},
		{"over what waits in a directory that no look could list, saved there, and it can be listed", []step29{shut, look, look, over, saved, opened}},
		{"the same, and saved before", []step29{shut, look, look, saved, over, opened}},
		{"the same, not saved", []step29{shut, look, look, over, opened}},
		{"the same, and it could be listed before the move", []step29{shut, look, look, opened, over, saved}},
		{"the same, shut and opened between two looks", []step29{shut, over, saved, opened}},
		{"another file, and a look", []step29{moved, file, look, gone}},
		{"another file, a look, and saved", []step29{moved, file, look, saved, gone}},
		{"saved by a rename, another file, and a look", []step29{moved, saved, file, look, gone}},
		{"saved by a rename, a directory, and a look", []step29{moved, saved, dir, look, gone}},
		{"saved by a rename, another file, a look, and another Worker", []step29{moved, saved, file, look, again, gone}},
		{"a directory, a look, and saved by a rename", []step29{moved, dir, look, saved, gone}},
		{"a directory, a look, and another Worker", []step29{moved, dir, look, again, gone}},
		{"another file, and no look", []step29{moved, file, gone}},
		{"a directory, and no look", []step29{moved, dir, gone}},
		{"a directory, and a look", []step29{moved, dir, look, gone}},
		{"a directory, a look, and saved by a rename when it is gone and seen to be", []step29{moved, dir, look, gone, look, look, saved}},
		{"asked about, and then another file", []step29{moved, look, look, file, look, gone}},
		{"asked about, and then a directory, a save and another Worker", []step29{moved, look, look, dir, look, saved, again, gone}},
		{"into a directory nobody can list", []step29{shut, look, look, into}},
		{"the same, and saved by a rename before", []step29{shut, look, look, saved, into}},
		{"the same, and saved by a rename there", []step29{shut, look, look, into, saved}},
		{"the same, another file, a look, and another Worker", []step29{shut, look, look, into, file, look, again, gone}},
	} {
		for _, forgets := range []bool{false, true} {
			t.Run(flat(c.name)+map[bool]string{false: "", true: ", and the Worker forgets"}[forgets], func(t *testing.T) {
				t.Parallel()
				w := start29(t, false)
				w.look("", 0)
				for _, s := range c.steps {
					w.step(s)
				}
				for range 3 {
					w.look("", 0)
				}
				if forgets { // and the walk is not told
					w.syncer.last = nil
					l := w.ledger(w.personal)
					delete(l.Uncertain, "q.md")
					delete(l.Why, "q.md")
					must23(t, l.forged(w.recordsOf(w.personal)))
					w.syncer.last = map[string]map[string]sighting{w.personal.ID: {"q.md": {decided: true}}}
				}
				for range 4 {
					w.look("", 0)
				}
				went := w.sentOf() != nil && w.sentOf()["q.md"] == ""
				if went != forgets {
					t.Errorf("q.md went from the other PCs: %v; %s", went, w.statusLines())
				}
				if said := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, "removed: q.md went") }); said != went || len(w.found) > 0 && !said {
					t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
				}
			})
		}
	}
}

// A directory m that waits is listed by a look, and m/x in it is not. What is in m/x was there all
// along, and nobody was shown it: that it is new is not known. 'add --all' lets go of m, and m/x
// waits on. A Worker that let go of m/x too is found, whether it says so or not: what waited, a
// second name of that, and one of q.md. Where the look has listed m/x and the second names came
// after it, they are new, and are not asked about.
func TestTheWalksCallNothingNewThatNoLookCouldSee(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	if up := upTo("/a/b"); !slices.Equal(up, []string{"/a/b", "/a"}) {
		t.Errorf("above /a/b are %q", up)
	}
	const isNew = "not asked: it is new in a directory that was listed"
	names := []string{"m/x/l.md", "m/x/q.md", "m/x/s.md"}
	for _, mode := range []os.FileMode{0, 0o300, 0o755} {
		for _, lets := range [][]string{nil, {"m"}, {"m", "m/x"}} { // nil: what the Worker does
			t.Run(fmt.Sprintf("%o, let go of %v", mode, lets), func(t *testing.T) {
				t.Parallel()
				w := start29(t, true)
				link := func() {
					must23(t, errors.Join(os.Link(w.path("personal/q.md"), w.path("personal/m/x/q.md")), os.Link(w.path("personal/"+w.at("S3!")[0]), w.path("personal/m/x/l.md"))))
				}
				t.Cleanup(func() { _ = os.Chmod(w.path("personal/m/x"), 0o755) })
				w.open(func() {
					must23(t, errors.Join(os.Mkdir(w.path("personal/m/x"), 0o755), os.Rename(w.path("personal/m/s.md"), w.path("personal/m/x/s.md"))))
					if mode != 0o755 {
						link()
					}
					must23(t, os.Chmod(w.path("personal/m/x"), mode))
				})
				must23(t, os.Chmod(w.path("personal/m"), 0o755))
				w.look("", 0)
				for d := range w.listed {
					if strings.HasPrefix(d, "/") {
						t.Errorf("listed is %s", d)
					}
				}
				if !w.listed["m"] || w.listed["m/x"] != (mode == 0o755) || w.closed["m/x"] != (mode != 0o755) || !w.record().Held["m"] || w.record().Held["m/x"] != (mode != 0o755) {
					t.Fatalf("listed are %v, closed %v, held %v", w.listed, w.closed, w.record().Held)
				}
				if mode == 0o755 {
					link()
				}
				var want []string
				if lets == nil {
					w.step(step29{"add", "all", "", 0})
				} else {
					l := w.ledger(w.personal)
					delete(l.Held, "m")
					delete(l.Held, "m/x")
					must23(t, l.forged(w.recordsOf(w.personal)))
					clear(w.free)
					w.lets(lets, true, map[string]bool{"m/x/s.md": mode == 0o755})
				}
				news := 0
				for _, p := range lets {
					for _, at := range names {
						if mode != 0o755 {
							want = append(want, "unshown: add --all let go of "+p+", and "+at+" is there, which nothing showed")
						}
					}
				}
				if mode == 0o755 {
					news = 2 * max(1, len(lets))
				}
				if slices.Sort(w.found); !slices.Equal(w.found, want) || w.counts[isNew] != news {
					t.Errorf("found %q, and %d are new\n%s", w.found, w.counts[isNew], strings.Join(w.log, "\n"))
				}
				if lets != nil || mode == 0o755 {
					return
				}
				must23(t, os.Chmod(w.path("personal/m/x"), 0o755))
				for range 3 {
					w.look("", 0)
				}
				if held := w.record().Held; held["m"] || !held["m/x"] || len(w.found) > 0 {
					t.Errorf("m/x can be listed again: held are %v, found %q", held, w.found)
				}
				for i := range w.plane.published {
					for at := range w.plane.sentFiles(t, i) {
						if strings.HasPrefix(at, "m/x/") {
							t.Errorf("%s was sent", at)
						}
					}
				}
			})
		}
	}
}

// Moved over what waited, and another Worker looks first: where a command wrote the record in between, and where another
// file is at the old name then and is taken away later, it asks, and the walks say so where it does not. With a record
// that is of the time of the start they say what went (934601; the nine walks of the closing runs on b2a42e91 that were
// let off until round 25). They let nothing off here.
func TestTheWalksFollowAMoveThatAnotherWorkerSeesFirst(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	moved, saved, look := step29{"mv", "Q!", "h.md", 0}, step29{"save", "Q!", "by rename", 0}, step29{"look", "", "", 0}
	file, gone, again := step29{"put", "q.md", "new", 0}, step29{"rm", "q.md", "", 0}, step29{"restart", "", "", 0}
	add := step29{"add", "", "", 0} // d/h.md, which waits as well
	now := func(w *walk29) {        // (a step after the move: what is of the same one may be of after the date, and it asks)
		aStep()
		w.dated(time.Now())
	}
	for name, c := range map[string]struct {
		steps []step29
		plant func(w *walk29) // before the Worker starts anew
		goes  bool            // alone, and the walks say so
	}{
		"a command wrote the record":                             {[]step29{moved, saved, add, again}, nil, false},
		"a command wrote the record, and its own time on it":     {[]step29{moved, saved, add, again}, now, true},
		"another file is there":                                  {[]step29{moved, saved, file, again, look, gone}, nil, false},
		"another file is there, and the record is of the start":  {[]step29{moved, saved, file, again, look, gone}, now, true},
		"another file is there, and goes before the first look":  {[]step29{moved, saved, file, again, gone}, nil, false},
		"another file is there, and the Worker is another again": {[]step29{moved, saved, file, again, look, again, gone}, nil, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := start29(t, false)
			w.look("", 0)
			for _, s := range c.steps {
				if s == again && c.plant != nil {
					c.plant(w)
				}
				w.step(s)
			}
			for range 7 {
				w.look("", 0)
			}
			found := strings.Contains(strings.Join(w.found, "\n"), "removed: q.md went from the other PCs")
			if sent := w.sentOf(); (sent != nil && sent["q.md"] == "") != c.goes || found != c.goes || !found && len(w.found) > 0 {
				t.Errorf("sent %v, found %q, counts %v\n%s", sent, w.found, w.counts, strings.Join(w.log, "\n"))
			}
		})
	}
}

// Four sequences in which the walks had failed a Worker that does what it did before (707327,
// 706180, 1619), or what its contract says (705797). They let off exactly that and count it by its own
// name; next to each they still say what went wrong.
func TestTheWalksLetOffASecondNameAHiddenOneAndADirectoryThatCame(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	look := is("look", "", "", 0)
	forgets := func(names ...string) func(w *walk29) {
		return func(w *walk29) {
			l := w.ledger(w.personal)
			for _, p := range names {
				delete(l.Held, p)
				delete(l.Why, p)
				delete(l.Conflicts, p)
			}
			must23(w.t, l.forged(w.recordsOf(w.personal)))
			w.restart() // and the walk is not told
		}
	}
	hidden := func(chmod ...step29) []step29 {
		return append([]step29{is("start", "", "", 0), is("mv", "S2!", "D/H.md", 0), is("mkdir", "d/h.md", "new", 0)}, append(chmod, look)...)
	}
	came := []step29{is("start", "", "", 0), is("peer", "q other", "", 85946), look, is("mv", "S1!", "H.md", 0), look, is("mv", "S1!", "h.md/s.md", 0)}
	for _, c := range []struct {
		name  string
		steps []step29
		plant func(w *walk29)
		last  []step29
		let   string // what it is counted as
		finds string
		apart bool
	}{
		{"707327: a second name, another file at the first, and the directory has another case", []step29{is("start", "", "", 0), is("ln", "S2!", "d/l.md", 0), is("mv", "Q!", "d/h.md", 0)}, nil, []step29{is("mvdir", "d", "", 0)}, linkDir, "", false},
		{"the same, a look saw both names, and the Worker forgets the second", []step29{is("start", "", "", 0), is("ln", "S2!", "d/l.md", 0), look, is("mv", "Q!", "d/h.md", 0)}, forgets("d/l.md"), []step29{is("mvdir", "d", "", 0)}, "", "published: S2! at D/l.md", false},
		{"706180: from a name where nobody could look into the directory at the one it had", hidden(is("chmod", "D", "", 0o300)), nil, []step29{is("mv", "S2!", "d/h.md/s.md", 0)}, asBelow, "", true},
		{"the same, and the Worker forgets that the name waits", hidden(is("chmod", "D", "", 0o300)), forgets("d/h.md"), []step29{is("mv", "S2!", "d/h.md/s.md", 0)}, "", "published: S2! at d/h.md/s.md", true},
		{"the same from where a look saw it, and the Worker forgets that", hidden(), forgets("D/H.md"), []step29{is("mv", "S2!", "d/h.md/s.md", 0)}, "", "published: S2! at d/h.md/s.md", true},
		{"837720: what waits and cannot be read is renamed to a wholly different name", []step29{is("start", "", "", 0), is("dark", "h.md", "", 0), look}, nil, []step29{is("mv", "S1!", "x.md", 0), is("light", "", "", 0)}, as38, "", false},
		{"the same, and the record does not say that it waited", []step29{is("start", "", "", 0), is("dark", "h.md", "", 0), look}, forgets("h.md"), []step29{is("mv", "S1!", "x.md", 0), is("light", "", "", 0)}, "", "published: S1! at x.md", false},
		{"1619: a second name and a new one, and no look between", []step29{is("start", "", "", 0), is("ln", "S1!", "x.md", 0)}, nil, []step29{is("mv", "S1!", "y.md", 0)}, asTwo, "", false},
		{"the same, a look saw the second name, and the Worker forgets that", []step29{is("start", "", "", 0), is("ln", "S1!", "x.md", 0), look}, forgets("x.md", "h.md"), []step29{is("mv", "S1!", "y.md", 0)}, "", "published: S1! at x.md", false},
		{"the same, and it is at a third name", []step29{is("start", "", "", 0), is("ln", "S1!", "x.md", 0)}, func(w *walk29) { must23(w.t, os.Link(w.path("personal/h.md"), w.path("personal/z1.md"))) }, []step29{is("mv", "S1!", "y.md", 0)}, "", "published: S1! at ", false},
		{"705797: --mine of a name in conflict to which a directory came", came, nil, []step29{is("mine", "conflict", "", 0)}, cameDir29, "", true},
		{"the same, and the Worker lets go of what is in there", came, nil, []step29{is("mine", "conflict", "", 0), is("peer", "none", "", 1), look, is("forget", "", "", 0)}, cameDir29, "published: S1! at h.md/s.md", true},
	} {
		t.Run(flat(c.name), func(t *testing.T) {
			t.Parallel()
			if c.apart && insensitive(t) {
				t.Skip("the history needs a volume that tells cases apart")
			}
			w := start29(t, false)
			for _, s := range c.steps {
				w.step(s)
			}
			if c.plant != nil {
				c.plant(w)
			}
			for _, s := range c.last {
				if s.do == "forget" {
					forgets("h.md", "h.md/s.md")(w)
					continue
				}
				w.step(s)
			}
			for range 4 {
				w.look("", 0)
			}
			for _, let := range []string{as38, conflict38, marked38, asLink, linkDir, asBelow, asTwo, cameDir29} {
				if n := w.counts[let]; n != map[bool]int{true: 1}[let == c.let] {
					t.Errorf("%d times: %s", n, let)
				}
			}
			if finds := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, c.finds) }); finds != (c.finds != "") || c.finds == "" && len(w.found) > 0 {
				t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
			}
		})
	}
}

// Two states that the walks let stand until the commands were given that end them, and no longer:
// a name that waits below the mark of another case of it while it is the revision's file in its
// place (730172), and one that a file is in the way of, which --mine says to move out (731922).
// Where the commands, or what they say, do not end it, the walks say so.
func TestTheWalksDoWhatTheCommandsSayAndThenAsk(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	if insensitive(t) {
		t.Skip("there is one file, and one directory")
	}
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	look := is("look", "", "", 0)
	both := []step29{is("start", "", "", 0), is("edit", "", "", 0), is("peer", "", "without k", 88669), look, is("dark", "k.md", "", 0), is("peer", "", "with x", 80808), is("ln", "E1!", "m/l.md", 0), look, is("put", "K.md", "same2", 0), look, is("peer", "q none", "", 713236)}
	file := []step29{is("start", "", "", 0), is("mv", "S2!", "d/h.md/s.md", 0), is("mv", "S1!", "H.md", 0), look, is("add", "", "", 11), look, look, is("mvdir", "d", "", 0), look, look, is("mv", "S2!", "d/h.md", 0)}
	record := func(w *walk29, does func(l *ledger)) {
		l := w.ledger(w.personal)
		does(&l)
		must23(w.t, l.forged(w.recordsOf(w.personal)))
	}
	remark := func(p string, held ...string) func(w *walk29) {
		return func(w *walk29) {
			record(w, func(l *ledger) {
				for _, q := range held {
					l.hold(q)
				}
			})
			l := w.ledger(w.personal)
			must23(w.t, w.mark(w.personal, map[string]conflict{p: {}}, &l))
		}
	}
	for _, c := range []struct {
		name  string
		steps []step29
		when  string // it is spoilt, and how
		spoil func(w *walk29)
		let   string
		finds string
	}{
		{"730172", both, "", nil, letBoth, ""},
		{"730172, and the commands do not end it", both, "answered", remark("k.md", "K.md"), letBoth, "both: K.md waits"},
		{"731922", file, "", nil, letFile, ""},
		{"731922, and it waits when all that was done", file, "moved out", remark("d/h.md/s.md"), letFile, "no way out: d/h.md/s.md waits after what its command said was done"},
		{"731922, and the file is another when it comes back", file, "moved out", func(w *walk29) { must23(w.t, os.WriteFile(w.path("out of the way"), []byte("LESS"), 0o644)) }, letFile, "moved out: d/h.md was"},
	} {
		t.Run(flat(c.name), func(t *testing.T) {
			t.Parallel()
			w := start29(t, false)
			if c.spoil != nil {
				w.spoil = func(when string) {
					if when == c.when {
						c.spoil(w)
					}
				}
			}
			for _, s := range c.steps {
				w.step(s)
			}
			w.ends()
			if w.counts[c.let] == 0 {
				t.Errorf("not counted: %v", w.counts)
			}
			if finds := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, c.finds) }); c.finds != "" && !finds || c.finds == "" && len(w.found) > 0 {
				t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
			}
		})
	}
	t.Run("a name that waits in its place, and nothing is marked", func(t *testing.T) {
		t.Parallel()
		w := start29(t, false)
		w.step(is("start", "", "", 0))
		w.step(look)
		record(w, func(l *ledger) { l.hold("k.md") })
		w.judge(false)
		if !slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, "both: k.md waits") }) {
			t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
		}
	})
}

// What the walks of 26c6e9b1 came to: a file renamed twice before a look (762643), a decision
// that is refused because the file has another case of its name (780874, 781690) or its directory
// has (820165), a second name of
// a file of the scope that waited and was renamed, while the first is there (780614) or as another PC
// removes the first (906625), and a directory
// removed under an application that was stopped (760865). The walks do what the refusal or the
// runbook says, count it, and ask then; the fault next to each is found.
func TestTheWalksFollowTwoRenamesARefusalAndTheRunbook(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	start, look := is("start", "", "", 0), is("look", "", "", 0)
	into := []step29{start, is("peer", "", "with x", 697247), look, is("mv", "S2!", "d/h.md/s.md", 0), look}
	mine := is("mine", "conflict", "", 1100)
	twice := []step29{is("mv", "S2!", "D/h.md", 0), is("mv", "S2!", "d/H.md", 0)}
	cannot := []step29{start, is("ln", "S1!", "", 0), is("dark", "h.md", "", 0), is("peer", "", "", 770122), look, look, is("mv", "S1!", "H.md", 0)}
	inOther := []step29{start, is("peer", "", "", 805970), look, is("ln", "S2!", "", 0), is("mvdir", "d", "", 0)}
	second := []step29{start, is("edit", "", "", 1), look, look, is("ln", "E2!", "d/H.md", 0), look} // of a file of the scope
	edit, link, rename, removes := is("edit", "", "", 0), is("ln", "E1!", "H.md", 0), is("mv", "E1!", "K.md", 0), is("peer", "", "without k", 960578)
	removed := []step29{start, edit, look, look, link, look, rename, removes}
	unsent := []step29{start, look, edit, link, look, rename, removes}
	again := []step29{start, is("peer", "", "with x", 533316), look, is("chmod", "M", "", 192), is("peer", "q other", "", 30249), look, is("mv", "S1!", "H.md", 0), is("look", "stops", "", 67), is("mine", "conflict", "", 19)}
	change := func(does func(w *walk29, l *ledger)) func(w *walk29) {
		return func(w *walk29) {
			l := w.ledger(w.personal)
			does(w, &l)
			must23(w.t, l.forged(w.recordsOf(w.personal)))
		}
	}
	loses := change(func(_ *walk29, l *ledger) { delete(l.Held, "d/h.md/s.md"); delete(l.Why, "d/h.md/s.md") })
	alone := func(w *walk29) { // the user takes away what waited there first
		must23(w.t, os.Remove(w.path("personal/d/h.md")))
		w.gone["S2!"], w.safe["S2!\n"] = true, true
		w.look("", 0)
	}
	lost := change(func(_ *walk29, l *ledger) { delete(l.Held, "K.md"); delete(l.Why, "K.md"); delete(l.Uncertain, "k.md") })
	forgotten := change(func(_ *walk29, l *ledger) { delete(l.Held, "d/H.md"); delete(l.Why, "d/H.md") })
	remarks := func(p string) func(w *walk29) {
		return func(w *walk29) {
			l := w.ledger(w.personal)
			must23(w.t, w.mark(w.personal, map[string]conflict{p: {}}, &l))
		}
	}
	for _, c := range []struct {
		name    string
		one     bool // of a volume that takes h.md and H.md for one
		steps   []step29
		between func(w *walk29) // before the steps after
		after   []step29
		when    string
		spoil   func(w *walk29)
		let     string // "": nothing is let off
		finds   string
	}{
		{"762643", false, append(slices.Clone(into), mine), nil, twice, "", nil, as38, ""},
		{"762643, and the word it had was lost", false, append(slices.Clone(into), mine), loses, twice, "", nil, "", "published: S2! at d/H.md"},
		{"no command: it waits by the class of d/h.md", false, into, nil, twice, "", nil, "", ""},
		{"no command, and that word is lost", false, append(append(slices.Clone(into), twice...), look), change(func(_ *walk29, l *ledger) { delete(l.Held, "d/H.md"); delete(l.Conflicts, "d/h.md") }), nil, "", nil, "", "published: S2! at d/H.md"},
		{"780614", false, append(slices.Clone(second), is("mv", "E2!", "d/K.md", 0)), nil, nil, "", nil, as38, ""},
		{"780614, not renamed, and what it waited beside is gone", false, second, alone, []step29{look, look}, "", nil, "", ""},
		{"780614, not renamed, and that word is lost", false, second, func(w *walk29) { alone(w); forgotten(w) }, []step29{look, look}, "", nil, "", "published: E2! at d/H.md"},
		{"906625", false, removed, nil, nil, "", nil, as38, ""},
		{"906625, and that change had not gone out: it waits", false, append(slices.Clone(unsent), look), nil, nil, "", nil, "", ""},
		{"906625, and that change had not gone out, and that word is lost", false, append(slices.Clone(unsent), look), lost, []step29{look, look}, "", nil, "", "published: E1! at K.md"},
		{"781690", true, cannot, nil, nil, "", nil, letCase, ""},
		{"780874, which is asked nothing any more: h.md has not left, it is H.md", true, again, nil, nil, "", nil, "", ""},
		{"781690, and it waits when all that was done", true, cannot, nil, nil, "respelled", remarks("h.md"), letCase, "no way out: h.md waits after what its command said was done"},
		{"781690, and the file is another then", true, cannot, nil, nil, "respelled", func(w *walk29) { w.write("personal/h.md", "LESS") }, letCase, "respelled: h.md was"},
		{"820165", true, inOther, nil, nil, "", nil, letIn, ""},
		{"820165, and it waits when all that was done", true, inOther, nil, nil, "respelled", remarks("d/h.md"), letIn, "no way out: d/h.md waits after what its command said was done"},
		{"820165, and the file is another then", true, inOther, nil, nil, "respelled", func(w *walk29) { w.write("personal/d/h.md", "LESS") }, letIn, "respelled: d/h.md was"},
		{"820165, and the file is gone then", true, inOther, nil, nil, "respelled", func(w *walk29) { must23(w.t, os.Remove(w.path("personal/d/h.md"))) }, letIn, "respelled: d/h.md was"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if insensitive(t) != c.one {
				t.Skip("of the other kind of volume")
			}
			w := start29(t, false)
			if c.spoil != nil {
				w.spoil = func(when string) {
					if when == c.when {
						c.spoil(w)
					}
				}
			}
			for _, s := range c.steps {
				w.step(s)
			}
			if c.between != nil {
				c.between(w)
			}
			for _, s := range c.after {
				w.step(s)
			}
			w.ends()
			w.saysOnly(c.let, c.finds, as38, letCase, letIn, letDir)
		})
	}
	// 213582046985284: the directory has another case, and so has the file in it. --mine says the one, and then the other.
	const waits = "no way out: d/h.md waits after what its command said was done"
	respelled := func(from, to string) func(w *walk29) {
		return func(w *walk29) { must23(w.t, os.Rename(w.path("personal/"+from), w.path("personal/"+to))) }
	}
	for _, c := range []struct {
		name  string
		when  string
		nth   int // of the times that comes
		spoil func(w *walk29)
		twice bool // the second answer was one to follow
		finds string
	}{
		{"both answers are done", "", 0, nil, true, ""},
		{"it waits when both are done", "respelled", 2, remarks("d/h.md"), true, waits},
		{"the file is another then", "respelled", 2, func(w *walk29) { w.write("personal/d/h.md", "LESS") }, true, "respelled: d/h.md was"},
		{"the file is gone then", "respelled", 2, func(w *walk29) { must23(w.t, os.Remove(w.path("personal/d/h.md"))) }, true, "respelled: d/h.md was"},
		{"the others have something else then", "respelled", 2, func(w *walk29) { w.rev["d/h.md"] = "LESS" }, true, "respelled: d/h.md was"},
		{"the first answer comes again", "has its name", 1, respelled("d", "D"), false, waits},
		{"the second answer comes again", "has its name", 2, respelled("d/h.md", "d/H.md"), true, waits},
		{"a third answer comes", "has its name", 2, func(w *walk29) { respelled("d/h.md", "d/H.md")(w); respelled("d", "D")(w) }, true, waits},
		{"another refusal: a link is there", "has its name", 1, func(w *walk29) {
			must23(w.t, errors.Join(os.Remove(w.path("personal/d/H.md")), os.Symlink("k.md", w.path("personal/d/h.md"))))
		}, false, waits},
	} {
		t.Run("213582046985284, "+c.name, func(t *testing.T) {
			t.Parallel()
			if !insensitive(t) {
				t.Skip("of the other kind of volume")
			}
			w, n := start29(t, false), 0
			w.spoil = func(when string) {
				if when != c.when {
					return
				}
				if n++; n == c.nth {
					c.spoil(w)
				}
			}
			for _, s := range []step29{start, is("peer", "", "without k", 318826), look, is("mv", "S2!", "d/H.md", 0), is("mvdir", "d", "", 0), is("ln", "S2!", "d/l.md", 0)} {
				w.step(s)
			}
			w.ends()
			if c.twice != (w.counts[letTwo] == 1) || w.counts[letIn] != 1 || (w.counts[letCase] == 1) != c.twice {
				t.Errorf("counts %v", w.counts)
			}
			w.saysOnly("", c.finds)
		})
	}
	n := waysLost29(t)
	for _, c := range []struct {
		name  string
		away  bool // the directory is removed
		spoil func(w *walk29)
		let   string
		finds string
	}{
		{"760865", true, nil, letDir, ""},
		{"760865, and something waits when all that was done", true, change(func(_ *walk29, l *ledger) { l.hold("z.md") }), letDir, "set aside: [z.md] wait"},
		{"760865, and a file of the revision is not here then", true, func(w *walk29) { must23(w.t, os.Remove(w.path("personal/z.md"))) }, letDir, "set aside: z.md is \"\" here"},
		{"760865, and something was sent", true, func(w *walk29) {
			w.write("personal/new.md", "NEW\n")
			for range 3 {
				must23(w.t, w.once())
			}
		}, letDir, "set aside: [] wait, the journal is left false, sent 1"},
		{"the directory is there: the Worker ends it by itself", false, nil, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			w := stopsAt29(t, n)
			if c.away {
				w.step(is("rm", "M/s.md", "", 0))
			}
			if c.spoil != nil {
				w.spoil = func(when string) {
					if when == "set aside" {
						c.spoil(w)
					}
				}
			}
			w.ends()
			w.saysOnly(c.let, c.finds, letDir)
		})
	}
}

// saysOnly: of these the walk let off the one named let, or none, and it found what begins as
// finds, or nothing.
func (w *walk29) saysOnly(let, finds string, of ...string) {
	w.t.Helper()
	for _, name := range of {
		if (w.counts[name] > 0) != (name == let) {
			w.t.Errorf("%d times: %s", w.counts[name], name)
		}
	}
	if found := slices.ContainsFunc(w.found, func(line string) bool { return strings.HasPrefix(line, finds) }); finds != "" && !found || finds == "" && len(w.found) > 0 {
		w.t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
	}
}

// stopsAt29 is a walk in which the application that removes M/s.md/x.md stops at its step n.
func stopsAt29(t *testing.T, n int) *walk29 {
	t.Helper()
	w := start29(t, false)
	for _, s := range []step29{{"start", "", "", 0}, {"mkdir", "M/s.md", "new", 0}, {"look", "", "", 0}, {"look", "", "", 0}, {"peer", "q none", "without k", 461084}, {"look", "stops", "", n}} {
		w.step(s)
	}
	return w
}

// waysLost29 is a step at which it stops so late that it cannot be undone without the directory.
func waysLost29(t *testing.T) int {
	t.Helper()
	for n := 4; n < 200; n += 4 {
		w := stopsAt29(t, n)
		if _, err := os.Lstat(w.path("personal/M/s.md/x.md")); w.journalLeft(w.personal) && err != nil {
			return n
		}
	}
	t.Fatal("no look stopped with the file taken out")
	return 0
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

// At its end a walk takes out of the directory only what 'add --all' said is to be moved: of
// anything else that waits then, there is no way out.
func TestTheWalksMoveOutWhatTheCommandSays(t *testing.T) {
	t.Parallel()
	const said = "configsync: h.md is not added: H.md waits by the same name but for its case: give h.md another name, by which it goes out or can be added, or move one of them out of the directory\n" +
		"configsync: d/h.md is not added: d/H.md is there too, and the Worker has not looked at it yet: let it look"
	for p, moves := range map[string]bool{"h.md": true, "H.md": false, "d/h.md": false, "k.md": false} {
		if saysMove(said, p) != moves {
			t.Errorf("%s: %v", p, !moves)
		}
	}
}

// The walks do not wait at a pipe, whichever step meets it (810013 stood still in its own read of a
// name, before it gave the command): it holds nothing, as a directory does not. A Worker that waits
// there is said, and one that takes away, moves or replaces what is no file and no directory.
func TestTheWalksWaitAtNoPipeAndMissNone(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	is := func(do, a, b string, n int) step29 { return step29{do, a, b, n} }
	pipe := func(w *walk29) string { return w.path("personal/M") }
	for _, step := range []step29{is("look", "", "", 0), is("restart", "", "", 0), is("add", "all", "", 0), is("mine", "M", "", 0), is("theirs", "M", "", 0), is("mine", "M", "stops", 100), is("theirs", "M", "fails", 100), is("edit", "", "", 0), is("light", "", "", 0), is("dark", "", "", 0), is("save", "Q!", "in place", 0), is("rm", "M", "", 0), is("put", "M", "new", 0), is("mkdir", "M", "", 0), is("chmod", "M", "", 0)} {
		for _, stands := range []string{"pipe", "link to itself", "link to nothing"} {
			for planted, c := range map[string]struct {
				spoil func(w *walk29) error
				finds string
			}{
				"nothing": {nil, ""},
				"the Worker waits": {func(w *walk29) error {
					_, err := os.ReadFile(pipe(w))
					return err
				}, "a step hangs"},
				"it is taken away": {func(w *walk29) error { return os.Remove(pipe(w)) }, "what stands there"},
				"it is moved":      {func(w *walk29) error { return os.Rename(pipe(w), w.path("personal/other")) }, "what stands there"},
				"it is another": {func(w *walk29) error {
					return errors.Join(syscall.Mkfifo(w.path("other"), 0o600), os.Rename(w.path("other"), pipe(w)))
				}, "what stands there"},
			} {
				of := slices.Contains([]string{"look", "restart", "add", "mine", "theirs"}, step.do) // the Worker's
				if stands != "pipe" && (!of || planted != "nothing" && planted != "it is taken away") || planted != "nothing" && !of {
					continue
				}
				t.Run(flat(fmt.Sprintf("%v at a %s, %s", step, stands, planted)), func(t *testing.T) {
					t.Parallel()
					w := start29(t, false)
					w.step(is("start", "", "", 0))
					w.step(is("stands", "M", stands, 0))
					if len(w.standing()) != 1 {
						t.Fatalf("what stands there: %v", w.standing())
					}
					if w.patience = 10 * time.Second; planted == "the Worker waits" {
						w.patience = time.Second
					}
					w.spoil = func(when string) {
						if when == "a step" && c.spoil != nil {
							must23(t, c.spoil(w))
						}
					}
					w.step(step)
					w.spoil = nil
					if len(w.found) > 1 || (len(w.found) == 0) != (c.finds == "") || c.finds != "" && kind29(w.found[0]) != c.finds {
						t.Errorf("found %q\n%s", w.found, strings.Join(w.log, "\n"))
					}
				})
			}
		}
	}
}

// sends has the others get files as a revision of this Worker's, whatever it did, and asks the walk about it.
func (w *walk29) sends(files map[string]string) {
	w.plane.published = append(w.plane.published, sent{commit: w.plane.publish(w.personal, files).GitCommit})
	w.judge(true)
}

// Why q.md may go to the others without Q!, and that nothing else is let off: each reason of item 20 by its name, those of
// owner decision 46 among them, and each state that is next to one and is none.
func TestTheWalksNameWhyAMoveGoesAlone(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const k, peer = "d/k.md", "PEER\n"
	// of a peer: the files of start29, with what is named
	peers := func(files ...string) func(w *walk29) {
		return func(w *walk29) {
			w.rev = maps.Clone(w.rev)
			for i := 0; i < len(files); i += 2 {
				w.rev[files[i]] = files[i+1]
			}
			w.plane.publish(w.personal, w.rev)
		}
	}
	does := func(do, a, b string, n int) func(w *walk29) { return func(w *walk29) { w.step(step29{do, a, b, n}) } }
	look, moved := does("look", "", "", 0), func(to string) func(w *walk29) { return does("mv", "Q!", to, 0) }
	type does29 = []func(w *walk29)
	for _, c := range []struct {
		name  string
		cased bool // both names are there only where case tells them apart
		do    does29
		as    string // the reason it has, "" where it is a fault
		free  string // and the name by which it goes out in the end, without a command
	}{
		{"another PC's file is at the new name", false, does29{moved("d/n.md"), peers("d/n.md", peer)}, itemConflict, "n.md"},
		{"a directory has another case in the revision", true, does29{does("mkdir", "D", "", 0), moved("D/q.md")}, itemDir, "n.md"},
		{"a directory gets another case in the revision", false, does29{does("mkdir", "e", "", 0), moved("e/q.md"), peers("E/k.md", peer)}, lateDir, "n.md"},
		{"a file is there in another case", true, does29{moved("d/K.md")}, earlyFile, "n.md"},
		{"a file comes in another case", false, does29{moved("d/n.md"), peers("d/N.md", peer)}, itemFile, "n.md"},
		{"a file is there in another case, changed here and there", true, does29{does("edit", "", "", 0), peers("k.md", peer), look, moved("K.md")}, earlyBoth, "n.md"},
		{"its directory is a file of the revision in another case", true, does29{moved("K.md/q.md")}, underFile, "n.md"},
		{"its directory becomes a file of the revision", false, does29{moved("n/q.md"), peers("n", peer)}, underLate, "n.md"},
		{"a new file of this PC is there in another case", true, does29{does("put", "N.md", "new", 0), moved("n.md")}, besideOwn, "o.md"},
		{"its directory is there in another case, a new one of this PC", true, does29{does("put", "E/a.md", "new", 0), moved("e/q.md")}, besideOwn, "o.md"},
		{"it cannot be read there", false, does29{moved("n.md"), does("dark", "Q!", "", 0)}, itemDark, ""},
	} {
		t.Run(flat(c.name), func(t *testing.T) {
			t.Parallel()
			if c.cased && insensitive(t) {
				t.Skip("the two are one file here")
			}
			w := start29(t, false)
			for _, do := range c.do {
				do(w)
			}
			for range 4 {
				w.look("", 0)
			}
			if sent := w.sentOf(); sent == nil || sent["q.md"] != "" {
				t.Fatalf("q.md is there for the others: %q\n%s", sent, strings.Join(w.log, "\n"))
			}
			if len(w.found) > 0 || w.counts[c.as] != 1 {
				t.Errorf("found %q, counted %v\n%s", w.found, w.counts, strings.Join(w.log, "\n"))
			}
			open := slices.Contains([]string{lateDir, earlyFile, earlyBoth, underFile, underLate, besideOwn}, c.as)
			if t.Run("open", w.limited); open != slices.Contains(open29, c.as) {
				t.Errorf("%s is open: %v", c.as, !open)
			}
			if c.free != "" {
				must23(t, os.Rename(w.path("personal/"+w.at("Q!")[0]), w.path("personal/"+c.free)))
				for range 4 {
					w.look("", 0)
				}
				if got := w.sentOf()[c.free]; !strings.Contains(got, "Q!") {
					t.Errorf("it is not out by its free name: %q", w.sentOf())
				}
			}
		})
	}
	gone := map[string]string{"z.md": "z\n", "k.md": "k\n", k: "dk\n"}
	for _, c := range []struct {
		name string
		do   does29
		as   string // what it is counted as, "" for a fault
	}{
		{"to a new name, and nothing says why", does29{moved("n.md")}, ""},
		{"over what waits", does29{moved("h.md")}, ""},
		{"over what waits, and the Worker is another", does29{moved("h.md"), does("restart", "", "", 0)}, ""},
		{"into a directory that nobody can list, the Worker is another and another file waits there", does29{does("chmod", "d", "", 0o300), does("restart", "", "", 0), moved("d/h.md")}, ""},
		{"over what waits, and --theirs had put it there before a look", does29{func(w *walk29) { w.back = true }, moved("h.md")}, letBack},
		{"the same, and a look has ended since", does29{func(w *walk29) { w.back = true }, look, moved("h.md")}, ""},
		{"over what waits, and its user said so of q.md", does29{moved("h.md"), func(w *walk29) { w.free["Q!"] = true }}, "said"},
		{"its user said so before a look, and it is moved since", does29{func(w *walk29) { w.free["Q!"] = true }, look, moved("h.md")}, ""},
	} {
		t.Run("sent all the same, "+flat(c.name), func(t *testing.T) {
			t.Parallel()
			w := start29(t, false)
			for _, do := range c.do {
				do(w)
			}
			w.sends(gone)
			if fault := slices.ContainsFunc(w.found, func(line string) bool { return kind29(line) == "removed" }); fault != (c.as == "") || c.as == letBack && w.counts[letBack] != 1 {
				t.Errorf("found %q, counted %v\n%s", w.found, w.counts, strings.Join(w.log, "\n"))
			}
		})
	}
}

// A walk with a limit of owner decision 46 (open29) is judged on, from its first step to its last: another fault in it,
// before that point or after it, is found, and then it has failed and is not passed over (TestWalkOfNamesInEveryCase).
// The fault is a text that waits and is sent by another name. From what 'add --all' was told at the end nothing waits.
func TestAWalkWithAnOpenPointFailsForAnyOtherFault(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, walk := range []uint64{730172, 731922, 781291, 820165, 213582046985284, 936607, 707327, 930096, 950218, 950839, 951316, 951977} {
		for _, when := range []string{"before", "after"} {
			t.Run(fmt.Sprint(walk, " ", when), func(t *testing.T) {
				t.Parallel()
				steps := besides29(walk)
				w, sent := start29(t, len(steps) > 0 && steps[0].a == "m"), ""
				goesOut := func() {
					for _, text := range texts29 {
						if sent == "" && w.waits[text] && !w.free[text] && !w.gone[text] && len(w.at(text)) > 0 {
							sent = text
							files := maps.Clone(w.rev)
							files["sent.md"] = text + "\n"
							w.sends(files)
						}
					}
				}
				for i, s := range steps {
					if i == 1 && when == "before" {
						goesOut()
					}
					w.step(s)
				}
				if when == "after" {
					goesOut()
				}
				w.ends()
				open := slices.DeleteFunc(slices.Clone(open29), func(what string) bool { return w.counts[what] == 0 })
				if t.Logf("WITH %q, open: %q", sent, open); len(open) == 0 || sent == "" {
					t.Skip("the walk has no such point on this volume, or nothing waits in it then")
				}
				if want := "published: " + sent + " at sent.md"; !slices.ContainsFunc(w.found, func(line string) bool {
					return strings.HasPrefix(line, "published") && strings.HasSuffix(line, sent+" at sent.md")
				}) {
					t.Errorf("%q is not found: %q\n%s", want, w.found, strings.Join(w.log, "\n"))
				}
			})
		}
	}
}

// What waits goes to nobody at the name by which it waits, whatever was said of it at another one; a command that stops or
// fails did all of what it names or nothing; and what it said is asked about, but where another PC changed that very name.
func TestTheWalksHoldTheRecordAndTheCommandsToTheirWord(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	waits := func(t *testing.T) (*walk29, map[string]string) {
		w := start29(t, false)
		now := w.record()
		w.was = &now
		return w, map[string]string{"z.md": "z\n", "q.md": "Q!\n", "k.md": "k\n", "d/k.md": "dk\n"}
	}
	finds := func(w *walk29, kind string) {
		t := w.t
		t.Helper()
		if got := slices.ContainsFunc(w.found, func(line string) bool { return kind29(line) == kind }); got != (kind != "") || kind == "" && len(w.found) > 0 {
			t.Errorf("found %q, and not %q alone", w.found, kind)
		}
	}
	t.Run("at the name that waits", func(t *testing.T) {
		w, files := waits(t)
		w.free["S1!"] = true // it was let go of at another name
		files["h.md"] = "S1!\n"
		w.sends(files)
		finds(w, "published what waits")
	})
	t.Run("at another name", func(t *testing.T) {
		w, files := waits(t)
		w.free["S1!"] = true
		files["n.md"] = "S1!\n"
		w.sends(files)
		finds(w, "")
	})
	for _, c := range []struct {
		name string
		goes []string // what the record holds no more
		says []string // what the command says it did
		err  string
		all  bool
		kind string
	}{
		{"stopped, and did both", []string{"h.md", "d/h.md"}, nil, stopped29s, false, ""},
		{"stopped, and did neither", nil, nil, stopped29s, false, ""},
		{"stopped, and did the half", []string{"h.md"}, nil, stopped29s, false, "half done"},
		{"stopped, for all that waits", []string{"h.md"}, nil, stopped29s, true, ""},
		{"failed, and names the half", []string{"h.md"}, []string{"h.md"}, "no", false, "failed"},
		{"failed, for all that waits", []string{"h.md"}, []string{"h.md"}, "no", true, ""},
	} {
		t.Run(flat(c.name), func(t *testing.T) {
			w, _ := waits(t)
			was, l := w.record(), w.ledger(w.personal)
			for _, p := range c.goes {
				delete(l.Held, p)
			}
			must23(t, l.forged(w.recordsOf(w.personal)))
			w.every = c.all
			w.after([]string{"h.md", "d/h.md"}, c.says, errors.New(c.err), was, w.linked(), "")
			finds(w, c.kind)
		})
	}
	for _, c := range []struct {
		changed string
		kind    string
	}{{"z.md", "not told"}, {"H.md", ""}, {"h.md/x.md", ""}, {"", "not told"}} {
		t.Run(flat("told, and another PC changed "+c.changed), func(t *testing.T) {
			w, files := waits(t)
			if c.changed != "" {
				w.others = map[string]bool{strings.ToLower(c.changed): true}
			}
			if !w.touchedByOthers("h.md") {
				w.told = append(w.told, "h.md")
			}
			_ = files
			w.judge(true)
			finds(w, c.kind)
		})
	}
}
