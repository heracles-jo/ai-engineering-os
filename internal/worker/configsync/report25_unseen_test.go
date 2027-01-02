//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// A look writes down which file is at each name of the revision, and that is what the question of a removal goes
// by (tree.cameTo). A name can be of the revision, and its file gone from there, with no look that did: it was sent
// by this PC, or put there, since the last one. Found by a row for a mutant that lived; no walk of names has a step
// in which a sending fails or a file moves while it is sent (BL-296). main lets the removal go alone, or puts a file
// back that moved while it was sent.

// unseenIs is what becomes of n.md in one of these states.
type unseenIs string

const (
	unseenAsks  unseenIs = "asks"             // its removal waits for the user, and the others have it
	unseenGoes  unseenIs = "it is gone there" // as its user removed it
	unseenBoth  unseenIs = "both"             // it is at its new name at the others too
	unseenAlone unseenIs = "ALONE"            // moved here to where it waits, and removed at the others, unasked
	unseenNever unseenIs = "never there"      // the others never had it: there is nothing to ask about
)

// becameOf says what became of p, which was moved to to, "" for removed. The content that waits is out in no case.
func (r *row23) becameOf(p, to string) unseenIs {
	r.t.Helper()
	l := r.ledger(r.personal)
	if at := r.sentWith("S1"); at != nil {
		r.t.Errorf("what waits is out, at %v", at)
	}
	switch _, of := l.Files[p]; {
	case of && l.marks(p):
		return unseenAsks
	case of:
		return unseenIs("of the scope and not asked about: " + r.statusLines())
	case to == "":
		return unseenGoes
	case l.Files[to] != "":
		return unseenBoth
	}
	for i := range r.plane.published {
		r.peers[p] = r.peers[p] || r.plane.sentFiles(r.t, i)[p] != ""
	}
	if !r.peers[p] {
		return unseenNever
	}
	return unseenAlone
}

// TestAFileThatMovesWhileItsRevisionIsSent: 108 states, none of them alone. (After a start ten were, limit 28 (m) of
// ADR-037, accepted for a time by owner decision 42, 2, until decision 44: the change times tell.) What could not be sent
// before it moved is not sent any more (ADR-037 B), so the others never have it; what it was renamed from they have.
func TestAFileThatMovesWhileItsRevisionIsSent(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, file := range []string{"a new file", "a file of the scope, renamed", "a file of the scope, changed"} {
		for _, when := range []string{"while it is sent", "it could not be sent yet", "a look after it was sent"} {
			for _, to := range []string{"h.md", "k.md", "m/n.md"} { // where a file waits, a new name, a directory nobody can list
				for _, saved := range []bool{false, true} {
					for _, start := range []bool{false, true} {
						name := file + "; " + when + "; to " + flat(to)
						if saved {
							name += ", saved by a rename"
						}
						if start {
							name += "; and a start"
						}
						t.Run(name, func(t *testing.T) {
							t.Parallel()
							r := &row23{env: newEnv(t)}
							r.plane.scopes = []*Scope{r.personal}
							r.wr("h.md", "S1\n")
							r.wr("m/s.md", "S1\n")
							r.peer("o.md", "O\n", "g.md", "G\n")
							r.looks(3)
							n := "n.md"
							switch file {
							case "a new file":
								r.wr(n, "N\n")
							case "a file of the scope, renamed":
								r.mv("g.md", n)
							default:
								n = "g.md"
								r.wr(n, "G 2\n")
							}
							moved := false
							move := func() {
								if moved {
									return
								}
								moved = true
								r.mv(n, to)
								if saved {
									saveByRename(t, r.path("personal/"+to), "N more\n")
								}
								if to == "m/n.md" {
									r.sh("m", 0o300)
								}
							}
							switch when {
							case "while it is sent":
								r.plane.receive = func(string, []byte) *Published { move(); return nil }
								r.looks(3)
								r.plane.receive = nil
							case "it could not be sent yet":
								r.plane.publishErr = errors.New("the connection broke before it arrived")
								r.looks(2)
								move()
								r.plane.publishErr = nil
							default:
								r.looks(3)
								move()
							}
							if !moved {
								t.Fatal("it was not sent")
							}
							if start {
								r.restart()
							}
							r.looks(5)
							want := unseenAsks
							if to == "k.md" {
								want = unseenBoth
							}
							wants := map[string]unseenIs{n: want}
							if when == "it could not be sent yet" && n == "n.md" && to != "k.md" {
								wants[n] = unseenNever
								if file != "a new file" {
									wants["g.md"] = want
								}
							}
							for p, want := range wants {
								if is := r.becameOf(p, to); is != want {
									t.Errorf("%s: %s, not %s; %s", p, is, want, r.statusLines())
								}
							}
						})
					}
				}
			}
		}
	}
}

// lossy is the Control Plane of a PC whose sendings fail, or are answered and the answer does not arrive.
type lossy struct {
	*plane
	fails func() error // before it arrives
	lost  bool
}

func (l *lossy) Publish(ctx context.Context, scope, parent string, bundle []byte) (Published, error) {
	if l.fails != nil {
		if err := l.fails(); err != nil {
			return Published{}, err
		}
	}
	out, err := l.plane.Publish(ctx, scope, parent, bundle)
	if l.lost && err == nil {
		return Published{}, errors.New("the answer did not arrive")
	}
	return out, err
}

// late is the Control Plane of a PC whose first sending is on its way until it arrives.
type late struct {
	*plane
	scope, parent string
	bundle        []byte
	there         bool
}

func (l *late) Publish(ctx context.Context, scope, parent string, bundle []byte) (Published, error) {
	if l.there {
		return l.plane.Publish(ctx, scope, parent, bundle)
	}
	if l.bundle == nil {
		l.scope, l.parent, l.bundle = scope, parent, slices.Clone(bundle)
	}
	return Published{}, errors.New("no answer yet")
}

func (l *late) arrives(t *testing.T) {
	t.Helper()
	l.there = true
	if out, err := l.plane.Publish(t.Context(), l.scope, l.parent, l.bundle); err != nil || out.Revision == nil {
		t.Fatalf("the first sending: %+v, %v", out, err)
	}
}

// TestEveryWayANameComesToBeOfTheRevisionUnseen: each way, and what is done to the file before a look sees it there.
func TestEveryWayANameComesToBeOfTheRevisionUnseen(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	// put has the next look do act once what the revision has is put there and written down, and before it looks.
	put := func(r *row23, act func()) {
		done := false
		r.syncer.fault = func(step, _ string) error {
			if step == "recorded" && !done {
				done = true
				act()
			}
			return nil
		}
		r.looks(2)
		r.syncer.fault = nil
	}
	offline := errors.New("this PC is offline")
	for _, way := range []struct {
		name string
		do   func(r *row23, act func())
	}{
		{"sent, and no look in between", func(r *row23, act func()) {
			r.wr("n.md", "N\n")
			r.plane.receive = func(string, []byte) *Published { act(); return nil }
			r.looks(3)
			r.plane.receive = nil
		}},
		{failedAsItMoved, func(r *row23, act func()) {
			r.wr("n.md", "N\n")
			source := &lossy{plane: r.plane, fails: func() error { act(); return offline }}
			r.syncer.o.Source = source
			r.looks(2)
			source.fails = nil
		}},
		{notSentYet, func(r *row23, act func()) {
			r.wr("n.md", "N\n")
			r.plane.publishErr = offline
			r.looks(2)
			act()
			r.looks(3)
			r.plane.publishErr = nil
		}},
		{"sent, and the answer was lost", func(r *row23, act func()) {
			r.wr("n.md", "N\n")
			source := &lossy{plane: r.plane, lost: true}
			r.syncer.o.Source = source
			r.looks(2)
			act()
			r.plane.listErr = offline
			_, _ = r.once(), r.once()
			r.plane.listErr, source.lost = nil, false
		}},
		{"sent, and it arrived two looks later", func(r *row23, act func()) {
			r.wr("n.md", "N\n")
			source := &late{plane: r.plane}
			r.syncer.o.Source = source
			r.looks(2)
			act()
			r.looks(2)
			source.arrives(r.t)
		}},
		{"another PC sent it", func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n")
			put(r, act)
		}},
		{"another PC sent it, and the look that put it there failed after", func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.failsAfterItPut()
			act()
		}},
		{"another PC changed it", func(r *row23, act func()) {
			r.peer("n.md", "OLD\n", "o.md", "O\n")
			r.looks(3)
			r.peer("n.md", "N\n", "o.md", "O\n")
			put(r, act)
		}},
		{"a rollback brought it back", func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.looks(3)
			r.peer("o.md", "O\n")
			r.looks(3)
			r.peer("n.md", "N\n", "o.md", "O\n")
			put(r, act)
		}},
		{"--theirs put it where this PC's stood", func(r *row23, act func()) {
			r.peer("n.md", "OLD\n", "o.md", "O\n")
			r.looks(3)
			r.wr("n.md", "MINE\n")
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.looks(2)
			r.cmd("theirs", "n.md")
			act()
		}},
		{theirsAfterRemoved, func(r *row23, act func()) {
			r.peer("n.md", "OLD\n", "o.md", "O\n")
			r.looks(3)
			r.rm("n.md")
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.looks(2)
			r.cmd("theirs", "n.md")
			act()
		}},
		{theFirstLook, func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n")
			put(r, act)
		}},
		{theFirstLook + ", which failed after", func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.failsAfterItPut()
			act()
		}},
		{shutSince, func(r *row23, act func()) {
			r.peer("n.md", "N\n", "o.md", "O\n", "d/n.md", "N\n")
			r.looks(3)
			r.sh("d", 0o300)
			r.restart()
			r.looks(2)
			r.sh("d", 0o755)
			act()
		}},
	} {
		for _, what := range []struct {
			name     string
			to       string
			waitsToo func(r *row23) // what waits is saved as well
			want     unseenIs
		}{
			{"moved over what waits", "h.md", nil, unseenAsks},
			{"moved over what waits, saved by a rename", "h.md", func(r *row23) { saveByRename(r.t, r.path("personal/h.md"), "N more\n") }, unseenAsks},
			{"moved to a new name", "k.md", nil, unseenBoth},
			{"removed", "", nil, unseenGoes},
			{"removed, and what waits saved in place", "", func(r *row23) { r.wr("h.md", "S1 2\n") }, unseenGoes},
			{"removed, and what waits saved by a rename", "", func(r *row23) { saveByRename(r.t, r.path("personal/h.md"), "S1 2\n") }, unseenAsks}, // the price: limit 29
		} {
			t.Run(way.name+"; "+what.name, func(t *testing.T) {
				t.Parallel()
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				r.wr("h.md", "S1\n")
				if !strings.HasPrefix(way.name, theFirstLook) {
					r.peer("o.md", "O\n")
					r.looks(3)
				}
				n := "n.md"
				if way.name == shutSince {
					n = "d/n.md"
				}
				done := false
				way.do(r, func() {
					if done {
						return
					}
					if done = true; what.to != "" {
						r.mv(n, what.to)
					} else {
						r.rm(n)
					}
					if what.waitsToo != nil {
						what.waitsToo(r)
					}
				})
				if !done {
					t.Fatal("it did not come to be there so")
				}
				r.looks(5)
				want := what.want
				if way.name == theirsAfterRemoved && want == unseenAsks {
					// Nothing says that the command was --theirs and not --mine, which says that it is removed: the same
					// record, and nothing at the name before and after. Accepted for a time, as on main (limit 28 (n), owner decision 42, 2; BL-296).
					if want = unseenAlone; what.to == "" {
						want = unseenGoes
					}
				}
				if (way.name == failedAsItMoved || way.name == notSentYet) && want == unseenAsks {
					// It is not sent any more, and the others never had it.
					if want = unseenNever; what.to == "" {
						want = unseenGoes
					}
				}
				if strings.HasPrefix(way.name, theFirstLook) && what.to == "" {
					// h.md is held, and no look has said yet what is there: as after a start, only the record is there
					// to go by. It is a price as well, and as short as the rest of that look: limit 29 of ADR-037.
					want = unseenAsks
				}
				if way.name == shutSince && what.to != "h.md" {
					// The file was in it at the last look that could tell, before the start: what waits may be it. (One at a
					// new name that is as old may be a copy made before. It went as the rename that it is until the record of
					// the start was no longer believed of what no look since could see: rule 10 and limit 29 of ADR-037.)
					want = unseenAsks
				}
				if strings.HasPrefix(way.name, theFirstLook) && what.to == "k.md" {
					// A file that came to be here in the first look of all: nothing says that it is no copy. (Where that look
					// failed after, it went as the rename that it is until only a survey dated the record: limit 29 of
					// ADR-037, TestDecision44RenamedBeforeALookSawIt.)
					want = unseenAsks
				}
				if is := r.becameOf(n, what.to); is != want {
					t.Errorf("%s: %s, not %s; %s", n, is, want, r.statusLines())
				}
			})
		}
	}
}

// failsAfterItPut has a look put there what the revision has, write that down, and fail.
func (r *row23) failsAfterItPut() {
	r.t.Helper()
	there := false
	r.syncer.fault = func(step, _ string) error { there = there || step == "recorded"; return nil }
	r.syncer.observe = func(string, string) error {
		if there {
			return errors.New("the disk said no")
		}
		return nil
	}
	if r.once() == nil || !there {
		r.t.Fatal("the look did not fail after it")
	}
	r.syncer.fault, r.syncer.observe = nil, nil
}

// What that rule did not reach: limit 28 (neo) and (deo) of ADR-037. Another PC's p.md is put here, and before any look
// has seen it at its name it is moved onto h.md, which waits. In all of these rows the removal of p.md waits for the
// user, and h.md is whole and held. Until owner decision 44 it went out in two of them:
//
// With a copy at a new name it went out with the copy: only the content told where the file went. Now a copy that was
// made since tells nothing, and goes out as the new file that it is.
//
// Without a copy it went out alone, if the move came after that same look listed the directory and before it read
// h.md: the look saw the name of p.md, not the file. Now that is no sighting of it.
func TestDecision44AMoveOfAFileThatNoLookSawAtItsName(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	const unread, unwritten, meanwhile = "a file could not be read after it was put there", "the record could not be written after it was put there", "moved before the look saw it"
	const listed = "moved after the look listed it"
	for _, when := range []string{unread, unwritten, meanwhile, listed} {
		for _, copied := range []bool{false, true} {
			for _, saved := range []string{"", "in place", "by a rename"} {
				name := when + map[bool]string{false: "", true: ", a copy"}[copied]
				if saved != "" {
					name += ", saved " + saved
				}
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr("h.md", "HELD\n")
					r.peer("k.md", "K\n")
					r.looks(3)
					text := "P\n"
					move := func() {
						r.mv("p.md", "h.md")
						if copied {
							r.wr("x.md", text)
						}
						switch saved {
						case "in place":
							text = "P and what nobody else has\n"
							writeInPlace(t, r.path("personal/h.md"), text)
						case "by a rename":
							text = "P and what nobody else has\n"
							saveByRename(t, r.path("personal/h.md"), text)
						}
					}
					r.peer("k.md", "K\n", "p.md", "P\n")
					// after has act done once p.md is put there and written down: at the first file that the look then looks at.
					after := func(act func() error) {
						done := false
						r.syncer.observe = func(string, string) error {
							if done || r.ledger(r.personal).Files["p.md"] == "" || r.journalLeft(r.personal) {
								return nil
							}
							done = true
							return act()
						}
						err := r.once()
						r.syncer.observe = nil
						if !done || (err != nil) != (when == unread || when == unwritten) {
							t.Fatalf("the look: %v, %v", done, err)
						}
					}
					switch when {
					case unread:
						after(func() error { return errors.New("the disk said no") })
						move()
					case unwritten:
						r.wr("w.md", "W\n") // so that there is something else to write down
						dir := r.recordsOf(r.personal)
						after(func() error { return os.Chmod(dir, 0o500) })
						must23(t, os.Chmod(dir, 0o700))
						move()
					case meanwhile:
						r.syncer.fault = func(step, _ string) error {
							if step == "recorded" {
								move()
							}
							return nil
						}
						r.looks(1)
						r.syncer.fault = nil
					case listed:
						after(func() error { move(); return nil })
					}
					r.looks(6)
					if here, err := os.ReadFile(r.path("personal/h.md")); err != nil || string(here) != text || !r.ledger(r.personal).Held["h.md"] {
						t.Errorf("h.md is %q, %v; %s", here, err, r.statusLines())
					}
					if at := r.sentWith("nobody else"); len(at) > 0 {
						t.Errorf("what was saved after the move is out, at %v", at)
					}
					if r.removes("p.md") || !r.asks("p.md") {
						t.Fatalf("p.md removed %v, asked about %v; %s", r.removes("p.md"), r.asks("p.md"), r.statusLines())
					}
					if copied && r.sentOf()["x.md"] != "P\n" {
						t.Errorf("the others do not have the copy: %v", r.sentOf())
					}
					if r.cmd("mine", "p.md"); saved != "" { // both ends of the question, each in some of the rows
						r.looks(3)
						if !r.removes("p.md") || r.asks("p.md") || len(r.errs) > 0 {
							t.Errorf("--mine does not send the removal: %q; %s", r.errs, r.statusLines())
						}
						return
					}
					r.mv("h.md", "p.md")
					if r.looks(4); r.filesOf(r.personal)["p.md"] != text || r.asks("p.md") {
						t.Errorf("p.md does not come back: %q; %s", r.filesOf(r.personal)["p.md"], r.statusLines())
					}
				})
			}
		}
	}
}

// TestARemovalInTheFirstLook: the price of the rule in the first look of a PC, or of a scope (limit 29 of ADR-037).
// Until that look ends, and for as long as it keeps failing, a file that it put there and that is removed is asked
// about if any file that was here before is held, touched or not: also after a start in between, and in a scope that
// comes while the Worker runs. Not a file that was here before as the revision has it. main asks nothing there. Then
// what ends it. (Told to the owner on 2026-12-31, and no part of decision 42.)
func TestARemovalInTheFirstLook(t *testing.T) {
	t.Parallel()
	type files = map[string]string
	const late, start, same = "the scope comes later", "a start in between", "n.md was here before, the same"
	for _, c := range []struct {
		name  string
		held  bool
		looks bool // one ended before the removal
		asks  bool
		end   func(r *row23)
		sent  files // at the end, nil: nothing was
	}{
		{"nothing is held", false, false, false, nil, files{"o.md": "O\n", "z.md": "z\n"}},
		{"a look ended before", true, true, false, nil, files{"o.md": "O\n", "z.md": "z\n"}},
		{"a file is held; --mine", true, false, true, func(r *row23) { r.cmd("mine", "n.md") }, files{"o.md": "O\n", "z.md": "z\n"}},
		{"a file is held; --theirs", true, false, true, func(r *row23) { r.cmd("theirs", "n.md") }, nil},
		{"a file is held; it is put back", true, false, true, func(r *row23) { r.wr("n.md", "N\n") }, nil},
		{"a file is held; " + late, true, false, true, func(r *row23) { r.cmd("mine", "n.md") }, files{"o.md": "O\n", "z.md": "z\n"}},
		{"a file is held; " + start, true, false, true, func(r *row23) { r.cmd("mine", "n.md") }, files{"o.md": "O\n", "z.md": "z\n"}},
		{"a file is held; " + same, true, false, false, nil, nil}, // (that look had not put it there)
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := &row23{env: newEnv(t)}
			if strings.HasSuffix(c.name, late) {
				r.plane.scopes = nil
				r.looks(3)
			}
			r.plane.scopes = []*Scope{r.personal}
			if c.held {
				r.wr("h.md", "S1\n")
			}
			if strings.HasSuffix(c.name, same) {
				r.wr("n.md", "N\n")
			}
			r.peer("n.md", "N\n", "o.md", "O\n")
			r.failsAfterItPut()
			r.syncer.observe = func(string, string) error { return errors.New("the disk says no") }
			for range 3 { // it keeps failing
				if r.once() == nil {
					t.Fatal("a look did not fail")
				}
			}
			r.syncer.observe = nil
			if c.looks {
				r.looks(1)
			}
			r.rm("n.md")
			if strings.HasSuffix(c.name, start) {
				r.restart()
			}
			r.looks(5)
			if is := r.asks("n.md"); is != c.asks {
				t.Fatalf("asks %v; %s", is, r.statusLines())
			}
			if c.end != nil {
				if sent := r.sentOf(); sent != nil {
					t.Errorf("sent before the answer: %q", sent)
				}
				c.end(r)
				r.looks(5)
			}
			if sent := r.sentOf(); r.asks("n.md") || (sent == nil) != (c.sent == nil) || !maps.Equal(sent, c.sent) {
				t.Errorf("at the end sent %q, not %q; %s", sent, c.sent, r.statusLines())
			}
			if here := filesBelow(t, r.path("personal"))["n.md"]; (here == "N\n") != (c.sent == nil) {
				t.Errorf("at the end n.md is %q here", here)
			}
		})
	}
}

const (
	theirsAfterRemoved = "--theirs put it back that this PC had removed"
	failedAsItMoved    = "it moved as the sending failed"
	notSentYet         = "not sent yet, and looks in between"
	shutSince          = "nobody could look into its directory since the start"
	theFirstLook       = "the first look of this PC put it there"
)
