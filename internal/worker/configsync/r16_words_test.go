//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"
)

// Every word the record has of a name, times what a revision of another PC does
// to it, where the file is here under another case of that name: with what it
// held, and with something else. (What the words say of the other things that
// can stand there: TestR15WhatStandsAtANameTheRecordKnows.) It is published
// where nobody else has a say: the name was agreed on and the revision leaves
// it, or it is to go again, by its new name, though it was refused by the old;
// or the revision has what is here. In every other cell nothing of it goes, the
// file is as it was, and the record or the status names it. The cells of a
// scope are files of one directory.
func TestR16NoWordLetsARenamedFileGoUnasked(t *testing.T) {
	t.Parallel()
	mine, blind := sha256Hex([]byte("mine\n")), caseBlind(t)
	words := []struct {
		name, theirs string
		say          func(l *ledger, p, self string)
	}{
		{"agreed", "mine\n", func(*ledger, string, string) {}},
		{"conflict, changed there", "theirs\n", func(l *ledger, p, _ string) {
			l.Conflicts[p] = conflict{Base: sha256Hex([]byte("b")), Mine: mine, Theirs: l.Files[p]}
		}},
		{"conflict, removed there", "", func(l *ledger, p, _ string) {
			l.Conflicts[p] = conflict{Base: sha256Hex([]byte("b")), Mine: mine}
		}},
		{"held", "", func(l *ledger, p, _ string) { l.Held[p], l.Why[p] = true, whyHeld }},
		{"refused", "", func(l *ledger, p, _ string) {
			l.RefusedFiles[p] = refusedFile{SHA256: mine, Rule: "content.secret"}
		}},
		{"unplaced", "theirs\n", func(l *ledger, p, _ string) { l.Unplaced[p] = true }},
		{"uncertain", "theirs\n", func(l *ledger, p, self string) {
			l.Uncertain[p] = conflict{Mine: mine, Theirs: l.Files[p], In: self}
		}},
	}
	type cell struct {
		word, act, p, up, holds string
	}
	for _, scope := range []string{"personal", "shared"} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.personal
			if scope == "shared" {
				sc = e.shared
			}
			e.plane.scopes = []*Scope{sc}
			files := map[string]string{"z.md": "z\n"}
			var cells []cell
			var say []func(l *ledger, self string)
			for _, w := range words {
				if scope == "shared" && w.name != "agreed" && w.name != "uncertain" {
					continue
				}
				for _, act := range []string{"leaves", "changes", "removes", "adds", "as here"} {
					if (act == "changes" || act == "removes") && w.theirs == "" || act == "adds" && w.theirs != "" || act == "as here" && w.name == "agreed" {
						continue
					}
					for _, holds := range []string{"mine\n", "other\n"} {
						p := fmt.Sprintf("w%02d.md", len(cells))
						cells = append(cells, cell{w.name, act, p, strings.ToUpper(p[:1]) + p[1:], holds})
						say = append(say, func(l *ledger, self string) { w.say(l, p, self) })
						if w.theirs != "" {
							files[p] = w.theirs
						}
					}
				}
			}
			e.plane.publish(sc, files)
			e.looks(2)
			root, err := os.OpenRoot(e.path(scope))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			self, err := tree{root: root}.self()
			if err != nil {
				t.Fatal(err)
			}
			l := e.ledger(sc)
			l.Conflicts, l.Uncertain, l.RefusedFiles = map[string]conflict{}, map[string]conflict{}, map[string]refusedFile{}
			l.Held, l.Unplaced, l.Why = map[string]bool{}, map[string]bool{}, map[string]string{}
			next := maps.Clone(files)
			next["z.md"] = "z2\n"
			for i, c := range cells {
				say[i](&l, self)
				// What is here has the case it has from the start: no look saw
				// it by the old one.
				if err := errors.Join(os.RemoveAll(e.path(scope+"/"+c.p)), os.WriteFile(e.path(scope+"/"+c.up), []byte(c.holds), 0o644)); err != nil {
					t.Fatal(err)
				}
				switch c.act {
				case "changes", "adds":
					next[c.p] = "new\n"
				case "removes":
					delete(next, c.p)
				case "as here":
					next[c.p] = "mine\n"
				}
			}
			if err := l.save(e.recordsOf(sc)); err != nil {
				t.Fatal(err)
			}
			e.restart()
			e.plane.publish(sc, next)
			e.looks(4)
			sent := map[string]string{}
			if scope == "shared" {
				e.nothingPublished()
			} else if n := len(e.plane.published); n != 1 {
				t.Fatalf("published %d times, want once", n)
			} else if sent = e.plane.sentFiles(t, 0); sent["z.md"] != "z2\n" {
				t.Errorf("published z.md as %q", sent["z.md"])
			}
			l = e.ledger(sc)
			for _, c := range cells {
				t.Run(fmt.Sprintf("%s, a revision %s, here %q", c.word, c.act, c.holds), func(t *testing.T) {
					if got := fileHoldsOrNone(e.path(scope), c.up); got != c.holds {
						t.Errorf("here it holds %q, want %q", got, c.holds)
					}
					if scope == "shared" {
						return
					}
					// (Where the two names are of two files, nothing is at the
					// one in conflict, and the user is still to say so.)
					if c.act == "leaves" && (c.word == "agreed" || c.word == "refused") ||
						c.act == "as here" && c.word == "conflict, changed there" && c.holds == "mine\n" && blind {
						if sent[c.up] != c.holds || sent[c.p] != "" {
							t.Errorf("published %q as %q and %q as %q, want it by its new name alone", c.up, sent[c.up], c.p, sent[c.p])
						}
						return
					}
					if sent[c.up] != "" || sent[c.p] != next[c.p] {
						t.Errorf("published %q as %q and %q as %q, and the revision has %q", c.up, sent[c.up], c.p, sent[c.p], next[c.p])
					}
					said, conflicting := l.Conflicts[c.p]
					_, waits := l.Uncertain[c.p]
					if !conflicting && !waits && !l.Held[c.up] && l.Why[c.up] == "" {
						t.Errorf("the status does not name it: %q", l.Why[c.p])
					}
					here := sha256Hex([]byte(c.holds))
					if !blind {
						here = absent
					}
					if conflicting && !l.Unplaced[c.p] && said.Mine != here {
						t.Errorf("the conflict says %+v, and %q is here", said, c.holds)
					}
				})
			}
		})
	}
}

// A held file gives way to a directory of its name. Within one look that may be
// the directory that was here from the start, and what is in it is held,
// whether a file was read at the name before or not, and whether a revision
// comes or not (Codex R15-H4 in round 16). Once a look saw nothing at the name,
// a directory made there is new, and its files go, if it was a file that was read
// there before: else it may be that directory, moved away and back.
func TestR16ADirectoryAtAHeldName(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, read := range []bool{true, false} {
		for _, meanwhile := range []string{"nothing", "a revision", "a look"} {
			t.Run(fmt.Sprintf("read %v, meanwhile %s", read, meanwhile), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/w.md", "mine\n")
				if !read {
					_ = os.Chmod(e.path("personal/w.md"), 0)
				}
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				e.looks(2)
				e.remove("personal/w.md")
				if meanwhile == "a look" {
					e.looks(1)
				}
				e.write("personal/w.md/x.md", "new\n")
				if meanwhile == "a revision" {
					e.plane.publish(e.personal, map[string]string{"z.md": "z2\n"})
				}
				e.looks(4)
				sent := map[string]string{}
				if len(e.plane.published) > 0 {
					sent = e.plane.sentFiles(t, 0)
				}
				l := e.ledger(e.personal)
				if goes := meanwhile == "a look" && read; (sent["w.md/x.md"] == "new\n") != goes || l.Held["w.md/x.md"] == goes {
					t.Errorf("published %q, held %v, the status says %v", sent, l.Held, l.Why)
				}
			})
		}
	}
}
