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
	"time"
)

// Owner decision 42, 1: that the user is asked about each file, where the file that is gone may be the one
// that waits, is accepted for a time, and is not to grow into the ordinary work: saving, making, renaming and
// removing files, one or many, asks nothing, and all of it goes out. With nothing that waits, and beside a file
// that is held, one in conflict and one that is to be looked at, which nobody saves in between; while the Worker
// runs, and while it is off. (Beside a waiting file that is saved by a rename it does ask: limit 29 of ADR-037,
// TestDecision38WhatWaitsCostsAnOrdinarySaveNothing.)
func TestDecision42OrdinaryWorkAsksNothing(t *testing.T) {
	t.Parallel()
	const many = 6
	each := func(do func(p string)) {
		for i := range many {
			do(fmt.Sprintf("d/%d.md", i))
		}
	}
	anew := func(r *row23, p, text string) { saveByRename(r.t, r.path("personal/"+p), text) }
	for _, work := range []struct {
		name string
		do   func(r *row23)
	}{
		{"a file is saved in place", func(r *row23) { r.wr("n.md", "N 2\n") }},
		{"a file is saved by a rename", func(r *row23) { anew(r, "n.md", "N 2\n") }},
		{"a file is saved twice", func(r *row23) { anew(r, "n.md", "N 2\n"); r.looks(1); anew(r, "n.md", "N 3\n") }},
		{"a new file", func(r *row23) { r.wr("new.md", "NEW\n") }},
		{"a new file beside what waits", func(r *row23) { r.wr("w/new.md", "NEW\n") }},
		{"a new directory", func(r *row23) { r.wr("e/f/new.md", "NEW\n") }},
		{"a file is copied", func(r *row23) { r.wr("copy.md", "N\n") }},
		{"a file is renamed", func(r *row23) { r.mv("n.md", "o.md") }},
		{"a file is renamed and saved", func(r *row23) { r.mv("n.md", "o.md"); anew(r, "o.md", "N 2\n") }},
		{"a file is renamed to another case of its name", func(r *row23) { r.mv("n.md", "x"); r.mv("x", "N.md") }},
		{"a file is moved into another directory", func(r *row23) { r.mv("n.md", "d/n.md") }},
		{"a file is moved over another", func(r *row23) { r.mv("n.md", "d/0.md") }},
		{"a file is removed", func(r *row23) { r.rm("n.md") }},
		{"a file is removed and made again", func(r *row23) { r.rm("n.md"); r.wr("n.md", "N 2\n") }},
		{"all files of a directory are saved in place", func(r *row23) { each(func(p string) { r.wr(p, "2\n") }) }},
		{"all files of a directory are saved by a rename", func(r *row23) { each(func(p string) { anew(r, p, "2\n") }) }},
		{"a directory is renamed", func(r *row23) { r.mv("d", "e") }},
		{"a directory is moved below another", func(r *row23) { r.mkdir("e"); r.mv("d", "e/d") }},
		{"a directory is removed (rm -r)", func(r *row23) { each(r.rm); r.rm("d") }},
		{"another branch is checked out: some are written anew, some are gone, some are new", func(r *row23) {
			for i := range many {
				p := fmt.Sprintf("d/%d.md", i)
				if r.rm(p); i%2 == 0 {
					r.wr(p, "of the branch\n")
				}
			}
			r.wr("d/b.md", "of the branch\n")
			r.rm("n.md")
		}},
	} {
		for _, waits := range []bool{false, true} {
			for _, off := range []bool{false, true} {
				name := work.name + map[bool]string{true: "; beside what waits"}[waits] + map[bool]string{true: "; while the Worker is off"}[off]
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					if waits {
						r.wr("h.md", "WAITS held\n")
						r.wr("w/h.md", "WAITS held\n")
					}
					files := []string{"n.md", "N\n", "c.md", "BASE\n", "u.md", "U\n"}
					each(func(p string) { files = append(files, p, p+"\n") })
					r.peer(files...)
					r.looks(3)
					if waits {
						r.wr("c.md", "WAITS in conflict\n")
						files[3] = "THEIRS\n"
						r.peer(files...)
						r.looks(2)
						r.uncertainAt(r.personal, "u.md", "WAITS to be looked at\n")
						r.looks(2)
					}
					before := r.ledger(r.personal)
					if n := len(before.Held) + len(before.Conflicts) + len(before.Uncertain); (n >= 4) != waits || !waits && n > 0 {
						t.Fatalf("%d wait: %s", n, r.statusLines())
					}
					work.do(r)
					if off {
						r.restart()
					}
					r.looks(6)
					after := r.ledger(r.personal)
					if !maps.Equal(after.Held, before.Held) || !maps.Equal(after.Conflicts, before.Conflicts) || !maps.Equal(after.Uncertain, before.Uncertain) {
						t.Errorf("the user is asked: held %v, in conflict %v, to be looked at %v; before %v, %v, %v", after.Held, after.Conflicts, after.Uncertain, before.Held, before.Conflicts, before.Uncertain)
					}
					want := filesBelow(t, r.path("personal"))
					maps.DeleteFunc(want, func(p, text string) bool { return own29(p) || strings.HasPrefix(text, "WAITS") })
					sent := r.filesOf(r.personal)
					if waits {
						delete(sent, "c.md")
						delete(sent, "u.md")
					}
					if !maps.Equal(sent, want) {
						t.Errorf("the others have %v, and here is %v; %s", sent, want, r.statusLines())
					}
				})
			}
		}
	}
}

// filesOf is what the head of sc has, which is what the other PCs get. Each file ends with a new line.
func (e *env) filesOf(sc *Scope) map[string]string {
	e.t.Helper()
	out := map[string]string{}
	for _, p := range strings.Split(e.plane.author.Git(nil, "ls-tree", "-r", "--name-only", sc.Head.GitCommit), "\n") {
		if p != "" && !own29(p) {
			out[p] = strings.TrimSuffix(e.plane.author.Git(nil, "cat-file", "blob", sc.Head.GitCommit+":"+p), "\n") + "\n"
		}
	}
	return out
}

// What owner decision 42, 2 and 4, accepts for a time, in its exact histories: what the user has is here,
// whole, a change of it that was never published too; the status names it; and it comes to the others by the
// steps of RECOVERY.md. The removal in 28 (k) and 28 (m) is held back since owner decision 44: the others keep the
// file under its old name until its user says so, and the same steps lead out.
func TestDecision42WhatIsAcceptedIsHereAndComesBack(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	type scene struct {
		name  string
		apart bool   // a volume that tells cases apart
		gone  string // the name whose removal goes out
		at    string // where its file is
		do    func(r *row23)
		says  string   // of at, in the status
		adds  []string // what 'config add' names; nil: a name that is free is given, with no command
		asks  bool     // the removal waits for the user
	}
	var scenes []scene
	for how, save := range map[string]func(r *row23, p string){
		"":                    func(*row23, string) {},
		", written in place":  func(r *row23, p string) { r.wr(p, "MINE, never published\n") },
		", saved by a rename": func(r *row23, p string) { saveByRename(r.t, r.path("personal/"+p), "MINE, never published\n") },
	} {
		// Limit 28 (k)
		for _, over := range [][2]string{{"h.md", "H.md"}, {"H.md", "h.md"}} {
			scenes = append(scenes, scene{"28 (k): moved over " + over[1] + " beside " + over[0] + ", which waits, while the Worker is off" + how, true, "q.md", over[1], func(r *row23) {
				r.wr(over[0], "HELD\n")
				r.peer("q.md", "Q\n")
				r.looks(3)
				r.wr(over[1], "HELD 2\n")
				r.looks(2)
				r.mv("q.md", over[1])
				save(r, over[1])
				r.restart()
			}, whyHeld, nil, true}) // (with 'config add': TestDecision42TheWaysOutBesideATwin)
		}
		// Limit 28 (m)
		for _, file := range []string{"a new file, sent", "a file, renamed and sent", "a file, changed and sent", "a file, renamed, and that was not sent", "a file, changed, and that was not sent"} {
			n := map[bool]string{true: "q.md", false: "n.md"}[strings.Contains(file, "changed")]
			gone := n
			if strings.Contains(file, "not sent") {
				gone = "q.md" // (nobody has n.md)
			}
			scenes = append(scenes, scene{"28 (m): " + file + ", moved over what waits, and a start" + how, false, gone, "h.md", func(r *row23) {
				r.wr("h.md", "HELD\n")
				r.peer("q.md", "Q\n")
				r.looks(3)
				switch {
				case strings.Contains(file, "new"):
					r.wr(n, "N\n")
				case strings.Contains(file, "renamed"):
					r.mv("q.md", n)
				default:
					r.wr(n, "Q 2\n")
				}
				if strings.Contains(file, "not sent") {
					r.plane.publishErr = errors.New("the connection broke before it arrived")
				}
				r.someLooks(3)
				r.plane.publishErr = nil
				r.mv(n, "h.md")
				save(r, "h.md")
				r.restart()
			}, whyHeld, []string{"h.md"}, true})
		}
		// Limit 28 (n)
		scenes = append(scenes, scene{"28 (n): --theirs put back what this PC had removed, moved over what waits" + how, false, "q.md", "h.md", func(r *row23) {
			r.wr("h.md", "HELD\n")
			r.peer("q.md", "Q\n")
			r.looks(3)
			r.rm("q.md")
			r.peer("q.md", "Q of another PC\n")
			r.looks(2)
			r.cmd("theirs", "q.md")
			r.mv("q.md", "h.md")
			save(r, "h.md")
		}, whyHeld, []string{"h.md"}, false})
		// Item 20, walk 762280
		scenes = append(scenes, scene{"20: moved to a name that another PC has in another case" + how, false, "q.md", "d/h.md", func(r *row23) {
			r.peer("q.md", "Q\n", "d/k.md", "K\n")
			r.looks(3)
			r.peer("q.md", "Q\n", "d/k.md", "K\n", "d/H.md", "PEER\n")
			r.mv("q.md", "d/h.md")
			save(r, "d/h.md")
		}, whyCase, nil, false})
	}
	for _, c := range scenes {
		for _, back := range []string{"config add", "a free name"} {
			if back == "config add" && c.adds == nil {
				continue // it has to have another name: this one is another PC's, or beside its twin
			}
			t.Run(c.name+"; "+back, func(t *testing.T) {
				t.Parallel()
				if c.apart {
					caseCounts(t)
				}
				r := &row23{env: newEnv(t)}
				r.plane.scopes = []*Scope{r.personal}
				c.do(r)
				has := filesBelow(t, r.path("personal"))[c.at]
				if has == "" || strings.HasPrefix(has, "HELD") {
					t.Fatalf("%q is at %s", has, c.at)
				}
				there := func(p string) bool { _, is := r.filesOf(r.personal)[p]; return is }
				was := there(c.gone)
				r.someLooks(6)
				if !was || there(c.gone) != c.asks || r.asks(c.gone) != c.asks || there(c.at) || !c.asks && slices.Contains(slices.Collect(maps.Values(r.filesOf(r.personal))), has) {
					t.Fatalf("it is not as it was decided: %s was there %v; there is %v; %s", c.gone, was, r.filesOf(r.personal), r.statusLines())
				}
				// It is here, whole, and the status names it.
				if here := filesBelow(t, r.path("personal"))[c.at]; here != has {
					t.Errorf("here it holds %q, not %q", here, has)
				}
				if why := r.statusOf(r.personal).Unsynced[c.at]; why != c.says {
					t.Errorf("the status says %q of %s; %s", why, c.at, r.statusLines())
				}
				at := c.at
				if back == "config add" {
					r.cmd("add", c.adds...)
				} else {
					at = "free/again.md"
					must23(t, os.MkdirAll(r.path("personal/"+path.Dir(at)), 0o755))
					r.mv(c.at, at)
				}
				r.someLooks(5)
				if c.asks {
					r.cmd("mine", c.gone)
					r.someLooks(3)
				}
				if sent := r.filesOf(r.personal); sent[at] != has || there(c.gone) || len(r.errs) > 0 || filesBelow(t, r.path("personal"))[at] != has {
					t.Errorf("it did not come back: the others have %v; %q; %s", sent, r.errs, r.statusLines())
				}
				if why, still := r.statusOf(r.personal).Unsynced[at]; still {
					t.Errorf("the status still says %q of %s", why, at)
				}
			})
		}
	}
}

// The same for limit 28 (k), where the file is beside another that waits by the same name but for its case, and a
// revision holds one of the two. The removal of the old name waits since owner decision 44, and goes with 'config
// resolve --mine', or ends when the file is back. Each way that the refusal of 'config add' names, and the one that
// RECOVERY.md puts first: what is here then, and what the others have. No revision has both names at any time, so that a PC whose volume
// folds case gets a revision like any other.
func TestDecision42TheWaysOutBesideATwin(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	for how, save := range map[string]func(r *row23, p string){
		"as it was":         func(*row23, string) {},
		"written in place":  func(r *row23, p string) { r.wr(p, "MINE, never published\n") },
		"saved by a rename": func(r *row23, p string) { saveByRename(r.t, r.path("personal/"+p), "MINE, never published\n") },
	} {
		for _, names := range [][2]string{{"h.md", "H.md"}, {"H.md", "h.md"}} {
			twin, at := names[0], names[1]
			for _, way := range []string{"a free name", "its old name", "add alone is refused", "add, a look after the other is out of the directory", "add of both"} {
				t.Run(fmt.Sprintf("moved over %s beside %s, %s; %s", at, twin, how, way), func(t *testing.T) {
					t.Parallel()
					r := &row23{env: newEnv(t)}
					r.plane.scopes = []*Scope{r.personal}
					r.wr(twin, "HELD\n")
					r.peer("q.md", "Q\n")
					r.looks(3)
					r.wr(at, "HELD 2\n")
					r.looks(2)
					r.mv("q.md", at)
					save(r, at)
					r.restart()
					r.looks(5)
					here := func(p string) string { return filesBelow(t, r.path("personal"))[p] }
					others := func() map[string]string {
						has := r.filesOf(r.personal)
						delete(has, "z.md")
						return has
					}
					has := here(at)
					if has == "" || strings.HasPrefix(has, "HELD") || !maps.Equal(others(), map[string]string{"q.md": "Q\n"}) || !r.asks("q.md") ||
						!r.ledger(r.personal).Held[twin] || !r.ledger(r.personal).Held[at] {
						t.Fatalf("it does not begin so: %q here, there %v; %s", has, others(), r.statusLines())
					}
					if way != "its old name" {
						r.cmd("mine", "q.md")
						if r.looks(3); len(r.errs) > 0 || len(others()) != 0 || r.asks("q.md") {
							t.Fatalf("%q; there %v; %s", r.errs, others(), r.statusLines())
						}
					}
					sent := len(r.plane.published)
					goes, stays := map[string]string{at: has}, "HELD\n" // what the others get, and what is here at twin
					notSent := map[string]string{twin: whyHeld}
					switch way {
					case "a free name":
						r.mkdir("free")
						r.mv(at, "free/again.md")
						goes = map[string]string{"free/again.md": has}
					case "its old name": // as it was that ends the question; else what it holds now is asked about
						r.mv(at, "q.md")
						if r.looks(3); r.asks("q.md") != (has != "Q\n") {
							t.Fatalf("asked about %v; %s", r.asks("q.md"), r.statusLines())
						}
						if has != "Q\n" {
							r.cmd("mine", "q.md")
						}
						goes = map[string]string{"q.md": has}
					case "add alone is refused":
						for range 2 {
							r.cmd("add", at)
							if len(r.errs) != 1 || !strings.Contains(r.errs[0], "give "+at+" another name, by which it goes out or can be added, or move one of them out of the directory, let the Worker look at it") {
								t.Fatalf("it says %q", r.errs)
							}
							r.errs = nil
							r.looks(3)
						}
						goes, notSent[at] = map[string]string{}, whyHeld
						if len(r.plane.published) != sent || here(at) != has {
							t.Errorf("the refusal changed something: %d sent, %q here", len(r.plane.published)-sent, here(at))
						}
					case "add, a look after the other is out of the directory":
						must23(t, os.Rename(r.path("personal/"+twin), path.Join(t.TempDir(), "outside")))
						r.cmd("add", at)
						if len(r.errs) != 1 || !strings.Contains(r.errs[0], "out of the directory, let the Worker look at it, see 'config status', then try again") || len(r.plane.published) != sent {
							t.Fatalf("before that look it says %q", r.errs)
						}
						r.errs = nil
						r.looks(1)
						r.cmd("add", at)
						notSent, stays = map[string]string{}, ""
					case "add of both": // the first by name goes, whichever it is, and the other waits for another name
						r.cmd("add", at, twin)
						notSent = map[string]string{"h.md": whyCase}
						if at == "h.md" {
							goes = map[string]string{twin: "HELD\n"}
						}
					}
					r.looks(6)
					if len(r.errs) > 0 || !maps.Equal(others(), goes) || here(twin) != stays || !maps.Equal(r.statusOf(r.personal).Unsynced, notSent) {
						t.Errorf("%q; the others have %v, not %v; here is %q at %s; not sent %v, not %v", r.errs, others(), goes, here(twin), twin, r.statusOf(r.personal).Unsynced, notSent)
					}
					if way != "add of both" && r.sentWith("HELD") != nil {
						t.Errorf("what nobody asked for is out: %v", r.sentWith("HELD"))
					}
					if way == "add of both" && here(at) != has {
						t.Errorf("here %s is %q, not %q", at, here(at), has)
					}
					for i := range r.plane.published {
						if of := r.plane.sentFiles(t, i); of["H.md"] != "" && of["h.md"] != "" {
							t.Errorf("a revision has both names: %v", of)
						}
					}
				})
			}
		}
	}
}

// Owner decision 42, 2, and limit 44: b.md waits as long as the refusal of it, though its reason is gone, for
// a.md was moved onto what waits. All that the user has is here, the status says both the refusal and the
// question, and each of the ways of RECOVERY.md ends it at the next looks. (When it goes by itself:
// TestARefusalOutlivesAQuestion.)
func TestDecision42WhatWaitsForARefusalIsHereAndGoes(t *testing.T) {
	t.Parallel()
	const every = 5 * time.Minute
	for name, then := range map[string]func(e *env) error{
		"config resolve --mine a.md": func(e *env) error { return Resolve(context.Background(), e.stateDir, "a.md", true) },
		"b.md is saved":              func(e *env) error { e.write("personal/b.md", "MINE, never published 2\n"); return nil },
		"another file is saved":      func(e *env) error { e.write("personal/z.md", "z 2\n"); return nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "H\n")
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "b.md": "B\n", "z.md": "z\n"})
			e.looks(2)
			e.write("personal/b.md", "MINE, never published\n")
			p, pass := e.tried(every)
			e.syncer.o.Source = &answersWith{tries: p, answer: Published{Violations: []Violation{{Rule: "publish.forbidden"}}}}
			pass(every)
			if err := os.Rename(e.path("personal/a.md"), e.path("personal/h.md")); err != nil {
				t.Fatal(err)
			}
			pass(2 * every)
			e.syncer.o.Source = p
			pass(every)
			st := e.statusOf(e.personal)
			if len(p.at) != 1 || st.ProposalRefused != "publish.forbidden" || len(st.Uncertain) != 1 || st.Uncertain[0].Path != "a.md" || st.Unsynced["h.md"] != whyHeld || st.Pending == 0 {
				t.Errorf("sent %d times; the status does not say what waits: refused %q, to be looked at %v, not sent %v, pending %d", len(p.at), st.ProposalRefused, st.Uncertain, st.Unsynced, st.Pending)
			}
			if here := filesBelow(t, e.path("personal")); here["b.md"] != "MINE, never published\n" || here["h.md"] != "A\n" {
				t.Errorf("here is %v", here)
			}
			if err := then(e); err != nil {
				t.Fatal(err)
			}
			pass(3 * every)
			if here, there := filesBelow(t, e.path("personal"))["b.md"], e.filesOf(e.personal)["b.md"]; here != there || !strings.HasPrefix(there, "MINE") {
				t.Errorf("b.md is %q here and %q at the others; %s", here, there, e.statusLines())
			}
			// And what was moved: its name of now is let go of.
			if _, err := Add(context.Background(), e.stateDir, []string{"h.md"}, false); err != nil {
				t.Fatal(err)
			}
			pass(3 * every)
			if e.filesOf(e.personal)["h.md"] != "A\n" {
				t.Errorf("h.md did not go out: %s", e.statusLines())
			}
		})
	}
}
