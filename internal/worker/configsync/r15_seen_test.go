//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// What the record says of a path (held, in conflict, refused, not put here,
// waiting for the user) is judged by what is seen there. While the file
// cannot be seen (it cannot be read, a link stands there, its directory
// cannot be listed) every word stays; and when it can, the scope comes to
// what it would have come to had it been seen all the while (Codex R15-H2 and
// H4 as a class).
func TestR15AWordOfTheRecordStaysWhileTheFileIsNotSeen(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	const p = "d/w.md"
	words := map[string]func(l *ledger, sum, self string){
		"held": func(l *ledger, _, _ string) { l.Held = map[string]bool{p: true} },
		"conflict": func(l *ledger, sum, _ string) {
			l.Conflicts = map[string]conflict{p: {Base: sum, Mine: sum, Theirs: l.Files[p]}}
		},
		"refused": func(l *ledger, sum, _ string) {
			l.RefusedFiles = map[string]refusedFile{p: {SHA256: sum, Rule: "secret.detected"}}
		},
		"unplaced": func(l *ledger, _, _ string) { l.Unplaced = map[string]bool{p: true} },
		"waiting": func(l *ledger, sum, self string) {
			l.Uncertain = map[string]conflict{p: {Mine: sum, Theirs: l.Files[p], In: self}}
		},
	}
	unseen := map[string]func(e *env) (back func() error){
		"cannot be read": func(e *env) func() error {
			_ = os.Chmod(e.path("personal/"+p), 0)
			return func() error { return os.Chmod(e.path("personal/"+p), 0o644) }
		},
		"is a link": func(e *env) func() error {
			at, aside := e.path("personal/"+p), e.path("aside")
			_ = errors.Join(os.Rename(at, aside), os.Symlink(aside, at))
			return func() error { return errors.Join(os.Remove(at), os.Rename(aside, at)) }
		},
		"is in a directory that cannot be listed": func(e *env) func() error {
			_ = os.Chmod(e.path("personal/d"), 0)
			return func() error { return os.Chmod(e.path("personal/d"), 0o755) }
		},
	}
	for word, say := range words {
		run := func(t *testing.T, hide func(*env) func() error) (end string) {
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			files := map[string]string{"z.md": "z\n"}
			if word == "conflict" || word == "unplaced" || word == "waiting" {
				files[p] = "theirs\n"
			}
			e.plane.publish(e.personal, files)
			e.looks(2)
			e.write("personal/"+p, "mine\n")
			root, err := os.OpenRoot(e.path("personal"))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			self, err := tree{root: root}.self()
			if err != nil {
				t.Fatal(err)
			}
			l := e.ledger(e.personal)
			say(&l, sha256Hex([]byte("mine\n")), self)
			if err := l.forged(e.recordsOf(e.personal)); err != nil {
				t.Fatal(err)
			}
			e.restart()
			said := func() string {
				l := e.ledger(e.personal)
				for q, c := range l.Uncertain {
					c.In = ""
					l.Uncertain[q] = c
				}
				return fmt.Sprint(l.Held, l.Conflicts, l.RefusedFiles, l.Unplaced, l.Uncertain)
			}
			if hide != nil {
				was := said()
				back := hide(e)
				e.looks(3)
				then := said()
				if word == "waiting" {
					// What stands at a path that waits is shown as it is now.
					then = strings.ReplaceAll(then, " unsafe ", " "+sha256Hex([]byte("mine\n"))+" ")
				}
				if then != was {
					t.Errorf("while it is not seen the record says %s, and said %s", then, was)
				}
				if err := back(); err != nil {
					t.Fatal(err)
				}
			}
			e.looks(4)
			return said() + fmt.Sprint(len(e.plane.published), e.ledger(e.personal).Why)
		}
		t.Run(word, func(t *testing.T) {
			t.Parallel()
			want := run(t, nil)
			for how, hide := range unseen {
				t.Run(how, func(t *testing.T) {
					if got := run(t, hide); got != want {
						t.Errorf("ends as\n%s\nand seen all the while as\n%s", got, want)
					}
				})
			}
		})
	}
}

// Codex R15-H2: the file of a conflict is saved again and cannot be read when
// the other side becomes what this one was at the last look. That is not that
// both are the same: the conflict stays, whatever the other side does next,
// and nothing is published of it.
func TestR15AConflictIsNotOverWhileItsFileIsNotSeen(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, next := range []string{"mine\n", "other\n", ""} {
		t.Run(fmt.Sprintf("then %q", next), func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "base\n", "z.md": "z\n"})
			e.looks(2)
			e.write("personal/a.md", "mine\n")
			e.plane.publish(e.personal, map[string]string{"a.md": "theirs\n", "z.md": "z\n"})
			e.looks(1)
			e.write("personal/a.md", "mine, saved again\n")
			_ = os.Chmod(e.path("personal/a.md"), 0)
			e.plane.publish(e.personal, map[string]string{"a.md": "mine\n", "z.md": "z\n"})
			e.someLooks(2)
			files := map[string]string{"z.md": "z\n"}
			theirs := absent
			if next != "" {
				files["a.md"], theirs = next, sha256Hex([]byte(next))
			}
			e.plane.publish(e.personal, files)
			e.someLooks(2)
			_ = os.Chmod(e.path("personal/a.md"), 0o644)
			e.someLooks(3)
			want := map[string]conflict{"a.md": {Base: sha256Hex([]byte("base\n")), Mine: sha256Hex([]byte("mine, saved again\n")), Theirs: theirs}}
			if got := e.ledger(e.personal).Conflicts; !maps.Equal(got, want) {
				t.Errorf("the conflicts are %v, want %v", got, want)
			}
			e.nothingPublished()
			e.holds("personal/a.md", "mine, saved again\n")
		})
	}
}

// Codex R15-H4: a directory that was here before the Worker kept a record,
// and could not be listed at the first look, is held by its name. What is in
// it was here before too: once it can be listed its files are held. So where a
// held file gives way to a directory of its name within one look: the two cannot
// be told apart, and the name stays held for the same reason (a file may come
// back to it, TestAHeldFileWaitsBehindADirectory).
func TestR15AHeldDirectoryIsWhatIsInIt(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, how := range []string{"not listed at first", "one in it not listed at first", "a held file before"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
			closed := e.path("personal/d")
			if how == "a held file before" {
				e.write("personal/d", "D\n")
			} else {
				e.write("personal/d/local.md", "L\n")
				e.write("personal/d/sub/x.md", "X\n")
			}
			if how == "one in it not listed at first" {
				closed += "/sub"
			}
			_ = os.Chmod(closed, 0)
			e.looks(3)
			_ = os.Chmod(closed, 0o755)
			if how == "a held file before" {
				e.remove("personal/d")
				e.write("personal/d/local.md", "L\n")
				e.write("personal/d/sub/x.md", "X\n")
			}
			e.looks(4)
			e.nothingPublished()
			l := e.ledger(e.personal)
			was := "d"
			if how == "one in it not listed at first" {
				was = "d/sub"
			}
			want := map[string]reason{was: reason(whyCase), "d/local.md": reason(whyHeld), "d/sub/x.md": reason(whyHeld)}
			if got := slices.Sorted(maps.Keys(l.Held)); !slices.Equal(got, slices.Sorted(maps.Keys(want))) {
				t.Errorf("held %v", got)
			}
			if !maps.Equal(l.Why, want) {
				t.Errorf("the status says %v, want %v", l.Why, want)
			}
		})
	}
}

// Codex R15-H6 as a class: a directory renamed by case, and a file in it, or
// each of them, that cannot be sent under the new name, for whatever reason.
// The other PC, with the ages of a Worker as it runs, loses no file: a name
// is removed there only together with what has it in the other case here. And
// once the reason is gone, all of it is there under the new name. What the
// revision never had, and cannot be sent, holds nothing up.
func TestR15ARenameByCaseRemovesNothingItDoesNotSend(t *testing.T) {
	t.Parallel()
	for name, hinder := range map[string]func(at string) error{
		"not text": func(at string) error { return os.WriteFile(at, []byte("\x00\xff"), 0o644) },
		"not read": func(at string) error { return os.Chmod(at, 0) },
		"a link":   func(at string) error { return errors.Join(os.Remove(at), os.Symlink("elsewhere", at)) },
		"too large": func(at string) error {
			return os.Truncate(at, configspec.MaxFileBytes+1)
		},
		"nothing": func(string) error { return nil },
	} {
		for _, all := range []bool{false, true} {
			if name == "nothing" && all || name == "not read" && os.Geteuid() == 0 {
				continue
			}
			t.Run(fmt.Sprintf("%s, all %v", name, all), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, caseBase)
				e.looks(2)
				other := e.peer()
				other.looks(2)
				c := e.clocked(defaultTiming.quiet)
				e.syncer.unsureAge = defaultTiming.unsure
				e.recase("dir", "Dir")
				e.write("personal/Dir/.DS_Store", "x")
				e.write("personal/Dir/i.png", "\x00\xff")
				hindered := []string{"Dir/k.md"}
				if all {
					hindered = append(hindered, "Dir/v.md")
				}
				for _, p := range hindered {
					if err := hinder(e.path("personal/" + p)); err != nil {
						t.Fatal(err)
					}
				}
				look := func() []string {
					for range 14 {
						e.mustOnce()
						c.pass(2 * time.Second)
					}
					other.looks(2)
					return names(t, other.path("personal"))
				}
				got, want := look(), []string{"dir/k.md", "dir/v.md"}
				if name == "nothing" {
					want = []string{"Dir/k.md", "Dir/v.md"}
				}
				if !slices.Equal(got, want) {
					t.Fatalf("the other PC has %v, want %v", got, want)
				}
				for _, p := range hindered {
					e.remove("personal/" + p)
					e.write("personal/"+p, "sent\n")
				}
				if got, want := look(), []string{"Dir/k.md", "Dir/v.md"}; !slices.Equal(got, want) {
					t.Errorf("at the end the other PC has %v, want %v", got, want)
				}
			})
		}
	}
}

// recase gives a name of the owner's own scope another spelling, by way of a
// third. Where a directory of the other spelling is there besides, which only
// a file system that tells the two apart has, what is in this one goes to it.
func (e *env) recase(from, to string) { e.t.Helper(); e.recase2("personal", from, to) }

// A file of the renamed directory that is saved again and again holds the
// whole rename up, and not the other files alone: what it was is not removed
// from the other PC before it is there under the new name.
func TestR15ARenameByCaseWaitsForAFileStillBeingSaved(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, caseBase)
	e.looks(2)
	c := e.clocked(defaultTiming.quiet)
	e.syncer.unsureAge = defaultTiming.unsure
	e.recase("dir", "Dir")
	for i := range 30 {
		e.write("personal/Dir/k.md", fmt.Sprintf("save %d\n", i))
		e.mustOnce()
		c.pass(2 * time.Second)
	}
	e.nothingPublished()
	for range 10 {
		e.mustOnce()
		c.pass(2 * time.Second)
	}
	if n := len(e.plane.published); n != 1 {
		t.Fatalf("%d publications", n)
	}
	if got, want := e.plane.sentFiles(t, 0), map[string]string{"Dir/k.md": "save 29\n", "Dir/v.md": "V\n"}; !maps.Equal(got, want) {
		t.Errorf("sent %v, want %v", got, want)
	}
}

// Codex R15-H7: another PC removes a file of a directory that has another
// spelling here. It was here before the removal came in and nobody made it
// anew: it is held, edited here or not, whether the directory gets the
// revision's name back or stays as it is, and it is published only when the
// user asks for it.
func TestR15AFileRemovedThereIsHeldUnderEitherSpelling(t *testing.T) {
	t.Parallel()
	for _, edited := range []bool{false, true} {
		for _, added := range []bool{false, true} {
			for _, restored := range []bool{false, true} {
				t.Run(fmt.Sprintf("edited %v, another added %v, restored %v", edited, added, restored), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					e.plane.publish(e.personal, caseBase)
					e.looks(2)
					other := e.peer()
					other.looks(2)
					e.recase("dir", "Dir")
					holds, dir := "K\n", "Dir"
					if edited {
						holds = "mine\n"
						e.write("personal/Dir/k.md", holds)
					}
					next := map[string]string{"dir/v.md": "V\n"}
					if added {
						next["dir/r.md"] = "R\n"
					}
					e.plane.publish(e.personal, next)
					e.looks(5)
					if restored {
						e.recase("Dir", "dir")
						dir = "dir"
						e.looks(5)
					}
					other.looks(2)
					k := dir + "/k.md"
					if !added && !restored {
						// It holds nothing else of the renaming up.
						if n := len(e.plane.published); n == 0 {
							t.Error("the rest of the renaming was not published")
						} else if got := e.plane.sentFiles(t, n-1); !maps.Equal(got, map[string]string{"Dir/v.md": "V\n"}) {
							t.Errorf("sent %v", got)
						}
					}
					for i := range e.plane.published {
						for p := range e.plane.sentFiles(t, i) {
							if p == "dir/k.md" || p == "Dir/k.md" {
								t.Fatalf("%s was published again", p)
							}
						}
					}
					if got := names(t, other.path("personal")); slices.Contains(got, "dir/k.md") || slices.Contains(got, "Dir/k.md") {
						t.Errorf("the other PC has %v", got)
					}
					e.holds("personal/"+k, holds)
					if l := e.ledger(e.personal); !maps.Equal(l.Held, map[string]bool{k: true}) || l.Why[k] != reason(whyHeld) {
						t.Errorf("held %v, and the status says %v", l.Held, l.Why)
					}
				})
			}
		}
	}
}

// The same where the renamed file is left out for the number of files a
// revision may hold: its former name stays.
func TestR15ARenameThatDoesNotFitRemovesNothing(t *testing.T) {
	t.Parallel()
	holds := map[string]bool{"z.MD": true}
	for i := range configspec.MaxFiles {
		holds[fmt.Sprintf("f%04d.md", i)] = true
	}
	changes := map[string]string{"z.md": absent, "z.MD": "1"}
	got := fitting(holds, changes, map[string][]need{"z.md": {{[]string{"z.MD"}, reason(whyCase)}}}, func(p string) bool { return p == "z.MD" })
	if got["z.md"] == "" || got["z.MD"] == "" || len(got) != 2 {
		t.Errorf("left out %v", got)
	}
}

// What was held is held under another case of its name, or of the name of a
// directory above it, whether it is a file or the directory of files that
// could not be listed at first, and whether the renaming comes before it can
// be listed or after (sweep of round 15, X16-1). So is a file in conflict
// with its removal: renamed by case it is no new file nobody asked about.
func TestR15WhatIsHeldIsHeldInAnyCase(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	local := map[string]string{"x/dir/local.md": "L\n", "x/dir/sub/m.md": "M\n"}
	for word, before := range map[string]func(e *env) (after func()){
		"files held": func(e *env) func() {
			e.looks(3)
			return func() {}
		},
		"a directory held": func(e *env) func() {
			at := e.path("personal/x/dir")
			_ = os.Chmod(at, 0)
			e.looks(3)
			_ = os.Chmod(at, 0o755)
			return func() {}
		},
		"a directory held, renamed before it can be listed": func(e *env) func() {
			at := e.path("personal/x/dir")
			_ = os.Chmod(at, 0)
			e.looks(3)
			return func() {
				e.looks(2)
				_ = os.Chmod(e.path("personal/X/dir"), 0o755)
			}
		},
		"files in conflict with their removal": func(e *env) func() {
			theirs := map[string]string{"z.md": "z\n"}
			e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "x/dir/local.md": "1\n", "x/dir/sub/m.md": "1\n"})
			e.looks(1)
			for p, holds := range local {
				e.write("personal/"+p, holds)
			}
			e.plane.publish(e.personal, theirs)
			e.looks(1)
			if n := len(e.ledger(e.personal).Conflicts); n != len(local) {
				e.t.Fatalf("%d conflicts: the test does not run what it names", n)
			}
			return func() {}
		},
	} {
		for from, to := range map[string]string{"x/dir": "x/Dir", "x": "X", "x/dir/sub": "x/dir/SUB"} {
			t.Run(word+", "+from+" to "+to, func(t *testing.T) {
				t.Parallel()
				if from != "x" && strings.HasSuffix(word, "listed") {
					t.Skip("what nobody may enter cannot be renamed, nor what is in it")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.plane.publish(e.personal, map[string]string{"z.md": "z\n"})
				if !strings.Contains(word, "conflict") {
					for p, holds := range local {
						e.write("personal/"+p, holds)
					}
				}
				after := before(e)
				e.recase(from, to)
				after()
				e.looks(4)
				e.nothingPublished()
				want := map[string]bool{}
				for p := range local {
					if strings.HasPrefix(p, from+"/") {
						p = to + strings.TrimPrefix(p, from)
					}
					want[p] = true
				}
				if strings.HasPrefix(word, "a directory held") {
					// The name that was held, in the case it has now.
					want[map[string]string{"x/dir": "x/Dir", "x": "X/dir", "x/dir/sub": "x/dir"}[from]] = true
				}
				l := e.ledger(e.personal)
				got := maps.Clone(l.Held)
				if got == nil {
					got = map[string]bool{}
				}
				for p := range l.Conflicts {
					got[p] = true
				}
				if !maps.Equal(got, want) {
					t.Errorf("held or in conflict %v, want %v", got, want)
				}
				if len(l.Why)+len(l.Conflicts) != len(want) {
					t.Errorf("the status says %v and %v", l.Why, l.Conflicts)
				}
			})
		}
	}
}

// Every word the record has of a name times what stands there at the next
// looks. What stands there is said in one place (survey): the file, nothing
// (it is gone, it has another case, a directory that can be listed is there),
// or that it cannot be seen. While it cannot, every word stays. Else they
// differ, for each is of something else:
//
//   - held is of the name: any file there is held, and so is the file under
//     another case of it. It stays held behind a directory; and so is what is
//     in that held: it may have been that directory all the while.
//   - a conflict is for the user to resolve, whatever stands there. One with a
//     removal is over when the file is gone; under another case of its name
//     the file is held, for nobody asked to publish it.
//   - refused is of the content: another content is sent.
//   - not put here is of the revision: it ends when a file is there.
//   - waiting is for the user alone to end.
func TestR15WhatStandsAtANameTheRecordKnows(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	const p, up = "w.md", "W.md"
	mine := sha256Hex([]byte("mine\n"))
	words := []struct {
		name   string
		theirs string // the revision's content at p, "" for none
		say    func(l *ledger, self string)
	}{
		{"held", "", func(l *ledger, _ string) {
			l.Held, l.Why = map[string]bool{p: true}, map[string]reason{p: reason(whyHeld)}
		}},
		{"held, never seen", "", func(l *ledger, _ string) {
			l.Held, l.Why = map[string]bool{p: true}, map[string]reason{p: reason(whyUnsafe)}
		}},
		{"conflict, removed there", "", func(l *ledger, _ string) {
			l.Conflicts = map[string]conflict{p: {Base: sha256Hex([]byte("b")), Mine: mine}}
		}},
		{"conflict, changed there", "theirs\n", func(l *ledger, _ string) {
			l.Conflicts = map[string]conflict{p: {Base: sha256Hex([]byte("b")), Mine: mine, Theirs: l.Files[p]}}
		}},
		{"refused", "", func(l *ledger, _ string) {
			l.RefusedFiles = map[string]refusedFile{p: {SHA256: mine, Rule: "content.secret"}}
		}},
		{"unplaced", "theirs\n", func(l *ledger, _ string) { l.Unplaced = map[string]bool{p: true} }},
		{"waiting", "theirs\n", func(l *ledger, self string) {
			l.Uncertain = map[string]conflict{p: {Mine: mine, Theirs: l.Files[p], In: self}}
		}},
	}
	stands := []struct {
		name string
		put  func(at string) error
	}{
		{"gone", os.Remove},
		{"the same file", func(string) error { return nil }},
		{"another file", func(at string) error { return os.WriteFile(at, []byte("other\n"), 0o644) }},
		{"cannot be read", func(at string) error { return os.Chmod(at, 0) }},
		{"a link", func(at string) error { return errors.Join(os.Remove(at), os.Symlink("elsewhere", at)) }},
		{"a directory", func(at string) error {
			return errors.Join(os.Remove(at), os.Mkdir(at, 0o755), os.WriteFile(at+"/x.md", []byte("x\n"), 0o644))
		}},
		{"a directory not listed", func(at string) error { return errors.Join(os.Remove(at), os.Mkdir(at, 0)) }},
		{"another case", func(at string) error {
			return os.Rename(at, strings.TrimSuffix(at, p)+up)
		}},
	}
	want := map[string][]string{
		"held": {
			"", "held w.md; w.md: held", "held w.md; w.md: held", "held w.md; w.md: file.unsafe", "held w.md; w.md: file.unsafe",
			"held w.md; held w.md/x.md; w.md/x.md: held; w.md: path.case_conflict", "held w.md; w.md: file.unsafe", "W.md: held; held W.md",
		},
		"held, never seen": {
			"", "held w.md; w.md: held", "held w.md; w.md: held", "held w.md; w.md: file.unsafe", "held w.md; w.md: file.unsafe",
			"held w.md; held w.md/x.md; w.md/x.md: held; w.md: path.case_conflict", "held w.md; w.md: file.unsafe", "W.md: held; held W.md",
		},
		"conflict, removed there": {
			"", "conflict w.md", "conflict w.md", "conflict w.md; w.md: file.unsafe", "conflict w.md; w.md: file.unsafe",
			"conflict w.md; held w.md/x.md; w.md/x.md: held; w.md: path.case_conflict", "conflict w.md; w.md: file.unsafe", "W.md: held; held W.md",
		},
		"conflict, changed there": {
			"conflict w.md", "conflict w.md", "conflict w.md", "conflict w.md; w.md: file.unsafe", "conflict w.md; w.md: file.unsafe",
			"conflict w.md; w.md/x.md: path.case_conflict; w.md: file.unsafe", "conflict w.md; w.md: file.unsafe", "W.md: path.case_conflict; conflict w.md",
		},
		"refused": {
			"", "refused w.md; w.md: content.secret", "sent w.md", "refused w.md; w.md: file.unsafe", "refused w.md; w.md: file.unsafe",
			"sent w.md/x.md", "refused w.md; w.md: file.unsafe", "sent W.md",
		},
		"unplaced": {
			"", "conflict w.md", "conflict w.md", "unplaced w.md; w.md: file.unsafe", "unplaced w.md; w.md: file.unsafe",
			"unplaced w.md; w.md/x.md: path.case_conflict; w.md: file.unsafe", "unplaced w.md; w.md: file.unsafe", "W.md: path.case_conflict; unplaced w.md; w.md: file.unsafe",
		},
		"waiting": {
			"waiting w.md", "waiting w.md", "waiting w.md", "waiting w.md", "waiting w.md", "waiting w.md", "waiting w.md", "waiting w.md",
		},
	}
	if !caseBlind(t) {
		// The revision's file has a place of its own there, and is written.
		want["unplaced"][len(stands)-1] = "W.md: path.case_conflict"
		// What is there by another case of a marked name has a word of its own.
		want["waiting"][len(stands)-1] = "W.md: held; held W.md; waiting w.md"
	}
	for _, w := range words {
		for i, s := range stands {
			t.Run(w.name+", "+s.name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				files := map[string]string{"z.md": "z\n"}
				if w.theirs != "" {
					files[p] = w.theirs
				}
				e.plane.publish(e.personal, files)
				e.looks(2)
				at := e.path("personal/" + p)
				e.write("personal/"+p, "mine\n")
				root, err := os.OpenRoot(e.path("personal"))
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				self, err := tree{root: root}.self()
				if err != nil {
					t.Fatal(err)
				}
				l := e.ledger(e.personal)
				w.say(&l, self)
				if err := errors.Join(l.forged(e.recordsOf(e.personal)), s.put(at)); err != nil {
					t.Fatal(err)
				}
				e.restart()
				e.looks(4)
				l = e.ledger(e.personal)
				var got []string
				for word, of := range map[string]map[string]bool{"held": l.Held, "conflict": keys(l.Conflicts), "refused": keys(l.RefusedFiles), "unplaced": l.Unplaced, "waiting": keys(l.Uncertain)} {
					for q := range of {
						got = append(got, word+" "+q)
					}
				}
				for i := range e.plane.published {
					sent := e.plane.sentFiles(t, i)
					for q, holds := range sent {
						if files[q] != holds {
							got = append(got, "sent "+q)
						}
					}
					if _, has := sent[p]; w.theirs != "" && !has {
						got = append(got, "sent the removal")
					}
				}
				for q, why := range l.Why {
					got = append(got, q+": "+string(why))
				}
				slices.Sort(got)
				if got := strings.Join(got, "; "); got != want[w.name][i] {
					t.Errorf("%q,\nwant %q", got, want[w.name][i])
				}
			})
		}
	}
}
