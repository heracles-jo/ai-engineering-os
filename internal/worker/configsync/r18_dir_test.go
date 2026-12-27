//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Something that is no directory stands where a scope's directory has to be:
// a link to the directory, moved elsewhere (a usual thing: another disk), a
// link to nothing, a file. The Worker does nothing in the scope, and every
// look fails; the status said "revision 1" as when all is well (X18-1, main
// too). It says that the scope is not synced, what stands there and what to
// do, with a journal left and without, and before the scope was ever
// followed; so do the commands, which sent a person to the Worker where a
// journal is left. With the directory back in its place everything goes on.
//
// A directory that is not there is an ordinary first start: nothing is said.
func TestR18TheStatusOfAScopeWhereNoDirectoryStands(t *testing.T) {
	t.Parallel()
	stands := []struct {
		name, what, todo string
		put              func(at, aside string) error
	}{
		{"a link to the directory", "a link stands there, and", "remove the link", func(at, aside string) error { return os.Symlink(aside, at) }},
		{"a link to nothing", "a link stands there, and", "remove the link", func(at, _ string) error { return os.Symlink("nowhere", at) }},
		{"a file", "a file stands there, and", "move that file away", func(at, _ string) error { return os.WriteFile(at, []byte("a file\n"), 0o644) }},
		{"nothing", "", "", func(string, string) error { return nil }},
	}
	for _, dir := range []string{"personal", "shared"} {
		for _, s := range stands {
			for _, when := range []string{"followed", "a journal left", "never followed"} {
				t.Run(fmt.Sprintf("%s, %s, %s", dir, s.name, when), func(t *testing.T) {
					t.Parallel()
					e := newEnv(t)
					sc := e.shared
					if dir == "personal" {
						sc = e.personal
					}
					e.plane.scopes = []*Scope{sc}
					e.plane.publish(sc, map[string]string{"a.md": "A\n", "b.md": "B\n"})
					at, aside := e.path(dir), e.path("aside")
					switch when {
					case "never followed":
						if err := os.Mkdir(aside, 0o755); err != nil {
							t.Fatal(err)
						}
					default:
						e.looks(2)
						if when == "a journal left" {
							e.plane.publish(sc, map[string]string{"a.md": "A2\n", "b.md": "B\n"})
							if !e.crashAt("record", "") {
								t.Fatal("no stop before the revision was recorded")
							}
							e.restart()
						}
						if err := os.Rename(at, aside); err != nil {
							t.Fatal(err)
						}
					}
					if err := s.put(at, aside); err != nil {
						t.Fatal(err)
					}
					if s.what == "" {
						if when == "never followed" {
							return // no status of it, and none is expected
						}
						if said := fmt.Sprintf("%+v", e.asked(sc)); strings.Contains(said, "is not synced") {
							t.Errorf("the status of a directory that is not there: %s", said)
						}
						return
					}
					was := everything(t, aside)
					for range 2 {
						if err := e.once(); err == nil {
							t.Fatal("a look where no directory stands does not fail")
						}
					}
					want := []string{at + " is not synced", s.what, "nothing is applied, published or removed", s.todo, "move the directory back"}
					said := fmt.Sprintf("%+v", e.asked(sc))
					for _, w := range want {
						if strings.Count(said, w) != 1 {
							t.Errorf("the status says %q, without %q or not once", said, w)
						}
					}
					if when == "a journal left" && !strings.Contains(said, wayOut) {
						t.Errorf("the status does not say that an application waits: %q", said)
					}
					if when != "never followed" {
						ctx := context.Background()
						commands := map[string]func() error{
							"resolve --mine":   func() error { _, err := ResolveIn(ctx, e.stateDir, dir, "a.md", true); return err },
							"resolve --theirs": func() error { _, err := ResolveIn(ctx, e.stateDir, dir, "a.md", false); return err },
						}
						if dir == "personal" {
							commands["add"] = func() error { _, err := Add(ctx, e.stateDir, []string{"a.md"}, false); return err }
							commands["add --all"] = func() error { _, err := Add(ctx, e.stateDir, nil, true); return err }
							commands["diff"] = func() error { _, err := Diff(ctx, e.stateDir, "a.md"); return err }
						}
						for name, run := range commands {
							err := run()
							if err == nil {
								t.Errorf("%s does something where no directory stands", name)
								continue
							}
							for _, w := range want {
								if !strings.Contains(err.Error(), w) {
									t.Errorf("%s says %q, without %q", name, err, w)
								}
							}
						}
					}
					if diff := sameEverything(was, everything(t, aside)); diff != "" {
						t.Errorf("the directory moved away changed: %s", diff)
					}
					// The way back, with a change of each side meanwhile.
					e.plane.publish(sc, map[string]string{"a.md": "A3\n", "b.md": "B\n"})
					if when != "never followed" {
						if err := os.WriteFile(aside+"/new.md", []byte("new\n"), 0o644); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.Remove(at); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(aside, at); err != nil {
						t.Fatal(err)
					}
					e.looks(4)
					if st := e.asked(sc); strings.Contains(fmt.Sprintf("%+v", st), "not synced") || st.Waiting != "" || len(st.Conflicts)+len(st.Uncertain) != 0 {
						t.Errorf("the status with the directory back: %+v", st)
					}
					if got := fileHoldsOrNone(at, "a.md"); got != "A3\n" {
						t.Errorf("a.md holds %q; the change of the other PC did not come", got)
					}
					if when != "never followed" && dir == "personal" {
						if n := len(e.plane.published); n == 0 || e.plane.sentFiles(t, n-1)["new.md"] != "new\n" {
							t.Error("the file made meanwhile was not published")
						}
					}
				})
			}
		}
	}
}
