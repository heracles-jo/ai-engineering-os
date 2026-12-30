//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// The removals of owner decision 39 (rows 1 and 4 of its table, limit 28 (d), (h) and (i) of
// ADR-037): a removal goes out only where a look can say that the file is not on this PC where it
// waits, or where nobody can see it. Which way it went, what stood at its name since, how it was
// saved and whether the Worker was started anew makes no difference, and one act of the user
// ends it.

type way25 struct {
	name  string
	to    string
	apart bool // a volume that tells cases apart
	ready func(r *row23)
	after func(r *row23) // right after the file got there
	was   bool           // something waited at that very name: saved by a rename before a look, nobody can tell (28 (a))
}

func ways25() []way25 {
	return []way25{
		{name: "over a file that waits", to: "h.md", was: true, ready: func(r *row23) { r.wr("h.md", "HELD\n") }},
		{name: "beside it, in another case", to: "H.md", apart: true, ready: func(r *row23) { r.wr("h.md", "HELD\n") }},
		{name: "below a marked directory", to: "u/q.md", ready: func(r *row23) {
			r.wr("u/x.md", "HELD\n")
			r.looks(2)
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
			r.looks(2)
		}},
		{name: "into a directory that waits and nobody can list", to: "m/q.md", ready: func(r *row23) { r.wr("m/s.md", "HELD\n"); r.sh("m", 0o300) }},
		{name: "into one that does not wait", to: "k/q.md", ready: func(r *row23) { r.looks(3); r.sh("k", 0o300) }},
		{name: "into one that nobody can list since", to: "k/q.md", ready: func(*row23) {}, after: func(r *row23) { r.sh("k", 0) }},
	}
}

var stands25 = map[string]func(r *row23){ // at the old name, as a look comes by
	"nothing":             func(*row23) {},
	"too large":           func(r *row23) { must23(r.t, os.WriteFile(r.path("personal/q.md"), make([]byte, 3<<20), 0o644)) },
	"cannot be read":      func(r *row23) { r.wr("q.md", "OTHER\n"); must23(r.t, os.Chmod(r.path("personal/q.md"), 0)) },
	"no text":             func(r *row23) { r.wr("q.md", "\x00bin\n") },
	"a directory":         func(r *row23) { r.mkdir("q.md") },
	"a link":              func(r *row23) { must23(r.t, os.Symlink("k/k.md", r.path("personal/q.md"))) },
	"a pipe":              func(r *row23) { must23(r.t, syscall.Mkfifo(r.path("personal/q.md"), 0o600)) },
	"another, to be sent": func(r *row23) { r.wr("q.md", "OTHER\n") },
}

var saved25 = map[string]func(r *row23, p string){
	"not saved":         func(*row23, string) {},
	"written in place":  func(r *row23, p string) { r.wr(p, "Q\nmore\n") },
	"saved by a rename": func(r *row23, p string) { saveByRename(r.t, r.path("personal/"+p), "Q\nmore\n") },
}

func (r *row23) removes(p string) bool {
	l := r.ledger(r.personal)
	return l.Files[p] == ""
}

func TestReport25AFileThatLeftItsNameIsNotRemovedElsewhere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, w := range ways25() {
		for at, stands := range stands25 {
			for how, save := range saved25 {
				for _, when := range []string{"before a look", "after it"} {
					for _, anew := range []bool{false, true} {
						if how == "not saved" && when != "before a look" {
							continue
						}
						name := strings.Join([]string{w.name, at, how, when, map[bool]string{false: "running", true: "started anew"}[anew]}, "/")
						t.Run(name, func(t *testing.T) {
							t.Parallel()
							if w.apart {
								caseCounts(t)
							}
							if w.was && how == "saved by a rename" && when == "before a look" {
								t.Skip("28 (a): accepted for a time, TestTheLimitsOfDecision38AsTheyAre")
							}
							r := &row23{env: newEnv(t)}
							r.plane.scopes = []*Scope{r.personal}
							r.looks(1)
							t.Cleanup(func() {
								for _, d := range []string{"m", "k"} {
									_ = os.Chmod(r.path("personal/"+d), 0o755)
								}
							})
							r.peer("k/k.md", "K\n")
							r.looks(1)
							w.ready(r)
							l := r.ledger(r.personal)
							for _, p := range []string{"h.md", "m"} {
								if _, err := os.Lstat(r.path("personal/" + p)); err == nil {
									l.hold(p)
								}
							}
							must23(t, l.save(r.recordsOf(r.personal)))
							r.peer("k/k.md", "K\n", "q.md", "Q\n")
							r.looks(3)
							first := len(r.plane.published)

							r.mv("q.md", w.to)
							stands(r)
							shut := func(do func()) { // the user can write there all the same
								if d := strings.TrimSuffix(w.to, "/q.md"); d != w.to {
									info, err := os.Stat(r.path("personal/" + d))
									must23(t, err)
									must23(t, os.Chmod(r.path("personal/"+d), 0o755))
									defer func() { must23(t, os.Chmod(r.path("personal/"+d), info.Mode().Perm())) }()
								}
								do()
							}
							if when == "before a look" {
								shut(func() { save(r, w.to) })
							}
							if w.after != nil {
								w.after(r)
							}
							r.looks(1)
							if when != "before a look" {
								shut(func() { save(r, w.to) })
							}
							if anew {
								r.restart()
							}
							must23(t, os.RemoveAll(r.path("personal/q.md")))
							r.someLooks(6)
							if r.removes("q.md") {
								t.Fatalf("the removal went out: %s; sent %v", r.statusLines(), r.sentOf())
							}
							if len(r.plane.published) != first && at != "another, to be sent" {
								t.Errorf("something went out: %v", r.sentOf())
							}
							// The status says it, and one act ends it.
							st := r.statusOf(r.personal)
							if why := MovedTo(st.Unsynced["q.md"]); !r.asks("q.md") || why == "" || !covers(why, w.to) && fold(why) != fold(w.to) {
								t.Errorf("nothing says why: %s", r.statusLines())
							}
							r.cmd("mine", "q.md")
							r.someLooks(4)
							if !r.removes("q.md") || r.asks("q.md") || len(r.errs) > 0 {
								t.Errorf("it does not end: %q; %s", r.errs, r.statusLines())
							}
							for _, d := range []string{"m", "k"} {
								_ = os.Chmod(r.path("personal/"+d), 0o755)
							}
							if here := filesBelow(t, r.path("personal")); here[w.to] != map[bool]string{true: "Q\n", false: "Q\nmore\n"}[how == "not saved"] {
								t.Errorf("%s holds %q", w.to, here[w.to])
							}
						})
					}
				}
			}
		}
	}
}

// The same by other ways, and with things between that a look, a command or another PC does. asked:
// the removal waits for its user, who ends it with one command; else it went out.
func TestReport25WhatElseMayComeBetween(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	held := func(r *row23) { r.wr("h.md", "HELD\n"); r.peer("q.md", "Q\n", "k.md", "K\n"); r.looks(3) }
	closed := func(r *row23) {
		r.wr("m/s.md", "HELD\n")
		r.sh("m", 0o300)
		r.peer("q.md", "Q\n", "k.md", "K\n")
		r.looks(3)
	}
	known := func(r *row23, m os.FileMode) { // the record has m/d/k.md, and nobody can list m
		r.peer("q.md", "Q\n", "m/d/k.md", "K\n")
		r.looks(3)
		r.sh("m", m)
		r.looks(3)
	}
	bin := func(r *row23) { r.wr("q.md", "\x00bin\n") }
	outside := func(r *row23) { r.mv("q.md", "../x"); bin(r); r.looks(1) }
	for _, c := range []struct {
		name  string
		apart bool // a volume that tells cases apart
		do    func(r *row23)
		asked bool
	}{
		// Into a directory that nobody can list.
		{"it was outside as a look came by", false, func(r *row23) { closed(r); r.mv("q.md", "../x"); r.looks(1); r.mv("../x", "m/q.md") }, true},
		{"the directory is renamed after", false, func(r *row23) { closed(r); r.mv("q.md", "m/q.md"); r.mv("m", "e") }, true},
		{"the directory can be listed before the second look", false, func(r *row23) { closed(r); r.mv("q.md", "m/q.md"); r.looks(1); r.sh("m", 0o755) }, true},
		{"into a directory that the record knows below it", false, func(r *row23) { known(r, 0o300); r.mv("q.md", "m/d/q.md") }, true},
		{"the same, and another is at the name", false, func(r *row23) { known(r, 0o300); r.mv("q.md", "m/d/q.md"); bin(r); r.looks(2); r.rm("q.md") }, true},
		{"it got a second name there, looks saw both, and the first is removed", false, func(r *row23) {
			closed(r)
			must23(r.t, os.Link(r.path("personal/q.md"), r.path("personal/m/q.md")))
			r.looks(2)
			r.rm("q.md")
		}, false},
		// What that costs: one question for each file.
		{"price: removed beside a directory with one below it that the record knows", false, func(r *row23) { known(r, 0o300); r.rm("q.md") }, true},
		{"price: the same, and it cannot be entered either", false, func(r *row23) { known(r, 0); r.rm("q.md") }, true},
		{"price: removed while something is saved in the directory", false, func(r *row23) { closed(r); r.wr("m/t.md", "T\n"); r.rm("q.md") }, true},
		{"price: removed while the Worker is off", false, func(r *row23) { closed(r); r.rm("q.md"); r.restart() }, true},
		{"price: removed when one look has come by since a start", false, func(r *row23) { closed(r); r.restart(); r.looks(1); r.rm("q.md") }, true},
		{"price: removed when one look has found it so", false, func(r *row23) {
			r.peer("q.md", "Q\n", "m/k.md", "K\n")
			r.looks(3)
			r.sh("m", 0o300)
			r.looks(1)
			r.rm("q.md")
		}, true},
		// And what it does not.
		{"removed when two looks have come by since a start", false, func(r *row23) { closed(r); r.restart(); r.looks(2); r.rm("q.md") }, false},
		{"renamed beside a directory with one below it that the record knows", false, func(r *row23) { known(r, 0o300); r.mv("q.md", "n.md") }, false},
		{"renamed while the Worker is off", false, func(r *row23) { closed(r); r.mv("q.md", "n.md"); r.restart() }, false},
		{"renamed while something is saved in the directory", false, func(r *row23) { closed(r); r.wr("m/t.md", "T\n"); r.mv("q.md", "n.md") }, false},

		// To a name that waits, and something else is at the old one.
		{"it was outside as a look came by, and then over h.md", false, func(r *row23) { held(r); outside(r); r.mv("../x", "h.md"); r.looks(2); r.rm("q.md") }, true},
		{"it was outside as a look came by, and then beside h.md", true, func(r *row23) { held(r); outside(r); r.mv("../x", "H.md"); r.looks(2); r.rm("q.md") }, true},
		{"saved by a rename, a look saw that, and then over h.md", false, func(r *row23) {
			held(r)
			saveByRename(r.t, r.path("personal/q.md"), "Q2\n")
			r.looks(1)
			r.mv("q.md", "h.md")
			bin(r)
			r.looks(1)
			r.rm("q.md")
		}, true},
		{"over h.md, and a look failed", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			bin(r)
			next24["a look failed"](r)
			r.looks(1)
			r.rm("q.md")
		}, true},
		{"into the closed directory, and a look could not say how that is", false, func(r *row23) {
			closed(r)
			r.mv("q.md", "m/q.md")
			r.syncer.observe = func(call, p string) error {
				if call == "lstat" && p == "m" {
					return errors.New("the disk said no")
				}
				return nil
			}
			if r.once() == nil {
				r.t.Fatal("the look did not fail")
			}
			r.syncer.observe = nil
		}, true},
		{"into the closed directory, a look failed, and a start", false, func(r *row23) { closed(r); r.mv("q.md", "m/q.md"); next24["a look failed"](r); r.restart() }, true},
		{"over h.md, one look, and a start when the other is gone", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			r.wr("q.md", "OTHER\n")
			r.looks(1)
			r.rm("q.md")
			r.restart()
		}, true},
		{"over h.md, and what is there instead has the number that q.md had", false, func(r *row23) {
			held(r)
			r.mv("q.md", "h.md")
			saveByRename(r.t, r.path("personal/h.md"), "Q\nmore\n") // (many file systems give the number that is free then)
			bin(r)
			r.looks(1)
			r.rm("q.md")
		}, false}, // limit 28 (a): saved by a rename over a name that waited, before a look
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.apart {
				caseCounts(t)
			}
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			t.Cleanup(func() {
				for _, d := range []string{"m", "e"} {
					_ = os.Chmod(r.path("personal/"+d), 0o755)
				}
			})
			c.do(r)
			r.someLooks(6)
			if r.asks("q.md") != c.asked || r.removes("q.md") == c.asked {
				t.Fatalf("asked: %v; %s; sent %v", r.asks("q.md"), r.statusLines(), r.sentOf())
			}
			if c.asked {
				r.cmd("mine", "q.md")
				r.someLooks(4)
			}
			if !r.removes("q.md") || r.asks("q.md") || r.statusOf(r.personal).Unsynced["q.md"] != "" || len(r.errs) > 0 {
				t.Errorf("it does not end: %q; %s", r.errs, r.statusLines())
			}
		})
	}
}

// Nothing is asked of a file that is here, or that its user has answered for.
func TestReport25WhereNothingIsAsked(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	closed := func(r *row23, files ...string) {
		r.wr("m/s.md", "HELD\n")
		r.sh("m", 0o300)
		r.peer(files...)
		r.looks(3)
	}
	for _, c := range []struct {
		name string
		do   func(r *row23)
		here string // what q.md holds here in the end, as Q.md too
		sent string // and for the others
	}{
		{"edited while the Worker is off", func(r *row23) { closed(r, "q.md", "Q\n"); r.restart(); r.wr("q.md", "MINE\n") }, "MINE\n", "MINE\n"},
		{"saved by a rename while something is saved in the directory", func(r *row23) {
			closed(r, "q.md", "Q\n")
			r.wr("m/t.md", "T\n")
			saveByRename(r.t, r.path("personal/q.md"), "MINE\n")
		}, "MINE\n", "MINE\n"},
		{"files of another branch, and back", func(r *row23) {
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.mv("q.md", "../x")
			r.wr("q.md", "B\n")
			r.looks(1)
			r.rm("q.md")
			r.wr("q.md", "Q\n")
		}, "Q\n", ""},
		{"put back", func(r *row23) {
			closed(r, "q.md", "Q\n")
			r.mv("q.md", "m/q.md")
			r.wr("q.md", "\x00bin\n")
			r.looks(2)
			r.rm("q.md")
			r.mv("m/q.md", "q.md")
		}, "Q\n", ""},
		{"asked, and --theirs", func(r *row23) { closed(r, "q.md", "Q\n"); r.mv("q.md", "m/q.md"); r.looks(3); r.cmd("theirs", "q.md") }, "Q\n", ""},
		{"it has another case by now, and nobody can read it", func(r *row23) {
			closed(r, "q.md", "Q\n")
			must23(r.t, os.Chmod(r.path("personal/q.md"), 0))
			r.mv("q.md", "Q.md")
			r.wr("m/t.md", "T\n")
			r.looks(3)
			must23(r.t, os.Chmod(r.path("personal/Q.md"), 0o644))
		}, "Q\n", "Q\n"},
	} {
		for _, anew := range []bool{false, true} {
			t.Run(c.name+map[bool]string{false: "", true: ", and a start"}[anew], func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
				c.do(r)
				if anew {
					r.restart()
				}
				r.someLooks(6)
				l := r.ledger(r.personal)
				if len(l.Uncertain) > 0 || len(r.errs) > 0 || r.statusOf(r.personal).Unsynced["q.md"] != "" {
					t.Errorf("%q; %s", r.errs, r.statusLines())
				}
				_ = os.Chmod(r.path("personal/m"), 0o755)
				here := filesBelow(t, r.path("personal"))
				sent := r.sentOf()
				if got := here["q.md"] + here["Q.md"]; got != c.here {
					t.Errorf("here it holds %q, not %q", got, c.here)
				}
				if got := sent["q.md"] + sent["Q.md"]; got != c.sent {
					t.Errorf("sent %q, not %q; %s", got, c.sent, r.statusLines())
				}
			})
		}
	}
}

// The user said that q.md is removed, and before that went out another PC changed it. That is a
// conflict (ADR-016), shown as one: the other PCs keep theirs, nothing is put here or taken from
// here, and either command ends it.
func TestReport25RemovedHereAndChangedThere(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, does := range []string{"mine", "theirs"} {
		for _, anew := range []bool{false, true} {
			t.Run(does+map[bool]string{false: "", true: ", and a start"}[anew], func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
				r.wr("m/s.md", "HELD\n")
				r.sh("m", 0o300)
				r.peer("q.md", "Q\n")
				r.looks(3)
				r.mv("q.md", "m/q.md")
				r.looks(3)
				r.cmd("mine", "q.md")
				r.peer("q.md", "PEER\n")
				if anew {
					r.restart()
				}
				r.someLooks(4)
				l := r.ledger(r.personal)
				if _, conflicting := l.Conflicts["q.md"]; !conflicting || len(l.Uncertain) > 0 || l.Files["q.md"] != sha256Hex([]byte("PEER\n")) || r.sentOf() != nil {
					t.Fatalf("no conflict: %s; sent %v", r.statusLines(), r.sentOf())
				}
				if at, err := os.Lstat(r.path("personal/q.md")); err == nil {
					t.Errorf("%s was put here", at.Name())
				}
				r.cmd(does, "q.md")
				r.someLooks(6)
				l = r.ledger(r.personal)
				_, err := os.Lstat(r.path("personal/q.md"))
				if len(l.Conflicts)+len(l.Uncertain) > 0 || len(r.errs) > 0 || r.removes("q.md") != (does == "mine") || (err == nil) != (does == "theirs") {
					t.Errorf("no end: %q; %s; here: %v", r.errs, r.statusLines(), err)
				}
				_ = os.Chmod(r.path("personal/m"), 0o755)
				if here := filesBelow(t, r.path("personal"))["m/q.md"]; here != "Q\n" {
					t.Errorf("m/q.md holds %q", here)
				}
			})
		}
	}
}

// One command ends the question also below a marked directory; a start before the removal went
// has it asked once more, and no oftener.
func TestReport25OneCommandEndsIt(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, w := range ways25() {
		for _, anew := range []bool{false, true} {
			t.Run(w.name+map[bool]string{false: "", true: ", and a start"}[anew], func(t *testing.T) {
				t.Parallel()
				if w.apart {
					caseCounts(t)
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() {
					for _, d := range []string{"m", "k"} {
						_ = os.Chmod(r.path("personal/"+d), 0o755)
					}
				})
				r.looks(1)
				r.peer("k/k.md", "K\n", "q.md", "Q\n")
				r.looks(1)
				w.ready(r)
				l := r.ledger(r.personal)
				for _, p := range []string{"h.md", "m"} {
					if _, err := os.Lstat(r.path("personal/" + p)); err == nil {
						l.hold(p)
					}
				}
				must23(t, l.save(r.recordsOf(r.personal)))
				r.looks(3)
				r.mv("q.md", w.to)
				if w.after != nil {
					w.after(r)
				}
				commands := 0
				for range 4 {
					r.someLooks(3)
					if !r.asks("q.md") {
						break
					}
					r.cmd("mine", "q.md")
					if commands++; anew && commands == 1 {
						r.restart()
					}
				}
				if most := map[bool]int{false: 1, true: 2}[anew]; commands == 0 || commands > most || !r.removes("q.md") || len(r.errs) > 0 {
					t.Errorf("%d commands; %q; %s", commands, r.errs, r.statusLines())
				}
			})
		}
	}
}

// What stays of the first row of decision 39, and is accepted for a time (owner decision 40; limit 28
// (d) of ADR-037, BL-318): a directory that can be entered and not listed, one below it that the
// record does not know, for no file of the revision is in it and none that waits, and q.md is moved
// into that. Nothing on the way to it shows. Then the removal goes out alone, and BL-318 turns this
// round. The content is here, whole, and what the runbook says brings it back to the others:
// give the right to list back, let a look pass, and add the file by its name if it waits.
func TestDecision40WhatIsMovedWhereNobodyKnowsADirectory(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, waits := range []bool{true, false} { // m as a whole
		for _, home := range []bool{false, true} { // back to its old name
			t.Run(map[bool]string{true: "in a directory that waits", false: "in one that does not"}[waits]+map[bool]string{false: "", true: ", and back"}[home], func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
				if waits {
					r.wr("m/s.md", "HELD\n")
					r.mkdir("m/new")
					r.sh("m", 0o300)
					r.peer("q.md", "Q\n")
				} else {
					r.peer("q.md", "Q\n", "m/k.md", "K\n")
					r.looks(2)
					r.mkdir("m/new")
					r.sh("m", 0o300)
				}
				r.looks(3)
				r.wr("q.md", "Q\nmine\n") // not published yet
				r.mv("q.md", "m/new/q.md")
				r.looks(3)
				if !r.removes("q.md") || r.asks("q.md") {
					t.Fatalf("the limit is not as it was: %s", r.statusLines())
				}
				r.sh("m", 0o755)
				if here := filesBelow(t, r.path("personal"))["m/new/q.md"]; here != "Q\nmine\n" {
					t.Fatalf("here it holds %q", here)
				}
				r.someLooks(4)
				at := "m/new/q.md"
				if held := r.ledger(r.personal).Held[at]; held != waits {
					t.Errorf("it waits: %v; %s", held, r.statusLines())
				}
				if home {
					r.mv(at, "q.md")
					at = "q.md"
				} else if waits {
					r.cmd("add", at)
				}
				r.someLooks(4)
				if sent := r.sentOf(); sent[at] != "Q\nmine\n" || len(r.errs) > 0 || filesBelow(t, r.path("personal"))[at] != "Q\nmine\n" {
					t.Errorf("it did not come back: sent %v; %q; %s", sent, r.errs, r.statusLines())
				}
			})
		}
	}
}

// What has nothing to do with what waits, or with a directory nobody can list, is asked about by
// nobody: each beside a file that waits, a marked directory and two directories that cannot be
// listed, with each thing that can stand at the name for a while.
func TestReport25AnOrdinaryRemovalIsNotAskedAbout(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for name, do := range map[string]func(r *row23) (sent map[string]string){
		"deleted": func(r *row23) map[string]string { r.rm("q.md"); return nil },
		"renamed": func(r *row23) map[string]string { r.mv("q.md", "r.md"); return map[string]string{"r.md": "Q\n"} },
		"its directory renamed": func(r *row23) map[string]string {
			r.mv("a", "b")
			r.rm("q.md")
			return map[string]string{"b/1.md": "1\n", "b/2.md": "2\n"}
		},
		"saved by a rename, sent, and deleted": func(r *row23) map[string]string {
			saveByRename(r.t, r.path("personal/q.md"), "Q\nmore\n")
			r.someLooks(3)
			if r.sentOf()["q.md"] != "Q\nmore\n" {
				r.t.Errorf("not sent: %s", r.statusLines())
			}
			r.rm("q.md")
			return nil
		},
		"moved to where it waits, another sent in its place, and that deleted": func(r *row23) map[string]string {
			r.mv("q.md", "h.md")
			r.wr("q.md", "OTHER\n")
			r.someLooks(3)
			if r.sentOf()["q.md"] != "OTHER\n" {
				r.t.Errorf("not sent: %s", r.statusLines())
			}
			r.rm("q.md")
			return nil
		},
		"files of another branch": func(r *row23) map[string]string {
			r.rm("q.md")
			r.rm("a/1.md")
			r.wr("a/2.md", "TWO\n")
			r.wr("n/new.md", "NEW\n")
			return map[string]string{"a/2.md": "TWO\n", "n/new.md": "NEW\n"}
		},
	} {
		for at, stands := range stands25 {
			t.Run(name+"/"+at, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() {
					for _, d := range []string{"m", "k"} {
						_ = os.Chmod(r.path("personal/"+d), 0o755)
					}
				})
				r.wr("h.md", "HELD\n")
				r.wr("u/x.md", "HELD 2\n")
				r.wr("m/s.md", "HELD 3\n")
				r.sh("m", 0o300)
				r.peer("k/k.md", "K\n", "q.md", "Q\n", "a/1.md", "1\n", "a/2.md", "2\n")
				r.looks(2)
				l := r.ledger(r.personal)
				must23(t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
				r.sh("k", 0o300)
				r.looks(3)
				want := do(r)
				if _, err := os.Lstat(r.path("personal/q.md")); err != nil && at != "nothing" {
					stands(r)
					r.looks(1)
					must23(t, os.RemoveAll(r.path("personal/q.md")))
				}
				r.someLooks(6)
				l = r.ledger(r.personal)
				sent := r.sentOf()
				if l.Files["q.md"] != "" || len(l.Uncertain) != 1 || len(r.errs) > 0 {
					t.Errorf("it is asked about: %s; sent %v", r.statusLines(), sent)
				}
				for p, text := range want {
					if sent[p] != text {
						t.Errorf("%s: sent %q, not %q", p, sent[p], text)
					}
				}
				if held := r.heldNow(); !slices.Equal(held, []string{"h.md", "m", "u/x.md"}) {
					t.Logf("held %v", held)
				}
			})
		}
	}
}

// What is at the name may stay there, and the word on where the file went with it. Nothing of
// the name goes out while the rules refuse what is there; no command is asked for as long as
// something is there; and once it is ended, the look says of the path what the rules say.
func TestReport25WhatStaysAtTheName(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	refused := map[string]string{"too large": whyUnsafe, "cannot be read": whyUnsafe, "a directory": whyUnsafe, "a link": whyUnsafe, "a pipe": whyUnsafe, "no text": "content.not_text"}
	for at, rule := range refused {
		for _, to := range []string{"m/q.md", "h.md"} {
			for _, anew := range []bool{false, true} {
				for _, ends := range []string{"mine", "theirs", "it can be sent"} {
					t.Run(strings.Join([]string{at, to, map[bool]string{false: "running", true: "started anew"}[anew], ends}, "/"), func(t *testing.T) {
						t.Parallel()
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
						r.wr("m/s.md", "HELD\n")
						r.wr("h.md", "HELD\n")
						r.sh("m", 0o300)
						r.peer("q.md", "Q\n")
						r.looks(3)
						r.mv("q.md", to)
						stands25[at](r)
						r.looks(1)
						if anew {
							r.restart()
						}
						r.someLooks(6)
						why := r.statusOf(r.personal).Unsynced["q.md"]
						if MovedTo(why) == "" || r.asks("q.md") || r.removes("q.md") || r.sentOf() != nil {
							t.Fatalf("it says %q; %s; sent %v", why, r.statusLines(), r.sentOf())
						}
						if ends == "it can be sent" {
							must23(t, os.RemoveAll(r.path("personal/q.md")))
							r.wr("q.md", "OTHER\n")
							r.someLooks(6)
							if why = r.statusOf(r.personal).Unsynced["q.md"]; r.sentOf()["q.md"] != "OTHER\n" || why != "" || r.asks("q.md") {
								t.Errorf("sent %v; %q; %s", r.sentOf(), why, r.statusLines())
							}
							return
						}
						// The name is empty: it is asked, one command ends it, and what comes there
						// then has its own reason.
						must23(t, os.RemoveAll(r.path("personal/q.md")))
						r.someLooks(3)
						if !r.asks("q.md") {
							t.Fatalf("not asked: %s", r.statusLines())
						}
						r.cmd(ends, "q.md")
						if ends == "theirs" {
							r.someLooks(1)
							must23(t, os.RemoveAll(r.path("personal/q.md")))
						}
						stands25[at](r)
						r.someLooks(1)
						if why = r.statusOf(r.personal).Unsynced["q.md"]; why != rule || r.asks("q.md") || r.sentOf() != nil || len(r.errs) > 0 {
							t.Errorf("after --%s it says %q, not %q: %q; %s; sent %v", ends, why, rule, r.errs, r.statusLines(), r.sentOf())
						}
					})
				}
			}
		}
	}
}

// A file that is in conflict or marked already when it leaves its name: that question stands, no
// second one comes, nothing goes before the user has answered, and one command is the end of it.
func TestReport25ItWaitedBeforeItLeft(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for name, waits := range map[string]func(r *row23){
		"in conflict": func(r *row23) {
			r.wr("q.md", "MINE\n")
			r.peer("q.md", "PEER\n")
			r.looks(1)
			if l := r.ledger(r.personal); len(l.Conflicts) != 1 {
				r.t.Fatalf("no conflict: %s", r.statusLines())
			}
		},
		"marked": func(r *row23) {
			l := r.ledger(r.personal)
			must23(r.t, r.mark(r.personal, map[string]conflict{"q.md": {Base: l.Files["q.md"], Mine: l.Files["q.md"], Theirs: l.Files["q.md"]}}, &l))
			r.looks(1)
		},
		"refused by a rule": func(r *row23) { r.wr("q.md", "\x00bin\n"); r.looks(2) },
		"cannot be read":    func(r *row23) { must23(r.t, os.Chmod(r.path("personal/q.md"), 0)); r.looks(2) },
	} {
		for _, to := range []string{"m/q.md", "h.md"} {
			for _, stays := range []string{"nothing", "too large", "no text", "a directory"} {
				for _, anew := range []bool{false, true} {
					for _, does := range []string{"mine", "theirs"} {
						t.Run(strings.Join([]string{name, to, stays, map[bool]string{false: "running", true: "started anew"}[anew], does}, "/"), func(t *testing.T) {
							t.Parallel()
							r := &row23{env: newEnv(t)}
							r.plane.scopes = []*Scope{r.personal}
							t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
							r.wr("m/s.md", "HELD\n")
							r.wr("h.md", "HELD\n")
							r.sh("m", 0o300)
							r.peer("q.md", "Q\n")
							r.looks(3)
							waits(r)
							r.mv("q.md", to)
							stands25[stays](r)
							r.looks(1)
							if anew {
								r.restart()
							}
							r.someLooks(2)
							must23(t, os.RemoveAll(r.path("personal/q.md")))
							r.someLooks(4)
							if r.removes("q.md") || r.sentOf() != nil {
								t.Fatalf("the removal went out: %s; sent %v", r.statusLines(), r.sentOf())
							}
							r.cmd(does, "q.md")
							r.someLooks(6)
							l := r.ledger(r.personal)
							_, err := os.Lstat(r.path("personal/q.md"))
							if len(l.Conflicts)+len(l.Uncertain) > 0 || len(r.errs) > 0 || r.removes("q.md") != (does == "mine") || (err == nil) != (does == "theirs") {
								t.Errorf("no end: %q; %s; here: %v", r.errs, r.statusLines(), err)
							}
						})
					}
				}
			}
		}
	}
}

// Below a marked directory the word on that directory is not one on the file: where it went is
// asked after it, once.
func TestReport25ItWasBelowAMarkedDirectory(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, to := range []string{"m/q.md", "h.md"} {
		for _, looks := range []int{0, 1, 3} {
			t.Run(to+"/"+string(rune('0'+looks)), func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
				r.wr("m/s.md", "HELD\n")
				r.wr("h.md", "HELD\n")
				r.sh("m", 0o300)
				r.peer("u/q.md", "Q\n", "u/k.md", "K\n")
				r.looks(3)
				l := r.ledger(r.personal)
				must23(t, r.mark(r.personal, map[string]conflict{"u": {}}, &l))
				r.looks(1)
				r.mv("u/q.md", to)
				r.looks(looks)
				commands := 0
				for range 4 {
					l = r.ledger(r.personal)
					for _, p := range []string{"u", "u/q.md"} {
						if l.marks(p) {
							r.cmd("mine", p)
							commands++
							break
						}
					}
					r.someLooks(4)
				}
				if l = r.ledger(r.personal); commands > 2 || !r.removes("u/q.md") || r.removes("u/k.md") || len(l.Uncertain) > 0 || len(r.errs) > 0 {
					t.Errorf("%d commands; %q; %s", commands, r.errs, r.statusLines())
				}
				t.Logf("COMMANDS %d", commands)
			})
		}
	}
}
