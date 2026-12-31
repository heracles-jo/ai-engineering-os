//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
)

// The sequences of review round 24, and of what was found next to them: each is an
// assumption of older code that round 23 had made untrue.

// A name that waits speaks for a directory in its place too, in whatever case that is
// spelled: on a volume that ignores case the directory A/ is found by the name a, and is not
// the file a (R24-H1).
func TestR24ADirectoryAtANameIsNotItsFile(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, dir string }{{"a", "A"}, {"a", "a"}, {"d/a", "D/a"}, {"d/a", "D/A"}, {"d/a", "d/A"}} {
		for _, ends := range []string{"mine", "theirs", "nothing"} {
			for _, off := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s is a directory %s, %s, off %v", c.name, c.dir, ends, off), func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.held(c.name)
					r.peer(c.name, "THEIRS\n")
					r.looks(3)
					r.conflicting(r.personal, c.name)
					must23(t, os.Rename(r.path("personal/"+c.name), r.path("aside")))
					if from, to := path.Dir(c.name), path.Dir(c.dir); from != to {
						r.mv(from, to)
					}
					r.mkdir(c.dir)
					must23(t, os.Rename(r.path("aside"), r.path("personal/"+c.dir+"/secret.md")))
					if off {
						r.restart()
					}
					r.looks(1)
					if ends != "nothing" {
						r.cmd(ends, c.name)
					}
					r.someLooks(2)
					r.peer()
					r.someLooks(4)
					if at := r.sentWith("SECRET"); len(at) > 0 || !r.ledger(r.personal).Held[c.dir+"/secret.md"] {
						t.Errorf("%v went out, and nobody asked for it; %s", at, r.statusLines())
					}
				})
			}
		}
	}
}

// What a command may add and no look has given a word of its own is not made a file of its
// own: whether the command ended is told by those words alone, so one that failed said that it
// was done, and one that was stopped left the two names two files (R24-M1). It is refused, and
// done after the next look.
func TestReport24AddOfAnotherNameThatNoLookHasSeen(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	link := func(r *row23, to string) {
		must23(r.t, os.Link(r.path("personal/other.md"), r.path("personal/"+to)))
	}
	for _, c := range []struct {
		name  string
		apart bool
		do    func(r *row23)
		add   []string
		file  string
	}{
		{"in a directory that can be listed again", false, func(r *row23) {
			r.mkdir("m")
			link(r, "m/a.md")
			r.sh("m", 0o300)
			r.peer()
			r.looks(3)
			r.sh("m", 0o755)
		}, []string{"m"}, "m/a.md"},
		{"made in a directory that was listed", false, func(r *row23) {
			r.wr("m/s.md", "S\n")
			r.sh("m", 0o300)
			r.peer()
			r.looks(3)
			r.sh("m", 0o755)
			r.looks(2)
			link(r, "m/a.md")
		}, []string{"m"}, "m/a.md"},
		{"in another case of a name that waits", true, func(r *row23) {
			r.wr("h.md", "H\n")
			r.peer()
			r.looks(3)
			link(r, "H.md")
		}, []string{"h.md", "H.md"}, "H.md"},
	} {
		for _, where := range []string{"nothing", "it fails", "it is stopped", "the record cannot be written"} {
			t.Run(c.name+", "+where, func(t *testing.T) {
				t.Parallel()
				if c.apart {
					caseCounts(t)
				}
				for n, hit := 1, true; hit && n < 100; n++ { // at each step
					hit = refusedOrWhole24(t, c.do, c.add, c.file, where, n) && strings.HasPrefix(where, "it ")
				}
			})
		}
	}
}

// refusedOrWhole24 has add said once, where the step n goes wrong (where), and then again
// after a look. It says whether the command came to that step.
func refusedOrWhole24(t *testing.T, do func(r *row23), add []string, file, where string, n int) (hit bool) {
	t.Helper()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("other.md", "TEXT\n")
	do(r)
	one := func() bool {
		a, err := os.Lstat(r.path("personal/other.md"))
		must23(t, err)
		b, err := os.Lstat(r.path("personal/" + file))
		must23(t, err)
		return os.SameFile(a, b)
	}
	before, dir := words38(r.ledger(r.personal)), r.recordsOf(r.personal)
	steps := 0
	step := func(string, string) error {
		if steps++; steps != n {
			return nil
		}
		switch where {
		case "it fails":
			return errors.New("the disk said no")
		case "it is stopped":
			panic(crash{})
		}
		return nil
	}
	_, err := r.commanded(step, func(d *desk) error {
		if where == "the record cannot be written" {
			must23(t, os.Chmod(dir, 0o500))
			defer func() { must23(t, os.Chmod(dir, 0o700)) }()
		}
		_, err := d.add(add, false)
		return err
	})
	did := err == nil
	t.Logf("add %v, step %d: %v", add, n, err)
	if after := r.ledger(r.personal); !did && !maps.Equal(words38(after), before) || did && after.Held[add[0]] {
		t.Errorf("step %d: done %v, and what waited as %v waits as %v", n, did, before, words38(after))
	}
	r.syncer = r.newSyncer()
	r.someLooks(1)
	if !did && !one() && r.ledger(r.personal).Held[add[0]] {
		t.Errorf("step %d: it did not end, and the two names are two files", n)
	}
	if sent := r.sentWith("TEXT"); len(sent) > 0 && !did {
		t.Errorf("step %d: %v went out", n, sent)
	}
	if r.ledger(r.personal).Held[add[0]] {
		r.cmd("add", add...)
	}
	r.someLooks(4)
	if at := r.sentWith("TEXT"); !slices.Equal(at, []string{file}) || one() || !r.ledger(r.personal).Held["other.md"] {
		t.Errorf("step %d, and again after a look: sent %v; one file %v; %v; %s", n, at, one(), r.errs, r.statusLines())
	}
	return steps >= n
}

// A file of the scope that waited itself is known to the look that read it: resolved, and
// moved before the next, its removal waits as any other's (M24-1). But for one that a command
// has just put there, which no look has seen (limit 28, (f)).
func TestReport24ResolvedAndMoved(t *testing.T) {
	t.Parallel()
	for _, was := range []string{"a conflict of two new files", "a conflict with a removal", "a conflict of two changes", "marked", "marked, another file"} {
		for _, saved := range []string{"", "in place"} {
			for _, look := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, saved %q, a look between %v", was, saved, look), func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "HELD\n")
					at := []string{"q.md", "BASE\n"}
					if was == "a conflict of two new files" {
						at = nil
					}
					r.peer(at...)
					r.looks(3)
					switch was {
					case "marked", "marked, another file":
						r.uncertainAt(r.personal, "q.md", "MINE\n")
						if was != "marked" {
							saveByRename(t, r.path("personal/q.md"), "MINE\n")
						}
					case "a conflict with a removal":
						r.wr("q.md", "MINE\n")
						r.peer()
					default:
						r.wr("q.md", "MINE\n")
						r.peer("q.md", "THEIRS\n")
					}
					r.looks(3)
					r.cmd("mine", "q.md")
					if len(r.errs) > 0 {
						t.Fatal(r.errs)
					}
					if look {
						r.looks(1)
					}
					r.mv("q.md", "h.md")
					if saved != "" {
						writeInPlace(t, r.path("personal/h.md"), "MINE\nmore\n")
					}
					r.someLooks(6)
					// (After a conflict with a removal the revision has none.)
					if sent := r.sentOf(); was != "a conflict with a removal" && sent != nil && sent["q.md"] == "" {
						t.Errorf("the other PCs lose q.md, and h.md waits: %v; %s", sent, r.statusLines())
					}
					if at := append(r.sentWith("HELD"), r.sentWith("MINE")...); slices.Contains(at, "h.md") {
						t.Errorf("h.md went out: %v", at)
					}
				})
			}
		}
	}
}

// Of two names of a class 'add --all' lets go of both or of none: also where one of them is
// left out only when it is asked which other names it has (R24-L1).
func TestReport24AddAllAsksAgainOfWhatIsLeft(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	caseCounts(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "h\n")
	r.wr("H.md", "H\n")
	r.wr("x.md", "x\n")
	r.wr("m/s.md", "s\n")
	must23(t, os.Link(r.path("personal/H.md"), r.path("outside.md"))) // it has another name, and that may be in m
	r.sh("m", 0o300)
	r.peer()
	r.looks(3)
	a, err := Add(context.Background(), r.stateDir, nil, true)
	t.Logf("%v, %v", a, err)
	l := r.ledger(r.personal)
	if err == nil || !slices.Equal(a.Paths, []string{"x.md"}) || !l.Held["h.md"] || !l.Held["H.md"] {
		t.Errorf("added %v, and held are %v: %v", a.Paths, l.Held, err)
	}
	for _, p := range []string{"h.md", "H.md", "m"} {
		if err != nil && !strings.Contains(err.Error(), "configsync: "+p+" is not added") {
			t.Errorf("it does not say that %s is left out: %v", p, err)
		}
	}
	r.looks(2)
	if l := r.ledger(r.personal); !l.Held["h.md"] || !l.Held["H.md"] {
		t.Errorf("held are %v", l.Held)
	}
}

// What another PC has at a name while a file waits by another case of it is not here. The
// commands say so, and which file is to be dealt with (L24-2).
func TestReport24WhatIsNotHereIsSaidToBeNotHere(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.held("h.md")
	r.peer("H.md", "PEER\n")
	r.looks(3)
	r.cmd("add", "H.md")
	r.cmd("theirs", "H.md")
	r.cmd("mine", "H.md")
	if len(r.errs) != 3 {
		t.Fatalf("%v", r.errs)
	}
	for _, said := range r.errs {
		if !strings.Contains(said, "h.md waits") || strings.Contains(said, "'config add' publishes it") {
			t.Errorf("it says %q", said)
		}
	}
	must23(t, os.Rename(r.path("personal/h.md"), r.path("aside.md"))) // as they say
	r.looks(3)
	if !r.peerIsThere("H.md") || r.sentOf() != nil {
		t.Errorf("H.md is not here, or %v went out: %s", r.sentOf(), r.statusLines())
	}
}

// Every place a file of the scope may be moved to between two looks and wait there, or be
// below something that waits, by what became of that place meanwhile: the removal of the old
// name waits too (M24-2 was a place no test named). "goes" are the histories in which it goes
// out alone all the same, and "by" names the limit of ADR-037 that says so.
func TestReport24WhereAFileOfTheScopeMayBeMoved(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const (
		seen, fresh, shut = "seen", "new and just sent", "unreadable"
		inPlace, renames  = "saved in place", "saved by a rename"
	)
	type history struct {
		state, saved string
		off          bool // the Worker is, when it is moved
	}
	never := func(history) bool { return false }
	always := func(history) bool { return true }
	unread := func(h history) bool { return h.state == shut && h.saved == "" }
	// Over a file that waited: the first look after a start remembers none. (Until 2026-12-31 also while it
	// runs, where it was saved by a rename: that was accepted for a time, and is asked about now.)
	over := func(h history) bool { return h.off }
	// The same, where the record has what was at the name: the content tells an unchanged one.
	overMarked := func(h history) bool { return h.off && (h.saved != "" || h.state == shut) }
	// What waits by the mark above it has no word of its own: only the memory says when it came.
	below := func(h history) bool { return h.off && (h.saved != "" || h.state == shut) }

	marks := func(r *row23, p string) {
		r.looks(2)
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{p: {Base: l.Files[p], Theirs: l.Files[p]}}, &l))
	}
	held := func(r *row23) { r.wr("h.md", "HELD\n") }
	cannot := func(d string) func(r *row23) {
		return func(r *row23) { r.wr(d+"/s.md", "HELD\n"); r.sh(d, 0o300) }
	}
	opens := func(d string) func(r *row23) { return func(r *row23) { r.sh(d, 0o755) } }
	both := func(r *row23) { r.wr("c.md", "HELD\n") }
	theirs := []string{"c.md", "THEIRS\n"}
	for _, c := range []struct {
		name  string
		peer  []string       // what other PCs have, but for q.md
		do    func(r *row23) // before the looks
		then  func(r *row23) // between the looks, before it is moved
		later func(r *row23) // a look after that
		to    string
		by    string
		goes  func(h history) bool
	}{
		{"over a held file", nil, held, nil, nil, "h.md", "28 (a), (b)", over},
		{"beside a held file", nil, held, nil, nil, "H.md", "", never},
		{"where a held file was", nil, held, func(r *row23) { r.rm("h.md") }, nil, "h.md", "28 (a), (b)", over},
		{"to another case of where a held file was", nil, held, func(r *row23) { r.rm("h.md") }, nil, "H.md", "", never},
		{"into a directory made where a held file was", nil, held, func(r *row23) { r.rm("h.md"); r.mkdir("h.md") }, nil, "h.md/q.md", "", never},
		{"into a held directory that a look has listed", nil, func(r *row23) { cannot("m")(r); r.peer(); r.looks(2); r.sh("m", 0o755) }, nil, nil, "m/q.md", "20", unread},
		{"over a held file in one", nil, func(r *row23) { cannot("m")(r); r.peer(); r.looks(2); r.sh("m", 0o755) }, nil, nil, "m/s.md", "28 (a), (b)", over},
		{"into a directory that can be listed again", nil, cannot("m"), opens("m"), nil, "m/q.md", "", never},
		{"over what waited in one", nil, cannot("m"), opens("m"), nil, "m/s.md", "", never},
		{"deeper into one", nil, cannot("m"), opens("m"), nil, "m/e/q.md", "", never},
		{"into another case of one", nil, cannot("m"), opens("m"), nil, "M/q.md", "", never},
		{"into one that is in a directory of the scope", nil, cannot("o/m"), opens("o/m"), nil, "o/m/q.md", "", never},
		{"into one that can be listed a look later", nil, cannot("m"), nil, opens("m"), "m/q.md", "", never},
		{"into one that cannot be listed", nil, cannot("m"), nil, nil, "m/q.md", "", never},
		{"to an empty marked name", nil, func(r *row23) { r.peer(); marks(r, "u.md") }, nil, nil, "u.md", "", never},
		{"to another case of one", nil, func(r *row23) { r.peer(); marks(r, "u.md") }, nil, nil, "U.md", "", never},
		{"into a directory of one", nil, func(r *row23) { r.peer(); marks(r, "u.md") }, nil, nil, "u.md/q.md", "", never},
		{"over a marked file", nil, func(r *row23) { r.wr("u.md", "HELD\n"); r.peer(); marks(r, "u.md") }, nil, nil, "u.md", "28 (a)", overMarked},
		{"beside a marked file", nil, func(r *row23) { r.wr("u.md", "HELD\n"); r.peer(); marks(r, "u.md") }, nil, nil, "U.md", "", never},
		{"where a marked file was", nil, func(r *row23) { r.wr("u.md", "HELD\n"); r.peer(); marks(r, "u.md") }, func(r *row23) { r.rm("u.md") }, nil, "u.md", "28 (a)", overMarked},
		{"into a marked directory", nil, func(r *row23) { r.wr("u/x.md", "HELD\n"); r.peer(); marks(r, "u") }, nil, nil, "u/q.md", "28 (g)", below},
		{"over a file in one", nil, func(r *row23) { r.wr("u/x.md", "HELD\n"); r.peer(); marks(r, "u") }, nil, nil, "u/x.md", "28 (a), (b)", over},
		{"into another case of one", nil, func(r *row23) { r.wr("u/x.md", "HELD\n"); r.peer(); marks(r, "u") }, nil, nil, "U/q.md", "", never},
		{"into a marked directory that can be listed again", nil, func(r *row23) { cannot("u")(r); r.peer(); marks(r, "u") }, opens("u"), nil, "u/q.md", "28 (g)", below},
		{"over a file that another PC removed and this one changed", nil, func(r *row23) { r.conflict("c.md") }, nil, nil, "c.md", "20", always},
		{"beside one", nil, func(r *row23) { r.conflict("c.md") }, nil, nil, "C.md", "", never},
		{"into a directory made where one was", nil, func(r *row23) { r.conflict("c.md") }, func(r *row23) { r.rm("c.md") }, nil, "c.md/q.md", "", never},
		{"beside a file that two PCs made", theirs, both, nil, nil, "C.md", "", never},
		{"into a directory made where one was made", theirs, both, func(r *row23) { r.rm("c.md") }, nil, "c.md/q.md", "", never},
	} {
		for _, state := range []string{seen, fresh, shut} {
			for _, saved := range []string{"", inPlace, renames} {
				for _, off := range []bool{false, true} {
					h := history{state, saved, off}
					if state == shut && saved == inPlace {
						continue
					}
					t.Run(fmt.Sprintf("%s, %s, %q, off %v", c.name, state, saved, off), func(t *testing.T) {
						t.Parallel()
						if strings.ContainsAny(c.to, "HMUC") {
							caseCounts(t)
						}
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						c.do(r)
						if state == fresh {
							r.peer(c.peer...)
							r.looks(3)
							r.wr("q.md", "Q\n")
							for n := 0; len(r.sentWith("Q")) == 0; n++ {
								if r.looks(1); n > 5 {
									t.Fatal("q.md does not go out")
								}
							}
						} else {
							r.peer(append([]string{"q.md", "Q\n"}, c.peer...)...)
							r.looks(3)
						}
						if state == shut {
							must23(t, os.Chmod(r.path("personal/q.md"), 0))
						}
						if c.then != nil {
							c.then(r)
						}
						must23(t, os.MkdirAll(r.path("personal/"+path.Dir(c.to)), 0o755))
						r.mv("q.md", c.to)
						switch saved {
						case inPlace:
							writeInPlace(t, r.path("personal/"+c.to), "Q\nmore\n")
						case renames:
							saveByRename(t, r.path("personal/"+c.to), "Q\nmore\n")
						}
						if off {
							r.restart()
						}
						if c.later != nil {
							r.someLooks(1)
							c.later(r)
						}
						r.someLooks(6)
						sent := r.sentOf()
						alone := sent != nil && sent["q.md"] == "" && sent[c.to] == ""
						if alone != c.goes(h) {
							t.Errorf("the removal of q.md went out alone %v, and is to %v (limit %q): %v; %s", alone, c.goes(h), c.by, sent, r.statusLines())
						}
						if len(r.sentWith("HELD")) > 0 || !alone && !r.waitsNow("q.md") && sent[c.to] == "" {
							t.Errorf("sent %v; %s", sent, r.statusLines())
						}
					})
				}
			}
		}
	}
}

// waitsNow says that the status shows p: its user is asked.
func (r *row23) waitsNow(p string) bool {
	r.t.Helper()
	l := r.ledger(r.personal)
	return l.Why[p] != "" || l.marks(p) || l.Held[p]
}

// What came to where it waits is asked about once: the answer sends the removal, and no look
// asks again (limit 29).
func TestReport24ARemovalIsAskedAboutOnce(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		do   func(r *row23)
		then func(r *row23)
	}{
		{"moved into a directory that can be listed again", func(r *row23) { r.wr("m/s.md", "HELD\n"); r.sh("m", 0o300) }, func(r *row23) {
			r.sh("m", 0o755)
			r.mv("q.md", "m/q.md")
			saveByRename(r.t, r.path("personal/m/q.md"), "Q\nmore\n")
		}},
		{"removed when a directory can be listed again", func(r *row23) { r.wr("m/s.md", "HELD\n"); r.sh("m", 0o300) }, func(r *row23) { r.sh("m", 0o755); r.rm("q.md") }},
		{"moved into a marked directory", func(r *row23) {
			r.wr("u/x.md", "HELD\n")
			r.peer()
			r.looks(2)
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
		}, func(r *row23) { r.mv("q.md", "u/q.md"); saveByRename(r.t, r.path("personal/u/q.md"), "Q\nmore\n") }},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			c.do(r)
			r.peer("q.md", "Q\n", "k.md", "K\n")
			r.looks(3)
			c.then(r)
			r.looks(4)
			if sent := r.sentOf(); sent != nil || !r.ledger(r.personal).marks("q.md") {
				t.Errorf("it is not asked about: sent %v; %s", sent, r.statusLines())
			}
			r.cmd("mine", "q.md")
			r.looks(3)
			if sent := r.sentOf(); len(r.errs) > 0 || sent == nil || sent["q.md"] != "" || sent["k.md"] == "" || r.waitsNow("q.md") {
				t.Errorf("the answer does not end it: %v; sent %v; %s", r.errs, sent, r.statusLines())
			}
			// And another that goes later is no question.
			r.rm("k.md")
			r.looks(3)
			if sent := r.sentOf(); sent["k.md"] != "" || r.waitsNow("k.md") {
				t.Errorf("k.md is asked about: sent %v; %s", sent, r.statusLines())
			}
		})
	}
}

// Another name of a file that waits, which a look saw and could not read, waits as one that it
// could: which file it is can be told (walks 3358 and 3508 of the walk of round 24).
func TestReport24AnotherNameThatCannotBeRead(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct{ name, at string }{{"a new name", "l.md"}, {"a file of the scope", "q.md"}} {
		for _, first := range []string{"taken away", "another file"} {
			t.Run(c.name+", the first is "+first, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.held("h.md")
				r.peer("q.md", "Q\n", "k.md", "K\n")
				r.looks(3)
				_ = os.Remove(r.path("personal/" + c.at))
				must23(t, os.Link(r.path("personal/h.md"), r.path("personal/"+c.at)))
				must23(t, os.Chmod(r.path("personal/h.md"), 0))
				r.looks(2)
				r.rm("h.md")
				if first == "another file" {
					r.wr("h.md", "ANOTHER\n")
				}
				must23(t, os.Chmod(r.path("personal/"+c.at), 0o644))
				r.wr("n.md", "N\n") // what waits for nothing goes out
				r.looks(4)
				if at := r.sentWith("SECRET"); len(at) > 0 || !r.waitsNow(c.at) || r.sentOf()["n.md"] == "" || r.sentOf()["k.md"] == "" {
					t.Errorf("%v went out; %s", r.sentOf(), r.statusLines())
				}
			})
		}
	}
}

// Where the volume takes two cases for one name, a file of a revision is found at the name of a
// waiting file in another case. That is the waiting file and no second name of it, also where
// it has one: nothing is to be decided of the name of the revision (walk 184186038454288, which
// had no way out), and the ways out are as ever.
func TestReport24AnotherCaseOfAWaitingFileIsNoSecondName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, held, sent, out string }{
		{"a file", "H.md", "h.md", "H.md"}, {"in a directory", "d/H.md", "d/h.md", "d/H.md"}, {"the directory", "D/h.md", "d/h.md", "D"},
	} {
		for _, dark := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, unreadable %v", c.name, dark), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.held(c.held)
				must23(t, os.Link(r.path("personal/"+c.held), r.path("personal/l.md")))
				r.looks(2)
				if dark {
					must23(t, os.Chmod(r.path("personal/l.md"), 0))
				}
				r.peer(c.sent, "PEER\n")
				r.looks(4)
				if l := r.ledger(r.personal); len(l.Uncertain) > 0 || !r.waitsNow(c.held) || !r.waitsNow("l.md") {
					t.Errorf("uncertain %v; %s", l.Uncertain, r.statusLines())
				}
				r.nothingPublished()
				must23(t, errors.Join(os.Chmod(r.path("personal/l.md"), 0o644), os.Rename(r.path("personal/"+c.out), r.path("moved out"))))
				r.looks(3)
				if text := filesBelow(t, r.path("personal"))[c.sent]; text != "PEER\n" {
					t.Errorf("%s holds %q when what waited is out of the way; %s", c.sent, text, r.statusLines())
				}
			})
		}
	}
}

// The price of that question is the removal in that very interval, and nothing else: what goes
// in a later look, what goes while nothing came there, and saves, new files and renames in the
// same interval need no word of their user.
func TestReport24WhatIsNotAskedAbout(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	shut := func(r *row23) { r.wr("m/s.md", "HELD\n"); r.sh("m", 0o300); r.peer() }
	marked := func(r *row23) {
		r.wr("u/x.md", "HELD\n")
		r.peer()
		r.looks(2)
		l := r.ledger(r.personal)
		must23(r.t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
	}
	for _, place := range []struct {
		name string
		do   func(r *row23)
		come func(r *row23) // something comes there
	}{
		{"a directory that can be listed again", shut, func(r *row23) { r.sh("m", 0o755) }},
		{"a new file below a marked directory", marked, func(r *row23) { r.wr("u/n.md", "HELD 2\n") }},
	} {
		for _, act := range []struct {
			name string
			when string // "with": in the interval in which something comes; "later"; "never": nothing comes
			do   func(r *row23)
			sent map[string]string // of k.md and what became of it; "" is that it went
		}{
			{"a removal in a later look", "later", func(r *row23) { r.rm("k.md") }, map[string]string{"k.md": ""}},
			{"a removal while nothing came", "never", func(r *row23) { r.rm("k.md") }, map[string]string{"k.md": ""}},
			{"a rename", "with", func(r *row23) { r.mv("k.md", "n.md") }, map[string]string{"k.md": "", "n.md": "K\n"}},
			{"a rename of a directory", "with", func(r *row23) { r.mv("e", "f") }, map[string]string{"e/k.md": "", "f/k.md": "EK\n"}},
			{"a save in place", "with", func(r *row23) { writeInPlace(r.t, r.path("personal/k.md"), "K 2\n") }, map[string]string{"k.md": "K 2\n"}},
			{"a save by a rename", "with", func(r *row23) { saveByRename(r.t, r.path("personal/k.md"), "K 2\n") }, map[string]string{"k.md": "K 2\n"}},
			{"a new file", "with", func(r *row23) { r.wr("n.md", "N\n") }, map[string]string{"k.md": "K\n", "n.md": "N\n"}},
		} {
			t.Run(place.name+", "+act.name, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				place.do(r)
				r.peer("k.md", "K\n", "e/k.md", "EK\n")
				r.looks(3)
				switch act.when {
				case "with":
					place.come(r)
				case "later":
					place.come(r)
					r.looks(1)
				}
				act.do(r)
				r.looks(2)
				sent := r.sentOf()
				for p, text := range act.sent {
					if sent == nil || sent[p] != text {
						t.Errorf("%s is to be %q for the other PCs: %v; %s", p, text, sent, r.statusLines())
					}
				}
				for _, p := range []string{"k.md", "n.md", "e/k.md", "f/k.md"} {
					if r.waitsNow(p) {
						t.Errorf("%s is asked about; %s", p, r.statusLines())
					}
				}
				if at := r.sentWith("HELD"); len(at) > 0 {
					t.Errorf("%v went out", at)
				}
			})
		}
	}
}

// One of a file's two names of which neither waits is as any other file, once it can be read
// again: it goes out by itself. And while it cannot be, it holds up nothing else.
func TestReport24TwoNamesThatCannotBeReadForAWhile(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, agreed := range []bool{false, true} {
		for _, beside := range []bool{false, true} {
			t.Run(fmt.Sprintf("the revision has one %v, a file waits beside %v", agreed, beside), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				if beside {
					r.wr("h.md", "SECRET\n")
					must23(t, os.Link(r.path("personal/h.md"), r.path("personal/h2.md")))
				}
				r.peer("a.md", "A\n", "k.md", "K\n")
				r.looks(3)
				want := map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "B\n"}
				if agreed {
					want = map[string]string{"a.md": "A 2\n", "b.md": "A 2\n"}
					writeInPlace(t, r.path("personal/a.md"), "A 2\n")
					must23(t, os.Link(r.path("personal/a.md"), r.path("personal/b.md")))
				} else {
					r.wr("b.md", "B\n")
					must23(t, os.Link(r.path("personal/b.md"), r.path("personal/c.md")))
				}
				must23(t, os.Chmod(r.path("personal/b.md"), 0))
				r.looks(1)
				r.wr("n.md", "N\n")
				r.rm("k.md")
				r.looks(3)
				if sent := r.sentOf(); sent["n.md"] != "N\n" || sent["k.md"] != "" || sent["b.md"] != "" || sent["a.md"] != "A\n" {
					t.Errorf("while it cannot be read, sent is %v; %s", sent, r.statusLines())
				}
				must23(t, os.Chmod(r.path("personal/b.md"), 0o644))
				r.looks(2)
				sent := r.sentOf()
				for p, text := range want {
					if sent[p] != text || r.waitsNow(p) {
						t.Errorf("%s does not go out by itself: %v; %s", p, sent, r.statusLines())
					}
				}
				if at := r.sentWith("SECRET"); len(at) > 0 {
					t.Errorf("%v went out", at)
				}
			})
		}
	}
}

// What the runbook says of a directory that was made where a file was in conflict: which files
// in it wait, by which conflict it was, and what waits while the revision has the file.
func TestReport24ADirectoryWhereAFileWasInConflict(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name      string
		agreed    bool // the revision had it before
		theirs    bool // and has one now
		firstHeld bool
	}{
		{"with a removal", true, false, true},
		{"of two new files", false, true, true},
		{"of two changes", true, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			at := map[bool][]string{true: {"c.md", "BASE\n"}}[c.agreed]
			if !c.agreed {
				r.wr("c.md", "MINE\n")
			}
			r.peer(at...)
			r.looks(2)
			r.wr("c.md", "MINE\n")
			r.peer(map[bool][]string{true: {"c.md", "THEIRS\n"}}[c.theirs]...)
			r.looks(2)
			r.conflicting(r.personal, "c.md")
			r.rm("c.md")
			r.wr("c.md/first.md", "FIRST\n")
			r.looks(2)
			r.wr("c.md/later.md", "LATER\n")
			r.looks(3)
			sent, l := r.sentOf(), r.ledger(r.personal)
			if l.Held["c.md/first.md"] != c.firstHeld || l.Held["c.md/later.md"] {
				t.Errorf("held are %v", l.Held)
			}
			if _, conflicting := l.Conflicts["c.md"]; !conflicting {
				t.Errorf("the conflict is over: %s", r.statusLines())
			}
			if goes := sent["c.md/later.md"] != ""; goes == c.theirs || !goes && l.Why["c.md/later.md"] != whyCase {
				t.Errorf("the later file goes %v: %v; %s", goes, sent, r.statusLines())
			}
			if goes := sent["c.md/first.md"] != ""; goes != (!c.firstHeld && !c.theirs) {
				t.Errorf("the first file goes %v: %v; %s", goes, sent, r.statusLines())
			}
		})
	}
}
