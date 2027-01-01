//go:build darwin || linux

package configsync

import (
	"errors"
	"maps"
	"os"
	"path"
	"slices"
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

func TestWhatStandsAtTheOldNameInAnotherCase(t *testing.T) {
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
						// On a volume that tells them apart nothing stands at the old name. (Saved at h.md
						// by a rename the removal went out there until 2026-12-31: limit 28 (a).)
						want := "asked"
						if then == "it stays" && one {
							want = map[bool]string{true: "the text goes", false: "waits for what is there"}[what == text]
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
func TestTheOtherCaseAndTheRemovalGoTogether(t *testing.T) {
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
					must23(t, l.forged(r.recordsOf(r.personal)))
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
func TestNoOtherNewFileTakesTheRemovalWithIt(t *testing.T) {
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
func TestAnotherPCTakesTheOtherCase(t *testing.T) {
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
func TestAnotherCaseOfItsNameIsNoQuestion(t *testing.T) {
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
					// What keeps it back is said of the file that is there. That the two are one name is not said of the one that is
					// gone beside where its file may be: nothing is there to put right.
					if why := r.statusOf(r.personal).Unsynced; !goes && (RuleOf(why[n[1]]) == "" || MovedTo(why[n[0]]) != "" && RuleOf(why[n[0]]) == whyCase) {
						t.Errorf("%s: the status says %q", beside, why)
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

// A file that has its name in another case, on a volume that folds case, is there, also where a second name of it (a
// hard link) took the place of what waits in the same interval. The word for it is that of the case, no question.
func TestAnotherCaseOfItsNameWithASecondNameWhereItWaits(t *testing.T) {
	t.Parallel()
	if !insensitive(t) {
		t.Skip("the volume of the tests does not fold case")
	}
	for _, at := range []string{"h.md", "m.md"} { // held, and marked while nothing was there
		t.Run(at, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("a.md", "A\n")
			r.looks(3)
			l := r.ledger(r.personal)
			must23(t, r.mark(r.personal, map[string]conflict{"m.md": {}}, &l))
			r.looks(2)
			must23(t, os.Link(r.path("personal/a.md"), r.path("personal/second")))
			r.mv("second", at)
			r.mv("a.md", "A.md")
			for range 4 {
				r.looks(1)
				if l = r.ledger(r.personal); l.Why["a.md"] != reason(whyCase) || r.asks("a.md") || r.removes("a.md") || r.sentOf() != nil {
					t.Fatalf("%s; why %q; sent %q", r.statusLines(), l.Why["a.md"], r.sentOf())
				}
			}
		})
	}
}

// What it costs that a file that waits, and that no look saw before, may be the one that is gone (limit 29
// of ADR-037): in the interval in which its user saved it by a rename, or a directory with it could be listed
// again, a file that is removed is asked about, and one that was saved by a rename and has another name as well.
// After a start it is so of a file that was touched since the record was written (owner decision 44). A plain
// new name, a save and a new file are never asked about. One command ends each question, and what is removed
// two looks later is not asked about.
func TestWhatNoLookSawMayBeWhatIsGone(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	rm := func(r *row23, names ...string) {
		for _, p := range names {
			must23(r.t, os.Remove(r.path("personal/"+p)))
		}
	}
	save := func(r *row23, p, text string) { saveByRename(r.t, r.path("personal/"+p), text) }
	anotherCase := []string{"q.md"}
	if insensitive(t) {
		anotherCase = nil // Q.md is at that name
	}
	for name, c := range map[string]struct {
		do    func(r *row23)
		asks  []string
		there map[string]string // what goes out, asked about or not
	}{
		"one file removed":                 {func(r *row23) { rm(r, "q.md") }, []string{"q.md"}, nil},
		"a directory of three removed":     {func(r *row23) { rm(r, "a/1.md", "a/2.md", "a/3.md", "a") }, []string{"a/1.md", "a/2.md", "a/3.md"}, nil},
		"renamed":                          {func(r *row23) { r.mv("q.md", "n.md") }, nil, map[string]string{"n.md": "Q\n", "q.md": ""}},
		"renamed, and saved by a rename":   {func(r *row23) { r.mv("q.md", "n.md"); save(r, "n.md", "Q 2\n") }, []string{"q.md"}, map[string]string{"n.md": "Q 2\n"}},
		"saved by a rename, and renamed":   {func(r *row23) { save(r, "q.md", "Q 2\n"); r.mv("q.md", "n.md") }, []string{"q.md"}, map[string]string{"n.md": "Q 2\n"}},
		"saved by a rename":                {func(r *row23) { save(r, "q.md", "Q 2\n") }, nil, map[string]string{"q.md": "Q 2\n"}},
		"to another case":                  {func(r *row23) { r.mv("q.md", "Q.md") }, nil, map[string]string{"Q.md": "Q\n", "q.md": ""}},
		"the same, and saved by a rename":  {func(r *row23) { r.mv("q.md", "Q.md"); save(r, "Q.md", "Q 2\n") }, anotherCase, map[string]string{"Q.md": "Q 2\n"}},
		"a directory renamed":              {func(r *row23) { r.mv("a", "b") }, nil, map[string]string{"a/1.md": "", "b/1.md": "1\n", "b/3.md": "3\n"}},
		"the same, and a file in it saved": {func(r *row23) { r.mv("a", "b"); save(r, "b/1.md", "1 2\n") }, []string{"a/1.md"}, map[string]string{"a/2.md": "", "b/1.md": "1 2\n"}},
		"a new file":                       {func(r *row23) { r.wr("n.md", "N\n") }, nil, map[string]string{"n.md": "N\n"}},
	} {
		for _, opened := range []bool{false, true} {
			for _, anew := range []bool{false, true} {
				t.Run(name+map[bool]string{false: "; what waits is saved by a rename", true: "; its directory can be listed"}[opened]+map[bool]string{true: "; and a start"}[anew], func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					t.Cleanup(func() { _ = os.Chmod(r.path("personal/m"), 0o755) })
					r.wr("m/s.md", "HELD\n")
					r.peer("q.md", "Q\n", "o.md", "O\n", "a/1.md", "1\n", "a/2.md", "2\n", "a/3.md", "3\n")
					r.looks(3)
					if opened {
						r.sh("m", 0)
						r.looks(2)
						r.sh("m", 0o755)
					} else {
						save(r, "m/s.md", "HELD 2\n")
					}
					c.do(r)
					if anew {
						r.restart()
					}
					r.looks(4)
					want := c.asks
					if asked := slices.Sorted(maps.Keys(r.ledger(r.personal).Uncertain)); !slices.Equal(asked, want) {
						t.Errorf("asked about %q, not %q; %s", asked, want, r.statusLines())
					}
					for _, p := range want {
						r.cmd("mine", p)
					}
					if r.ledger(r.personal).Held["Q.md"] {
						r.cmd("add", "Q.md") // it waited beside the question: a second command
					}
					r.looks(2)
					rm(r, "o.md")
					r.looks(3)
					sent := r.sentOf()
					for _, p := range append([]string{"o.md"}, c.asks...) {
						if _, there := sent[p]; there {
							t.Errorf("%s is still there; %s", p, r.statusLines())
						}
					}
					for p, text := range c.there {
						if sent[p] != text {
							t.Errorf("%s is %q at the others, not %q", p, sent[p], text)
						}
					}
					if asked := r.ledger(r.personal).Uncertain; len(asked) > 0 || len(r.errs) > 0 || r.sentWith("HELD") != nil {
						t.Errorf("asked about %v; %q; what waits is out: %v", asked, r.errs, r.sentWith("HELD"))
					}
				})
			}
		}
	}
}

// q.md is given another name and saved, and moved on to where h.md waits. What counts for a name that a file is gone
// from is what the look saw that last found it there: a look since may have seen the file on its way, at a name that
// does not wait. And a file that was on its way to the others is one of the scope by the time it is gone.
func TestAFileThatALookSawOnItsWayToWhatWaits(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		set  func(r *row23, hold bool)
		asks string
		sent map[string]string // "" for a name that is not there
	}{
		{"sent before it was moved on", func(*row23, bool) {}, "n.md", map[string]string{"n.md": "Q 2\n", "q.md": ""}},
		{"not to be sent yet", func(r *row23, hold bool) {
			if r.syncer.confirmAge = 0; hold {
				r.syncer.confirmAge = time.Hour
			}
		}, "q.md", map[string]string{"n.md": "", "q.md": "Q\n"}},
		{"it could not be sent, and is not sent any more", func(r *row23, hold bool) {
			if r.plane.publishErr = nil; hold {
				r.plane.publishErr = errors.New("the connection broke before it arrived")
			}
		}, "q.md", map[string]string{"n.md": "", "q.md": "Q\n"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n", "o.md", "O\n")
			r.looks(3)
			c.set(r, true)
			r.mv("q.md", "n.md")
			saveByRename(t, r.path("personal/n.md"), "Q 2\n")
			r.looks(2)
			r.mv("n.md", "h.md")
			c.set(r, false)
			r.looks(4)
			r.wr("o.md", "O 2\n")
			r.looks(3)
			sent := r.sentOf()
			for p, text := range c.sent {
				if sent[p] != text {
					t.Errorf("%s is %q at the others, not %q", p, sent[p], text)
				}
			}
			if asked := slices.Sorted(maps.Keys(r.ledger(r.personal).Uncertain)); !slices.Equal(asked, []string{c.asks}) {
				t.Errorf("asked about %q; %s", asked, r.statusLines())
			}
		})
	}
}

// What waits at a marked name was away as a look came by, and is back: it is the file that it was, and no removed one.
func TestWhatWaitsWasAwayForALookAndIsNoRemovedFile(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "HELD\n")
	r.peer("q.md", "Q\n", "o.md", "O\n")
	r.looks(2)
	l := r.ledger(r.personal)
	must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
	r.looks(2)
	r.syncer.confirmAge = time.Hour // nothing is sent meanwhile
	r.rm("q.md")
	r.mv("h.md", "../aside")
	r.looks(1)
	r.mv("../aside", "h.md")
	r.looks(1)
	r.syncer.confirmAge = 0
	r.looks(3)
	if sent := r.sentOf(); r.asks("q.md") || sent == nil || sent["q.md"] != "" || !r.asks("h.md") {
		t.Errorf("%s; sent %q", r.statusLines(), sent)
	}
}

// After a start a file that was removed may be one that waits, and of which the record says that nobody could
// see what it was, or that nothing was there. It is not asked about for a name at which nothing is, nor for
// a file of the scope that can be read again.
func TestWhatTheRecordSaysOfWhatWaitsAfterAStart(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range []struct {
		name string
		off  func(r *row23) // before the start, and q.md is removed
		asks bool
	}{
		{"a file came to an empty marked name", func(r *row23) { r.wr("n.md", "Q 2\n") }, true},
		{"nothing came to it", func(*row23) {}, false},
		{"what is held can be read again", func(r *row23) { r.sh("h.md", 0o644) }, true},
		{"a file of the scope can be read again", func(r *row23) { r.sh("a.md", 0o644) }, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n", "a.md", "A\n")
			r.looks(3)
			l := r.ledger(r.personal)
			must23(t, r.mark(r.personal, map[string]conflict{"n.md": {}}, &l))
			r.sh("h.md", 0)
			r.sh("a.md", 0)
			r.looks(2)
			must23(t, os.Remove(r.path("personal/q.md")))
			c.off(r)
			r.restart()
			r.looks(4)
			if l = r.ledger(r.personal); r.asks("q.md") != c.asks || r.removes("q.md") == c.asks || !l.marks("n.md") || !l.Held["h.md"] {
				t.Errorf("asked about q.md: %v; %s; sent %q", r.asks("q.md"), r.statusLines(), r.sentOf())
			}
		})
	}
}

// A command holds what nobody was shown (letItsFileGo), and the record says of it no more than that. A file of the scope
// may have been moved there before.
func TestWhatACommandHeldUnseenMayBeWhatIsGone(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, start := range []bool{false, true} {
		t.Run(map[bool]string{false: "running", true: "started"}[start], func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			r.plane.scopes = []*Scope{r.personal}
			r.wr("m/s.md", "HELD\n")
			r.sh("m", 0o300)
			r.peer("k.md", "K\n", "q.md", "Q\n")
			r.looks(2)
			r.wr("k.md", "MINE\n")
			r.peer("k.md", "THEIRS\n", "q.md", "Q\n")
			r.looks(1)
			r.sh("m", 0o755)
			r.mv("q.md", "m/s.md")
			saveByRename(t, r.path("personal/m/s.md"), "Q 2\n")
			r.cmd("mine", "k.md")
			if l := r.ledger(r.personal); !l.heldAnew("m/s.md") {
				t.Fatalf("the row is not what it was: %s", r.statusLines())
			}
			if start {
				r.restart()
			}
			r.looks(4)
			if !r.asks("q.md") || r.sentWith("Q 2") != nil {
				t.Errorf("%s; sent %q", r.statusLines(), r.sentOf())
			}
		})
	}
}
