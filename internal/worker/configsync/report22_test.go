//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

// The histories of the report of round 22, and those of the same root that were found
// while its findings were cured: the Worker puts nothing at a name by which something of
// the user's waits, and only a look says where that is now, or that it is gone.

// endsAfterTheRecord has the look that applies the revision rev end between the end of its
// application (the journal is gone) and the save of its first survey: it stops, a file
// cannot be looked at, or the scope's directory cannot be listed.
func (e *env) endsAfterTheRecord(rev, how string) {
	e.t.Helper()
	root, applied := e.path("personal"), func() bool {
		return e.ledger(e.personal).RevisionID == rev && !e.journalLeft(e.personal)
	}
	hit := false
	e.syncer.observe = func(_, _ string) error {
		if hit || !applied() {
			return nil
		}
		switch hit = true; how {
		case "it stops":
			panic(crash{})
		case "a file cannot be looked at":
			return syscall.EIO
		}
		return os.Chmod(root, 0o300)
	}
	var err error
	e.stoppable(func() { err = e.once() })
	e.syncer.observe = nil
	e.does(func(*env) error { return os.Chmod(root, 0o755) })
	if !hit || err == nil && how != "it stops" {
		e.t.Errorf("the look did not end there: %v, %v", hit, err)
	}
	e.recordIsRight(e.ledger(e.personal), false)
}

var afterTheRecord = []string{"it stops", "a file cannot be looked at", "the directory cannot be listed"}

func (e *env) statusLines() string {
	st := e.statusOf(e.personal)
	return fmt.Sprintf("held %v; not sent %v, conflicts %v, uncertain %v", e.heldNow(), st.Unsynced, st.Conflicts, st.Uncertain)
}

// publishes says whether a publication has what holds the text at a path that is one of at
// (any, for none).
func (e *env) publishes(text string, at ...string) bool {
	return slices.ContainsFunc(e.sentWith(text), func(p string) bool { return len(at) == 0 || slices.Contains(at, p) })
}

func (e *env) shuts(dir string, mode fs.FileMode) func(e *env) error {
	at := e.path("personal/" + dir)
	e.t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
	return func(*env) error { return os.Chmod(at, mode) }
}

func (e *env) makes(dir string) func(e *env) error {
	return func(*env) error { return os.MkdirAll(e.path("personal/"+dir), 0o755) }
}

func mayListAll(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
}

// R22-H1 A and B: what is held is where it cannot be seen, and a revision has a file for its
// name. The file is not put there, the status shows the name, and no command lets go of it.
func TestReport22HiddenAndFilled(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	for _, c := range []struct{ to, shut string }{{"D/h.md", "D"}, {"d/H.md", "d"}} {
		for _, does := range []string{"add --all", "add", "--mine", "--theirs", "edited, --mine", "edited, --theirs"} {
			t.Run(c.to+", "+does, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/d/h.md", "SECRET\n")
				e.write("personal/foo.md", "FOO\n")
				base := map[string]string{"z.md": "z\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.does(e.makes(filepath.Dir(c.to)), renamed("d/h.md", c.to), e.shuts(c.shut, 0o300))
				e.plane.publish(e.personal, with(base, "d/h.md", "PEER\n", "z.md", "z2\n"))
				e.looks(2)
				e.holds("personal/z.md", "z2\n") // the rest of the revision is there
				if c.shut != "d" {
					if got := fileHoldsOrNone(e.path("personal"), "d/h.md"); got != "" {
						t.Errorf("d/h.md holds %q", got)
					}
				}
				if strings.HasPrefix(does, "edited") {
					e.write("personal/d/h.md", "LOCAL\n") // by its user, there
					e.plane.publish(e.personal, with(base, "d/h.md", "PEER2\n"))
					e.looks(1)
				}
				e.recordIsRight(e.ledger(e.personal), true)
				if l := e.ledger(e.personal); e.statusOf(e.personal).Unsynced["d/h.md"] != whyUnsafe || len(l.Conflicts) != 0 || !l.Unplaced["d/h.md"] {
					t.Errorf("not shown: %s", e.statusLines())
				}
				var a Added
				var err error
				switch does {
				case "add --all":
					a, err = Add(context.Background(), e.stateDir, nil, true)
				case "add":
					a, err = Add(context.Background(), e.stateDir, []string{"d/h.md"}, false)
				default:
					err = Resolve(context.Background(), e.stateDir, "d/h.md", strings.HasSuffix(does, "--mine"))
				}
				if err == nil || !strings.Contains(err.Error(), "d/h.md") || slices.Contains(a.Paths, "d/h.md") || !e.ledger(e.personal).Held["d/h.md"] {
					t.Errorf("the command says %v, %v; %s", a, err, e.statusLines())
				}
				e.does(e.shuts(c.shut, 0o755))
				e.looks(2)
				if got := fileHoldsOrNone(e.path("personal"), "d/h.md"); !strings.HasPrefix(does, "edited") && got != "PEER\n" {
					t.Errorf("now that all can be listed d/h.md holds %q", got)
				}
				e.does(func(*env) error { return os.Remove(e.path("personal/d/h.md")) })
				e.someLooks(5)
				if e.publishes("SECRET") {
					t.Errorf("published at %v, and nobody asked", e.sentWith("SECRET"))
				}
				if does == "add --all" && !e.publishes("FOO", "foo.md") {
					t.Error("foo.md was added, and does not go out")
				}
			})
		}
	}
}

// R22-H1 C: the look that applies the revision ends before its survey is written down.
func TestReport22BetweenTheRecordAndTheLook(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	for _, says := range []word{saysHeld, saysConflict} {
		for _, how := range afterTheRecord {
			for _, does := range []string{"", "add", "add --all", "--mine", "--theirs"} {
				t.Run(fmt.Sprintf("%04b, %s, %q", says, how, does), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.write("personal/h.md", "SECRET\n")
					base := map[string]string{"z.md": "z\n"}
					e.plane.publish(e.personal, base)
					e.looks(2)
					if says == saysConflict {
						l := e.ledger(e.personal)
						l.Held = nil
						l.Conflicts = map[string]conflict{"h.md": {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("SECRET\n"))}}
						if err := l.save(e.recordsOf(e.personal)); err != nil {
							t.Fatal(err)
						}
						e.looks(1)
					}
					e.does(renamed("h.md", "H.md"))
					theirs := "PEER\n"
					if strings.HasPrefix(does, "--") {
						theirs = "SECRET\n" // what the status showed there last
					}
					e.endsAfterTheRecord(e.plane.publish(e.personal, with(base, "h.md", theirs)).ID, how)
					l := e.ledger(e.personal)
					if got := fileHoldsOrNone(e.path("personal"), "h.md"); got != "" || !l.Held["h.md"] || !l.Unplaced["h.md"] || len(l.Conflicts) != 0 {
						t.Errorf("h.md holds %q; %s; not in place %v", got, e.statusLines(), l.Unplaced)
					}
					var err error
					switch does {
					case "":
					case "add":
						_, err = Add(context.Background(), e.stateDir, []string{"h.md"}, false)
					case "add --all":
						_, err = Add(context.Background(), e.stateDir, nil, true)
					default:
						err = Resolve(context.Background(), e.stateDir, "h.md", does == "--mine")
					}
					if does != "" && err == nil {
						t.Errorf("the command let go of h.md: %s", e.statusLines())
					}
					e.looks(1)
					e.holds("personal/h.md", theirs)
					if held := e.heldNow(); !slices.Equal(held, []string{"H.md"}) {
						t.Errorf("held %v", held)
					}
					e.remove("personal/h.md")
					e.someLooks(5)
					if e.publishes("SECRET", "H.md") {
						t.Error("H.md is published, and nobody asked")
					}
				})
			}
		}
	}
}

// A revision that has a file for the name what is held had costs one look, as any: the
// file is there then, and the other waits by the name it has.
func TestReport22AFilledNameTakesOneLook(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "SECRET\n")
	e.write("personal/g.md", "GONE\n")
	base := map[string]string{"z.md": "z\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	e.recase("h.md", "H.md")
	e.remove("personal/g.md")
	e.plane.publish(e.personal, with(base, "h.md", "PEER\n", "g.md", "PEER G\n", "z.md", "z2\n"))
	e.looks(1)
	e.holds("personal/g.md", "PEER G\n")
	e.holds("personal/z.md", "z2\n")
	want := []string{"H.md"}
	if insensitive(t) {
		want = []string{"H.md", "h.md"} // its user's file is in the way of h.md, and stays
	} else {
		e.holds("personal/h.md", "PEER\n")
	}
	if l, held := e.ledger(e.personal), e.heldNow(); !slices.Equal(held, want) || len(l.Unplaced) != len(want)-1 {
		t.Errorf("held %v; not in place %v", held, l.Unplaced)
	}
}

// R22-H1 D: a file of the scope is moved onto the name. Its old path goes nowhere before
// what is at the new one does.
func TestReport22ARenameOntoTheFilledName(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/d/h.md", "SECRET\n")
	base := map[string]string{"z.md": "z\n", "q.md": "Q\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	e.does(e.makes("D"), renamed("d/h.md", "D/h.md"), e.shuts("D", 0o300))
	e.plane.publish(e.personal, with(base, "d/h.md", "PEER\n"))
	e.looks(3)
	e.does(renamed("q.md", "d/h.md"))
	e.looks(5)
	e.nothingPublished()
	if marked := e.unsure(e.personal); !slices.Equal(marked, []string{"q.md"}) || e.statusOf(e.personal).Unsynced["d/h.md"] == "" {
		t.Errorf("uncertain %v; %s", marked, e.statusLines())
	}
	e.does(e.shuts("D", 0o755))
	e.looks(2)
	if _, conflicting := e.ledger(e.personal).Conflicts["d/h.md"]; !conflicting || !slices.Equal(e.heldNow(), []string{"D/h.md"}) {
		t.Errorf("both are there, and nobody chose: %s", e.statusLines())
	}
}

// R22-M1: what is held below a path that waits, or under another case of it, is not let go
// of, and nothing is written there.
func TestReport22HeldBelowAMark(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"the other case", "the directory came back"} {
		for _, does := range []string{"add --all", "add", "add, a hard link"} {
			t.Run(how+", "+does, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				below, base := "m/a.md", map[string]string{"z.md": "z\n"}
				if how == "the other case" {
					caseCounts(t)
					below, base["m"] = "M/a.md", "rev\n"
				}
				e.write("personal/"+below, "SECRET\n")
				if strings.Contains(does, "link") {
					e.does(linked(below, "h.md"))
				}
				e.write("personal/foo.md", "FOO\n")
				e.plane.publish(e.personal, base)
				e.looks(2)
				if how != "the other case" {
					e.does(renamed("m", "../m.away"))
				}
				e.plane.publish(e.personal, with(base, "m", "rev2\n"))
				e.syncer.fault = func(step, p string) error {
					if step+" "+p != "after m" {
						return nil
					}
					if e.syncer.fault = nil; how == "the other case" {
						saveByRename(t, e.path("personal/m"), "SAVED\n")
						return nil
					}
					e.does(func(*env) error { return os.Remove(e.path("personal/m")) }, renamed("../m.away", "m"))
					return nil
				}
				e.someLooks(2)
				if marked := e.unsure(e.personal); !slices.Equal(marked, []string{"m"}) {
					t.Fatalf("uncertain %v", marked)
				}
				e.recordIsRight(e.ledger(e.personal), true)
				was, _ := os.Lstat(e.path("personal/" + below))
				var a Added
				var err error
				if does == "add --all" {
					a, err = Add(context.Background(), e.stateDir, nil, true)
				} else {
					a, err = Add(context.Background(), e.stateDir, []string{below}, false)
				}
				now, _ := os.Lstat(e.path("personal/" + below))
				if err == nil || !strings.Contains(err.Error(), below) || slices.Contains(a.Paths, below) || !os.SameFile(was, now) {
					t.Errorf("the command says %v, %v; %s is written there: %v", a, err, below, !os.SameFile(was, now))
				}
				if does != "add --all" {
					return
				}
				if err := Resolve(context.Background(), e.stateDir, "m", how != "the other case"); err != nil {
					t.Error(err)
				}
				e.someLooks(3)
				if how == "the other case" { // the other PC takes away what is in its way
					e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				}
				e.someLooks(5)
				if e.publishes("SECRET") || !slices.Equal(e.heldNow(), []string{below}) {
					t.Errorf("published at %v; %s", e.sentWith("SECRET"), e.statusLines())
				}
				if !e.publishes("FOO", "foo.md") {
					t.Error("foo.md was added, and does not go out")
				}
				if a, err := Add(context.Background(), e.stateDir, []string{below}, false); err != nil {
					t.Errorf("once nothing above it waits: %v, %v", a, err)
				}
			})
		}
	}
}

// R22-M2 A: that a name was held is said no longer than it is. A file that is moved to it
// while the revision's is put there waits since then, and its old path with it: also where
// nobody let go of the name, and what was held had only been deleted.
func TestReport22AMoveOntoANameThatWaitedOnce(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "q.md": "Q\n"}
	for _, first := range []string{"added and deleted", "deleted", "never held"} {
		for _, at := range []string{"in the application", "before the survey"} {
			for _, then := range []string{"edited", "deleted", "left"} {
				t.Run(first+", stopped "+at+", then "+then, func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					if first != "never held" {
						e.write("personal/h.md", "old\n")
					}
					e.plane.publish(e.personal, base)
					e.looks(2)
					if first == "added and deleted" {
						e.addOnly("h.md")
					}
					if first != "never held" {
						e.remove("personal/h.md")
					}
					e.plane.publish(e.personal, with(base, "h.md", "peer\n", "z.md", "z2\n"))
					moved, stopped := false, false
					stop := func(now bool) error {
						if now && moved && !stopped {
							stopped = true
							panic(crash{})
						}
						return nil
					}
					e.syncer.fault = func(step, p string) error {
						if step+" "+p == "after h.md" && !moved {
							moved = true
							e.does(renamed("q.md", "h.md"))
						}
						// (What was only deleted is held still, and the look puts the file there.)
						return stop(at == "in the application" && (step == "unlink" || first == "deleted" && step == "flushed"))
					}
					e.syncer.observe = func(_, _ string) error {
						return stop(at != "in the application" && len(e.unsure(e.personal)) > 0 && !e.journalLeft(e.personal))
					}
					e.stoppable(func() { _ = e.once() })
					e.syncer.fault, e.syncer.observe = nil, nil
					if !moved || !stopped {
						t.Fatalf("moved %v, stopped %v", moved, stopped)
					}
					e.someLooks(1)
					switch then {
					case "edited":
						e.write("personal/h.md", "edited\n")
					case "deleted":
						e.does(func(*env) error { return os.Remove(e.path("personal/h.md")) })
					}
					e.someLooks(6)
					for i := range e.plane.published {
						if f := e.plane.sentFiles(t, i); f["q.md"] == "" && f["h.md"] != "Q\n" {
							t.Errorf("q.md is removed for the other PCs, and nobody asked: %v; %s", f, e.statusLines())
							break
						}
					}
				})
			}
		}
	}
}

// The user's word on a path ends every word the record has of it, also why it was not sent.
func TestReport22SettledIsAllOfIt(t *testing.T) {
	t.Parallel()
	with := map[string]bool{"h.md": true, "o.md": true}
	of := map[string]conflict{"h.md": {}, "o.md": {}}
	l := ledger{Held: maps.Clone(with), Unplaced: maps.Clone(with), Conflicts: maps.Clone(of), Uncertain: maps.Clone(of), Why: map[string]string{"h.md": whyHeld, "o.md": whyHeld}}
	l.settled("h.md")
	for word, has := range map[string]map[string]bool{"held": l.Held, "unplaced": l.Unplaced, "in conflict": keys(l.Conflicts), "uncertain": keys(l.Uncertain), "why": keys(l.Why)} {
		if !maps.Equal(has, map[string]bool{"o.md": true}) {
			t.Errorf("%s: %v", word, has)
		}
	}
}

func (e *env) addOnly(p string) {
	e.t.Helper()
	if a, err := Add(context.Background(), e.stateDir, []string{p}, false); err != nil || !slices.Equal(a.Paths, []string{p}) {
		e.t.Fatalf("added %v, %v", a, err)
	}
}

// R22-M2 B: what a look said of the directory before says nothing of another at its place.
func TestReport22TheReasonsOfAnotherDirectory(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "held\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n"})
	e.looks(2)
	e.does(renamed("q.md", "h.md"))
	e.looks(1)
	if why := e.ledger(e.personal).Why["q.md"]; MovedTo(why) != "h.md" {
		t.Fatalf("q.md is not sent for %q", why)
	}
	e.does(renamed("../personal", "../was"), func(*env) error { return os.Mkdir(e.path("personal"), 0o755) })
	put, removed := false, false
	e.syncer.fault = func(step, p string) error {
		if put = put || step+" "+p == "held q.md"; put && !removed && step == "flushed" {
			removed = true
			e.remove("personal/q.md") // it was put there, and its user deletes it at once
		}
		return nil
	}
	e.looks(1)
	e.syncer.fault = nil
	if marked := e.unsure(e.personal); !removed || len(marked) > 0 {
		t.Errorf("removed %v; uncertain %v", removed, marked)
	}
	e.looks(4)
	if len(e.plane.published) == 0 || e.sentOf()["q.md"] != "" {
		t.Errorf("an ordinary removal does not go out: %s", e.statusLines())
	}
}

// Nothing of a revision, and a command: what waits is elsewhere, or not to be seen, and no
// look has said so yet.
func TestReport22AddOfWhatIsElsewhere(t *testing.T) {
	t.Parallel()
	for _, where := range []string{"D/h.md, shut", "D/h.md", "d/H.md", "d/H.md, and another at its name", "D/h.md, shut, and another at its name"} {
		for _, looked := range []bool{false, true} {
			for _, all := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s, looked %v, all %v", where, looked, all), func(t *testing.T) {
					t.Parallel()
					to, how, _ := strings.Cut(where, ", ")
					shut, another := strings.HasPrefix(how, "shut"), strings.HasSuffix(how, "at its name")
					if how != "" || strings.HasPrefix(to, "D") {
						caseCounts(t)
					}
					if shut {
						mayListAll(t)
					}
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.write("personal/d/h.md", "SECRET\n")
					e.write("personal/foo.md", "FOO\n")
					e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n"})
					e.looks(2)
					e.does(e.makes(filepath.Dir(to)))
					if to == "d/H.md" {
						e.recase("d/h.md", to)
					} else {
						e.does(renamed("d/h.md", to))
					}
					if another {
						e.does(renamed("q.md", "d/h.md"))
					}
					if shut {
						e.does(e.shuts("D", 0o300))
					}
					if looked {
						e.looks(1)
					}
					names := []string{"d/h.md"}
					if all {
						names = nil
					}
					held := slices.Contains(e.heldNow(), "d/h.md")
					if held != (!looked || another || shut) {
						t.Errorf("held: %s", e.statusLines())
					}
					e.recordIsRight(e.ledger(e.personal), looked)
					a, err := Add(context.Background(), e.stateDir, names, all)
					if known := looked && !shut; held && !known && (err == nil || !strings.Contains(err.Error(), "d/h.md") || slices.Contains(a.Paths, "d/h.md")) {
						t.Errorf("the command says %v, %v", a, err)
					}
					if shut {
						e.does(e.shuts("D", 0o755))
					}
					e.someLooks(4)
					if e.publishes("SECRET") && !slices.Contains(a.Paths, to) {
						t.Errorf("published at %v; added %v", e.sentWith("SECRET"), a.Paths)
					}
				})
			}
		}
	}
	t.Run("a directory that can be listed now", func(t *testing.T) {
		t.Parallel()
		mayListAll(t)
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.write("personal/m/s.md", "ASKED\n")
		e.does(e.shuts("m", 0))
		e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
		e.looks(2)
		e.does(e.shuts("m", 0o755))
		// With it goes what is in it, which no look has seen.
		if a, err := Add(context.Background(), e.stateDir, []string{"m"}, false); err != nil || !slices.Equal(a.Paths, []string{"m/"}) {
			t.Errorf("the command says %v, %v", a, err)
		}
		e.looks(3)
		if !e.publishes("ASKED", "m/s.md") {
			t.Errorf("m was added: %s", e.statusLines())
		}
	})
	t.Run("nothing can be listed", func(t *testing.T) {
		t.Parallel()
		mayListAll(t)
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.write("personal/h.md", "SECRET\n")
		e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
		e.looks(2)
		if _, err := e.commanded(func(string, string) error { return nil }, func(d *desk) error {
			e.does(e.shuts("", 0o300))
			_, err := d.add([]string{"h.md"}, false)
			return err
		}); err == nil || !strings.Contains(err.Error(), "which cannot be listed") {
			t.Errorf("nobody could see what is there, and the command says %v", err)
		}
	})
}

// What an application holds back and no look has said yet is shown, so that 'config add
// --all' lets go of nothing its user did not see.
func TestReport22WhatIsHeldIsShown(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	base := map[string]string{"z.md": "z\n", "u.md": "u\n"}
	e.plane.publish(e.personal, base)
	e.looks(2)
	l := e.ledger(e.personal)
	l.Unplaced = map[string]bool{"u.md": true}
	if err := l.save(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	e.write("personal/u.md", "OLD\n")
	e.endsAfterTheRecord(e.plane.publish(e.personal, map[string]string{"z.md": "z\n"}).ID, "it stops")
	if st := e.statusOf(e.personal); !slices.Equal(e.heldNow(), []string{"u.md"}) || st.Unsynced["u.md"] != whyHeld {
		t.Errorf("not shown: %s", e.statusLines())
	}
	e.addOnly("u.md") // it is there, by its own name

	// What waits for a decision has that word in the status, and not two.
	l = e.ledger(e.personal)
	l.Held, l.Why = map[string]bool{"u.md": true, "c.md": true, "m.md": true}, nil
	l.Conflicts, l.Uncertain = map[string]conflict{"c.md": {}}, map[string]conflict{"m.md": {}}
	if err := l.save(e.recordsOf(e.personal)); err != nil {
		t.Fatal(err)
	}
	if st := e.statusOf(e.personal); !maps.Equal(st.Unsynced, map[string]string{"u.md": whyHeld}) {
		t.Errorf("shown as not sent: %v", st.Unsynced)
	}
}

// What is held is a directory that could not be listed. It has its name in another case, and
// a revision has a file below the one it had.
func TestReport22BelowAHeldDirectory(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	for _, how := range append([]string{""}, afterTheRecord...) {
		for _, all := range []bool{false, true} {
			t.Run(fmt.Sprintf("%q, add --all %v", how, all), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/M/s.md", "SECRET\n")
				e.does(e.shuts("M", 0))
				base := map[string]string{"z.md": "z\n"}
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.does(renamed("M", "m"))
				rev := e.plane.publish(e.personal, with(base, "M/x.md", "PEER\n"))
				if how != "" {
					e.endsAfterTheRecord(rev.ID, how)
				} else {
					e.looks(1)
				}
				e.recordIsRight(e.ledger(e.personal), how == "")
				if _, err := os.Lstat(e.path("personal/M")); err == nil || !e.ledger(e.personal).Unplaced["M/x.md"] {
					t.Errorf("the Worker made M, by which what is in m waits: %s", e.statusLines())
				}
				if all {
					if a, err := Add(context.Background(), e.stateDir, nil, true); err == nil || slices.Contains(a.Paths, "M/") {
						t.Errorf("the command says %v, %v", a, err)
					}
				}
				e.does(e.shuts("m", 0o755))
				e.someLooks(1)
				e.holds("personal/M/x.md", "PEER\n")
				if held := e.heldNow(); !slices.Equal(held, []string{"m", "m/s.md"}) {
					t.Errorf("held %v", held)
				}
				e.someLooks(3)
				e.does(func(*env) error { return os.RemoveAll(e.path("personal/M")) })
				e.someLooks(5)
				if e.publishes("SECRET") {
					t.Errorf("published at %v, and nobody asked", e.sentWith("SECRET"))
				}
			})
		}
	}
}

// Another file of the user's is at a held name, and something is there in another case of
// it. Where the last look saw that very file at the name, or knew the other one, the other
// is a file as any. Else nobody can tell which of the two waits, and both do. So it is where
// what is at the name is in conflict with its removal from the scope.
func TestReport22AnotherFileAtAHeldName(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	both := []string{"H.md", "h.md"}
	write := func(p, holds string) func(e *env) error {
		return func(e *env) error { e.write("personal/"+p, holds); return nil }
	}
	saved := func(p, holds string) func(e *env) error {
		return func(e *env) error { saveByRename(e.t, e.path("personal/"+p), holds); return nil }
	}
	look := func(e *env) error { e.looks(1); return nil }
	start := func(e *env) error { e.restart(); return nil }
	for name, c := range map[string]struct {
		first func(e *env) error // before the first look: what is there then waits
		does  []func(e *env) error
		held  []string
		goes  string // what goes out, and no command was given
	}{
		"a new one":                                     {nil, []func(e *env) error{write("H.md", "NEW\n")}, []string{"h.md"}, "H.md"},
		"a new one, what is held is edited":             {nil, []func(e *env) error{write("H.md", "NEW\n"), write("h.md", "more\n")}, []string{"h.md"}, "H.md"},
		"what is held is saved as an editor does":       {nil, []func(e *env) error{saved("h.md", "more\n")}, []string{"h.md"}, ""},
		"a new one, a look, and what is held is saved":  {nil, []func(e *env) error{write("H.md", "NEW\n"), look, saved("h.md", "more\n")}, []string{"h.md"}, "H.md"},
		"a new one, and what is held is saved":          {nil, []func(e *env) error{write("H.md", "NEW\n"), saved("h.md", "more\n")}, both, ""},
		"a new one that is no text":                     {nil, []func(e *env) error{write("H.md", "\x00NEW\n")}, []string{"h.md"}, ""},
		"a copy of it":                                  {nil, []func(e *env) error{write("H.md", "SECRET\n")}, []string{"h.md"}, "H.md"},
		"a hard link of it":                             {nil, []func(e *env) error{linked("h.md", "H.md")}, both, ""},
		"it was renamed":                                {nil, []func(e *env) error{renamed("h.md", "H.md"), write("h.md", "NEW\n")}, both, ""},
		"it was renamed, and a file of the scope moved": {nil, []func(e *env) error{renamed("h.md", "H.md"), renamed("q.md", "h.md")}, both, ""},
		"it was renamed, and saved":                     {nil, []func(e *env) error{renamed("h.md", "H.md"), saved("H.md", "SECRET 2\n"), write("h.md", "NEW\n")}, both, ""},
		"it was renamed over one that a look knew":      {nil, []func(e *env) error{write("H.md", "NEW\n"), look, renamed("h.md", "H.md"), write("h.md", "NEW 2\n")}, both, ""},
		// What is saved may be given the number of the file that is gone.
		"it was saved, and renamed to one that a look knew": {nil, []func(e *env) error{write("H.md", "NEW\n"), look, func(e *env) error { e.remove("personal/H.md"); return nil }, saved("h.md", "SECRET 2\n"), renamed("h.md", "H.md"), write("h.md", "NEW 2\n")}, both, ""},
		"a new one, the Worker was off":                     {nil, []func(e *env) error{write("H.md", "NEW\n"), start}, both, ""},
		"it was renamed, the Worker was off":                {nil, []func(e *env) error{renamed("h.md", "H.md"), write("h.md", "NEW\n"), start}, both, ""},
		"a link, and a new file": {func(e *env) error { return os.Symlink("nowhere", e.path("personal/s.md")) },
			[]func(e *env) error{write("S.md", "NEW\n")}, []string{"h.md", "s.md"}, "S.md"},
		"a directory nobody can list, and a new one": {func(e *env) error { e.write("personal/m/s.md", "SECRET\n"); return e.shuts("m", 0)(e) },
			[]func(e *env) error{write("M/n.md", "NEW\n")}, []string{"h.md", "m"}, "M/n.md"},
		"a directory nobody can list was renamed, and a new one": {func(e *env) error { e.write("personal/m/s.md", "SECRET\n"); return e.shuts("m", 0)(e) },
			[]func(e *env) error{renamed("m", "M"), write("m/n.md", "NEW\n"), func(e *env) error { return e.shuts("M", 0)(e) }}, []string{"M", "h.md", "m", "m/n.md"}, ""},
	} {
		for _, conflicting := range []bool{false, true} {
			if conflicting && c.first != nil {
				continue // the row has a name of its own that waits
			}
			name, held := name, c.held
			if conflicting {
				name += ", in conflict"
				held = slices.DeleteFunc(slices.Clone(c.held), func(p string) bool { return p == "h.md" })
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				of := map[string]string{"z.md": "z\n", "q.md": "Q\n"}
				if conflicting {
					e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n", "h.md": "H\n"})
					e.looks(2)
				}
				e.write("personal/h.md", "SECRET\n")
				if c.first != nil {
					e.does(c.first)
				}
				e.plane.publish(e.personal, of)
				e.looks(2)
				e.does(c.does...)
				if name == "a new one" {
					e.looks(1)
					// A command remembers no look: it cannot tell the two apart, and says so.
					if a, err := Add(context.Background(), e.stateDir, []string{"h.md"}, false); err == nil || !strings.Contains(err.Error(), "H.md is there") {
						t.Errorf("the command says %v, %v", a, err)
					}
				}
				e.looks(4)
				if now := e.heldNow(); !slices.Equal(now, held) {
					t.Errorf("held %v, want %v", now, held)
				}
				if _, is := e.ledger(e.personal).Conflicts["h.md"]; is != conflicting {
					t.Errorf("in conflict: %v", is)
				}
				switch {
				case conflicting && strings.HasSuffix(name, "a file of the scope moved, in conflict"):
					// Its old name goes out first (ADR-037, item 20 of the table), as before.
					if e.publishes("SECRET") {
						t.Errorf("published at %v, and nobody asked", e.sentWith("SECRET"))
					}
				case c.goes == "":
					e.nothingPublished()
				case len(e.plane.published) == 0 || e.sentOf()[c.goes] == "":
					t.Errorf("%s does not go out: %s", c.goes, e.statusLines())
				}
				// What waits for nothing but that nobody could tell needs one command, once.
				if strings.Contains(name, "the Worker was off") {
					e.addOnly("H.md")
					e.looks(3)
					if slices.Contains(e.heldNow(), "H.md") || e.sentOf()["H.md"] == "" {
						t.Errorf("H.md was added: %s", e.statusLines())
					}
				}
				if name == "a new one that is no text" { // a look said of it what it is
					e.addOnly("h.md")
				}
			})
		}
	}
}

// Nothing below a directory without any right can be looked at, a name that waits neither:
// that is no error of the look, and the rest of the revision comes.
func TestReport22AHeldNameBelowADirectoryWithNoRights(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for name, mode := range map[string]fs.FileMode{"none": 0, "only to list it": 0o400} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/d/h.md", "SECRET\n")
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			e.looks(2)
			e.does(e.shuts("d", mode))
			for _, files := range []map[string]string{{"z.md": "z 2\n"}, {"z.md": "z 3\n", "d/h.md": "PEER\n"}} {
				e.plane.publish(e.personal, files)
				for range 3 {
					if err := e.once(); err != nil {
						t.Fatal(err)
					}
				}
				e.holds("personal/z.md", files["z.md"])
				if st := e.statusOf(e.personal); st.Unsynced["d/h.md"] != whyUnsafe || !slices.Contains(e.heldNow(), "d/h.md") {
					t.Errorf("not shown: %s", e.statusLines())
				}
			}
			e.does(e.shuts("d", 0o755))
			e.looks(3)
			e.holds("personal/d/h.md", "SECRET\n")
			e.nothingPublished()
		})
	}
}

// What is there in another case of a name that is held, and has a word of its own, waits by
// that word: it does not keep the user from letting go of the name.
func TestReport22WhatHasAWordOfItsOwnIsNotElsewhere(t *testing.T) {
	t.Parallel()
	there, held := map[string]bool{"h.md": true, "H.md": true}, map[string]bool{"H.md": true}
	word := map[string]conflict{"h.md": {}}
	for name, c := range map[string]struct {
		l    ledger
		free bool
	}{
		"no word":        {ledger{Held: held}, false},
		"held":           {ledger{Held: there}, true},
		"in conflict":    {ledger{Held: held, Conflicts: word}, true},
		"marked":         {ledger{Held: held, Uncertain: word}, true},
		"a look said it": {ledger{Held: held, Why: map[string]string{"h.md": whyUnsafe}}, true},
	} {
		if why := c.l.elsewhere("H.md", there, nil, nil); (why == "") != c.free {
			t.Errorf("%s: %q", name, why)
		}
	}
}

// A look remembers which objects stood at a name that waits and beside it, each by its
// number and its birth: Linux gives the number of a file that is gone to the next one.
func TestReport22WhichFileALookSaw(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "c.md": "C\n"})
	e.looks(2)
	e.write("personal/c.md", "MINE\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.write("personal/C.md", "NEW\n")
	e.looks(1)
	last := e.syncer.last[e.personal.ID]
	saw := last["c.md"]
	for _, at := range []string{"c.md", "C.md"} {
		if saw.ids[at] == "" || saw.made[at] == "" {
			t.Errorf("of %s: number %q, birth %q", at, saw.ids[at], saw.made[at])
		}
	}
	// Of a name the scope has no more, and of which the record says nothing, nothing.
	e.plane.publish(e.personal, map[string]string{"y.md": "y\n"})
	e.looks(2)
	if _, seen := last["z.md"]; seen || last["y.md"].id == "" {
		t.Errorf("remembered are %v", slices.Sorted(maps.Keys(last)))
	}
	was := sighting{ids: map[string]string{"h": "1", "H": "2"}, made: map[string]string{"h": "a", "H": "b"}}
	for name, c := range map[string]struct {
		ids, made map[string]string
		last      map[string]sighting
		want      bool
	}{
		"as it was":                   {was.ids, was.made, map[string]sighting{"h": was}, true},
		"another number at both":      {map[string]string{"h": "3", "H": "4"}, was.made, map[string]sighting{"h": was}, false},
		"another birth at both":       {was.ids, map[string]string{"h": "c", "H": "d"}, map[string]sighting{"h": was}, false},
		"the name is as it was":       {map[string]string{"h": "1", "H": "4"}, map[string]string{"h": "a", "H": "d"}, map[string]sighting{"h": was}, true},
		"the other one is as it was":  {map[string]string{"h": "3", "H": "2"}, map[string]string{"h": "c", "H": "b"}, map[string]sighting{"h": was}, true},
		"each has the other's number": {map[string]string{"h": "2", "H": "1"}, map[string]string{"h": "b", "H": "a"}, map[string]sighting{"h": was}, false},
		"nothing is remembered":       {was.ids, was.made, nil, false},
		"nothing is there":            {nil, nil, map[string]sighting{"h": {}}, false},
	} {
		if got := (tree{ids: c.ids, made: c.made, last: c.last}).distinct("h", "H"); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// What is held and is there, by its own name, is in conflict with the file a revision has
// for the name as soon as the record has that revision: 'config add' would send it over the
// other PC's, and does not.
func TestReport22WhatIsHeldAndThereIsInConflict(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "SECRET\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
	e.looks(2)
	e.endsAfterTheRecord(e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "h.md": "PEER\n"}).ID, "it stops")
	if l := e.ledger(e.personal); len(l.Conflicts) != 1 || l.Unplaced["h.md"] {
		t.Errorf("%v in conflict, %v not put there", l.Conflicts, l.Unplaced)
	}
	if a, err := Add(context.Background(), e.stateDir, []string{"h.md"}, false); err == nil {
		t.Errorf("added %v", a)
	}
	e.looks(3)
	e.holds("personal/h.md", "SECRET\n")
	e.nothingPublished()
}

// A file in conflict with the one of the revision that its user deletes is no file that is
// not seen: that it is gone is the user's side of the conflict, which the next revision
// leaves for them to decide.
func TestReport22AConflictWhoseFileIsGone(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"c.md": "1\n"})
	e.looks(2)
	e.plane.publish(e.personal, map[string]string{"c.md": "2\n"})
	e.write("personal/c.md", "MINE\n")
	e.looks(2)
	if len(e.ledger(e.personal).Conflicts) != 1 {
		t.Fatalf("no conflict: %s", e.statusLines())
	}
	e.remove("personal/c.md")
	// Stopped after the record: no look mends what it says.
	e.endsAfterTheRecord(e.plane.publish(e.personal, map[string]string{"c.md": "3\n"}).ID, "it stops")
	for _, when := range []string{"after the record", "after the looks"} {
		if when == "after the looks" {
			e.looks(3)
		}
		l := e.ledger(e.personal)
		if _, is := l.Conflicts["c.md"]; !is || l.Unplaced["c.md"] || len(l.Held) != 0 {
			t.Errorf("%s: %v in conflict, %v held, %v not put there", when, l.Conflicts, l.Held, l.Unplaced)
		}
	}
	e.holds("personal/c.md", "")
	e.nothingPublished()
}

// The same where the place the file went to cannot be listed, and where the look that saw
// it could not write down what it saw: what is at the name since is not known for the
// file that waits until both are done.
func TestReport22WhatALookSawIsWhatTheRecordHas(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	for _, how := range []string{"hidden", "hidden, and the scope had a file for the name", "not written down"} {
		for _, waits := range []string{"held", "in conflict with its removal"} {
			t.Run(how+", "+waits, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				if waits != "held" {
					e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "d/h.md": "H\n"})
					e.looks(2)
				}
				e.write("personal/d/h.md", "SECRET\n")
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				e.does(e.makes("D"), renamed("d/h.md", "D/h.md"))
				e.write("personal/d/h.md", "NEW\n")
				switch how {
				case "not written down":
					records := e.recordsOf(e.personal)
					t.Cleanup(func() { _ = os.Chmod(records, 0o700) })
					e.does(func(*env) error { return os.Chmod(records, 0o500) })
					if e.once() == nil {
						t.Error("the record was written")
					}
					e.does(func(*env) error { return os.Chmod(records, 0o700) })
				default:
					e.does(e.shuts("D", 0o300))
					e.looks(2)
					if how != "hidden" {
						e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "d/h.md": "PEER\n"})
						e.looks(2)
						e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
						e.looks(2)
					}
					e.does(e.shuts("D", 0o755))
				}
				e.looks(4)
				l := e.ledger(e.personal)
				if _, conflicting := l.Conflicts["d/h.md"]; !l.Held["D/h.md"] || !l.Held["d/h.md"] && !conflicting {
					t.Errorf("not both wait: %s", e.statusLines())
				}
				e.nothingPublished()
			})
		}
	}
}

// A file of the scope waits for nothing: what a look saw at its name is that file, also
// while a directory of the other case cannot be listed, and where it went is known.
func TestReport22AFileOfTheScopeBesideAHiddenDirectory(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	mayListAll(t)
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.write("personal/h.md", "SECRET\n")
	e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "d/q.md": "Q\n"})
	e.looks(2)
	e.does(e.makes("D"), e.shuts("D", 0o300))
	e.looks(1)
	saveByRename(t, e.path("personal/d/q.md"), "Q 2\n")
	e.looks(4)
	sent := len(e.plane.published)
	if sent == 0 || e.sentOf()["d/q.md"] == "" {
		t.Fatalf("the edit does not go out: %s", e.statusLines())
	}
	e.does(renamed("d/q.md", "h.md"))
	e.looks(2)
	e.does(e.shuts("D", 0o755)) // until then it may be there
	e.looks(4)
	if now := len(e.plane.published); now != sent {
		t.Errorf("the removal of the file that was moved to a held name goes out, and nobody asked: %s", e.statusLines())
	}
}

// filling is a name by which something waited, what became of that, and a revision that has
// a file for the name.
type filling struct{ where, before, how, does, next string }

func fillings(cased bool) (out []filling) {
	wheres := []string{"the same directory", "in conflict with its removal"}
	if cased && os.Geteuid() != 0 {
		wheres = append(wheres, "another directory", "a directory nobody can list")
	}
	hows := []string{""}
	if os.Geteuid() != 0 {
		hows = append(hows, afterTheRecord...)
	}
	for _, where := range wheres {
		for _, before := range []string{"", "gone", "added and gone"} {
			if before != "" && where != "the same directory" {
				continue
			}
			for _, how := range hows {
				for _, does := range []string{"", "add", "add --all", "--mine", "--theirs"} {
					for _, next := range []string{"", "the file of the revision goes", "the revision takes it away", "a file of the scope is moved there, and a start", "another revision, and a start"} {
						out = append(out, filling{where, before, how, does, next})
					}
				}
			}
		}
	}
	return out
}

// What was held or in conflict with its removal has another name by now, or none, a
// revision has a file for the name, the look that applies it ends early or not, and a
// command comes then. Whatever follows, it goes out only where it was let go of by the name
// it had, no file of the scope is removed for the other PCs while what it held waits here,
// and the status shows what waits (walker).
func TestWhatARevisionHasForAHeldName(t *testing.T) {
	t.Parallel()
	runs, _, _ := sampleOf(t, fillings(!insensitive(t)), 48)
	for _, c := range runs {
		t.Run(fmt.Sprintf("%+v", c), func(t *testing.T) {
			t.Parallel()
			base := map[string]string{"z.md": "z\n", "q.md": "Q!\n"}
			w := newWalker(t, rand.New(rand.NewPCG(0, 0)), base)
			from, to := "d/h.md", "d/H.md"
			if strings.Contains(c.where, "directory") && c.where != "the same directory" {
				to = "D/h.md"
			}
			if c.where == "in conflict with its removal" {
				l := w.ledger(w.personal)
				delete(l.Held, from)
				l.Conflicts = map[string]conflict{from: {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("SECRET2\n"))}}
				if err := l.save(w.recordsOf(w.personal)); err != nil {
					t.Fatal(err)
				}
				w.look(0)
			}
			switch {
			case c.before != "":
				if c.before != "gone" {
					w.add(from)
				}
				w.remove("personal/" + from)
				w.deleted = "SECRET2"
			case to == "d/H.md":
				w.recase(from, to)
			default:
				w.does(w.makes("D"), renamed(from, to))
			}
			if strings.HasPrefix(c.where, "a directory nobody") {
				w.does(w.shuts("D", 0o300))
			}
			next := with(base, from, "PEER\n", "z.md", "z2\n")
			rev := w.plane.publish(w.personal, next)
			if c.how == "" {
				w.look(0)
			} else {
				w.endsAfterTheRecord(rev.ID, c.how)
			}
			switch c.does {
			case "":
			case "add":
				w.add(from)
			case "add --all":
				w.add()
			default:
				w.resolve(from, c.does == "--mine")
			}
			w.judge(false)
			switch c.next {
			case "the file of the revision goes":
				if !slices.Contains(w.at("SECRET2"), to) || !insensitive(t) { // there both names are one file
					_ = os.Remove(w.path("personal/" + from))
				}
			case "the revision takes it away":
				w.plane.publish(w.personal, base)
			case "a file of the scope is moved there, and a start":
				w.move("q.md", from)
				w.restart()
			case "another revision, and a start":
				w.plane.publish(w.personal, with(next, from, "PEER 2\n"))
				w.restart()
			}
			for range 2 {
				w.look(0)
			}
			w.ends()
			if files := w.sentOf(); files != nil && !w.conflicted["Q!"] && !slices.ContainsFunc(slices.Collect(maps.Values(files)), func(holds string) bool { return strings.Contains(holds, "Q!") }) {
				t.Errorf("what q.md held is gone for the other PCs, and nobody asked: %v", files)
			}
		})
	}
}
