//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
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
	// Another name for p: what has a name of its own goes out, or is added by it, and the others have it.
	another := func(p string) func(r *row23) {
		return func(r *row23) {
			must23(r.t, os.Rename(in(r, p), in(r, "another.md")))
			if r.looks(3); r.waitsNow("another.md") {
				r.cmd("add", "another.md")
				r.looks(3)
			}
			if r.filesOf(r.personal)["another.md"] == "" {
				r.t.Errorf("by another name it does not go out: %s", r.statusLines())
			}
		}
	}
	type next struct {
		says string
		do   func(r *row23)
	}
	const inOther = "a directory it would be in is here under another spelling of its name: give that directory the name it has in this path, or move it out of the directory"
	both, sides := []string{"mine", "theirs"}, []string{"add", "all"}
	for _, c := range []struct {
		name string
		one  []bool // whether the volume takes two cases for one name: where the state is one
		p    string
		does []string
		make func(r *row23)
		says string
		not  string // and what it does not say
		// Each way does what the words say and nothing besides, also where its user would see what
		// else is wrong. What is left is named by the refusal after that one, and done then.
		ways map[string]func(r *row23)
		then map[string]next // by way, where there is another refusal
		put  bool            // the scope's file is there at the end, whatever way was taken
		by   string          // what waits and keeps it out, as the status says it
	}{
		{"another name waits, held", []bool{false}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() { must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md"))) })
		}, "it is not put while h.md waits, which is the same name but for its case, or a directory it would be in. Move h.md out of the directory, and the Worker puts it at its next look. So it does once 'config add h.md' lets that one be sent", "let the Worker look",
			map[string]func(r *row23){"moved out": out("h.md"), "the command": command("add", "h.md")}, nil, true, "h.md"},
		{"another name waits, and a link is there", []bool{false}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() { must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md"))) })
			must23(r.t, os.Symlink("z.md", in(r, "H.md")))
		}, "nothing is changed; make it a file that can be read, under this name", "h.md",
			map[string]func(r *row23){"a file": func(r *row23) { r.rm("H.md"); r.wr("H.md", "MADE\n") }}, nil, false, "h.md"},
		{"the directory above waits in another case", []bool{false}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {
				r.wr("D/s.md", "SECRET\n")
				l := r.ledger(r.personal)
				l.hold("D")
				must23(r.t, l.forged(r.recordsOf(r.personal)))
			})
		}, "So it does once 'config add D' lets that one be sent", "", map[string]func(r *row23){"moved out": out("D"), "the command": command("add", "D")}, nil, true, "D"},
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
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh(shut(r), 0o755) }, "moved out": func(r *row23) { out(shut(r))(r) }}, nil, false, ""},
		{"its directory has another case", []bool{true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {})
			respell("d", "D")(r)
		}, "nothing is here, and " + inOther, "",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, nil, true, ""},
		{"its directory has another case, and one in it cannot be listed", []bool{true}, "d/e/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.mkdir("d/e")
			notPut(r, "d/e/H.md", func() {})
			respell("d", "D")(r)
			r.sh("D/e", 0o300)
		}, "what waits by this name may be in D/e, which cannot be listed", "nothing is here",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D/e", 0o755) }}, map[string]next{"it can be": {"nothing is here, and " + inOther, respell("D", "d")}}, true, ""},
		{"a directory above its own has another case, and cannot be listed", []bool{true}, "d/e/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.mkdir("d/e")
			notPut(r, "d/e/H.md", func() {})
			respell("d", "D")(r)
			r.sh("D", 0o300)
		}, "what waits by this name may be in D, which cannot be listed", "nothing is here",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D", 0o755) }}, map[string]next{"it can be": {"nothing is here, and " + inOther, respell("D", "d")}}, true, ""},
		{"its directory has another case, and it was put", []bool{true}, "d/H.md", []string{"theirs"}, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.rm("d/H.md")
			r.peer("d/H.md", "AGAIN\n")
			r.looks(2)
			respell("d", "D")(r)
		}, "nothing is here, and a directory it would be in is here under another spelling of its name", "While nothing is here, --mine",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, nil, true, ""},
		{"its directory has another case, and waits", []bool{true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			notPut(r, "d/H.md", func() {})
			respell("d", "D")(r)
			l := r.ledger(r.personal)
			l.hold("D")
			must23(r.t, l.forged(r.recordsOf(r.personal)))
		}, "it is not put while D waits", "config add", map[string]func(r *row23){"moved out": out("D")}, nil, true, "D"},
		{"it is here, and its directory cannot be listed", []bool{false, true}, "d/H.md", both, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			r.sh("d", 0o300)
		}, "what waits by this name may be in d, which cannot be listed", "",
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("d", 0o755) }, "moved out": out("d")}, nil, false, ""},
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
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D", 0o755) }, "moved out": out("D")}, nil, false, ""},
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
			map[string]func(r *row23){"it can be": func(r *row23) { r.sh("D", 0o755) }, "moved out": out("D")}, nil, false, ""},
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
		}, "nothing is changed: " + inOther + ", let the Worker look at it, see 'config status', then try again. While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has", "make it a file",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, nil, false, ""},
		{"it is here in a directory of another case", []bool{true}, "d/H.md", []string{"theirs"}, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			respell("d", "D")(r)
		}, "nothing is changed: " + inOther + ", let the Worker look at it, see 'config status', then try again. While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has", "make it a file",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, nil, false, ""},
		{"a link is there, and its directory has another case", []bool{true}, "d/H.md", []string{"theirs"}, func(r *row23) {
			r.mkdir("d")
			r.peer("d/H.md", "BASE\n")
			r.looks(3)
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			r.rm("d/H.md")
			must23(r.t, os.Symlink("z.md", in(r, "d/H.md")))
			respell("d", "D")(r)
		}, "make it a file that can be read, under this name", "a directory it would be in", map[string]func(r *row23){"moved out": out("d/H.md"), "a file": func(r *row23) { r.rm("d/H.md"); r.wr("d/H.md", "MADE\n") }},
			map[string]next{"moved out": {"nothing is here, and " + inOther, respell("D", "d")}, "a file": {"nothing is changed: " + inOther, respell("D", "d")}}, false, ""},
		{"it has a second name, which waits, and its directory has another case", []bool{true}, "d/H.md", both, func(r *row23) { // 820165, 820924
			r.mkdir("d")
			r.wr("d/H.md", "MINE\n")
			r.peer("d/H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "d/H.md"), in(r, "second.md")))
			respell("d", "D")(r)
		}, "nothing is changed: " + inOther + ", let the Worker look at it, see 'config status', then try again. While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has", "make it a file",
			map[string]func(r *row23){"its name": respell("D", "d"), "moved out": out("D")}, nil, false, ""},
		{"not put, and another file is there in another case", []bool{true}, "H.md", both, func(r *row23) {
			notPut(r, "H.md", func() {})
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
		}, "it is not put while h.md waits, which is the same name but for its case, or a directory it would be in. Move h.md out of the directory", "config add",
			map[string]func(r *row23){"moved out": out("h.md")}, nil, true, "h.md"},
		{"held, and a link is where a revision has a file", []bool{false, true}, "h.md", sides, func(r *row23) {
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			r.looks(2)
			r.rm("h.md")
			must23(r.t, os.Symlink("z.md", in(r, "h.md")))
			r.peer("h.md", "PEER\n")
		}, "it is a link, a directory, a file that is too large, something that cannot be read, or there under another spelling of its name: make it a file that can be read, under this name, or move it out of the directory", "no look has said",
			map[string]func(r *row23){"moved out": out("h.md"), "a file": func(r *row23) { r.rm("h.md"); r.wr("h.md", "MADE\n") }}, nil, false, ""},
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
			map[string]func(r *row23){"moved out": out("d"), "it can be": func(r *row23) { r.sh("d", 0o755) }}, map[string]next{"it can be": {"it is a link, a directory", func(r *row23) { r.rm("d/h.md"); r.wr("d/h.md", "MADE\n") }}}, false, ""},
		{"held beside one in conflict", []bool{false}, "h.md", sides, func(r *row23) {
			r.wr("H.md", "MINE\n")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
		}, "give h.md another name, by which it goes out or can be added, or move h.md out of the directory", "config add h.md H.md",
			map[string]func(r *row23){"another name": another("h.md"), "moved out": out("h.md")}, nil, false, ""},
		{"held beside one that is held", []bool{false}, "h.md", []string{"add"}, func(r *row23) {
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
			must23(r.t, os.Link(in(r, "x.md"), in(r, "H.md")))
			r.looks(2)
		}, "give h.md another name, by which it goes out or can be added, or move one of them out of the directory, let the Worker look at it", "move h.md out",
			map[string]func(r *row23){"another name": another("h.md"), "this one moved out": out("h.md"), "the other moved out": out("H.md")}, nil, false, ""},
		{"a second name of one in conflict, and nobody can read it", []bool{false, true}, "second.md", sides, func(r *row23) {
			r.wr("H.md", "MINE\n")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "H.md"), in(r, "second.md")))
			r.looks(2)
			must23(r.t, os.Chmod(in(r, "second.md"), 0))
		}, "it cannot be read as a file of this name: make it a file that can be read, under this name, or move it out of the directory, let the Worker look at it", "",
			map[string]func(r *row23){"it can be read": func(r *row23) { must23(r.t, os.Chmod(in(r, "second.md"), 0o644)) }, "moved out": out("second.md")}, nil, false, ""},
		{"it is there in another case, and is another name of a held file", []bool{true}, "H.md", []string{"mine"}, func(r *row23) {
			r.peer("H.md", "BASE\n")
			r.looks(3)
			r.rm("H.md")
			r.peer("H.md", "PEER\n")
			r.looks(2)
			must23(r.t, os.Link(in(r, "x.md"), in(r, "h.md")))
		}, "or there under another spelling of its name: nothing is changed; make it a file that can be read, under this name, or move it out of the directory, let the Worker look at it, see 'config status', then try again. While nothing is here, --mine removes the file", "the writing failed",
			map[string]func(r *row23){"its name": respell("h.md", "H.md"), "moved out": out("h.md")}, nil, false, ""},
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
					if next, is := c.then[way]; is {
						if said := asks(); !strings.Contains(said, next.says) {
							t.Errorf("then it says %q", said)
						}
						r.errs = nil
						next.do(r)
						r.looks(3)
					}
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

// A file in conflict got another case, its directory did, or both, and it may have a second name (walk 213582046985284).
// Whoever does what each refusal says, letter for letter, is through after as many as there are names to give back. The
// price of the second name with --mine: main takes that at once. (--theirs main refuses, and does not say which name.)
func TestReport25ARefusalForEachNameWithAnotherCase(t *testing.T) {
	t.Parallel()
	if !insensitive(t) {
		t.Skip("the volume tells the cases apart")
	}
	const itsDirectory, itself = "give that directory the name it has in this path", "or there under another spelling of its name: nothing is changed; make it a file that can be read, under this name"
	for _, c := range []struct {
		at   string // where d/h.md is
		says []string
	}{{"D/H.md", []string{itsDirectory, itself}}, {"D/h.md", []string{itsDirectory}}, {"d/H.md", []string{itself}}} {
		for _, second := range []bool{false, true} {
			for _, mine := range []bool{true, false} {
				t.Run(fmt.Sprintf("%s, a second name %v, mine %v", flat(c.at), second, mine), func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("d/h.md", "HELD\n")
					r.peer("k.md", "K\n")
					r.looks(3)
					r.peer("k.md", "K\n", "d/h.md", "PEER\n")
					r.looks(3)
					give := func(from, to string) {
						if from != to { // (Rename refuses to give a directory the name it has)
							must23(t, os.Rename(r.path("personal/"+from), r.path("personal/"+to)))
						}
					}
					give("d/h.md", "d/"+path.Base(c.at))
					give("d", path.Dir(c.at))
					if second {
						must23(t, os.Link(r.path("personal/"+c.at), r.path("personal/d/l.md")))
					}
					r.looks(4)
					sent, says := len(r.plane.published), c.says
					if mine && !second {
						says = nil // it goes out by the name it has now
					}
					for _, want := range says {
						err := Resolve(context.Background(), r.stateDir, "d/h.md", mine)
						if err == nil || !strings.Contains(err.Error(), want) {
							t.Fatalf("it says %v, not %q", err, want)
						}
						if want == itsDirectory {
							give("D", "d")
						} else {
							give("d/H.md", "d/h.md")
						}
						r.looks(2)
					}
					if len(r.plane.published) != sent {
						t.Errorf("sent before it was decided: %v", r.sentOf())
					}
					must23(t, Resolve(context.Background(), r.stateDir, "d/h.md", mine))
					r.looks(4)
					l, here, others := r.ledger(r.personal), "PEER\n", []string(nil)
					if mine {
						here, others = "HELD\n", []string{"d/h.md"}
						if !second {
							others[0] = c.at
						}
					}
					if b, err := os.ReadFile(r.path("personal/d/h.md")); err != nil || string(b) != here || len(l.Conflicts) > 0 || len(l.Uncertain) > 0 {
						t.Errorf("d/h.md is %q, %v; %s", b, err, r.statusLines())
					}
					if out := r.sentWith("HELD"); !slices.Equal(out, others) || !mine && len(r.plane.published) != sent {
						t.Errorf("the others have it at %v", out)
					}
					if b, err := os.ReadFile(r.path("personal/d/l.md")); second && (err != nil || string(b) != "HELD\n" || !l.Held["d/l.md"]) {
						t.Errorf("the second name is %q, %v; %s", b, err, r.statusLines())
					}
				})
			}
		}
	}
}

// What 'config add' says of a path beside, or below, another that waits by the same name but for its case, or by the
// name of its directory, and each way that it names, in each place where it says that: only on a volume that tells
// cases apart. The way that stands first
// publishes that file and nothing else. The last one, which is said with what it does, lets go of both, and one of
// two names that differ in case only goes out: that is not always the one that was asked for.
func TestReport25TheWaysOutBesideWhatWaitsByTheSameName(t *testing.T) {
	t.Parallel()
	move := func(from, to string) func(r *row23) {
		return func(r *row23) {
			must23(r.t, os.MkdirAll(path.Dir(r.path("personal/"+to)), 0o755))
			r.mv(from, to)
		}
	}
	out := func(p string) func(r *row23) {
		return func(r *row23) { must23(r.t, os.Rename(r.path("personal/"+p), r.path("moved out"))) }
	}
	type files = map[string]string
	type way struct {
		do    func(r *row23)
		again bool  // a look, and then the same command
		goes  files // what the others have then
	}
	for _, c := range []struct {
		name     string
		p, other string
		make     func(r *row23)
		ways     map[string]way
	}{
		{"two files", "h.md", "H.md", func(r *row23) {
			r.wr("H.md", "OTHER\n")
			r.wr("h.md", "THIS\n")
			r.looks(2)
		}, map[string]way{
			"another name":  {move("h.md", "free.md"), false, files{"free.md": "THIS\n"}},
			"the other out": {out("H.md"), true, files{"h.md": "THIS\n"}},
			"this one out":  {out("h.md"), false, files{}},
			"both":          {func(r *row23) { r.cmd("add", "h.md", "H.md") }, false, files{"H.md": "OTHER\n"}},
		}},
		{"two files, the other way round", "H.md", "h.md", func(r *row23) {
			r.wr("h.md", "OTHER\n")
			r.wr("H.md", "THIS\n")
			r.looks(2)
		}, map[string]way{
			"another name":  {move("H.md", "free.md"), false, files{"free.md": "THIS\n"}},
			"the other out": {out("h.md"), true, files{"H.md": "THIS\n"}},
			"both":          {func(r *row23) { r.cmd("add", "H.md", "h.md") }, false, files{"H.md": "THIS\n"}},
		}},
		{"a file in a directory, and a file by the name of that directory", "K/n.md", "k", func(r *row23) {
			r.wr("k", "OTHER\n")
			r.wr("K/n.md", "THIS\n")
			r.looks(2)
		}, map[string]way{
			"another name":                  {move("K/n.md", "free.md"), false, files{"free.md": "THIS\n"}},
			"another name of its directory": {move("K", "free"), false, files{"free/n.md": "THIS\n"}},
			"the other out":                 {out("k"), true, files{"K/n.md": "THIS\n"}},
			"both":                          {func(r *row23) { r.cmd("add", "K/n.md", "k") }, false, files{"K/n.md": "THIS\n"}},
		}},
	} {
		for name, w := range c.ways {
			t.Run(c.name+"; "+name, func(t *testing.T) {
				t.Parallel()
				caseCounts(t)
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.peer()
				c.make(r)
				had := r.ledger(r.personal)
				if r.cmd("add", c.p); len(r.errs) != 1 || !strings.Contains(r.errs[0], c.p+" is not added: "+c.other+" waits by the same name but for its case, or is the directory it is in, and a revision holds one of them: give "+c.p+" another name, by which it goes out or can be added, or move one of them out of the directory, let the Worker look at it, see 'config status', then try again. ('config add "+c.p+" "+c.other+"' lets go of both, and of two names that differ in case only one goes out, the first by name, capitals first.)") {
					t.Fatalf("it says %q; %s", r.errs, r.statusLines())
				}
				if r.errs = nil; !reflect.DeepEqual(had, r.ledger(r.personal)) {
					t.Errorf("the refusal changed the record: %s", r.statusLines())
				}
				w.do(r)
				if w.again {
					r.looks(1)
					r.cmd("add", c.p)
				}
				r.looks(6)
				others := r.filesOf(r.personal)
				delete(others, "z.md")
				if len(r.errs) > 0 || !maps.Equal(others, w.goes) {
					t.Errorf("%q; the others have %v, not %v; %s", r.errs, others, w.goes, r.statusLines())
				}
				if name != "both" && r.sentWith("OTHER") != nil {
					t.Errorf("the other went out too: %v", r.sentWith("OTHER"))
				}
			})
		}
	}
	// Where the directory has the very name by which a file waited, the command is taken: that file is not there.
	t.Run("a file in a directory, where a file was that waits", func(t *testing.T) {
		t.Parallel()
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.peer()
		r.wr("k", "OTHER\n")
		r.looks(2)
		r.rm("k")
		r.wr("k/n.md", "THIS\n")
		r.looks(2)
		r.cmd("add", "k/n.md")
		r.looks(4)
		if len(r.errs) > 0 || r.filesOf(r.personal)["k/n.md"] != "THIS\n" || r.sentWith("OTHER") != nil {
			t.Errorf("%q; the others have %v; %s", r.errs, r.filesOf(r.personal), r.statusLines())
		}
	})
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
					if r.cmd(does, c.p); len(r.errs) != 1 || !strings.Contains(r.errs[0], "'config resolve --mine "+c.p+"' (what is here goes out)") ||
						!strings.Contains(r.errs[0], "'config resolve --theirs "+c.p+"' (a file that is here is REPLACED by what the configuration has") ||
						!strings.Contains(r.errs[0], "copy it out of the sync directory first") { // (owner decision 42, 1)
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

// What --mine and --theirs do while nothing is there is said to whom it concerns: nothing is there, or
// what is there is to be moved away, in the user's own scope. Not of a file that is there to be
// read, and not in the scope that is only received, where --mine removes nothing for anybody.
func TestReport25WhatIsSaidOfNothingBeingThere(t *testing.T) {
	t.Parallel()
	const hint = "While nothing is here, --mine removes the file for the other PCs too"
	for name, c := range map[string]struct {
		shared, said bool
		then         func(at string) error
	}{
		"removed since":                     {false, true, os.Remove},
		"saved since":                       {false, false, func(at string) error { return os.WriteFile(at, []byte("SAVED\n"), 0o644) }},
		"a directory now":                   {false, true, func(at string) error { return errors.Join(os.Remove(at), os.Mkdir(at, 0o755)) }},
		"a directory now, in the other one": {true, false, func(at string) error { return errors.Join(os.Remove(at), os.Mkdir(at, 0o755)) }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			scope, dir := e.personal, ScopePersonal
			if c.shared {
				scope, dir = e.shared, ScopeShared
			}
			e.plane.scopes = []*Scope{scope}
			e.plane.publish(scope, map[string]string{"a.md": "A\n", "z.md": "z\n"})
			e.looks(2)
			e.uncertainAt(scope, "a.md", "MINE\n")
			must23(t, c.then(e.path(dir+"/a.md")))
			if err := Resolve(context.Background(), e.stateDir, "a.md", false); err == nil || strings.Contains(err.Error(), hint) != c.said {
				t.Errorf("--theirs says %v", err)
			}
		})
	}
}
