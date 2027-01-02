//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// shutAway is a way to put something at the name p, or at that of its directory, so that a look does not see what is at p.
type shutAway struct {
	name, p   string
	hides     bool // no look sees whether anything is at p
	put, away func(r *row23) error
}

// shutAways are those of round 28, and none. (As root every directory can be listed, and the tests are skipped: mayListAll.)
func shutAways(t *testing.T) []shutAway {
	mode := func(m os.FileMode) func(r *row23) error {
		return func(r *row23) error { return os.Chmod(r.path("personal/d"), m) }
	}
	none := func(*row23) error { return nil }
	elsewhere := t.TempDir()
	return []shutAway{
		{"nothing", "d/q.md", false, none, none},
		{"its directory can be neither listed nor entered", "d/q.md", true, mode(0), mode(0o755)},
		{"its directory cannot be listed", "d/q.md", true, mode(0o300), mode(0o755)},
		{"a directory that nobody can list is at the name", "q.md", true,
			func(r *row23) error { return os.Mkdir(r.path("personal/q.md"), 0) },
			func(r *row23) error {
				return errors.Join(os.Chmod(r.path("personal/q.md"), 0o755), os.Remove(r.path("personal/q.md")))
			}},
		{"a directory is at the name", "q.md", false,
			func(r *row23) error { return os.Mkdir(r.path("personal/q.md"), 0o755) },
			func(r *row23) error { return os.Remove(r.path("personal/q.md")) }},
		{"a file that is too large is at the name", "q.md", false,
			func(r *row23) error { return os.WriteFile(r.path("personal/q.md"), make([]byte, 3<<20), 0o644) },
			func(r *row23) error { return os.Remove(r.path("personal/q.md")) }},
		{"its directory is a link now", "d/q.md", false,
			func(r *row23) error {
				return errors.Join(os.Remove(r.path("personal/d")), os.Symlink(elsewhere, r.path("personal/d")))
			},
			func(r *row23) error { return os.Remove(r.path("personal/d")) }},
		{"a link is at the name", "q.md", false,
			func(r *row23) error { return os.Symlink(filepath.Join(elsewhere, "no"), r.path("personal/q.md")) },
			func(r *row23) error { return os.Remove(r.path("personal/q.md")) }},
	}
}

// Round 28, R28-M1: a file of the scope is moved over one that waits, a copy of it is made then, and the looks until the
// Worker is stopped cannot see what is at its old name. Their record says so (file.unsafe), and not that the file was seen
// there: so that the copy is older than the record says nothing of when it was made, and no copy releases the removal.
func TestReport28ACopyBesideWhatNobodyCouldRead(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, h := range shutAways(t) {
		for _, looks := range []int{1, 2, 4} {
			for _, offline := range []bool{false, true} {
				for _, before := range []bool{true, false} {
					t.Run(fmt.Sprintf("%s; %d looks; the Control Plane is away: %v; put right before the start: %v", h.name, looks, offline, before), func(t *testing.T) {
						t.Parallel()
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						r.real()
						do := func(err error) {
							t.Helper()
							if err != nil {
								t.Fatal(err)
							}
						}
						r.wr("h.md", "WAITS\n")
						r.peer(h.p, "Q\n")
						r.looks(3)
						aStep()
						r.mv(h.p, "h.md")
						do(h.put(r))
						aStep()
						r.wr("x.md", "Q\n")
						aStep()
						if offline {
							r.plane.publishErr = errors.New("nobody is there")
						}
						for range looks {
							_ = r.once()
						}
						why := r.ledger(r.personal).Why[h.p]
						if before {
							do(h.away(r))
						}
						r.restart()
						r.real()
						if !before {
							_ = r.once()
							do(h.away(r))
						}
						r.plane.publishErr = nil
						r.someLooks(8)
						if r.removes(h.p) || !r.asks(h.p) {
							t.Fatalf("%s is removed at the others: %v; asked about: %v; the record said %q; %s", h.p, r.removes(h.p), r.asks(h.p), why, r.statusLines())
						}
						if asked := len(r.ledger(r.personal).Uncertain); asked != 1 {
							t.Errorf("%d questions; %s", asked, r.statusLines())
						}
						r.cmd("mine", h.p)
						r.looks(4)
						if got := r.filesOf(r.personal); !r.removes(h.p) || got["x.md"] != "Q\n" || got["h.md"] != "" || len(r.ledger(r.personal).Uncertain) > 0 || len(r.errs) > 0 {
							t.Errorf("after --mine the others have %q; %q; %s", got, r.errs, r.statusLines())
						}
					})
				}
			}
		}
	}
}

// What a look said of where a file may be stands while a later one cannot see its name: that one knows no more.
func TestReport28WhatWasSaidStandsWhileNobodySees(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, h := range shutAways(t) {
		if !h.hides && h.name != "a link is at the name" {
			continue
		}
		for _, off := range []bool{false, true} {
			for _, said := range []int{1, 2} {
				for _, again := range []bool{false, true} {
					for _, copied := range []bool{false, true} {
						t.Run(fmt.Sprintf("%s; moved while it is off: %v; %d looks say it, and one does not see; another start: %v; a copy: %v", h.name, off, said, again, copied), func(t *testing.T) {
							t.Parallel()
							r := &row23{env: newEnv(t)}
							r.plane.scopes = []*Scope{r.personal}
							r.real()
							r.wr("h.md", "WAITS\n")
							r.peer(h.p, "Q\n")
							r.looks(3)
							aStep()
							r.plane.publishErr = errors.New("nobody is there")
							r.mv(h.p, "h.md")
							if off {
								r.restart()
								r.real()
							}
							for range said {
								_ = r.once()
							}
							if copied {
								aStep()
								r.wr("x.md", "Q\n")
								aStep()
							}
							if err := h.put(r); err != nil {
								t.Fatal(err)
							}
							_ = r.once()
							if again {
								r.restart()
								r.real()
							}
							if err := h.away(r); err != nil {
								t.Fatal(err)
							}
							r.plane.publishErr = nil
							r.someLooks(8)
							if r.removes(h.p) || !r.asks(h.p) {
								t.Errorf("%s is removed at the others: %v; asked about: %v; %s", h.p, r.removes(h.p), r.asks(h.p), r.statusLines())
							}
						})
					}
				}
			}
		}
	}
}

// What it costs that the word of a look stands, and that a record which says anything else of a name than that its file
// was there lets no copy go with its removal (limit 29 of ADR-037, (pa)): R28-L1 and L28-1 of round 28, beside
// TestReport27WhatItCostsThatTheWordStands. q.md is renamed while the Worker is off and nothing else is touched then, and
// the Worker is stopped again before the new name went out (cut) or not. Each is one question that one --mine ends.
func TestReport28WhatItCosts(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	forged := func(r *row23, do func(l *ledger)) {
		r.t.Helper()
		l := r.ledger(r.personal)
		do(&l)
		must23(r.t, l.forged(r.recordsOf(r.personal)))
	}
	mark := func(r *row23, mine string) {
		forged(r, func(l *ledger) {
			l.mark(map[string]conflict{"u.md": {Base: l.Files["u.md"], Mine: mine, Theirs: l.Files["u.md"]}}, "")
		})
	}
	for _, c := range []struct {
		name      string
		asks, cut int  // how often q.md is asked about: with one start, and with one that was cut short
		waits     bool // h.md does
		margin    bool // the looks count what was touched in the 30 s before a record as touched since (lookMargin)
		was       func(r *row23)
	}{
		{name: "nothing waits", was: func(*row23) {}},
		{name: "a file waits, and is left alone", waits: true, was: func(*row23) {}},
		{name: "a file waits, and was saved just before the stop, while the Worker ran", cut: 1, waits: true, margin: true, was: func(r *row23) {
			saveByRename(r.t, r.path("personal/h.md"), "WAITS 2\n")
			_ = r.once()
		}},
		{name: "nothing waits, and a directory that nobody can list is there", cut: 1, was: func(r *row23) {
			must23(r.t, os.Mkdir(r.path("personal/s"), 0))
			r.looks(2)
		}},
		{name: "a file waits for a decision, and holds the same", asks: 1, cut: 1, was: func(r *row23) {
			r.wr("u.md", "Q\n")
			mark(r, r.ledger(r.personal).Files["q.md"])
			r.looks(2)
		}},
		{name: "a file waits for a decision, and holds something else", was: func(r *row23) {
			r.wr("u.md", "U 2\n")
			mark(r, r.ledger(r.personal).Files["z.md"])
			r.looks(2)
		}},
		{name: "a file waits and was saved while it was off, and another save is not sent yet", asks: 1, cut: 1, waits: true, was: func(r *row23) {
			r.wr("u.md", "U 2\n")
			_, _ = r.once(), r.once()
			saveByRename(r.t, r.path("personal/h.md"), "WAITS 2\n")
		}},
		{name: "the same, and the other file is in question instead", asks: 1, cut: 1, waits: true, was: func(r *row23) {
			r.wr("u.md", "U 2\n")
			mark(r, r.ledger(r.personal).Files["z.md"])
			r.looks(2)
			saveByRename(r.t, r.path("personal/h.md"), "WAITS 2\n")
		}},
		{name: "the same, and no other file differs", cut: 1, waits: true, was: func(r *row23) {
			saveByRename(r.t, r.path("personal/h.md"), "WAITS 2\n")
		}},
		{name: "a file waits, and no look has come by since a command had it wait", cut: 1, waits: true, was: func(r *row23) {
			forged(r, func(l *ledger) { delete(l.Why, "h.md") })
		}},
		{name: "a file waits for a decision, and nothing was there when a look last came by", cut: 1, was: func(r *row23) {
			r.wr("u.md", "U 2\n")
			mark(r, absent)
		}},
		{name: "q.md was moved over a file that waits, a look saw it, and both were put back", asks: 1, cut: 1, waits: true, was: func(r *row23) {
			r.mv("q.md", "h.md")
			_ = r.once()
			r.restart()
			r.mv("h.md", "q.md")
			r.wr("h.md", "WAITS\n")
		}},
		{name: "the same, and a look saw it put back", waits: true, was: func(r *row23) {
			r.mv("q.md", "h.md")
			_ = r.once()
			r.restart()
			r.mv("h.md", "q.md")
			r.wr("h.md", "WAITS\n")
			_ = r.once()
		}},
	} {
		for _, cut := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s; the first start is cut short: %v", c.name, cut), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				if c.waits {
					r.wr("h.md", "WAITS\n")
				}
				r.peer("q.md", "Q\n", "u.md", "U\n")
				r.looks(3)
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/s"), 0o755) })
				aStep()
				r.plane.publishErr = errors.New("nobody is there")
				c.was(r)
				aStep()
				r.mv("q.md", "n.md")
				aStep()
				want := c.asks
				start := func() {
					if r.restart(); c.margin {
						r.real()
					}
				}
				if cut {
					want = c.cut
					start()
					_ = r.once()
				}
				start()
				r.plane.publishErr = nil
				r.someLooks(6)
				if got := r.asks("q.md"); got != (want > 0) || got == r.removes("q.md") {
					t.Fatalf("asked about: %v, not %v; removed at the others: %v; %s", got, want > 0, r.removes("q.md"), r.statusLines())
				}
				if want > 0 {
					r.cmd("mine", "q.md")
					r.looks(4)
				}
				if got := r.filesOf(r.personal); got["q.md"] != "" || got["n.md"] != "Q\n" || r.asks("q.md") {
					t.Errorf("the others have %q; %s", got, r.statusLines())
				}
			})
		}
	}
}

// The record that was found at the start says that q.md was not put here yet. The Worker puts it there then, and it is
// moved over a file that waits before a look has seen it. A file of the same content made before the start is no new name
// of it: the record did not have the file at its name, so it does not say what has become of it.
func TestReport28TheRecordSaysThatTheFileWasNeverHere(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "WAITS\n")
	r.peer("q.md", "Q\n")
	r.looks(3)
	aStep()
	r.plane.publishErr = errors.New("nobody is there")
	r.wr("x.md", "Q\n")
	_ = r.once()
	must23(t, os.Remove(r.path("personal/q.md")))
	l := r.ledger(r.personal)
	l.Unplaced = map[string]bool{"q.md": true}
	must23(t, l.forged(r.recordsOf(r.personal)))
	r.restart()
	moved := ""
	r.syncer.fault = func(step, _ string) error {
		if moved == "" && !r.ledger(r.personal).Unplaced["q.md"] && fileHoldsOrNone(r.path("personal"), "q.md") == "Q\n" {
			moved = step
			r.mv("q.md", "h.md")
		}
		return nil
	}
	_ = r.once()
	if r.syncer.fault = nil; moved == "" {
		t.Fatalf("q.md was not put there; %s", r.statusLines())
	}
	r.plane.publishErr = nil
	r.someLooks(8)
	if r.removes("q.md") || !r.asks("q.md") {
		t.Errorf("q.md is removed at the others: %v; asked about: %v (moved at %q); %s", r.removes("q.md"), r.asks("q.md"), moved, r.statusLines())
	}
}

// movedAsItIsPut has one look, and moves d/q.md over h.md as soon as it holds text and the record has it so.
func movedAsItIsPut(r *row23, text string) {
	r.t.Helper()
	moved := false
	r.syncer.fault = func(string, string) error {
		if !moved && r.ledger(r.personal).Files["d/q.md"] == hashOf(text) && fileHoldsOrNone(r.path("personal"), "d/q.md") == text {
			moved = true
			r.mv("d/q.md", "h.md")
		}
		return nil
	}
	_ = r.once()
	if r.syncer.fault = nil; !moved {
		r.t.Fatalf("d/q.md was not put there; %s", r.statusLines())
	}
}

// What the record found at the start says of a name holds as long as no look since then failed to see it, and as long as
// the file is the one of then; where the first look failed, of none. Each row makes x.md before the start, and moves the file of the name over one that waits
// after it, at a time when no look has seen that file there.
func TestReport28TheRecordOfTheStartIsNoLongerWhatIsThere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name  string
		moves func(r *row23)
	}{
		{"its directory could not be entered since the start", func(r *row23) {
			must23(r.t, os.Chmod(r.path("personal/d"), 0))
			_ = r.once()
			must23(r.t, os.Chmod(r.path("personal/d"), 0o755))
			r.mv("d/q.md", "h.md")
		}},
		{"its directory could not be listed since the start", func(r *row23) {
			must23(r.t, os.Chmod(r.path("personal/d"), 0o300))
			_, _ = r.once(), r.once()
			must23(r.t, os.Chmod(r.path("personal/d"), 0o755))
			r.mv("d/q.md", "h.md")
		}},
		{"no look since the start could write down what it found", func(r *row23) {
			r.wr("new.md", "NEW\n")
			r.cannotWrite(2)
			r.mv("d/q.md", "h.md")
		}},
		{"no look since the start came to its end", func(r *row23) {
			r.syncer.fault = func(step, _ string) error {
				if step == "read" {
					return errors.New("cannot be read")
				}
				return nil
			}
			r.wr("new.md", "NEW\n")
			for range 2 {
				_ = r.once()
			}
			r.syncer.fault = nil
			r.mv("d/q.md", "h.md")
		}},
		{"another PC removed it and put it there again", func(r *row23) {
			_ = r.once()
			r.peer()
			r.looks(2)
			r.peer("d/q.md", "Q\n")
			movedAsItIsPut(r, "Q\n")
		}},
		{"another PC changed it, and the change was put there before anything else", func(r *row23) {
			r.wr("x.md", "Q 2\n")
			_ = r.once()
			r.restart()
			r.peer("d/q.md", "Q 2\n")
			movedAsItIsPut(r, "Q 2\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("d/q.md", "Q\n")
			r.looks(3)
			t.Cleanup(func() { _ = os.Chmod(r.path("personal/d"), 0o755) })
			aStep()
			r.plane.publishErr = errors.New("nobody is there")
			r.wr("x.md", "Q\n")
			_ = r.once()
			r.restart()
			c.moves(r)
			r.plane.publishErr = nil
			r.someLooks(8)
			if r.removes("d/q.md") || !r.asks("d/q.md") {
				t.Errorf("d/q.md is removed at the others: %v; asked about: %v; %s", r.removes("d/q.md"), r.asks("d/q.md"), r.statusLines())
			}
		})
	}
}

// A look that cannot see the name says nothing new of where its file is, whatever became of what waits: here the file is
// where it was. So the status does not say that it was moved, and its user is asked nothing.
func TestReport28NobodySeesAndNothingWasMoved(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, h := range shutAways(t) {
		if !h.hides || h.p != "d/q.md" {
			continue
		}
		for _, again := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s; another start: %v", h.name, again), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.peer(h.p, "Q\n")
				r.looks(3)
				aStep()
				must23(t, h.put(r))
				saveByRename(t, r.path("personal/h.md"), "WAITS 2\n")
				if again {
					r.restart()
				}
				for range 4 {
					_ = r.once()
					if why := r.ledger(r.personal).Why[h.p]; MovedTo(why) != "" {
						t.Fatalf("the status says of %s: %s", h.p, why)
					}
				}
				must23(t, h.away(r))
				r.someLooks(4)
				if got := r.filesOf(r.personal)[h.p]; r.asks(h.p) || r.removes(h.p) || got != "Q\n" {
					t.Errorf("asked about %s: %v; the others have %q; %s", h.p, r.asks(h.p), got, r.statusLines())
				}
			})
		}
	}
}

// What it costs that the record of the start says nothing of a name any more that the first look after it could not see, and
// of none where that look failed: a file that was renamed while the Worker was off is asked about, once.
func TestReport28WhatItCostsAfterTheStart(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	shut := func(r *row23, m os.FileMode) { must23(r.t, os.Chmod(r.path("personal/d"), m)) }
	for _, c := range []struct {
		name  string
		asks  bool
		first func(r *row23)
	}{
		{"the first look sees and ends", false, func(r *row23) { _ = r.once() }},
		{"the first look cannot list the directory", true, func(r *row23) {
			shut(r, 0o300)
			_ = r.once()
			shut(r, 0o755)
		}},
		{"the first look fails, and what waits was saved", true, func(r *row23) { r.cannotWrite(1) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "WAITS\n")
			r.peer("d/q.md", "Q\n")
			r.looks(3)
			t.Cleanup(func() { _ = os.Chmod(r.path("personal/d"), 0o755) })
			aStep()
			saveByRename(t, r.path("personal/h.md"), "WAITS 2\n")
			r.mv("d/q.md", "n.md")
			aStep()
			r.restart()
			c.first(r)
			r.someLooks(8)
			if got := r.asks("d/q.md"); got != c.asks || got == r.removes("d/q.md") {
				t.Fatalf("asked about: %v, not %v; removed at the others: %v; %s", got, c.asks, r.removes("d/q.md"), r.statusLines())
			}
			if c.asks {
				r.cmd("mine", "d/q.md")
				r.looks(4)
			}
			if got := r.filesOf(r.personal); got["d/q.md"] != "" || got["n.md"] != "Q\n" || r.asks("d/q.md") {
				t.Errorf("the others have %q; %s", got, r.statusLines())
			}
		})
	}
}

// A rename is on its way when the Worker is stopped, and a copy of the file was made after it. The record gives no reason
// for the old name then, as if the file were there. Before the first look the new name becomes one that waits: the
// directory it is in can no longer be listed, or the file is moved over one that waits.
func TestReport28TheRecordIsOfARenameOnItsWay(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name, to string
		then     func(r *row23)
	}{
		{"nobody can list the directory any more", "s/f.md", func(r *row23) { must23(r.t, os.Chmod(r.path("personal/s"), 0o300)) }},
		{"it is moved on over what waits", "n.md", func(r *row23) { r.mv("n.md", "h.md") }},
	} {
		for _, looks := range []int{1, 3} {
			t.Run(fmt.Sprintf("%s; %d looks", c.name, looks), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "WAITS\n")
				r.mkdir("s")
				r.peer("q.md", "Q\n")
				r.looks(3)
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/s"), 0o755) })
				aStep()
				r.plane.publishErr = errors.New("nobody is there")
				r.mv("q.md", c.to)
				aStep()
				r.wr("x.md", "Q\n")
				aStep()
				for range looks {
					_ = r.once()
				}
				c.then(r)
				r.restart()
				r.plane.publishErr = nil
				r.someLooks(8)
				if r.removes("q.md") || !r.asks("q.md") {
					t.Errorf("q.md is removed at the others: %v; asked about: %v; %s", r.removes("q.md"), r.asks("q.md"), r.statusLines())
				}
			})
		}
	}
}

// The same, and a revision comes to be written down before the Worker is stopped, and no look after it: it has a file at
// the name of one that is held. The record has a reason for that one, which the last look did not count as it found it.
func TestReport28ARevisionComesWhileARenameIsOnItsWay(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "WAITS\n")
	r.wr("k.md", "WAITS TOO\n")
	r.peer("q.md", "Q\n")
	r.looks(3)
	aStep()
	r.plane.publishErr = errors.New("nobody is there")
	r.mv("q.md", "n.md")
	aStep()
	r.wr("x.md", "Q\n")
	aStep()
	_, _ = r.once(), r.once()
	r.peer("q.md", "Q\n", "k.md", "K\n")
	r.failsAfterItPut()
	if l := r.ledger(r.personal); l.Files["k.md"] == "" || l.Why["k.md"] == "" {
		t.Fatalf("no revision with k.md was written down before a look: %v, %v", l.Files, l.Why)
	}
	r.mv("n.md", "h.md")
	r.restart()
	r.plane.publishErr = nil
	r.someLooks(8)
	if r.removes("q.md") || !r.asks("q.md") {
		t.Errorf("q.md is removed at the others: %v; asked about: %v; %s", r.removes("q.md"), r.asks("q.md"), r.statusLines())
	}
}
