//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

// The question of a removal while something comes to where another file waits (tree.cameTo), and
// what is known already that answers it: ADR-037, review round 24, the walks 705599 and 720419
// to 721860.

type comes24 struct {
	name  string
	setup func(r *row23)
	come  func(r *row23)
	knows bool // the Worker that has seen the file before knows it again
}

// come24 are the ways for something to come to where HELD waits, on either kind of volume.
func come24(one bool) (ways []comes24) {
	held := func(r *row23) { r.wr("h.md", "HELD\n") }
	ways = []comes24{
		{"a directory that can be listed again", func(r *row23) { r.wr("m/s.md", "HELD\n"); r.sh("m", 0o300) }, func(r *row23) { r.sh("m", 0o755) }, false},
		{"a directory where the file was that waits", held, func(r *row23) { r.rm("h.md"); r.wr("h.md/s.md", "HELD\n") }, false},
		{"the file that waits has another case of its name", held, func(r *row23) { r.mv("h.md", "H.md") }, true},
	}
	if !one {
		ways = append(ways, comes24{"a file at another case of the name that waits", held, func(r *row23) { r.wr("H.md", "HELD 2\n") }, false})
	}
	return ways
}

// How the Worker is when it looks next.
var next24 = map[string]func(r *row23){
	"running": func(*row23) {},
	"started": func(r *row23) { r.restart() },
	"a look failed": func(r *row23) {
		r.syncer.observe = func(string, string) error { return errors.New("the disk said no") }
		if r.once() == nil {
			r.t.Fatal("the look did not fail")
		}
		r.syncer.observe = nil
	},
	"a look stopped": func(r *row23) {
		r.syncer.observe = func(string, string) error { panic(crash{}) }
		r.stoppable(func() { _ = r.once() })
	},
}

func (r *row23) asks(p string) bool { r.t.Helper(); l := r.ledger(r.personal); return l.marks(p) }

// goes has p gone from the directory; it is kept outside, for its number would be given to another
// file, which is limit 29 (b) of ADR-037 and another question (tree.wentTo).
func (r *row23) goes(p string) {
	r.t.Helper()
	must23(r.t, os.Rename(r.path("personal/"+p), r.path("gone "+flat(p))))
}

// decide has p in conflict or marked, with nothing there at a look.
func (r *row23) decide(p, as string) {
	r.t.Helper()
	switch r.goes(p); as {
	case "conflict": // another PC changed it
		r.peer(p, "THEIRS\n", "e/k.md", "EK\n")
		r.looks(1)
		r.conflicting(r.personal, p)
	case "below a mark":
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{path.Dir(p): {}}, &l))
		r.looks(1)
	case "marked":
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{p: {Base: l.Files[p], Mine: absent, Theirs: l.Files[p]}}, &l))
		r.looks(1)
	}
}

// What the look must know before it asks about a file that is gone (p), each beside each way for
// something to come, and each state of the Worker. Where it asks, one --mine sends the removal,
// and nobody is asked again; where it does not, the removal goes by itself, and what waits never.
func TestR24WhatIsKnownOfAFileThatIsGone(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	one := insensitive(t)
	never, always := func(string) bool { return false }, func(string) bool { return true }
	restarted := func(how string) bool { return how == "started" || how == "a look stopped" }
	apart := func(how string) bool { return !one && restarted(how) } // the names alone do not tell
	for _, c := range []struct {
		known, p string
		before   func(r *row23) // and a look
		do       func(r *row23) // in the interval in which something comes
		asks     func(how string) bool
		beside   string // what is there by another case of the name: it waits then, and add sends both
	}{
		{"nothing: it is removed", "k.md", nil, func(r *row23) { r.goes("k.md") }, always, ""},
		{"nothing: it is gone since the look before, and that is not sent yet", "k.md", func(r *row23) { r.goes("k.md") }, nil, always, ""},
		{"it has another name", "k.md", nil, func(r *row23) { r.mv("k.md", "n.md") }, never, ""},
		{"it has another case of its name", "k.md", nil, func(r *row23) { r.mv("k.md", "K.md") }, never, ""},
		{"it was changed, and has another case of its name", "k.md", nil, func(r *row23) { writeInPlace(r.t, r.path("personal/k.md"), "K 2\n"); r.mv("k.md", "K.md") }, apart, "K.md"},
		{"its directory has another case", "e/k.md", nil, func(r *row23) { r.mv("e", "E") }, never, ""},
		{"another file is at another case of its name", "k.md", nil, func(r *row23) { r.goes("k.md"); r.wr("K.md", "OTHER\n") }, func(string) bool { return !one }, "K.md"},
		{"nothing: it is removed, and its directory has another case", "e/k.md", nil, func(r *row23) { r.mv("e", "E"); r.goes("E/k.md") }, always, ""},
		{"it is in conflict at this look", "k.md", nil, func(r *row23) { r.goes("k.md"); r.peer("k.md", "THEIRS\n", "e/k.md", "EK\n") }, never, ""},
		{"it is marked at this look", "k.md", func(r *row23) { r.decide("k.md", "marked") }, nil, never, ""},
		{"it was in conflict while nothing was there, and its user decided", "k.md", func(r *row23) { r.decide("k.md", "conflict") }, func(r *row23) { r.cmd("mine", "k.md") }, restarted, ""},
		{"it was marked while nothing was there, and its user decided", "k.md", func(r *row23) { r.decide("k.md", "marked") }, func(r *row23) { r.cmd("mine", "k.md") }, restarted, ""},
		{"its directory was marked while it was gone, and its user decided", "e/k.md", func(r *row23) { r.wr("e/x.md", "X\n"); r.decide("e/k.md", "below a mark") }, func(r *row23) { r.cmd("mine", "e") }, restarted, ""},
	} {
		for _, way := range come24(one) {
			for how, next := range next24 {
				t.Run(c.known+"; "+way.name+"; "+how, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					way.setup(r)
					r.peer("k.md", "K\n", "e/k.md", "EK\n")
					r.looks(3)
					if c.before != nil {
						c.before(r)
						r.looks(1)
					}
					if c.do != nil {
						c.do(r)
					}
					way.come(r)
					next(r)
					l := r.ledger(r.personal)
					_, conflicting := l.Conflicts[c.p]
					open := conflicting || l.marks(c.p) || strings.HasPrefix(c.known, "it is in conflict")
					r.looks(2)
					asked := !open && r.asks(c.p)
					_, still := r.ledger(r.personal).Files[c.p]
					t.Logf("ASKED %v, by itself %v", asked, !still)
					if asked != (c.asks(how) && !(way.knows && !restarted(how))) {
						t.Errorf("%s is asked about: %v; %s", c.p, asked, r.statusLines())
					}
					if asked || open {
						if !still {
							t.Errorf("the removal went before its user said so; %s", r.statusLines())
						}
						r.looks(1) // (where another case of the name is there, it has a word of its own by now)
						r.cmd("mine", c.p)
						r.looks(2)
						if c.beside != "" { // the other file is not let go of with it
							if l := r.ledger(r.personal); !l.Held[c.beside] || l.Files["k.md"] == "" {
								t.Errorf("%s is to wait, and the removal with it: %s", c.beside, r.statusLines())
							}
							r.cmd("add", c.beside)
							r.looks(2)
						}
					}
					r.looks(1)
					if _, still := r.ledger(r.personal).Files[c.p]; still || len(r.errs) > 0 || r.asks(c.p) {
						t.Errorf("the removal of %s is not sent: %v; %s", c.p, r.errs, r.statusLines())
					}
					if at := r.sentWith("HELD"); len(at) > 0 {
						t.Errorf("%v went out", at)
					}
					if sent := r.sentOf(); c.beside != "" && sent[c.beside] != "OTHER\n" && sent[c.beside] != "K 2\n" {
						t.Errorf("%s is not sent with it: %q", c.beside, sent)
					}
				})
			}
		}
	}
}

// Walk 705599: the removal that --mine decided goes with the file's new name, and 'add --all' is
// the last command it takes, also where the file got one more name beside another that waits.
func TestReport24ADecidedRemovalGoesWithTheNewName(t *testing.T) {
	t.Parallel()
	if insensitive(t) {
		t.Skip("the history needs a volume that tells cases apart")
	}
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "S1\n")
	r.wr("d/h.md", "S2\n")
	r.peer("d/k.md", "DK\n")
	r.looks(2)
	r.peer("D/H.md", "PEER\n", "h.md", "PEER\n")
	r.looks(1)
	r.mv("h.md", "H.md")
	r.looks(1)
	r.cmd("mine", "h.md")
	must23(t, os.Link(r.path("personal/H.md"), r.path("personal/d/H.md")))
	r.looks(1)
	r.cmd("all")
	r.looks(3)
	l, sent := r.ledger(r.personal), r.sentOf()
	if len(l.Held) > 0 || r.asks("h.md") || len(r.errs) > 0 {
		t.Errorf("after the commands %v wait, and h.md is asked about: %v; %v", l.Held, r.asks("h.md"), r.errs)
	}
	if _, old := sent["h.md"]; old || sent["H.md"] != "S1\n" || len(r.plane.published) != 1 {
		t.Errorf("sent is %q, in %d revisions", sent, len(r.plane.published))
	}
}

// What its user has decided while nothing was there (--mine) is not asked about again because
// something comes to H.md beside h.md that waits, before the command, after it or a look later;
// but where that is the very file, moved there, the removal waits for its new name as ever
// (owner decision 36, item 20): the user's own copy of a file that both changed.
func TestReport24ADecidedRemovalAndWhatComes(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	kinds := []string{"never agreed", "both changed", "no conflict"}
	for _, kind := range kinds {
		for _, comes := range []string{"nothing", "a new file", "a link of what waits", "the user's own copy"} {
			for at, when := range []string{"before the command", "after it", "a look later"} {
				own, new := comes == "the user's own copy", comes == "a new file"
				asks := own && kind == "both changed" || (own || new) && kind == "no conflict" && at < 2 // (nobody decided)
				t.Run(kind+", "+comes+", "+when, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "HELD\n")
					if kind == "never agreed" {
						r.wr("c.md", "MINE\n")
						r.peer()
					} else {
						r.peer("c.md", "C\n")
					}
					r.looks(2)
					switch kind {
					case "both changed":
						r.wr("c.md", "MINE\n")
						fallthrough
					case "never agreed":
						r.peer("c.md", "THEIRS\n")
						r.looks(1)
						r.conflicting(r.personal, "c.md")
					}
					r.goes("c.md")
					r.looks(1)
					for step := range 3 {
						if step == at {
							switch comes {
							case "a new file":
								r.wr("H.md", "NEW\n")
							case "a link of what waits":
								must23(t, os.Link(r.path("personal/h.md"), r.path("personal/H.md")))
							case "the user's own copy":
								must23(t, os.Rename(r.path("gone c.md"), r.path("personal/H.md")))
							}
						}
						if step == 0 && kind != "no conflict" {
							r.cmd("mine", "c.md")
						}
						if step == 1 {
							r.looks(1)
						}
					}
					r.looks(4)
					asked, l := r.asks("c.md"), r.ledger(r.personal)
					if _, still := l.Files["c.md"]; asked != asks || still != asks || len(r.errs) > 0 {
						t.Errorf("asked about: %v; %v; %s", asked, r.errs, r.statusLines())
					}
					if !asks {
						return
					}
					r.cmd("mine", "c.md")
					r.looks(3)
					if _, still := r.ledger(r.personal).Files["c.md"]; still || len(r.errs) > 0 || r.asks("c.md") {
						t.Errorf("the removal is not sent: %v; %s", r.errs, r.statusLines())
					}
				})
			}
		}
	}
}

// --mine of a name of which the last look said that nothing is there is the removal, where
// nothing is there in any case of the name and of the directories above it. What came since is
// refused, and so is what nobody can tell; the word ends for that name alone.
func TestReport24MineWhereNothingIs(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	one := insensitive(t)
	for _, c := range []struct {
		name  string
		do    func(r *row23) // after the look
		done  bool
		tells bool // a look can say what is there then
		apart bool // only where cases are told apart
	}{
		{"nothing came", func(*row23) {}, true, true, false},
		{"a file came at the name", func(r *row23) { r.wr("d/k.md", "CAME\n") }, false, true, false},
		{"a file came at another case of it", func(r *row23) { r.wr("d/K.md", "CAME\n") }, false, true, false},
		{"a file came at it, and the directory has another case", func(r *row23) { r.mv("d", "D"); r.wr("D/k.md", "CAME\n") }, false, true, false},
		{"the directory has another case", func(r *row23) { r.mv("d", "D") }, true, true, false},
		{"the directory cannot be listed", func(r *row23) { r.sh("d", 0o300) }, false, false, false},
		{"the directory cannot be looked into", func(r *row23) { r.sh("d", 0) }, false, false, false},
		{"the directory has another case, and cannot be listed", func(r *row23) { r.mv("d", "D"); r.sh("D", 0o300) }, false, false, false},
		{"the directory has another case, and cannot be looked into", func(r *row23) { r.mv("d", "D"); r.sh("D", 0) }, false, false, false},
		{"a directory in another case beside it cannot be listed", func(r *row23) { r.mkdir("D"); r.sh("D", 0o300) }, false, false, true},
	} {
		for _, look := range []bool{false, true} { // one more, after that
			name := c.name
			if look {
				name += ", and a look saw it"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				if c.apart && one {
					t.Skip("there is one directory")
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "HELD\n")
				r.wr("d/o.md", "O\n")
				r.peer("d/k.md", "K\n", "d/o.md", "O\n")
				r.looks(2)
				r.decide("d/k.md", "marked")
				r.looks(1)
				if !r.asks("d/k.md") {
					t.Fatalf("it is not asked about: %s", r.statusLines())
				}
				c.do(r)
				if look {
					r.looks(1)
				}
				was := r.ledger(r.personal)
				r.cmd("mine", "d/k.md")
				l := r.ledger(r.personal)
				done := len(r.errs) == 0
				t.Logf("DONE %v", done)
				// What a look says is there now is what is decided on, with what waits as ever.
				if done != c.done && !(look && c.tells) {
					t.Errorf("--mine is done: %v; %v", done, r.errs)
				}
				if !done && (!slices.Equal(inOrder(l.Held), inOrder(was.Held)) || !l.marks("d/k.md")) {
					t.Errorf("it failed, and what waits is another: %s", r.statusLines())
				}
				if !l.Held["h.md"] {
					t.Errorf("h.md is let go of: %s", r.statusLines())
				}
				for _, d := range []string{"d", "D"} {
					_ = os.Chmod(r.path("personal/"+d), 0o755)
				}
				r.looks(3)
				if sent := r.sentOf(); sent != nil && !done && sent["d/k.md"] == "" {
					t.Errorf("the removal went: %q", sent)
				}
				if at := r.sentWith("HELD"); len(at) > 0 {
					t.Errorf("%v went out", at)
				}
			})
		}
	}
}

// In the shared directory it stays as it was: nothing says there whether all could be listed.
func TestReport24MineWhereNothingIsInTheSharedDirectory(t *testing.T) {
	t.Parallel()
	if !insensitive(t) {
		t.Skip("there are two directories")
	}
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.shared}
	r.plane.publish(r.shared, map[string]string{"z.md": "z\n", "d/o.md": "O\n"})
	r.looks(2)
	l := r.ledger(r.shared)
	must23(t, r.mark(r.shared, map[string]conflict{"d/k.md": {}}, &l))
	must23(t, os.Rename(r.path("shared/d"), r.path("shared/D")))
	must23(t, os.Chmod(r.path("shared/D"), 0o300))
	t.Cleanup(func() { _ = os.Chmod(r.path("shared/D"), 0o755) })
	_, err := ResolveIn(t.Context(), r.stateDir, ScopeShared, "d/k.md", true)
	if l := r.ledger(r.shared); err == nil || !l.marks("d/k.md") {
		t.Errorf("--mine: %v; marked: %v", err, l.marks("d/k.md"))
	}
}

// d and D are two directories where cases are told apart: --mine d/k.md says of that name alone.
func TestReport24MineOfOneOfTwoDirectories(t *testing.T) {
	t.Parallel()
	if insensitive(t) {
		t.Skip("there is one directory")
	}
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.peer("d/k.md", "K\n", "d/o.md", "O\n")
	r.looks(2)
	r.decide("d/k.md", "marked")
	r.wr("D/k.md", "HELD\n")
	r.wr("D/j.md", "HELD J\n")
	r.looks(2)
	was := r.ledger(r.personal)
	r.cmd("mine", "d/k.md")
	r.looks(3)
	l := r.ledger(r.personal)
	if l.marks("d/k.md") || len(r.errs) > 0 {
		t.Errorf("--mine did not end the word: %v; %s", r.errs, r.statusLines())
	}
	for _, p := range []string{"D/k.md", "D/j.md"} {
		if _, err := os.Lstat(r.path("personal/" + p)); err != nil || l.Why[p] != was.Why[p] || l.Held[p] != was.Held[p] || r.sentOf()[p] != "" {
			t.Errorf("%s: %v; %s, before %v", p, err, r.statusLines(), was.Why)
		}
	}
	t.Logf("before %v; %s; sent %q", was.Why, r.statusLines(), r.sentOf())
	r.mv("D", "../D")
	r.looks(3)
	if _, still := r.ledger(r.personal).Files["d/k.md"]; still {
		t.Errorf("the removal is not sent once D is out of the way: %s", r.statusLines())
	}
}

// The --mine of a removal in a directory that got another case, where the record cannot be
// written, changes nothing of what waits; asked again it is done (owner decision 38, 1).
func TestReport24MineWhereNothingIsThatFails(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "HELD\n")
	r.wr("d/h.md", "HELD D\n")
	r.peer("d/k.md", "K\n")
	r.looks(2)
	r.decide("d/k.md", "marked")
	r.mv("d", "D")
	r.looks(2)
	was, records := r.ledger(r.personal), r.recordsOf(r.personal)
	must23(t, os.Chmod(records, 0o500))
	t.Cleanup(func() { _ = os.Chmod(records, 0o700) })
	r.cmd("mine", "d/k.md")
	must23(t, os.Chmod(records, 0o700))
	if l := r.ledger(r.personal); len(r.errs) != 1 || !slices.Equal(inOrder(l.Held), inOrder(was.Held)) || !l.marks("d/k.md") {
		t.Errorf("it is to fail and to change nothing: %v; %s", r.errs, r.statusLines())
	}
	r.looks(2)
	if _, still := r.ledger(r.personal).Files["d/k.md"]; !still {
		t.Error("the removal went after a command that failed")
	}
	r.errs = nil
	r.cmd("mine", "d/k.md")
	r.looks(3)
	if l := r.ledger(r.personal); l.Files["d/k.md"] != "" || len(r.errs) > 0 || !slices.Equal(inOrder(l.Held), inOrder(was.Held)) {
		t.Errorf("the removal is not sent, or something else was let go of: %v; %s", r.errs, r.statusLines())
	}
}

// A command gives what waits by the name it ends a word of its own, and so does one that was
// about something else (letting.goes). No look has seen that file any more than before: a second
// command that ends the name, still before a look, is refused as the first would have been, or
// the removal of a file that got there went out alone (walk 732875).
func TestR24TwoCommandsBeforeALook(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	one := insensitive(t)
	for _, word := range []string{"held", "in conflict", "marked"} {
		seconds := map[string]func(r *row23){"mine h.md": func(r *row23) { r.cmd("mine", "h.md") }, "theirs h.md": func(r *row23) { r.cmd("theirs", "h.md") }}
		if word == "held" {
			seconds = map[string]func(r *row23){"add h.md": func(r *row23) { r.cmd("add", "h.md") }, "add --all": func(r *row23) { r.cmd("all") }}
		}
		for first, does := range map[string]func(r *row23){
			"no other command": func(*row23) {},
			"mine k.md":        func(r *row23) { r.cmd("mine", "k.md") },
			"theirs k.md":      func(r *row23) { r.cmd("theirs", "k.md") },
			"add x.md":         func(r *row23) { r.cmd("add", "x.md") },
			"mine n.md":        func(r *row23) { r.cmd("mine", "n.md") },
		} {
			for second, ends := range seconds {
				for _, stands := range []bool{true, false} { // h.md itself is there, or was moved out
					for _, look := range []bool{false, true} { // between the two
						if stands && one {
							continue
						}
						t.Run(word+"/"+first+"/"+second+"/"+map[bool]string{true: "beside it", false: "in its place"}[stands]+map[bool]string{true: ", a look between"}[look], func(t *testing.T) {
							t.Parallel()
							r := &row23{env: newEnv(t)}
							r.plane.scopes = []*Scope{r.personal}
							r.wr("x.md", "HELD X\n")
							if word == "held" {
								r.wr("h.md", "HELD\n")
							}
							rev := []string{"q.md", "Q\n", "k.md", "K\n", "n.md", "N\n"}
							if word == "in conflict" {
								r.peer(append(rev, "h.md", "BASE\n")...)
								r.looks(2)
								r.wr("h.md", "HELD\n")
							}
							r.peer(rev...)
							r.looks(2)
							r.wr("k.md", "MINE\n")
							rev[3] = "THEIRS\n"
							r.peer(rev...)
							r.looks(1)
							u := map[string]conflict{"n.md": {Base: absent}}
							if word == "marked" {
								r.wr("h.md", "HELD\n")
								u["h.md"] = conflict{}
							}
							l := r.ledger(r.personal)
							must23(t, r.mark(r.personal, u, &l))
							r.looks(1)
							if l = r.ledger(r.personal); !l.speaks("h.md") || !l.marks("n.md") || !l.Held["x.md"] || l.Conflicts["k.md"] == (conflict{}) {
								t.Fatalf("not set up: %s", r.statusLines())
							}
							if !stands {
								r.goes("h.md")
							}
							r.wr("H.md/q.md", "Q\n") // moved there, and saved by a rename
							r.goes("q.md")
							does(r)
							if look {
								r.looks(1)
							}
							n := len(r.errs)
							ends(r)
							seen := len(r.errs) > n && slices.ContainsFunc(r.errs[n:], func(s string) bool { return strings.Contains(s, "has not looked at it yet") })
							if look && seen {
								t.Errorf("a look has seen it, and the command says it has not: %q", r.errs[n:])
							}
							r.looks(3)
							l = r.ledger(r.personal)
							if _, is := l.Files["q.md"]; !is && l.Files["H.md/q.md"] == "" {
								t.Errorf("q.md went from the other PCs, and nobody was asked: %s; sent %q", r.statusLines(), r.sentOf())
							}
							t.Logf("%q; %s; sent %q", r.errs, r.statusLines(), r.sentOf())
						})
					}
				}
			}
		}
	}
}

// What is in a directory that can be listed again was shown to nobody, and add --all leaves it
// out until a look came by and says so, whatever an earlier command about something else did in
// between: that one held the file (owner decision 39, row 12).
func TestReport24AddAllBeforeALook(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, first := range []bool{false, true} {
		for _, all := range []bool{false, true} {
			t.Run(map[bool]string{false: "no other command", true: "mine k.md"}[first]+map[bool]string{false: ", add of the file", true: ", add --all"}[all], func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("m/s.md", "HELD\n")
				r.sh("m", 0o300)
				r.peer("k.md", "K\n")
				r.looks(2)
				r.wr("k.md", "MINE\n")
				r.peer("k.md", "THEIRS\n")
				r.looks(1)
				r.sh("m", 0o755)
				if first {
					r.cmd("mine", "k.md")
				}
				says := map[bool]string{true: "m/s.md is not added: no look has shown it yet"}[first && all] // (else m/s.md is not held yet)
				if r.cmd(map[bool]string{false: "add", true: "all"}[all], map[bool][]string{false: {"m/s.md"}}[all]...); len(r.errs) != 1 || !strings.Contains(r.errs[0], says) {
					t.Errorf("refused: %q", r.errs)
				}
				r.looks(2)
				if r.sentOf()["m/s.md"] != "" || !r.ledger(r.personal).Held["m/s.md"] {
					t.Errorf("%s; sent %q", r.statusLines(), r.sentOf())
				}
				r.cmd("all")
				r.looks(2)
				if r.sentOf()["m/s.md"] != "HELD\n" {
					t.Errorf("shown and added, and not sent: %q; %s; sent %q", r.errs, r.statusLines(), r.sentOf())
				}
			})
		}
	}
}

// Add takes names beside all of them (the command line does not). What is named is added, though no
// look has shown it: then nothing is left out, and nothing is said of it.
func TestReport25WhatIsNamedIsAddedWithAllToo(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("m/s.md", "HELD\n")
	r.sh("m", 0o300)
	r.peer("k.md", "K\n")
	r.looks(2)
	r.wr("k.md", "MINE\n")
	r.peer("k.md", "THEIRS\n")
	r.looks(1)
	r.sh("m", 0o755)
	r.cmd("mine", "k.md") // (holds what is in m, which nobody was shown)
	if l := r.ledger(r.personal); !l.Held["m/s.md"] || !l.heldAnew("m/s.md") {
		t.Fatalf("the row is not what it was: %s", r.statusLines())
	}
	r.cmd("all", "m", "m/s.md")
	r.looks(2)
	if r.sentOf()["m/s.md"] != "HELD\n" || len(r.errs) > 0 {
		t.Errorf("named, and not added: %q; %s; sent %q", r.errs, r.statusLines(), r.sentOf())
	}
}

// What --mine of an uncertain path goes by is what is at that name: a file the last look saw there,
// and that has the name in another case now, is not taken for it, and neither is, in the shared
// directory, nothing below a directory in another case. (That nothing is there in the user's own
// directory is said in every case: walk 720419, asFound.)
func TestReport25MineGoesByWhatIsAtTheNameItself(t *testing.T) {
	t.Parallel()
	for _, shared := range []bool{false, true} {
		t.Run(map[bool]string{false: "a file, in the user's directory", true: "nothing, in the shared one"}[shared], func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			files := map[string]string{"d/a.md": "A\n"}
			e.plane.publish(e.shared, files)
			e.plane.publish(e.personal, files)
			e.looks(2)
			p, sc, from, to := "d/a.md", e.personal, "personal/d/a.md", "personal/d/A.md"
			if shared {
				p, sc, from, to = "d/k.md", e.shared, "shared/d", "shared/D"
			}
			if shared {
				l := e.ledger(sc)
				if err := e.mark(sc, map[string]conflict{p: {}}, &l); err != nil {
					t.Fatal(err)
				}
			} else {
				e.uncertainAt(sc, p, "the user's\n")
			}
			if err := os.Rename(e.path(from), e.path(to)); err != nil {
				t.Fatal(err)
			}
			err := Resolve(context.Background(), e.stateDir, p, true)
			if shared && !insensitive(t) {
				if err != nil || e.stillWaits(sc, p) {
					t.Errorf("--mine of %s, where nothing is: %v; it waits: %v", p, err, e.stillWaits(sc, p))
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "nothing is changed") || !e.stillWaits(sc, p) {
				t.Errorf("--mine of %s, which is there in another case: %v; it waits: %v", p, err, e.stillWaits(sc, p))
			}
			if err := os.Rename(e.path(to), e.path(from)); err != nil {
				t.Fatal(err)
			}
			if err := Resolve(context.Background(), e.stateDir, p, true); err != nil || e.stillWaits(sc, p) {
				t.Errorf("--mine of %s, back at its name: %v; it waits: %v", p, err, e.stillWaits(sc, p))
			}
		})
	}
}

// Of a file that is held and has an uncertain name too, add --all names the command that decides.
// The record keeps no reason of such a name: that does not say that no look has seen it.
func TestReport25AddAllNamesTheDecisionToBeMade(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("u.md", "HELD\n")
	r.peer("k.md", "K\n")
	r.looks(2)
	l := r.ledger(r.personal)
	must23(t, r.mark(r.personal, map[string]conflict{"u.md": {}}, &l))
	r.looks(2)
	if l = r.ledger(r.personal); !l.Held["u.md"] || !l.marks("u.md") {
		t.Fatalf("the row is not what it was: %s", r.statusLines())
	}
	if r.cmd("all"); len(r.errs) != 1 || !strings.Contains(r.errs[0], "'config resolve --mine u.md'") {
		t.Errorf("add --all says %q", r.errs)
	}
}

// What a revision holds on its way (another PC removed it, and it cannot be read here) was at its
// name before: the removal of another file, before a look has found it held, is not asked about.
func TestReport25WhatARevisionHoldsDidNotComeThere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, looks := range []int{0, 1} {
		t.Run([]string{"removed before that look", "after it"}[looks], func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.peer("q.md", "Q\n", "u.md", "U\n")
			r.looks(2)
			must23(t, os.Chmod(r.path("personal/u.md"), 0))
			r.peer("q.md", "Q\n")
			r.looks(looks)
			r.rm("q.md")
			r.looks(3)
			if l := r.ledger(r.personal); l.Files["q.md"] != "" || !l.Held["u.md"] {
				t.Errorf("the removal of q.md is not sent, or u.md is not held: %s", r.statusLines())
			}
		})
	}
}

// Of a link at the name of the directory in which something waits, and of a file that is out of
// reach in a directory of its own, a command does not say that a file is in the way.
func TestReport25NotEverythingInTheWayIsAFile(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, link := range []bool{true, false} {
		t.Run(map[bool]string{true: "a link at m", false: "m/k.md cannot be read"}[link], func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.peer("m/k.md", "K\n")
			r.looks(2)
			r.decide("m/k.md", "marked")
			if link {
				must23(t, os.Remove(r.path("personal/m")))
				must23(t, os.Symlink("nowhere", r.path("personal/m")))
			} else {
				r.wr("m/k.md", "MINE\n")
				must23(t, os.Chmod(r.path("personal/m/k.md"), 0))
			}
			r.looks(2)
			r.cmd("mine", "m/k.md")
			if l := r.ledger(r.personal); len(r.errs) != 1 || !l.marks("m/k.md") || !strings.Contains(r.errs[0], "m/k.md is a link, a directory, ") || strings.Contains(r.errs[0], "which is a file here") {
				t.Errorf("it says %q; %s", r.errs, r.statusLines())
			}
		})
	}
}

// In the shared directory nothing of this PC is published: that the file in the way can come back
// after --mine is said in the user's own only.
func TestReport25AFileInTheWayInTheSharedDirectory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.publish(e.shared, map[string]string{"m/k.md": "K\n"})
	e.plane.publish(e.personal, map[string]string{"z.md": "Z\n"})
	e.looks(2)
	l := e.ledger(e.shared)
	must23(t, e.mark(e.shared, map[string]conflict{"m/k.md": {Theirs: l.Files["m/k.md"]}}, &l))
	must23(t, os.RemoveAll(e.path("shared/m")))
	e.write("shared/m", "A FILE\n")
	e.looks(2)
	err := Resolve(context.Background(), e.stateDir, "m/k.md", true)
	if err == nil || !e.stillWaits(e.shared, "m/k.md") || !strings.Contains(err.Error(), "m/k.md would be in m, which is a file here") || strings.Contains(err.Error(), "can come back") {
		t.Errorf("it says %v; it waits: %v", err, e.stillWaits(e.shared, "m/k.md"))
	}
}

// A held file below an uncertain directory has a word of its own: when that directory can be
// listed again it comes to light. No look could see which file it was, so it may be the one that is
// gone, and the removal of another file in the same interval is asked about: a price of the rule, asked
// of the owner on 2026-12-31, and accepted for a time (decision 42, 1). (Before, it went out unasked.) One command ends it.
func TestReport25WhatComesToLightBelowAMarkWasThere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, first := range []string{"shut", "marked"} {
		t.Run(first+" first", func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("m/s.md", "HELD\n")
			r.peer("q.md", "Q\n")
			r.looks(2)
			if first == "shut" {
				must23(t, os.Chmod(r.path("personal/m"), 0o300))
				r.looks(2)
			}
			l := r.ledger(r.personal)
			must23(t, r.mark(r.personal, map[string]conflict{"m": {}}, &l))
			must23(t, os.Chmod(r.path("personal/m"), 0o300))
			r.looks(2)
			must23(t, os.Chmod(r.path("personal/m"), 0o755))
			r.rm("q.md")
			r.looks(3)
			if l = r.ledger(r.personal); !r.asks("q.md") || !l.Held["m/s.md"] || !l.marks("m") {
				t.Errorf("the removal of q.md is not asked about, or what waits is let go of: %s", r.statusLines())
			}
			r.cmd("mine", "q.md")
			r.looks(3)
			if l = r.ledger(r.personal); !r.removes("q.md") || !l.Held["m/s.md"] || !l.marks("m") || len(r.errs) > 0 {
				t.Errorf("the removal of q.md is not sent, or what waits is let go of: %q; %s", r.errs, r.statusLines())
			}
		})
	}
}

// A file in conflict was put out of the directory, and --mine said that it is to go. Before a look
// sends that, the very file comes to a name that waits, over what was held there: the word was
// given while nothing was seen of it, and it is asked about as any other that went there.
func TestReport25DecidedWhileItWasElsewhere(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "HELD\n")
	r.peer("q.md", "Q\n")
	r.looks(3)
	r.wr("q.md", "MINE\n")
	r.peer("q.md", "PEER\n")
	r.looks(1)
	must23(t, os.Rename(r.path("personal/q.md"), r.path("aside.md")))
	r.looks(2)
	if l := r.ledger(r.personal); len(l.Conflicts) != 1 || !l.Held["h.md"] {
		t.Fatalf("not the state this is about: %s", r.statusLines())
	}
	r.cmd("mine", "q.md")
	must23(t, os.Rename(r.path("aside.md"), r.path("personal/h.md")))
	r.looks(4)
	if l := r.ledger(r.personal); r.removes("q.md") || !l.marks("q.md") || r.sentOf() != nil || r.errs != nil {
		t.Errorf("the removal went out alone, or nobody is asked: %q; %s", r.errs, r.statusLines())
	}
	r.cmd("mine", "q.md")
	if r.looks(4); !r.removes("q.md") || !r.waitsNow("h.md") || r.errs != nil {
		t.Errorf("the question does not end: %q; %s", r.errs, r.statusLines())
	}
}

// A file of the revision that is not put here while another case of its name waits: the commands
// say that of a name nobody was asked about (L24-2). One that is itself to be decided, or in
// conflict, is resolved as any other, for that is the word it waits for.
func TestReport25WhatIsToBeDecidedIsNotOnlyNotHere(t *testing.T) {
	t.Parallel()
	if insensitive(t) {
		t.Skip("this volume takes the two names for one")
	}
	marked := func(r *row23) { // h.md is held, and came first
		r.held("h.md")
		r.peer("H.md", "PEER\n")
		r.looks(3)
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{"H.md": {Theirs: l.Files["H.md"]}}, &l))
		r.looks(2)
	}
	for _, c := range []struct {
		name, side string
		do         func(r *row23)
	}{
		{"marked", "mine", marked},
		{"marked", "theirs", marked},
		{"in conflict, and a directory is there", "mine", func(r *row23) {
			r.held("x.md")
			r.peer("H.md", "BASE\n")
			r.looks(3)
			r.rm("H.md")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			r.mkdir("H.md")
			r.peer("H.md", "AGAIN\n")
			r.looks(3)
			must23(r.t, os.Link(r.path("personal/x.md"), r.path("personal/h.md")))
			r.looks(2)
		}},
	} {
		t.Run(c.name+", --"+c.side, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			c.do(r)
			l := r.ledger(r.personal)
			if _, conflicting := l.Conflicts["H.md"]; !l.Held["h.md"] || !l.Unplaced["H.md"] || !conflicting && !l.marks("H.md") {
				t.Fatalf("not the state this is about: %+v", l)
			}
			r.cmd(c.side, "H.md")
			l = r.ledger(r.personal)
			if _, conflicting := l.Conflicts["H.md"]; r.errs != nil || conflicting || l.marks("H.md") {
				t.Errorf("--%s: %q; %s", c.side, r.errs, r.statusLines())
			}
			if r.looks(2); r.sentOf() != nil || !r.waitsNow("h.md") {
				t.Errorf("%v went out: %s", r.sentOf(), r.statusLines())
			}
		})
	}
}

// That a file of the revision is not here while another case of its name waits is said only
// where that is so: not where something is there (what is said is of that), not of one that was
// here and was removed, and not of one that something else keeps out.
func TestReport25NothingElseIsSaidToWaitForAnotherCase(t *testing.T) {
	t.Parallel()
	const notHere = "which is not here"
	first := func(r *row23) { // h.md is held, and came first
		r.held("h.md")
		r.peer("H.md", "PEER\n")
		r.looks(3)
	}
	removed := func(r *row23) { // h.md is held, and came after H.md
		r.held("x.md")
		r.peer("H.md", "PEER\n")
		r.looks(3)
		r.rm("H.md")
		must23(r.t, os.Link(r.path("personal/x.md"), r.path("personal/h.md")))
		r.looks(2)
	}
	keptOut := func(r *row23) {
		r.peer()
		r.looks(1)
		must23(r.t, os.Symlink("z.md", r.path("personal/k.md")))
		r.peer("k.md", "PEER\n")
		r.looks(3)
	}
	for _, c := range []struct {
		name string
		do   func(r *row23)
		of   string
		says map[string]string // by command; "" is that it is done
	}{
		{"a link is there, and is held", func(r *row23) {
			first(r)
			must23(r.t, os.Symlink("z.md", r.path("personal/H.md")))
			r.looks(2)
		}, "H.md", map[string]string{"mine": "it is held back", "theirs": "it is held back"}},
		{"a file is there since the last look", func(r *row23) {
			first(r)
			r.wr("H.md", "MINE\n")
		}, "H.md", map[string]string{"mine": "is not in conflict", "theirs": "is not in conflict"}},
		{"it was removed", removed, "H.md", map[string]string{"add": "is not a file that is held back", "mine": "is not in conflict", "theirs": ""}},
		{"a link keeps it out", keptOut, "k.md", map[string]string{"add": "is not a file that is held back", "mine": "is not in conflict", "theirs": "is a link"}},
	} {
		for does, says := range c.says {
			t.Run(c.name+": "+does, func(t *testing.T) {
				t.Parallel()
				if c.of == "H.md" && insensitive(t) {
					t.Skip("this volume takes the two names for one")
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				c.do(r)
				r.cmd(does, c.of)
				switch said := strings.Join(r.errs, "; "); {
				case says == "" && said != "", strings.Contains(said, notHere), !strings.Contains(said, says):
					t.Errorf("it says %q; %s", said, r.statusLines())
				case says == "" && !r.peerIsThere(c.of):
					t.Errorf("%s did not come back: %s", c.of, r.statusLines())
				}
				if r.sentOf() != nil {
					t.Errorf("%v went out", r.sentOf())
				}
			})
		}
	}
}

// Another name of a file that waits goes out as a file of its own, and only where it is there to
// be read when the command comes to it: else it stays held, that is said, and the others go.
func TestReport25ASecondNameThatIsNotThereToReadStays(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	scene := func(t *testing.T) (r *row23, second string) {
		r = &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("h.md", "SECRET\n")
		r.wr("x.md", "X\n")
		second = r.path("personal/l.md")
		must23(t, os.Link(r.path("personal/h.md"), second))
		r.peer("k.md", "K\n")
		r.looks(2)
		l := r.ledger(r.personal)
		must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l)) // h.md is to be decided: --all leaves it
		r.looks(2)
		return r, second
	}
	t.Run("--all", func(t *testing.T) {
		t.Parallel()
		r, second := scene(t)
		must23(t, os.Chmod(second, 0))
		r.looks(2)
		if r.cmd("all"); !slices.Equal(r.let, []string{"x.md"}) || !r.waitsNow("l.md") || len(r.errs) != 1 || !strings.Contains(r.errs[0], "l.md is not added: whether it is another name of a file that waits cannot be told: it cannot be read") {
			t.Errorf("added %v: %q; %s", r.let, r.errs, r.statusLines())
		}
	})
	for what, c := range map[string]struct { // it was looked at, and then
		then func(second string) error
		says string
	}{
		"it is gone":                       {os.Remove, "it cannot be read as a file of this name: " + saysMakeIt + ", " + saysAgain},
		"nobody can read it":               {func(second string) error { return os.Chmod(second, 0) }, "it cannot be read as a file of this name: " + saysMakeIt + ", " + saysAgain},
		"what waits cannot be looked at":   {func(string) error { return errors.New("the disk said no") }, "the disk said no"},
		"nothing happens, and it goes out": {func(string) error { return nil }, ""},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			r, second := scene(t)
			_, err := r.commanded(func(string, string) error { return nil }, func(d *desk) error {
				id, err := d.t.identity("l.md")
				must23(t, err)
				holds, against := d.shared([]string{"l.md"}, func() (map[string][]string, error) {
					if err := c.then(second); err != nil {
						return nil, err
					}
					return map[string][]string{id: {"h.md", "l.md"}}, nil
				})
				if why := against["l.md"]; (why == "") != (c.says == "") || !strings.HasSuffix(why, c.says) || holds["l.md"] == "" && c.says == "" {
					t.Errorf("it holds %q, and against it is %q", holds, against)
				}
				return nil
			})
			must23(t, err)
		})
	}
}

// --mine of a name beside which another waits holds what is there, and the next look knows that this was
// there before. A file removed in that interval is not asked about. (Until 2026-12-31 it was, once: limit 29
// of ADR-037.)
func TestReport24MineBesideAnotherIsNoArrival(t *testing.T) {
	t.Parallel()
	if insensitive(t) {
		t.Skip("there is one file")
	}
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("H.md", "HELD\n")
	r.peer("q.md", "Q\n", "o.md", "O\n")
	r.looks(2)
	r.wr("h.md", "MINE\n")
	l := r.ledger(r.personal)
	must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
	r.looks(2)
	r.cmd("mine", "h.md")
	r.goes("q.md")
	r.looks(2)
	r.goes("o.md")
	r.looks(2)
	l = r.ledger(r.personal)
	if r.asks("q.md") || l.Files["q.md"] != "" || l.Files["o.md"] != "" || !l.Held["h.md"] || !l.Held["H.md"] || len(r.errs) > 0 {
		t.Errorf("asked about, or not removed: %q; %s; sent %q", r.errs, r.statusLines(), r.sentOf())
	}
}

// A file stands at the name of the directory in which something waits (walk 731922). What the
// commands say of it names that file, and who does it, word by word, is at the end of it.
func TestReport24AFileAtTheNameOfADirectory(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, word := range []string{"in conflict", "marked"} {
		for _, removed := range []bool{false, true} { // by the others, too
			for _, does := range []string{"mine", "theirs"} {
				t.Run(word+map[bool]string{false: "", true: ", and the others removed it"}[removed]+", "+does, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.peer("m/k.md", "K\n")
					r.looks(2)
					if want := "THEIRS\n"; word == "in conflict" {
						r.wr("m/k.md", "MINE\n")
						r.peer("m/k.md", want)
						r.looks(1)
						r.goes("m/k.md")
					} else {
						r.decide("m/k.md", "marked")
					}
					must23(t, os.Remove(r.path("personal/m")))
					r.wr("m", "A FILE\n")
					r.looks(2)
					if removed {
						r.peer()
						r.looks(2)
					}
					r.cmd(does, "m/k.md")
					said := "configsync: m/k.md would be in m, which is a file here: nothing is changed; move m out of the directory; let the Worker look at that, see 'config status', then try again"
					if !removed {
						said += ". While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has"
					}
					said += ". After --mine, and two looks of the Worker, m can come back"
					if len(r.errs) != 1 || r.errs[0] != said {
						t.Fatalf("it says\n%q, not\n%q", r.errs, said)
					}
					r.goes("m") // move m out of the directory
					r.looks(1)  // let the Worker look at that
					if l := r.ledger(r.personal); l.undecided("m/k.md") {
						if r.cmd(does, "m/k.md"); len(r.errs) != 1 {
							t.Fatalf("refused again: %q", r.errs)
						}
					} else if !removed {
						t.Fatalf("it waits no more, and nobody decided: %s", r.statusLines())
					}
					r.looks(2)
					l := r.ledger(r.personal)
					if does == "theirs" && !removed {
						if raw, err := os.ReadFile(r.path("personal/m/k.md")); err != nil || sha256Hex(raw) != l.Files["m/k.md"] {
							t.Errorf("--theirs did not write it: %q, %v", raw, err)
						}
						return
					}
					must23(t, os.Rename(r.path("gone m"), r.path("personal/m")))
					r.looks(3)
					if l = r.ledger(r.personal); l.undecided("m/k.md") || l.Files["m/k.md"] != "" || len(l.Why) > 0 || r.sentOf()["m"] != "A FILE\n" {
						t.Errorf("it is not at an end: %s; sent %q", r.statusLines(), r.sentOf())
					}
				})
			}
		}
	}
}

// The word on a removal holds for that name, whatever comes by another case of it: on a volume
// that takes the two for one, the look finds K.md where it asks for k.md, and what the user moves
// next is K.md. Nobody is asked about k.md a second time, and the removal goes.
func TestTheWordOnARemovalHoldsForItsName(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "HELD\n")
	r.peer("k.md", "K\n")
	r.looks(3)
	r.decide("k.md", "marked")
	if !r.asks("k.md") {
		t.Fatalf("k.md is not asked about; %s", r.statusLines())
	}
	r.cmd("mine", "k.md")
	r.wr("K.md", "OTHER\n")
	r.looks(1)
	r.mv("K.md", "h.md")
	for i := range 3 {
		r.looks(1)
		if r.asks("k.md") {
			t.Fatalf("look %d: k.md is asked about again; %s", i+1, r.statusLines())
		}
	}
	if !r.removes("k.md") {
		t.Errorf("the removal did not go; %s", r.statusLines())
	}
	if at := append(r.sentWith("HELD"), r.sentWith("OTHER")...); len(at) > 0 {
		t.Errorf("what waits at h.md was sent: %q", at)
	}
}

// A look that fails after it wrote the revision down has seen none of its files (Syncer.last goes
// back). A file that was here before as none of the revision's, refused for what it holds, and that
// another PC published meanwhile, is known only from what the survey before found at its name. Moved
// onto a name that waits, it is asked about: it is not removed on the other PCs.
func TestAMoveAfterALookThatFailedIsNoRemoval(t *testing.T) {
	t.Parallel()
	for name, then := range map[string]func(r *row23){
		"moved":             func(*row23) {},
		"moved and written": func(r *row23) { writeInPlace(r.t, r.path("personal/h.md"), "P\nmore\n") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("k.md", "K\n")
			r.looks(3)
			r.wr("p.md", "P\n")
			r.plane.answer = &Published{Violations: []Violation{{Rule: "secret.found", Path: "p.md"}}}
			r.looks(3)
			if r.ledger(r.personal).RefusedFiles["p.md"].Rule == "" {
				t.Fatalf("p.md was not refused; %s", r.statusLines())
			}
			r.plane.answer = nil
			r.peer("k.md", "K\n", "p.md", "P\n")
			r.syncer.observe = func(string, string) error {
				if r.ledger(r.personal).Files["p.md"] == "" {
					return nil
				}
				return errors.New("the disk said no")
			}
			if r.once() == nil || r.ledger(r.personal).Files["p.md"] == "" {
				t.Fatalf("no look failed after the revision was written down; %s", r.statusLines())
			}
			r.syncer.observe = nil
			r.mv("p.md", "h.md")
			then(r)
			r.looks(3)
			if !r.asks("p.md") || r.removes("p.md") {
				t.Fatalf("p.md is asked about %v, removed %v; %s", r.asks("p.md"), r.removes("p.md"), r.statusLines())
			}
			r.cmd("mine", "p.md")
			r.looks(3)
			if !r.removes("p.md") || r.asks("p.md") {
				t.Errorf("after --mine the removal did not go; %s", r.statusLines())
			}
		})
	}
}

// What the surveys remember of a file begins while it is on its way to the revision, and the file that the
// revision has is remembered on while another is at its name. So where it was moved onto a name that waits, the
// removal of its old name is asked about, whatever was done between the looks.
func TestAMoveIsKnownWhateverIsAtItsOldNameSince(t *testing.T) {
	t.Parallel()
	// sent has n.md sent, and does act while it is on its way.
	sent := func(r *row23, act func()) {
		done := false
		r.wr("n.md", "N\n")
		r.plane.receive = func(string, []byte) *Published {
			if !done {
				done = true
				act()
			}
			return nil
		}
		for i := 0; !done && i < 4; i++ {
			r.looks(1)
		}
		r.plane.receive = nil
		if !done || r.ledger(r.personal).Files["n.md"] == "" {
			r.t.Fatalf("n.md was not sent; %s", r.statusLines())
		}
	}
	for name, do := range map[string]func(r *row23){
		"another put there and removed before it was sent": func(r *row23) {
			sent(r, func() {})
			r.looks(2)
			r.mv("n.md", "g.md")
			r.wr("n.md", "OTHER\n")
			r.looks(1)
			r.mv("g.md", "h.md")
			r.rm("n.md")
		},
		"another put there while it was sent, and removed": func(r *row23) {
			sent(r, func() {
				r.mv("n.md", "g.md")
				r.wr("n.md", "OTHER\n")
			})
			r.mv("g.md", "h.md")
			r.rm("n.md")
		},
		"moved to a new name while it was sent, and from there": func(r *row23) {
			sent(r, func() { r.mv("n.md", "g.md") })
			r.mv("g.md", "h.md")
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("o.md", "O\n")
			r.looks(3)
			do(r)
			if has := r.sentOf()["n.md"]; has != "N\n" {
				t.Fatalf("the others have n.md %q", has)
			}
			r.looks(4)
			if !r.asks("n.md") || r.removes("n.md") {
				t.Errorf("n.md is asked about %v, removed %v; %s", r.asks("n.md"), r.removes("n.md"), r.statusLines())
			}
		})
	}
}
