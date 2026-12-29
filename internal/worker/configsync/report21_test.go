//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// The sequences the reports of round 21 give. What each showed at 3adbff4 is in
// context/evidence/P1-003J.

// R21-H1 and L21-1: the writing of a --theirs fails, and the path holds what the scope has
// all the same, or nothing where the scope has nothing. A command that says it failed ends
// no word of the record, and one that says it is done leaves none, has the scope's file
// there as one of its own, and has put nothing of the user's away without a word.
func TestReport21TheirsThatMeetsWhatTheScopeHas(t *testing.T) {
	t.Parallel()
	const own, theirs, saved = "mine\n", "theirs\n", "SAVED\n"
	type at struct{ step, does string }
	for name, c := range map[string]struct {
		agreed, linked bool
		user           []at // what the user does at each step, in this order
		fails          string
	}{
		"1: the scope's content is saved before the move":        {agreed: true, user: []at{{"rename", "saves theirs"}}},
		"2: another save, then the scope's content":              {agreed: true, user: []at{{"rename", "saves"}, {"held", "saves theirs"}}},
		"2: the scope's content is saved after the move":         {agreed: true, user: []at{{"after", "saves theirs"}}},
		"2: the file put there gets another time":                {agreed: true, user: []at{{"after", "touches"}}},
		"2: another save, then nothing":                          {user: []at{{"rename", "saves"}, {"held", "removes"}}},
		"2: a save nobody can read, and the scope has no file":   {user: []at{{"rename", "saves, closed"}}},
		"2: a save nobody can read after, the scope has no file": {user: []at{{"after", "saves, closed"}, {"held", "removes"}}},
		"4: the scope's content by the other name":               {agreed: true, linked: true, user: []at{{"stage", "writes theirs in place"}}, fails: "stage"},
		"4: the scope's content by the other name, prepared":     {agreed: true, linked: true, user: []at{{"commit", "writes theirs in place"}}},
		"4: removed before the move, the scope has no file":      {user: []at{{"commit", "removes"}}},
	} {
		for _, says := range []word{0, saysConflict, saysLook, saysApp} {
			if says == 0 && !c.agreed || says == saysLook && !c.agreed {
				continue // nothing to resolve; and a look marks what the revision has
			}
			t.Run(fmt.Sprintf("%s, the record says %04b", name, says), func(t *testing.T) {
				t.Parallel()
				if strings.Contains(name, "nobody can read") && os.Geteuid() == 0 {
					t.Skip("as root every file can be read")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base, want := map[string]string{"z.md": "z\n"}, ""
				if c.agreed {
					base["a.md"], want = theirs, theirs
				}
				if c.linked {
					e.write("personal/h.md", own)
				}
				e.plane.publish(e.personal, base)
				e.looks(2)
				path := e.path("personal/a.md")
				if c.linked {
					e.does(linked("h.md", "a.md"))
				} else {
					e.write("personal/a.md", own)
				}
				l, has := e.ledger(e.personal), absent
				if c.agreed {
					has = sha256Hex([]byte(theirs))
				}
				switch mine := sha256Hex([]byte(own)); says {
				case saysConflict:
					l.Conflicts = map[string]conflict{"a.md": {Base: sha256Hex([]byte("was\n")), Mine: mine, Theirs: has}}
				case saysLook:
					l.Uncertain = map[string]conflict{"a.md": {Base: has, Mine: mine, Theirs: has}}
				case saysApp:
					l.Uncertain = map[string]conflict{"a.md": {Base: sha256Hex([]byte("was\n")), Mine: mine, Theirs: has}}
				}
				if err := l.save(e.recordsOf(e.personal)); err != nil {
					t.Fatal(err)
				}
				e.restart()
				if says != 0 {
					e.looks(1) // the record is one a look leaves
				}
				next, marked, before := c.user, false, e.ledger(e.personal).Uncertain["a.md"]
				_, err := e.commanded(func(step, _ string) error {
					now, is := e.ledger(e.personal).Uncertain["a.md"]
					marked = marked || is && now != before
					if len(next) == 0 || step != next[0].step {
						return nil
					}
					does := next[0].does
					switch next = next[1:]; does {
					case "saves":
						saveByRename(t, path, saved)
					case "saves, closed":
						saveByRename(t, path, saved)
						return os.Chmod(path, 0)
					case "saves theirs":
						saveByRename(t, path, theirs)
					case "writes theirs in place":
						e.write("personal/h.md", theirs)
					case "touches":
						return os.Chtimes(path, time.Time{}, time.Now().Add(-48*time.Hour))
					case "removes":
						_ = os.Remove(path)
					}
					if step == c.fails {
						return errors.New("the disk said no")
					}
					return nil
				}, func(d *desk) error {
					_, err := d.resolve(context.Background(), "a.md", false, says == saysConflict, d.l.marks("a.md"))
					return err
				})
				now, holds := wordOf(e.ledger(e.personal), "a.md"), fileHoldsOrNone(e.path("personal"), "a.md")
				t.Logf("not reached %v; it says %v; the record says %04b, the path holds %q", next, err, now, holds)
				if err != nil && says&^saysLook&^now != 0 || err != nil && says == saysLook && now == 0 {
					t.Errorf("it failed, and the record said %04b and says %04b", says, now)
				}
				if err != nil {
					return
				}
				if now != 0 || marked || holds != want {
					t.Errorf("it is done, and the record says %04b (a mark was made meanwhile: %v), the path holds %q", now, marked, holds)
				}
				if a, aerr := os.Lstat(path); c.linked && aerr == nil {
					if h, herr := os.Lstat(e.path("personal/h.md")); herr == nil && os.SameFile(a, h) {
						t.Error("it is done, and the path is another name of the file that waits still")
					}
				}
				_ = filepath.WalkDir(e.path("personal/"+asideDir), func(p string, d os.DirEntry, _ error) error {
					if d != nil && d.Type().IsRegular() {
						_ = os.Chmod(p, 0o644)
					}
					return nil
				})
				for p, text := range filesBelow(t, e.path("personal")) {
					if text == saved && strings.HasPrefix(p, asideDir+"/") {
						t.Errorf("it is done, and a save of that instant is at %s without a word", p)
					}
				}
			})
		}
	}
}

// M21-1 and what is like it: q.md is moved to a name that waits since then, a revision comes
// in, and the look that applies it stops, or fails, before it has looked at what is there. By
// then the record may say that the name waits: because the application says so of what is at
// it (a path the revision takes away and that never had its file here, one that did not hold
// what was put there), or of what had it in another case, which the revision fills. Nobody
// asked to remove q.md.
func TestReport21AStopWhileARevisionIsApplied(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n", "q.md": "Q\n", "u.md": "u\n"}
	for name, c := range map[string]struct {
		first  func(e *env)
		record func(l *ledger)
		move   func(e *env) error
		at     string // the step and path of the application at which the user moves it; else before
		next   map[string]string
		cased  bool
	}{
		"into a directory at a held name": {
			first: func(e *env) { e.write("personal/h", "held\n") },
			move: func(e *env) error {
				return errors.Join(os.Remove(e.path("personal/h")), os.Mkdir(e.path("personal/h"), 0o755), renamed("q.md", "h/q.md")(e))
			},
			next: with(base, "z.md", "z2\n"),
		},
		"into a held directory, listed by then": {
			first: func(e *env) {
				e.write("personal/h/i.md", "held\n")
				e.does(func(e *env) error { return os.Chmod(e.path("personal/h"), 0) })
			},
			move: func(e *env) error {
				return errors.Join(os.Chmod(e.path("personal/h"), 0o755), renamed("q.md", "h/q.md")(e))
			},
			next: with(base, "z.md", "z2\n"),
		},
		"onto the other case of a held name": {
			first: func(e *env) { e.write("personal/h.md", "held\n") },
			move: func(e *env) error {
				return errors.Join(os.Remove(e.path("personal/h.md")), renamed("q.md", "H.md")(e))
			},
			next: with(base, "z.md", "z2\n"),
		},
		"onto the other case of a held name, which the revision fills": {
			first: func(e *env) { e.write("personal/h.md", "held\n") },
			move: func(e *env) error {
				return errors.Join(os.Remove(e.path("personal/h.md")), renamed("q.md", "H.md")(e))
			},
			next: with(base, "h.md", "of another PC\n"), cased: true,
		},
		"onto the other case of a name in conflict with its removal, which the revision fills": {
			first: func(e *env) { e.write("personal/h.md", "held\n") },
			record: func(l *ledger) {
				delete(l.Held, "h.md")
				l.Conflicts = map[string]conflict{"h.md": {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("held\n"))}}
			},
			move: func(e *env) error {
				return errors.Join(os.Remove(e.path("personal/h.md")), renamed("q.md", "H.md")(e))
			},
			next: with(base, "h.md", "of another PC\n"), cased: true,
		},
		"onto a path the revision takes away, and that never had its file here": {
			record: func(l *ledger) { l.Unplaced = map[string]bool{"u.md": true} },
			move:   renamed("q.md", "u.md"),
			next:   map[string]string{"z.md": "z\n", "q.md": "Q\n"},
		},
		"onto a path the revision changes, in that instant": {
			move: renamed("q.md", "u.md"), at: "after u.md",
			next: with(base, "u.md", "u2\n", "z.md", "z2\n"),
		},
	} {
		for _, step := range []string{"", "journal", "stage", "after", "record", "recorded", "unlink"} {
			for _, how := range []string{"stops", "fails"} {
				for _, before := range []bool{false, true} {
					if step == "" && how == "fails" {
						continue
					}
					t.Run(fmt.Sprintf("%s, %q %s, a start before %v", name, step, how, before), func(t *testing.T) {
						t.Parallel()
						if c.cased {
							caseCounts(t)
						}
						if strings.Contains(name, "listed") && os.Geteuid() == 0 {
							t.Skip("as root every directory can be listed")
						}
						e := newEnv(t)
						e.plane.scopes = []*Scope{e.personal}
						t.Cleanup(func() { _ = os.Chmod(e.path("personal/h"), 0o755) })
						if c.first != nil {
							c.first(e)
						}
						e.plane.publish(e.personal, base)
						e.looks(3)
						if c.record != nil {
							l := e.ledger(e.personal)
							if c.record(&l); l.Unplaced["u.md"] {
								e.remove("personal/u.md")
							}
							if err := l.save(e.recordsOf(e.personal)); err != nil {
								t.Fatal(err)
							}
						}
						moved := c.at == ""
						if moved {
							e.does(c.move)
						}
						e.plane.publish(e.personal, c.next)
						if before {
							e.restart()
						}
						hit := step == ""
						e.syncer.fault = func(s, p string) error {
							if !moved && s+" "+p == c.at {
								moved = true
								e.does(c.move)
							}
							if hit || s != step || !moved {
								return nil
							}
							if hit = true; how == "stops" {
								panic(crash{})
							}
							return errors.New("the disk said no")
						}
						func() {
							defer func() {
								if r := recover(); r != nil {
									if _, ours := r.(crash); !ours {
										panic(r)
									}
									e.restart()
								}
							}()
							_ = e.once()
						}()
						e.syncer.fault = nil
						if step == "" {
							e.restart()
						}
						e.someLooks(7)
						// (Where the look that could not apply it went on, u.md came to be in conflict:
						// ADR-037, item 20, BL-301. Of that name nobody asks this.)
						_, known := e.ledger(e.personal).Conflicts["u.md"]
						for i := range e.plane.published {
							if files := e.plane.sentFiles(t, i); files["q.md"] == "" && !known {
								t.Errorf("reached %v: q.md is removed for the other PCs, and nobody asked; held %v, marked %v", hit, e.heldNow(), e.unsure(e.personal))
								break
							}
						}
						t.Logf("reached %v; held %v, marked %v, conflicts %v", hit, e.heldNow(), e.unsure(e.personal), e.ledger(e.personal).Conflicts)
					})
				}
			}
		}
	}
}

// R21-M1: what is held has its name in another case, and a revision fills the one it had.
// Nobody asked to publish it: it waits by the name it has now, also where that could not be
// seen when the revision was applied, or the look that applied it stopped; and also once the
// file of the revision is gone, which was all that kept the other from going out.
func TestReport21WhatIsHeldWaitsByItsNameNow(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	for _, c := range []struct{ from, to, shut string }{
		{"h.md", "H.md", ""}, {"d/h.md", "d/H.md", ""}, {"d/h.md", "d/H.md", "d"},
		{"d/h.md", "D/h.md", ""}, {"d/h.md", "D/h.md", "D"},
	} {
		for _, says := range []word{saysHeld, saysConflict} {
			// The first time is in the application of the revision, which leaves the name alone;
			// the second where the look, which found what waits, puts the file there.
			for _, step := range []string{"", "after", "record", "recorded", "unlink", "2 stage", "2 after", "2 held"} {
				t.Run(fmt.Sprintf("%+v, the record says %04b, stopped at %q", c, says, step), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.write("personal/"+c.from, "held\n")
					base := map[string]string{"z.md": "z\n"}
					e.plane.publish(e.personal, base)
					e.looks(3)
					if says == saysConflict {
						l := e.ledger(e.personal)
						l.Held = nil
						l.Conflicts = map[string]conflict{c.from: {Base: sha256Hex([]byte("was\n")), Mine: sha256Hex([]byte("held\n"))}}
						if err := l.save(e.recordsOf(e.personal)); err != nil {
							t.Fatal(err)
						}
					}
					e.does(func(e *env) error { return os.MkdirAll(filepath.Dir(e.path("personal/"+c.to)), 0o755) }, renamed(c.from, c.to))
					e.plane.publish(e.personal, with(base, c.from, "of another PC\n", "z.md", "z2\n"))
					shut := func(mode os.FileMode) {
						if c.shut != "" {
							e.does(func(e *env) error { return os.Chmod(e.path("personal/"+c.shut), mode) })
						}
					}
					shut(0o300)
					t.Cleanup(func() { _ = os.Chmod(e.path("personal/"+c.shut), 0o755) })
					hit, times := step == "", 1
					if at, second := strings.CutPrefix(step, "2 "); second {
						step, times = at, 2
					}
					e.syncer.fault = func(s, p string) error {
						if s == step && !hit {
							if times--; times == 0 {
								hit = true
								panic(crash{})
							}
						}
						return nil
					}
					var err error
					func() {
						defer func() {
							if r := recover(); r != nil {
								if _, ours := r.(crash); !ours {
									panic(r)
								}
								e.restart()
							}
						}()
						err = e.once()
					}()
					e.syncer.fault = nil
					if !hit && c.shut == "" {
						t.Error("not stopped there")
					}
					e.recordIsRight(e.ledger(e.personal), false)
					there := fileHoldsOrNone(e.path("personal"), c.from)
					e.someLooks(2) // shut still
					if now := fileHoldsOrNone(e.path("personal"), c.from); c.shut != "" && there+now != "" {
						t.Errorf("%s was filled with %q before a look had found what waits by that name", c.from, there+now)
					}
					shut(0o755)
					e.someLooks(5)
					between := e.heldNow()
					if !slices.Equal(between, []string{c.to}) {
						t.Errorf("held %v", between)
					}
					_ = os.Remove(e.path("personal/" + c.from))
					e.someLooks(5)
					t.Logf("reached %v; the look says %v; %s held %q; held %v, then %v", hit, err, c.from, there, between, e.heldNow())
					if got := e.sentWith("held"); got != nil {
						t.Errorf("published at %v, and nobody asked", got)
					}
				})
			}
		}
	}
}

// R21-L1: what is the Worker's own is no name of the scope, whatever stands there, and
// takes nothing beside it out of the count.
func TestReport21TheWorkersOwnNamesAreNoFilesOfTheScope(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, p := range []string{markFile, asideDir + "/1-0/a.md", asideDir + "/removed", asideDir + "/z.md", "b.md", "a/c.md", tmpDir} {
		if err := errors.Join(os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755), os.WriteFile(filepath.Join(dir, p), nil, 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	files, kept, _, shut := tree{root: root}.names()
	if want := map[string]bool{"b.md": true, "a/c.md": true}; !maps.Equal(files, want) || !slices.Equal(kept, []string{asideDir + "/1-0/a.md", asideDir + "/z.md"}) || len(shut) > 0 {
		t.Errorf("files %v, kept %v, not listed %v", files, kept, shut)
	}
}
