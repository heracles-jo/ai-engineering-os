//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"testing"
)

// A revision removes a file, and the Worker cannot see what is at its name:
// it may not read it, or a link or a file stands in its place, or in the place
// of a directory above it. What comes to light there later may be the very
// file that was removed. So it is held, and not published as a new one: the
// other PC's removal would be undone, and nobody asked for that (X18-2). For a
// file that cannot be read it was so (R14); behind a link it was published.
//
// It is one rule for every name: whether the file had been put here, was
// changed there first, or never came to lie here (X17-1).
func TestR19AFileRemovedElsewhereIsHeldWhateverHidesIt(t *testing.T) {
	t.Parallel()
	const p = "d/w.md"
	stands := []struct {
		name string
		at   string // what is moved away, "" for nothing
		put  func(at, aside string) error
	}{
		{"a link to where the directory is now", "d", func(at, aside string) error { return os.Symlink(aside, at) }},
		{"a link to nothing in the directory's place", "d", func(at, _ string) error { return os.Symlink("nowhere", at) }},
		{"a file in the directory's place", "d", func(at, _ string) error { return os.WriteFile(at, []byte("a file\n"), 0o644) }},
		{"a link in the file's place", p, func(at, aside string) error { return os.Symlink(aside, at) }},
		{"a file that cannot be read", "", func(at, _ string) error { return os.Chmod(at+"/w.md", 0) }},
		{"a directory that cannot be passed", "", func(at, _ string) error { return os.Chmod(at, 0) }},
	}
	was := map[string]string{"a.md": "A\n", "d/v.md": "V\n", p: "W\n"}
	without := map[string]string{"a.md": "A\n", "d/v.md": "V\n"}
	for _, s := range stands {
		for _, there := range []string{"removes it", "changes it, and removes it", "adds it, and removes it"} {
			for _, then := range []string{"it is put back", "it is put back, edited", "another file is made there", "the directory is back without it", "the thing goes, and nothing is put there", "config add, and it is put back"} {
				t.Run(s.name+"; the other PC "+there+"; "+then, func(t *testing.T) {
					t.Parallel()
					if s.at == "" && os.Geteuid() == 0 {
						t.Skip("root reads everything")
					}
					e := newEnv(t)
					e.plane.scopes = []*Scope{e.personal}
					must := func(errs ...error) {
						t.Helper()
						if err := errors.Join(errs...); err != nil {
							t.Fatal(err)
						}
					}
					first := was
					if there == "adds it, and removes it" {
						first = without
					}
					e.plane.publish(e.personal, first)
					e.looks(2)
					if there == "adds it, and removes it" {
						// It was never here: what comes to lie there is the
						// user's, who has not shown it to the Worker.
						if s.at == p {
							must(os.WriteFile(e.path("aside"), []byte("W\n"), 0o644))
						} else if s.at == "" {
							// Made and hidden before a look came by.
							e.write("personal/"+p, "W\n")
						}
					}
					d, aside := e.path("personal/d"), e.path("aside")
					at := d
					if s.at != "" {
						at = e.path("personal/" + s.at)
						if fileHoldsOrNone(d, "w.md") == "W\n" || s.at == "d" {
							must(os.Rename(at, aside))
						}
						if s.at == "d" && there == "adds it, and removes it" {
							must(os.WriteFile(aside+"/w.md", []byte("W\n"), 0o644))
						}
					}
					must(s.put(at, aside))
					t.Cleanup(func() { _ = os.Chmod(d, 0o755) })
					e.looks(2)
					if there != "removes it" {
						files := map[string]string{"a.md": "A\n", "d/v.md": "V\n", p: "theirs\n"}
						e.plane.publish(e.personal, files)
						e.looks(2)
					}
					e.plane.publish(e.personal, without)
					e.looks(3)
					if l := e.ledger(e.personal); !l.Held[p] || l.Why[p] != reason(whyUnsafe) {
						t.Errorf("while it cannot be seen: held %v, the status %q", l.Held[p], l.Why[p])
					}
					// It is not in the revision, and is not to be sent.
					sent := len(e.plane.published)

					if then == "config add, and it is put back" {
						// Where nobody can look at the name, nobody can tell whether it is
						// another name of something that waits, and the command says so and
						// changes nothing (Claude L18-7).
						seen := s.name != "a directory that cannot be passed"
						if added, err := Add(context.Background(), e.stateDir, []string{p}, false); (err == nil) != seen || len(added.Paths) != map[bool]int{true: 1}[seen] {
							t.Fatalf("config add: %+v, %v", added, err)
						}
						e.looks(2)
						if got := len(e.plane.published); got != sent {
							t.Errorf("config add of what cannot be seen published %q", e.plane.sentFiles(t, got-1))
						}
						if l := e.ledger(e.personal); l.Held[p] == seen {
							t.Errorf("after config add it is held %v", l.Held[p])
						}
						if !seen {
							must(os.Chmod(d, 0o755))
							e.looks(1)
							if _, err := Add(context.Background(), e.stateDir, []string{p}, false); err != nil {
								t.Fatal(err)
							}
						}
					}
					// The way back.
					if s.at == "" {
						must(os.Chmod(d, 0o755), os.Chmod(d+"/w.md", 0o644))
					} else {
						must(os.Remove(at), os.Rename(aside, at))
					}
					stays, holds := true, "W\n"
					switch then {
					case "it is put back, edited":
						holds = "W, edited\n"
						e.write("personal/"+p, holds)
					case "another file is made there":
						holds = "new\n"
						must(os.Remove(d + "/w.md"))
						e.write("personal/"+p, holds)
					case "the directory is back without it", "the thing goes, and nothing is put there":
						stays, holds = false, ""
						if then == "the directory is back without it" || s.at != "d" {
							must(os.Remove(d + "/w.md"))
						} else {
							must(os.Rename(d, aside+"-gone"))
						}
					}
					e.looks(4)
					l := e.ledger(e.personal)
					if then == "config add, and it is put back" {
						if got := e.plane.sentFiles(t, len(e.plane.published)-1)[p]; got != "W\n" || l.Held[p] {
							t.Errorf("after config add: sent %q, held %v", got, l.Held[p])
						}
						return
					}
					for i := sent; i < len(e.plane.published); i++ {
						if got, has := e.plane.sentFiles(t, i)[p]; has {
							t.Errorf("published as %q, and nobody asked for it", got)
						}
					}
					if got := fileHoldsOrNone(d, "w.md"); got != holds {
						t.Errorf("it holds %q here, not %q", got, holds)
					}
					if l.Held[p] != stays || (l.Why[p] == reason(whyHeld)) != stays || !stays && l.Why[p] != "" {
						t.Errorf("held %v, the status %q; it is there: %v", l.Held[p], l.Why[p], stays)
					}
				})
			}
		}
	}
}

// A directory in the very place of the file hides nothing: the file is seen to
// be gone. What the user has in that directory is new, and is published.
func TestR19ADirectoryInTheFilesPlaceHidesNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "d/w.md": "W\n"})
	e.looks(2)
	at := e.path("personal/d/w.md")
	if err := errors.Join(os.Remove(at), os.Mkdir(at, 0o755)); err != nil {
		t.Fatal(err)
	}
	e.write("personal/d/w.md/in.md", "in\n")
	e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
	e.looks(4)
	if l := e.ledger(e.personal); len(l.Held)+len(l.Why) != 0 {
		t.Errorf("held %v, the status %v", l.Held, l.Why)
	}
	if got := e.plane.sentFiles(t, len(e.plane.published)-1)["d/w.md/in.md"]; got != "in\n" {
		t.Errorf("the file in it was sent as %q", got)
	}
}
