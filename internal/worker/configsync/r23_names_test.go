//go:build darwin || linux

package configsync

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

// 'config add' and 'config resolve --mine' let go of the name by which the
// Worker knows a file it took back. A command that failed, or was stopped, has
// what it named wait as before, all of it: nobody is told that a command failed
// and finds the file published under its next name. Repeated, it does what was
// asked.
func TestR23ACommandThatFailsLetsGoOfNothing(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root writes into every directory")
	}
	base := map[string]string{"z.md": "z\n", "zz/a.md": "a\n"}
	for _, names := range [][]string{{"m1.md"}, {"m1.md", "m2.md", "only-waits.md"}, nil, {"z.md"}} {
		for _, fails := range []string{"the record is not saved", "a name is not let go of", "it is stopped in between"} {
			way := "add " + strings.Join(names, " ")
			mine := slices.Contains(names, "z.md")
			if mine {
				way = "resolve --mine"
			}
			t.Run(way+", "+fails, func(t *testing.T) {
				t.Parallel()
				names := names
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				e.write("personal/only-waits.md", "waits\n")
				e.plane.publish(e.personal, base)
				e.looks(2)
				e.plane.publish(e.personal, with(base, "n1.md", "taken back 1\n", "sub/n2.md", "taken back 2\n"))
				if !e.crashAt("record", "") {
					t.Fatal("not stopped")
				}
				first := "m1.md"
				if mine {
					first = "z.md"
				}
				e.does(renamed("n1.md", first), renamed("sub/n2.md", "m2.md"))
				e.plane.publish(e.personal, base)
				e.restart()
				e.looks(2)
				if mine && !e.ledger(e.personal).waits("z.md") {
					t.Fatal("z.md does not wait")
				}
				run := func() (err error) {
					if mine {
						return Resolve(context.Background(), e.stateDir, "z.md", true)
					}
					_, err = Add(context.Background(), e.stateDir, names, names == nil)
					return err
				}
				// The names are let go of in their order: with several the first
				// one is when the second is refused.
				dir := e.recordsOf(e.personal)
				if fails != "the record is not saved" {
					if dir = e.path("personal/" + withdrawnDir); len(names) != 1 {
						dir += "/sub"
					}
				}
				if err := os.Chmod(dir, 0o500); err != nil {
					t.Fatal(err)
				}
				open := func() { _ = os.Chmod(dir, 0o700) }
				t.Cleanup(open)
				if fails == "it is stopped in between" {
					// What the disk has then: the record as it will be, and every
					// name where it was.
					l := e.ledger(e.personal)
					if l.settled("z.md"); !mine {
						l.Held = nil
					}
					if err := l.save(e.recordsOf(e.personal)); err != nil {
						t.Fatal(err)
					}
				} else if err := run(); err == nil {
					t.Fatal("it did not fail")
				}
				open()
				e.does(renamed(first, "other.md"))
				e.looks(4)
				for i := range e.plane.published {
					for p, text := range e.plane.sentFiles(t, i) {
						if strings.Contains(text, "taken back") || text == "waits\n" && fails != "it is stopped in between" {
							t.Errorf("published, though it failed: %s, %q", p, text)
						}
					}
				}
				e.does(renamed("other.md", first))
				e.looks(3)
				if fails == "it is stopped in between" && len(names) > 1 {
					names = names[:2] // the third is added
				}
				if err := run(); err != nil {
					t.Fatalf("repeated: %v", err)
				}
				e.looks(3)
				if got := e.sentOf()[first]; got != "taken back 1\n" {
					t.Errorf("repeated, it published %q", e.sentOf())
				}
			})
		}
	}
}

// does has the user do each.
func (e *env) does(each ...func(e *env) error) {
	e.t.Helper()
	for _, do := range each {
		if err := do(e); err != nil {
			e.t.Fatal(err)
		}
	}
}
