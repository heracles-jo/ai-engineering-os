//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A command that is refused for what no look will find otherwise says what it is and what ends it,
// and not to let the Worker look: that is the same answer after every look. Of each state: what
// the refusal says, that looks and the refusal change nothing, and that each way it names ends it,
// with nothing sent that nobody asked for.
func TestReport25ARefusalNamesWhatEndsIt(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	in := func(r *row23, p string) string { return r.path("personal/" + p) }
	out := func(p string) func(r *row23) {
		return func(r *row23) { must23(r.t, os.Rename(in(r, p), r.path("moved out"))) }
	}
	respell := func(from, to string) func(r *row23) { // in two steps: a volume may take the two for one
		return func(r *row23) {
			must23(r.t, os.Rename(in(r, from), in(r, "between")))
			must23(r.t, os.Rename(in(r, "between"), in(r, to)))
		}
	}
	shut := func(r *row23) string { // the directory nobody can list
		if insensitive(r.t) {
			return "d"
		}
		return "D"
	}
	command := func(does string, names ...string) func(r *row23) {
		return func(r *row23) { r.cmd(does, names...) }
	}
	// p is in conflict, for it was removed here and changed by another PC, which changed it
	// again while a link stood there: so it is not put. The link is gone at the end.
	notPut := func(r *row23, p string, then func()) {
		r.peer(p, "BASE\n")
		r.looks(3)
		r.rm(p)
		r.peer(p, "PEER\n")
		r.looks(2)
		must23(r.t, os.Symlink("z.md", in(r, p)))
		r.looks(1)
		r.peer(p, "AGAIN\n")
		r.looks(3)
		then()
		r.looks(2)
		r.rm(p)
	}
	both, sides := []string{"mine", "theirs"}, []string{"add", "all"}
	for _, c := range []struct {
		name string
		one  []bool // whether the volume takes two cases for one name: where the state is one
		p    string
		does []string
		make func(r *row23)
		says string
		not  string // and what it does not say
		ways map[string]func(r *row23)
		put  bool   // the scope's file is there at the end, whatever way was taken
		by   string // what waits and keeps it out, as the status says it
	}{
		{"another name waits, held", []bool{false}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() { must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md"))) })
		}, "it is not put while h.md waits, which is the same name but for its case, or a directory it would be in. Move h.md out of the directory, and the Worker puts it at its next look. So it does once 'config add h.md' lets that one be sent", "let the Worker look",
			map[string]func(r *row23){"moved out": out("h.md"), "the command": command("add", "h.md")}, true, "h.md"},
		{"another name waits, and a link is there", []bool{false}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() { must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md"))) })
			must23(r.t, os.Symlink("z.md", in(r, "H.md")))
		}, "nothing is changed; make it a file that can be read, under this name", "h.md",
			map[string]func(r *row23){"a file": func(r *row23) { r.rm("H.md"); r.wr("H.md", "MADE\n") }}, false, "h.md"},
		{"the directory above waits in another case", []bool{false}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {
				r.wr("D/s.md", "SECRET\n")
				l := r.ledger(r.personal)
				l.hold("D")
				must23(r.t, l.save(r.recordsOf(r.personal)))
			})
		}, "So it does once 'config add D' lets that one be sent", "", map[string]func(r *row23){"moved out": out("D"), "the command": command("add", "D")}, true, "D"},
		{"a directory in which it may be cannot be listed", []bool{false, true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.rm("d/H.md")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			if !insensitive(r.t) {
				respell("d", "D")(r)
			}
			r.sh(shut(r), 0o300)
		}, ", which cannot be listed: make it a directory that can be, or move it out of the directory", "nothing is here",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh(shut(r), 0o755) }, "moved out": func(r *row23) { out(shut(r))(r) }}, false, ""},
		{"its directory has another case", []bool{true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {})
			respell("d", "D")(r)
		}, "nothing is here, and a directory it would be in is here under another spelling of its name: give that directory the name it has in this path, or move it out of the directory", "",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, true, ""},
		{"its directory has another case, and one in it cannot be listed", []bool{true}, "d/e/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.mkdir("d/e")
			notPut(r, "d/e/H.md", func() {})
			respell("d", "D")(r)
			r.sh("D/e", 0o300)
		}, "what waits by this name may be in D/e, which cannot be listed", "nothing is here",
			map[string]func(r *row23){"it can be, and its name": func(r *row23) { r.sh("D/e", 0o755); respell("D", "d")(r) }}, true, ""},
		{"a directory above its own has another case, and cannot be listed", []bool{true}, "d/e/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.mkdir("d/e")
			notPut(r, "d/e/H.md", func() {})
			respell("d", "D")(r)
			r.sh("D", 0o300)
		}, "what waits by this name may be in D, which cannot be listed", "nothing is here",
			map[string]func(r *row23){"it can be, and its name": func(r *row23) { r.sh("D", 0o755); respell("D", "d")(r) }}, true, ""},
		{"its directory has another case, and it was put", []bool{true}, "d/H.md", []string{"theirs"}, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.rm("d/H.md")
			r.peer("d/H.md", "AGAIN\n")
			r.looks(2)
			respell("d", "D")(r)
		}, "nothing is here, and a directory it would be in is here under another spelling of its name", "",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, true, ""},
		{"its directory has another case, and waits", []bool{true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {})
			respell("d", "D")(r)
			l := r.ledger(r.personal)
			l.hold("D")
			must23(r.t, l.save(r.recordsOf(r.personal)))
		}, "it is not put while D waits", "config add", map[string]func(r *row23){"moved out": out("D")}, true, "D"},
		{"it is here, and its directory cannot be listed", []bool{false, true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			r.sh("d", 0o300)
		}, "what waits by this name may be in d, which cannot be listed", "",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("d", 0o755) }, "moved out": out("d")}, false, ""},
		{"it is here and nobody has it, and it may be in one that cannot be listed", []bool{false}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer()
			r.looks(2)
			r.mkdir("D")
			r.sh("D", 0o300)
		}, "what waits by this name may be in D, which cannot be listed", "",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D", 0o755) }, "moved out": out("D")}, false, ""},
		{"it is here, and it may be in another that cannot be listed", []bool{false}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			r.mkdir("D")
			r.sh("D", 0o300)
		}, "what waits by this name may be in D, which cannot be listed: make it a directory that can be", "",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D", 0o755) }, "moved out": out("D")}, false, ""},
		{"it is here in a directory of another case, which could not be listed", []bool{true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			respell("d", "D")(r)
			r.sh("D", 0o300)
			r.looks(1)
			r.peer("d/H.md", "AGAIN\n")
			r.looks(3)
			r.sh("D", 0o755)
		}, "or there under another spelling of its name: nothing is changed; make it a file that can be read, under this name, or move it out of the directory", "is not what the Worker found",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, false, ""},
		{"not put, and another file is there in another case", []bool{true}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() {})
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
		}, "it is not put while h.md waits, which is the same name but for its case, or a directory it would be in. Move h.md out of the directory", "config add",
			map[string]func(r *row23){"moved out": out("h.md")}, true, "h.md"},
		{"held, and a link is where a revision has a file", []bool{false, true}, "h.md", sides, func(r *row23) {
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			r.looks(2)
			r.rm("h.md")
			must23(r.t, os.Symlink("z.md", in(r, "h.md")))
			r.peer("h.md", "PEER\n")
		}, "it is a link, a directory, a file that is too large, something that cannot be read, or there under another spelling of its name: make it a file that can be read, under this name, or move it out of the directory", "no look has said",
			map[string]func(r *row23){"moved out": out("h.md"), "a file": func(r *row23) { r.rm("h.md"); r.wr("h.md", "MADE\n") }}, false, ""},
		{"held, and a link is there, and its directory cannot be listed", []bool{false, true}, "d/h.md", sides, func(r *row23) {
			r.mkdir("d")
			must23(r.t, os.Link(in(r, "x.md"), in(r, "d/h.md")))
			r.looks(2)
			r.rm("d/h.md")
			must23(r.t, os.Symlink("z.md", in(r, "d/h.md")))
			r.peer("d/h.md", "PEER\n")
			r.looks(2)
			r.sh("d", 0o300)
		}, "what waits by this name may be in d, which cannot be listed", "no look has said",
			map[string]func(r *row23){"moved out": out("d"), "it can be, and a file": func(r *row23) { r.sh("d", 0o755); r.rm("d/h.md"); r.wr("d/h.md", "MADE\n") }}, false, ""},
		{"it is there in another case, and is another name of a held file", []bool{true}, "H.md", []string{"mine"}, func(r *row23) {
			r.peer("H.md", "BASE\n")
			r.looks(3)
			r.rm("H.md")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
		}, "or there under another spelling of its name: nothing is changed; make it a file that can be read, under this name, or move it out of the directory", "the writing failed",
			map[string]func(r *row23){"its name": respell("h.md", "H.md"), "moved out": out("h.md")}, false, ""},
	} {
		for _, does := range c.does {
			for way, do := range c.ways {
				t.Run(c.name+", "+does+", "+way, func(t *testing.T) {
					t.Parallel()
					if !slices.Contains(c.one, insensitive(t)) {
						t.Skip("no such state on this volume")
					}
					r := &row23{env: newEnv(t)}
					t.Cleanup(func() {
						_, _, _ = os.Chmod(in(r, "d"), 0o755), os.Chmod(in(r, "D"), 0o755), os.Chmod(r.path("moved out"), 0o755)
					})
					r.plane.scopes = []*Scope{r.personal}
					r.held("x.md")
					c.make(r)
					r.looks(3)
					asks := func() string {
						r.errs = nil
						if does == "all" {
							r.cmd("all")
							r.errs = slices.DeleteFunc(strings.Split(strings.Join(r.errs, "\n"), "\n"), func(s string) bool { return !strings.HasPrefix(s, "configsync: "+c.p+" ") })
						} else {
							r.cmd(does, c.p)
						}
						if len(r.errs) != 1 {
							t.Fatalf("%s is refused with %q: %s", does, r.errs, r.statusLines())
						}
						return r.errs[0]
					}
					if does == "all" { // the rest of what waits goes with the first, as it was asked to
						asks()
						r.looks(2)
					}
					was, sent, said := r.ledger(r.personal), r.sentOf(), asks()
					if !strings.Contains(said, c.says) || c.not != "" && strings.Contains(said, c.not) {
						t.Errorf("it says %q", said)
					}
					r.looks(3)
					now := r.ledger(r.personal)
					was.Uncertain, now.Uncertain = nil, nil // (the look says where it found those)
					if st := r.statusOf(r.personal); st.NotPut[c.p] != c.by {
						t.Errorf("the status says that %q keeps %s out", st.NotPut[c.p], c.p)
					}
					if again := asks(); again != said || !reflect.DeepEqual(was, now) || !reflect.DeepEqual(sent, r.sentOf()) {
						t.Errorf("after looks it says %q; sent %v; %s", again, r.sentOf(), r.statusLines())
					}
					r.errs = nil
					do(r)
					if r.errs != nil {
						t.Fatalf("the way it names is refused: %q", r.errs)
					}
					r.looks(3)
					// It is decided now, or nothing is left to decide.
					if r.cmd(does, c.p); len(r.errs) > 0 && !strings.Contains(r.errs[0], "is not in conflict") && !strings.Contains(r.errs[0], "is not a file that is held back") && !strings.Contains(r.errs[0], "'config resolve --mine "+c.p+"'") {
						t.Errorf("after that it says %q; %s", r.errs, r.statusLines())
					}
					r.looks(3)
					if l := r.ledger(r.personal); l.Unplaced[c.p] || c.put && len(l.Conflicts) != 0 {
						t.Errorf("no end: %s", r.statusLines())
					}
					if has, err := os.ReadFile(in(r, c.p)); c.put && (err != nil || string(has) != "AGAIN\n") {
						t.Errorf("the scope's file is not here: %q, %v; %s", has, err, r.statusLines())
					}
				})
			}
		}
	}
}

// Where a look does end it, a refusal says so as ever, and names nothing else: one look later the
// same command is taken.
func TestReport25ARefusalSendsToALookWhereOneEndsIt(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	in := func(r *row23, p string) string { return r.path("personal/" + p) }
	changed := func(r *row23) { // d/H.md, here and by another PC
		r.mkdir("d")
		r.peer("d/H.md", "BASE\n")
		r.looks(3)
		r.wr("d/H.md", "MINE\n")
		r.peer("d/H.md", "PEER\n")
		r.looks(2)
	}
	both := []string{"mine", "theirs"}
	const found = "is not what the Worker found there at its last look"
	for _, c := range []struct {
		name  string
		one   []bool
		p     string
		does  []string
		make  func(r *row23)
		since func(r *row23) // after the last look
		says  string
	}{
		{"a link was there, and is gone", []bool{false, true}, "d/H.md", both, func(r *row23) {
			changed(r)
			r.rm("d/H.md")
			must23(r.t, os.Symlink("z.md", in(r, "d/H.md")))
		}, func(r *row23) { r.rm("d/H.md") }, found},
		{"another name waits, and a file is there now", []bool{false}, "H.md", both, func(r *row23) {
			r.peer("H.md", "BASE\n")
			r.looks(3)
			r.rm("H.md")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Symlink("z.md", in(r, "H.md")))
			r.looks(1)
			r.peer("H.md", "AGAIN\n")
			r.looks(3)
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			r.looks(2)
			r.rm("H.md")
		}, func(r *row23) { r.wr("H.md", "MORE\n") }, found},
		{"another name waits, which keeps nothing out, and a link was there, and is gone", []bool{false}, "H.md", both, func(r *row23) {
			r.peer("H.md", "BASE\n")
			r.looks(3)
			r.wr("H.md", "MINE\n")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			r.rm("H.md")
			must23(r.t, os.Symlink("z.md", in(r, "H.md")))
		}, func(r *row23) { r.rm("H.md") }, found},
		{"it is there in another case, and was saved", []bool{true}, "d/H.md", []string{"mine"}, func(r *row23) {
			changed(r)
			must23(r.t, os.Rename(in(r, "d/H.md"), in(r, "d/between")))
			must23(r.t, os.Rename(in(r, "d/between"), in(r, "d/h.md")))
		}, func(r *row23) { must23(r.t, os.WriteFile(in(r, "d/h.md"), []byte("MORE\n"), 0o644)) }, found},
		{"held, and a link was where a revision has a file, and a file is there", []bool{false, true}, "h.md", []string{"add"}, func(r *row23) {
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			r.looks(2)
			r.rm("h.md")
			must23(r.t, os.Symlink("z.md", in(r, "h.md")))
			r.peer("h.md", "PEER\n")
		}, func(r *row23) { r.rm("h.md"); r.wr("h.md", "MADE\n") }, "no look has said what that means for the one here: let the Worker look at it"},
	} {
		for _, does := range c.does {
			t.Run(c.name+", "+does, func(t *testing.T) {
				t.Parallel()
				if !slices.Contains(c.one, insensitive(t)) {
					t.Skip("no such state on this volume")
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.held("x.md")
				c.make(r)
				r.looks(3)
				c.since(r)
				if r.cmd(does, c.p); len(r.errs) != 1 || !strings.Contains(r.errs[0], c.says) || strings.Contains(r.errs[0], "it is not put while") {
					t.Fatalf("it says %q; %s", r.errs, r.statusLines())
				}
				r.errs = nil
				r.looks(2)
				if does == "add" { // (the look found the two that differ: it is a conflict now, and add says so)
					if r.cmd(does, c.p); len(r.errs) != 1 || !strings.Contains(r.errs[0], "'config resolve --mine "+c.p+"' (what is here goes out)") {
						t.Fatalf("after a look add says %q; %s", r.errs, r.statusLines())
					}
					does, r.errs = "mine", nil
				}
				if r.cmd(does, c.p); r.errs != nil {
					t.Errorf("after a look it says %q; %s", r.errs, r.statusLines())
				}
			})
		}
	}
}

// Where an application is left, a command sends to the Worker, and to the status for where a look
// does not end it: the status says what it waits for, and here a look ends it.
func TestReport25ACommandSaysWhereAnApplicationLeftIsExplained(t *testing.T) {
	t.Parallel()
	e := applicationLeft(t, func(e *env) *Scope { return e.personal })
	const says = "an application did not end; run the Worker so that it is undone, then try again. If this is said after a look too, 'config status' says what it waits for and what ends that"
	for _, err := range []error{
		Resolve(context.Background(), e.stateDir, "a.md", true),
		func() error { _, err := Add(context.Background(), e.stateDir, nil, true); return err }(),
	} {
		if err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("a command says %v", err)
		}
	}
	if st := e.asked(e.personal); st.Waiting != leftover {
		t.Errorf("the status says %+v", st)
	}
	e.looks(3)
	if err := Resolve(context.Background(), e.stateDir, "a.md", true); err == nil || strings.Contains(err.Error(), "did not end") {
		t.Errorf("after the looks a command says %v", err)
	}
	e.wantFiles(map[string]string{"personal/a.md": "A2\n"})
}
