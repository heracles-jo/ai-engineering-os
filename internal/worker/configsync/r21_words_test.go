//go:build darwin || linux

package configsync

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Codex R15-H4 in round 16: a directory that was here before the Worker kept a
// record, and could not be listed. Its name is held until the Worker saw that it
// is gone, whatever revisions come and go meanwhile, and whatever stands at the
// name for a while; once it is listed what is in it is held too. What was here
// before is never published unasked.
func TestR21AnUnlistedDirectoryIsHeldThroughRevisions(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every directory can be listed")
	}
	base := map[string]string{"z.md": "z\n"}
	for name, c := range map[string]struct {
		first map[string]string // the first revision, base where nil
		do    func(e *env)
		held  []string // d and d/i.md where nil
	}{
		"a file of that name comes and goes": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "d", "D\n"))
			e.looks(2)
			e.plane.publish(e.personal, base)
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
		}},
		"listed while the file is in the revision": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "d", "D\n"))
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
			e.looks(2)
			e.plane.publish(e.personal, base)
		}},
		"a file of the revision comes into it": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "d", "D\n"))
			e.looks(2)
			e.plane.publish(e.personal, with(base, "d/v.md", "V\n"))
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
		}},
		"the file was in the first revision": {first: with(base, "d", "D\n"), do: func(e *env) {
			e.plane.publish(e.personal, base)
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
		}},
		"the mark of the directory is lost meanwhile": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "d", "D\n"))
			e.looks(2)
			e.remove("personal/" + markFile)
			e.looks(2)
			e.plane.publish(e.personal, base)
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
		}},
		"another file stands there for a while": {do: func(e *env) {
			away := filepath.Join(e.t.TempDir(), "d")
			_ = os.Chmod(e.path("personal/d"), 0o755)
			if err := os.Rename(e.path("personal/d"), away); err != nil {
				e.t.Fatal(err)
			}
			e.write("personal/d", "a file\n")
			e.looks(2)
			e.remove("personal/d")
			if err := os.Rename(away, e.path("personal/d")); err != nil {
				e.t.Fatal(err)
			}
		}},
		"renamed by case meanwhile": {do: func(e *env) {
			e.plane.publish(e.personal, with(base, "d", "D\n"))
			e.looks(2)
			_ = os.Chmod(e.path("personal/d"), 0o755)
			e.recase("d", "D")
			e.looks(2)
			e.plane.publish(e.personal, base)
		}, held: []string{"D", "D/i.md"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			if c.first == nil {
				c.first = base
			}
			if c.held == nil {
				c.held = []string{"d", "d/i.md"}
			}
			e.plane.publish(e.personal, c.first)
			e.write("personal/d/i.md", "I\n")
			if err := os.Chmod(e.path("personal/d"), 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(e.path("personal/d"), 0o755) })
			e.looks(2)
			c.do(e)
			e.looks(4)
			e.nothingPublished()
			if got := slices.Sorted(maps.Keys(e.ledger(e.personal).Held)); !slices.Equal(got, c.held) {
				t.Errorf("held %v, want %v", got, c.held)
			}
		})
	}
}

// A held file is the revision's once the revision has the same at its name: the
// hold ends without a word of the user's. When the other PC removes it later it
// leaves its path here, and is kept.
func TestR21AHeldFileTheRevisionComesToHave(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, base)
	e.write("personal/h.md", "mine\n")
	e.looks(2)
	e.plane.publish(e.personal, with(base, "h.md", "mine\n"))
	e.looks(2)
	if l := e.ledger(e.personal); len(l.Held)+len(l.Conflicts)+len(l.Unplaced) != 0 {
		t.Fatalf("held %v, in conflict %v, not placed %v", l.Held, l.Conflicts, l.Unplaced)
	}
	e.plane.publish(e.personal, base)
	e.looks(2)
	if got := asideWith(t, e.path("personal"), "mine\n"); len(got) != 1 || slices.Contains(names(t, e.path("personal")), "h.md") {
		t.Errorf("kept %v, and there is %v", got, names(t, e.path("personal")))
	}
	e.nothingPublished()
}

// A held name stays held when only its case changes, on every volume (ADR-016
// decision 6): also where the file system tells the two names apart, and the
// former one is really gone. Where both names are there each has its own word,
// and where more than one has the other case, all of them wait.
func TestR21AHeldNameInAnotherCase(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	for name, c := range map[string]struct {
		first map[string]string
		was   string
		do    func(e *env)
		held  []string
		apart bool // only where the two are names of two files
	}{
		"a file":        {was: "h.md", do: func(e *env) { e.recase("h.md", "H.md") }, held: []string{"H.md"}},
		"its directory": {was: "d/h.md", do: func(e *env) { e.recase("d", "D") }, held: []string{"D/h.md"}},
		"its directory, with a file of the revision": {first: with(base, "D/v.md", "V\n"), was: "e/h.md", do: func(e *env) {
			e.recase("e", "E")
			e.plane.publish(e.personal, with(base, "D/v.md", "V\n", "E/v.md", "V\n"))
		}, held: []string{"E/h.md"}},
		"another file under both names": {was: "h.md", do: func(e *env) {
			e.write("personal/H.md", "2\n")
			e.write("personal/h.md", "3\n")
		}, held: []string{"H.md", "h.md"}, apart: true},
		"two of them": {was: "h.md", do: func(e *env) {
			e.recase("h.md", "H.md")
			e.write("personal/h.MD", "2\n")
		}, held: []string{"H.md", "h.MD"}, apart: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if c.apart && caseBlind(t) {
				t.Skip("names one case apart are one file here")
			}
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			if c.first == nil {
				c.first = base
			}
			e.plane.publish(e.personal, c.first)
			e.write("personal/"+c.was, "1\n")
			e.looks(2)
			c.do(e)
			e.looks(4)
			for i := range e.plane.published {
				for p, holds := range e.plane.sentFiles(t, i) {
					if holds == "1\n" || holds == "3\n" || slices.Contains(c.held, p) {
						t.Errorf("published %s", p)
					}
				}
			}
			if got := slices.Sorted(maps.Keys(e.ledger(e.personal).Held)); !slices.Equal(got, c.held) {
				t.Errorf("held %v, want %v", got, c.held)
			}
		})
	}
}

// So does the word of a file that was removed there, under a name that differs
// in case only: a file nobody could read when the removal came is held under
// its new name once it can be read. And a name whose removal went out from here
// is free: what is made under its other case later is new.
func TestR21ARemovedNameInAnotherCase(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	e := newEnv(t)
	e.plane.scopes = []*Scope{e.personal}
	e.plane.publish(e.personal, with(base, "g.md", "G\n", "n.md", "N\n"))
	e.looks(2)
	e.remove("personal/n.md")
	e.looks(2)
	e.write("personal/N.md", "new\n")
	e.looks(2)
	if n := len(e.plane.published); n != 2 {
		t.Fatalf("published %d times", n)
	} else if got := e.plane.sentFiles(t, 1); !maps.Equal(got, with(base, "g.md", "G\n", "N.md", "new\n")) {
		t.Errorf("published %v", got)
	}
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	at := e.path("personal/g.md")
	if err := os.Chmod(at, 0); err != nil {
		t.Fatal(err)
	}
	e.plane.publish(e.personal, with(base, "N.md", "new\n"))
	e.looks(2)
	e.recase("g.md", "G.md")
	e.looks(1)
	if err := os.Chmod(e.path("personal/G.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.looks(4)
	if n := len(e.plane.published); n != 2 {
		t.Errorf("published again: %v", e.plane.sentFiles(t, n-1))
	}
	if l := e.ledger(e.personal); !maps.Equal(l.Held, map[string]bool{"G.md": true}) {
		t.Errorf("held %v", l.Held)
	}
}

// Nor does the word end because another PC fills the former name in the same
// look: it goes over before the name is filled, and what is under the new name
// is not published when the other PC removes its file again. One volume finds
// the renamed file in the way, the other writes the new one beside it.
func TestR21AHeldNameThatIsFilledInTheLookOfItsRename(t *testing.T) {
	t.Parallel()
	base := map[string]string{"z.md": "z\n"}
	for name, c := range map[string]struct {
		first    map[string]string // of the first revision, besides base
		wait     func(e *env)      // has was wait
		was, now string
		dir      string // was is in it, and it is renamed
	}{
		"held":                                 {was: "h.md", now: "H.md", wait: func(e *env) { e.write("personal/h.md", "mine\n") }},
		"held, in a directory that is renamed": {was: "d/h.md", now: "D/h.md", dir: "d", wait: func(e *env) { e.write("personal/d/h.md", "mine\n") }},
		"in conflict with its removal": {was: "h.md", now: "H.md", first: map[string]string{"h.md": "H\n"}, wait: func(e *env) {
			e.looks(2)
			e.write("personal/h.md", "mine\n")
			e.plane.publish(e.personal, base)
		}},
	} {
		for _, between := range []int{0, 1} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				first := maps.Clone(base)
				maps.Copy(first, c.first)
				e.plane.publish(e.personal, first)
				c.wait(e)
				e.looks(2)
				if c.dir != "" {
					e.recase(c.dir, strings.ToUpper(c.dir))
				} else {
					e.recase(c.was, c.now)
				}
				e.looks(between)
				e.plane.publish(e.personal, with(base, c.was, "theirs\n"))
				e.looks(3)
				if l := e.ledger(e.personal); !l.Held[c.now] || !l.Unplaced[c.was] || !caseBlind(t) && fileHoldsOrNone(e.path("personal"), c.was) != "" {
					t.Errorf("held %v, want %s, and the revision's file not put beside it", l.Held, c.now)
				}
				e.plane.publish(e.personal, base)
				e.looks(4)
				e.nothingPublished()
				if l := e.ledger(e.personal); !maps.Equal(l.Held, map[string]bool{c.now: true}) {
					t.Errorf("at the end held %v, want %s alone", l.Held, c.now)
				}
				e.holds("personal/"+c.now, "mine\n")
			})
		}
	}
}
