//go:build darwin || linux

package configsync

import (
	"errors"
	"maps"
	"os"
	"path"
	"strings"
	"testing"
	"time"
)

// On a volume that takes Q.md for q.md, a file at Q.md is one at q.md. A file of the scope that was
// moved over one that waits has left its name also where something stands at that name in another
// case: the look says where it may be, and the removal waits for its user. (Found by bending the
// condition that said "it is here by another case": it had not compiled before, and so said nothing.)

// puts makes what a program or a user may put at a name.
func (r *row23) puts(what, at string) {
	r.t.Helper()
	p := r.path("personal/" + at)
	must23(r.t, errors.Join(os.MkdirAll(path.Dir(p), 0o755), os.RemoveAll(p)))
	switch what {
	case "a link":
		must23(r.t, os.Symlink("k.md", p))
	case "a directory":
		must23(r.t, os.Mkdir(p, 0o755))
	case "too large":
		must23(r.t, os.WriteFile(p, make([]byte, 3<<20), 0o644))
	case "unreadable":
		must23(r.t, os.WriteFile(p, []byte("OTHER\n"), 0))
	case "no text":
		must23(r.t, os.WriteFile(p, []byte("\x00bin\n"), 0o644))
	default:
		must23(r.t, os.WriteFile(p, []byte(what), 0o644))
	}
}

func TestReport25WhatStandsAtTheOldNameInAnotherCase(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	one := insensitive(t)
	const text = "OTHER\n"
	for _, n := range [][2]string{{"q.md", "Q.md"}, {"Q.md", "q.md"}, {"d/q.md", "D/q.md"}, {"d/q.md", "d/Q.md"}} {
		for _, saved := range []bool{false, true} { // at h.md by a rename, before any look
			for _, what := range []string{"a link", "a directory", "too large", "unreadable", "no text", text} {
				t.Run(n[0]+", then "+n[1]+", "+flat(strings.TrimSpace(what))+map[bool]string{true: ", saved"}[saved], func(t *testing.T) {
					t.Parallel()
					for _, then := range []string{"it stays", "it is removed", "it is removed, and a start", "a start, a look, and it is removed"} {
						r := &row23{env: newEnv(t)}
						r.plane.scopes = []*Scope{r.personal}
						r.wr("h.md", "HELD\n")
						r.peer(n[0], "Q\n", "k.md", "K\n")
						r.looks(3)
						r.mv(n[0], "h.md")
						content := "Q\n"
						if d := path.Dir(n[0]); d != "." {
							must23(t, os.Remove(r.path("personal/"+d)))
						}
						if saved {
							content = "Q\nmore\n"
							saveByRename(t, r.path("personal/h.md"), content)
						}
						r.puts(what, n[1])
						if then != "it stays" {
							r.plane.publishErr = errors.New("this PC is offline")
						}
						_ = r.once()
						if strings.HasPrefix(then, "a start") {
							r.restart()
							_ = r.once()
						}
						if then != "it stays" {
							r.rm(n[1])
						}
						if strings.HasSuffix(then, "and a start") {
							r.restart()
						}
						r.plane.publishErr = nil
						r.someLooks(5)
						// On a volume that tells them apart nothing stands at the old name: what was saved
						// at h.md by a rename is limit 28 (a), and what is at the other case is to go out
						// with the removal.
						want := "asked"
						switch {
						case then == "it stays" && (one || saved):
							want = map[bool]string{true: "the text goes", false: "waits for what is there"}[what == text]
						case !one && saved:
							want = "goes alone"
						}
						if want == "waits for what is there" && !one && what == "a directory" {
							want = "goes alone" // (an empty one is nothing that a revision could have)
						}
						sent, why := r.sentOf(), r.ledger(r.personal).Why[n[0]]
						got := "goes alone"
						switch {
						case r.asks(n[0]):
							got = "asked"
						case sent == nil:
							got = "waits for what is there"
						case sent[n[1]] == text && sent[n[0]] == "":
							got = "the text goes"
						}
						if got != want || (got == "asked" || got[0] == 'w' && one) && (sent != nil || MovedTo(why) != "h.md") {
							t.Errorf("%s: %s, not %s: sent %q, %s; %s", then, got, want, sent, why, r.statusLines())
						}
						switch theirs := strings.HasPrefix(then, "a start"); {
						case got != "asked":
						case theirs:
							if d := path.Dir(n[0]); d != path.Dir(n[1]) { // (it is put below the name the revision has)
								r.mv(path.Dir(n[1]), d)
							}
							r.cmd("theirs", n[0])
							r.looks(3)
							if here := filesBelow(t, r.path("personal"))[n[0]]; here != "Q\n" || r.asks(n[0]) || len(r.errs) > 0 || r.sentOf() != nil {
								t.Errorf("%s: --theirs does not end it: %q here, %q; %s", then, here, r.errs, r.statusLines())
							}
						default:
							r.cmd("mine", n[0])
							if then == "it stays" { // (two names: the other case is to go with it)
								must23(t, os.RemoveAll(r.path("personal/"+n[1])))
							}
							r.looks(3)
							if sent := r.sentOf(); sent == nil || sent[n[0]] != "" || r.asks(n[0]) || len(r.errs) > 0 {
								t.Errorf("%s: --mine does not end it: sent %q, %q; %s", then, sent, r.errs, r.statusLines())
							}
						}
						here, err := os.ReadFile(r.path("personal/h.md"))
						if must23(t, err); string(here) != content || !r.ledger(r.personal).Held["h.md"] || r.sentOf()["h.md"] != "" {
							t.Errorf("%s: h.md holds %q; %s", then, here, r.statusLines())
						}
					}
				})
			}
		}
	}
}

// Text at the other case goes out as text at the name itself does, and the removal of the old
// spelling with it, in one publication: never alone, and never with a part of that text, however the
// file came to be. What was moved stays where it waits. The other PCs have the new spelling.
func TestReport25TheOtherCaseAndTheRemovalGoTogether(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	if !insensitive(t) {
		t.Skip("there are two names")
	}
	const text = "OTHER\n"
	for name, first := range map[string][]string{ // what is there at the looks before
		"at once":                 nil,
		"in pieces":               {"OT", "OTH", "OTHER"},
		"too large at first":      {"too large", "too large", "too large"},
		"unreadable at one look":  {"unreadable"},
		"no text at first":        {"no text", "no text", "no text"},
		"a link at first":         {"a link", "a link"},
		"a directory at first":    {"a directory", "a directory"},
		"a start in between":      {"unreadable", "start", "unreadable"},
		"nothing at one look too": {"no text", "nothing"},
	} {
		for _, saved := range []bool{false, true} {
			for _, quiet := range []bool{false, true} { // with the time the Worker waits for a file to settle
				t.Run(name+map[bool]string{true: ", saved"}[saved]+map[bool]string{true: ", with the Worker's times"}[quiet], func(t *testing.T) {
					t.Parallel()
					var r *row23
					look := func() { _ = r.once() }
					if quiet {
						q := newQuietEnv(t)
						r = &row23{env: q.env}
						look = func() {
							q.c.pass(4800 * time.Millisecond)
							q.glance()
							_ = q.once()
						}
					} else {
						r = &row23{env: newEnv(t)}
					}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "HELD\n")
					l := r.ledger(r.personal)
					l.hold("h.md")
					must23(t, l.save(r.recordsOf(r.personal)))
					r.peer("q.md", "Q\n", "k.md", "K\n")
					other := r.env.peer()
					other.looks(2)
					for range 4 {
						look()
					}
					content := "Q\n"
					r.mv("q.md", "h.md")
					if saved {
						content = "Q\nmore\n"
						saveByRename(t, r.path("personal/h.md"), content)
					}
					asks := false
					for _, what := range first {
						switch what {
						case "start":
							old := r.syncer
							r.restart()
							r.syncer.now, r.syncer.confirmAge = old.now, old.confirmAge
							r.syncer.unsureAge, r.syncer.groupWait = old.unsureAge, old.groupWait
						case "nothing":
							r.rm("Q.md")
							look()
							asks = true // (nothing is there: that is the question)
						default:
							r.puts(what, "Q.md")
							look()
						}
					}
					r.puts(text, "Q.md")
					for range 8 {
						look()
					}
					for i := range r.plane.published {
						files := r.plane.sentFiles(t, i)
						if _, old := files["q.md"]; !old && files["Q.md"] != text || old && files["Q.md"] != "" || files["h.md"] != "" {
							t.Errorf("publication %d holds %q", i, files)
						}
					}
					l = r.ledger(r.personal)
					here := filesBelow(t, r.path("personal"))
					if here["h.md"] != content || !l.Held["h.md"] || r.statusOf(r.personal).Unsynced["h.md"] != whyHeld {
						t.Errorf("h.md holds %q; %s", here["h.md"], r.statusLines())
					}
					if asks {
						if !r.asks("q.md") || len(r.plane.published) > 0 {
							t.Errorf("sent %q; %s", r.sentOf(), r.statusLines())
						}
						return
					}
					if r.asks("q.md") || len(r.plane.published) != 1 {
						t.Fatalf("%d publications; %s", len(r.plane.published), r.statusLines())
					}
					other.looks(3)
					there := filesBelow(t, other.path("personal"))
					maps.DeleteFunc(there, func(p, _ string) bool { return !strings.EqualFold(p, "q.md") })
					if len(there) != 1 || there["Q.md"] != text {
						t.Errorf("another PC has %q", there)
					}
				})
			}
		}
	}
}

// What goes with the removal is the file at that name. Another new one, in the same look, is not it.
func TestReport25NoOtherNewFileTakesTheRemovalWithIt(t *testing.T) {
	t.Parallel()
	if !insensitive(t) {
		t.Skip("there are two names")
	}
	for _, saved := range []bool{false, true} {
		for _, start := range []bool{false, true} {
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n", "k.md", "K\n")
			r.looks(3)
			r.mv("q.md", "h.md")
			if saved {
				saveByRename(t, r.path("personal/h.md"), "Q\nmore\n")
			}
			r.puts("no text", "Q.md")
			if r.wr("n.md", "NEW\n"); start {
				_ = r.once()
				r.restart()
			}
			r.someLooks(4)
			if sent := r.sentOf(); sent["n.md"] != "NEW\n" || sent["q.md"] != "Q\n" || len(r.ledger(r.personal).Uncertain) > 0 {
				t.Errorf("saved %v, a start %v: sent %q; %s", saved, start, sent, r.statusLines())
			}
			r.rm("Q.md")
			r.someLooks(4)
			if sent := r.sentOf(); sent["q.md"] != "Q\n" || !r.asks("q.md") {
				t.Errorf("saved %v, a start %v, and it is removed: sent %q; %s", saved, start, sent, r.statusLines())
			}
		}
	}
}

// The revision that comes of it, at a PC that has q.md as it was: it has Q.md with the new text and
// nothing by the old name, whether its volume takes the two for one or not.
func TestReport25AnotherPCTakesTheOtherCase(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.peer("q.md", "Q\n", "k.md", "K\n")
	r.looks(2)
	r.peer("Q.md", "OTHER\n", "k.md", "K\n")
	r.looks(3)
	if here := filesBelow(t, r.path("personal")); here["Q.md"] != "OTHER\n" || here["q.md"] != "" || len(r.plane.published) > 0 {
		t.Errorf("here are %q, sent %d", here, len(r.plane.published))
	}
}

// A file that has only another case of its name has left nothing: however it got that, and whatever
// waits beside it, no question. (One written anew is another file. It may be that the old one went
// to what waits, where that changed in the same moment; it is not asked about while the new one is
// there, as at the name itself.)
func TestReport25AnotherCaseOfItsNameIsNoQuestion(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	one := insensitive(t)
	ways := []string{"renamed", "in two steps", "renamed, unreadable", "renamed, too large", "written anew", "written anew, unreadable", "written anew, no text"}
	for _, n := range [][2]string{{"q.md", "Q.md"}, {"Q.md", "q.md"}, {"d/q.md", "D/q.md"}} {
		for _, how := range ways {
			t.Run(n[0]+" to "+n[1]+", "+how, func(t *testing.T) {
				t.Parallel()
				anew := strings.HasPrefix(how, "written anew")
				for _, beside := range []string{"h.md waits", "h.md is saved by a rename", "m cannot be listed", "something came to m", "a look between the steps"} {
					if anew && !one {
						continue // two files: the one is gone
					}
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "HELD\n")
					r.wr("m/s.md", "HELD\n")
					if beside == "m cannot be listed" || beside == "something came to m" {
						r.sh("m", 0o300)
					}
					r.peer(n[0], "Q\n", "k.md", "K\n")
					r.looks(4)
					from, to, want := r.path("personal/"+n[0]), r.path("personal/"+n[1]), "Q\n"
					if path.Dir(n[0]) != "." {
						from, to = path.Dir(from), path.Dir(to)
					}
					if anew {
						want = "NEW\n"
						must23(t, os.RemoveAll(from))
						r.wr(n[1], want)
					} else {
						must23(t, os.Rename(from, from+"~"))
						if beside == "a look between the steps" && how == "in two steps" {
							r.looks(1)
						}
						must23(t, os.Rename(from+"~", to))
					}
					at := r.path("personal/" + n[1])
					switch _, as, _ := strings.Cut(how, ", "); as {
					case "unreadable":
						must23(t, os.Chmod(at, 0))
					case "too large":
						must23(t, os.WriteFile(at, make([]byte, 3<<20), 0o644))
					case "no text":
						must23(t, os.WriteFile(at, []byte("\x00bin\n"), 0o644))
					}
					switch beside {
					case "h.md is saved by a rename":
						saveByRename(t, r.path("personal/h.md"), "HELD\nmore\n")
					case "something came to m":
						r.wr("m/t.md", "T\n")
					}
					r.someLooks(5)
					goes := !strings.Contains(how, ",")
					sent := r.sentOf()
					if r.asks(n[0]) || len(r.ledger(r.personal).Uncertain) > 0 || goes != (sent != nil) || goes && (sent[n[1]] != want || sent[n[0]] != "") {
						t.Errorf("%s: sent %q; %s", beside, sent, r.statusLines())
					}
					if !goes { // it goes when it can be sent
						must23(t, errors.Join(os.Chmod(at, 0o644), os.WriteFile(at, []byte("LAST\n"), 0o644)))
						r.someLooks(4)
						if sent := r.sentOf(); r.asks(n[0]) || sent[n[1]] != "LAST\n" || sent[n[0]] != "" {
							t.Errorf("%s, and it is text again: sent %q; %s", beside, sent, r.statusLines())
						}
					}
					_ = os.Chmod(r.path("personal/m"), 0o755)
				}
			})
		}
	}
}
