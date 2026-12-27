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
)

// The record or the revision has a word of a file, and a directory above that
// file is no directory any more: a file or a link stands there, wherever the
// link leads (a directory kept elsewhere and linked into its place is a usual
// thing), or it cannot be passed. That is an answer: nothing can be said of
// the file, and it is no failure. So every look goes on with the rest of the
// scope, the word stays, the file is not sent and not taken for removed, and
// nothing is lost of what was moved away or put there. For the words "held"
// and "refused" every look failed instead, and the scope was followed no
// more; or, where the link led to a directory that has a directory of the
// file's name, the word was dropped and the file published once it was back
// (X17-3).
//
// Every word, in both scopes, times every thing that can stand there, at the
// directory of the file and at the one above, times what the other PC does
// with the file meanwhile. The things of one word are directories of one PC.
func TestR17AKnownNameBelowWhatIsNoDirectory(t *testing.T) {
	t.Parallel()
	const mine, theirs = "mine\n", "theirs\n"
	word := func(m map[string]bool, p string) map[string]bool {
		if m == nil {
			m = map[string]bool{}
		}
		m[p] = true
		return m
	}
	marked := func(m map[string]conflict, p string, c conflict) map[string]conflict {
		if m == nil {
			m = map[string]conflict{}
		}
		m[p] = c
		return m
	}
	base := sha256Hex([]byte("base\n"))
	words := []struct {
		name  string
		both  bool // of the shared scope too
		inRev bool // the revision has the file
		say   func(l *ledger, p, self string)
		has   func(l ledger, p string) bool // nil: there is no word to stay
	}{
		{"held", false, false, func(l *ledger, p, _ string) {
			l.Held = word(l.Held, p)
			l.Why[p] = whyHeld
		}, func(l ledger, p string) bool { return l.Held[p] }},
		{"held, never read", false, false, func(l *ledger, p, _ string) {
			l.Held = word(l.Held, p)
			l.Why[p] = whyUnsafe
		}, func(l ledger, p string) bool { return l.Held[p] }},
		{"refused", false, false, func(l *ledger, p, _ string) {
			if l.RefusedFiles == nil {
				l.RefusedFiles = map[string]refusedFile{}
			}
			l.RefusedFiles[p] = refusedFile{SHA256: sha256Hex([]byte(mine)), Rule: "content.secret"}
		}, func(l ledger, p string) bool { return l.RefusedFiles[p].Rule != "" }},
		{"in conflict", false, true, func(l *ledger, p, _ string) {
			l.Conflicts = marked(l.Conflicts, p, conflict{Base: base, Mine: sha256Hex([]byte(mine)), Theirs: l.Files[p]})
		}, func(l ledger, p string) bool { return l.Conflicts[p] != conflict{} }},
		{"in conflict, removed there", false, false, func(l *ledger, p, _ string) {
			l.Conflicts = marked(l.Conflicts, p, conflict{Base: base, Mine: sha256Hex([]byte(mine))})
		}, func(l ledger, p string) bool { return l.Conflicts[p] != conflict{} }},
		{"uncertain", true, true, func(l *ledger, p, self string) {
			l.Uncertain = marked(l.Uncertain, p, conflict{Base: l.Files[p], Mine: sha256Hex([]byte(mine)), Theirs: l.Files[p], In: self})
		}, func(l ledger, p string) bool { return l.Uncertain[p] != conflict{} }},
		{"not put here", false, true, func(l *ledger, p, _ string) {
			l.Unplaced = word(l.Unplaced, p)
		}, func(l ledger, p string) bool { return l.Unplaced[p] }},
		{"changed here", true, true, nil, nil},
		{"as the revision has it", true, true, nil, nil},
	}
	// What stands at the directory at, whose content is at aside now; up leads
	// from at to the top of the scope.
	stands := []struct {
		name string
		put  func(top, at, aside, up, file string) error
	}{
		{"a file", func(_, at, _, _, _ string) error { return os.WriteFile(at, []byte("a file\n"), 0o644) }},
		{"a link to a file", func(_, at, _, up, _ string) error { return os.Symlink(up+"z.md", at) }},
		{"a link to nothing", func(_, at, _, _, _ string) error { return os.Symlink("nowhere", at) }},
		{"a link to itself", func(_, at, _, _, _ string) error { return os.Symlink(filepath.Base(at), at) }},
		{"a link to where it is now", func(_, at, aside, _, _ string) error { return os.Symlink(aside, at) }},
		{"a link to an empty directory here", func(top, at, _, up, _ string) error {
			return errors.Join(os.MkdirAll(top+"/empty", 0o755), os.Symlink(up+"empty", at))
		}},
		{"a link to a directory here that has a directory of its name", func(top, at, _, up, file string) error {
			return errors.Join(os.MkdirAll(top+"/other/"+file, 0o755), os.Symlink(up+"other", at))
		}},
		{"a directory that cannot be passed", nil},
	}
	for _, kind := range []string{"personal", "shared"} {
		for _, w := range words {
			if kind == "shared" && !w.both {
				continue
			}
			for _, there := range []string{"nothing", "changes it", "removes it"} {
				t.Run(kind+", "+w.name+", and there "+there, func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.shared
					if kind == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					type cell struct {
						name, p, above, aside string
						closed                bool
						put                   func(top, at, aside, up, file string) error
					}
					var cells []cell
					rev := map[string]string{"z.md": "z\n"}
					for i, s := range stands {
						if s.put == nil && os.Geteuid() == 0 {
							continue // root passes everywhere
						}
						for k, above := range []string{fmt.Sprintf("d%d/e", i), fmt.Sprintf("u%d", i)} {
							c := cell{s.name, above + "/x.md", above, e.path(fmt.Sprintf("aside-%d-%d", i, k)), s.put == nil, s.put}
							if k == 1 {
								c.p = above + "/e/x.md"
							}
							cells = append(cells, c)
							if w.inRev {
								rev[c.p] = theirs
							}
						}
					}
					must := func(errs ...error) {
						t.Helper()
						if err := errors.Join(errs...); err != nil {
							t.Fatal(err)
						}
					}
					looks := func(when string) {
						t.Helper()
						for i := range 4 {
							if err := e.syncer.Once(context.Background()); err != nil {
								t.Fatalf("look %d %s: %v", i+1, when, err)
							}
						}
					}
					e.plane.publish(sc, rev)
					e.looks(2)
					root, err := os.OpenRoot(e.path(kind))
					must(err)
					defer root.Close()
					self, err := tree{root: root}.self()
					must(err)
					l := e.ledger(sc)
					if l.Why == nil {
						l.Why = map[string]string{}
					}
					holds := mine
					if w.name == "as the revision has it" {
						holds = theirs
					}
					for _, c := range cells {
						e.write(kind+"/"+c.p, holds)
						if w.say != nil {
							w.say(&l, c.p, self)
						}
					}
					must(l.save(e.recordsOf(sc)))
					for _, c := range cells {
						at := e.path(kind + "/" + c.above)
						if c.closed {
							must(os.Chmod(at, 0))
							t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
							continue
						}
						must(os.Rename(at, c.aside), c.put(e.path(kind), at, c.aside, strings.Repeat("../", strings.Count(c.above, "/")), strings.TrimPrefix(c.p, c.above+"/")))
					}
					e.restart()
					// The other PC, and a new file here.
					head := func(files map[string]string) map[string]string {
						for i, s := range e.plane.published {
							if s.commit == sc.Head.GitCommit {
								return maps.Clone(e.plane.sentFiles(t, i))
							}
						}
						return maps.Clone(files)
					}
					next := func(holds string) {
						rev = head(rev)
						rev["z.md"] += "more\n"
						for _, c := range cells {
							switch holds {
							case "-":
								delete(rev, c.p)
							case "":
							default:
								rev[c.p] = holds
							}
						}
						e.plane.publish(sc, rev)
					}
					e.write(kind+"/new.md", "new\n")
					switch there {
					case "nothing":
						next("")
					case "changes it":
						next("theirs again\n")
					case "removes it":
						if !w.inRev {
							next(theirs)
							looks("once it was added there")
						}
						next("-")
					}
					sentBefore := len(e.plane.published)
					looks("with something else in the place of the directory")
					if got := fileHoldsOrNone(e.path(kind), "z.md"); got != rev["z.md"] {
						t.Errorf("z.md holds %q, and the revision has %q: the rest of the scope is not followed", got, rev["z.md"])
					}
					if _, sent := head(rev)["new.md"]; kind == "personal" && !sent {
						t.Error("a new file beside them is not sent")
					}
					l = e.ledger(sc)
					for _, c := range cells {
						if w.has != nil && there == "nothing" && !w.has(l, c.p) {
							t.Errorf("%s at %s: the record does not say of %s any more that it is %s", c.name, c.above, c.p, w.name)
						}
						for i := sentBefore; i < len(e.plane.published); i++ {
							if got := e.plane.sentFiles(t, i)[c.p]; got != rev[c.p] {
								t.Errorf("%s at %s: %s was sent as %q, and the revision has %q", c.name, c.above, c.p, got, rev[c.p])
							}
						}
						if !c.closed {
							if got := fileHoldsOrNone(c.aside, strings.TrimPrefix(c.p, c.above+"/")); got != holds {
								t.Errorf("%s at %s: the file moved away holds %q", c.name, c.above, got)
							}
						}
						if got, _ := os.ReadFile(e.path(kind + "/" + c.above)); c.name == "a file" && string(got) != "a file\n" {
							t.Errorf("the file at %s holds %q", c.above, got)
						}
					}
					// The directories back in their places: what waited waits. (Not
					// where the file was added and removed there meanwhile: what is
					// put there after a removal is a new file.)
					sentBefore = len(e.plane.published)
					for _, c := range cells {
						at := e.path(kind + "/" + c.above)
						if c.closed {
							must(os.Chmod(at, 0o755))
							continue
						}
						must(os.Remove(at), os.Rename(c.aside, at))
					}
					looks("with the directories back")
					if w.has == nil || there == "removes it" {
						return
					}
					for i := sentBefore; i < len(e.plane.published); i++ {
						for p, c := range e.plane.sentFiles(t, i) {
							if c == mine && slices.ContainsFunc(cells, func(c cell) bool { return c.p == p }) {
								t.Errorf("%s was published, and nobody asked for it", p)
							}
						}
					}
				})
			}
		}
	}
}
