//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

// resolvedAway follows what 'config resolve' says where something stands at
// p, in the owner's own scope, that is no file: it is moved out of the
// directory, the Worker looks, --mine is taken, and it is moved back.
func (e *env) resolvedAway(p string) {
	e.t.Helper()
	at, away := e.path("personal/"+p), e.path("away")
	if err := Resolve(context.Background(), e.stateDir, p, true); err == nil || !strings.Contains(err.Error(), "move it out of the directory") {
		e.t.Fatalf("--mine of what is no file: %v", err)
	}
	if err := os.Rename(at, away); err != nil {
		e.t.Fatal(err)
	}
	e.someLooks(1)
	if err := errors.Join(Resolve(context.Background(), e.stateDir, p, true), os.Rename(away, at)); err != nil {
		e.t.Fatal(err)
	}
}

// Codex R16-H1 and R16-M2: the user chooses a side by what the status shows,
// which is what the Worker's last look found. Where the path holds something
// else by then, or what is there cannot be read, neither side is taken: the
// file stays, and so does the record. After the next look the same command is.
func TestR21ResolveActsOnWhatTheStatusShowed(t *testing.T) {
	t.Parallel()
	since := map[string]struct {
		do   func(at string) error
		read bool // the next look can say what is there
	}{
		"saved":                       {func(at string) error { return os.WriteFile(at, []byte("saved since\n"), 0o644) }, true},
		"removed":                     {os.Remove, true},
		"cannot be read":              {func(at string) error { return os.Chmod(at, 0) }, false},
		"a directory":                 {func(at string) error { return errors.Join(os.Remove(at), os.Mkdir(at, 0o755)) }, false},
		"a directory nobody can list": {func(at string) error { return errors.Join(os.Remove(at), os.Mkdir(at, 0)) }, false},
		"a link":                      {func(at string) error { return errors.Join(os.Remove(at), os.Symlink("elsewhere", at)) }, false},
	}
	for _, word := range []string{"conflict", "uncertain", "uncertain, shared"} {
		for how, c := range since {
			t.Run(word+", "+how, func(t *testing.T) {
				t.Parallel()
				if (how == "cannot be read" || how == "a directory nobody can list") && os.Geteuid() == 0 {
					t.Skip("as root every file can be read")
				}
				e, scope, dir := newEnv(t), (*Scope)(nil), ScopePersonal
				if scope = e.personal; word == "uncertain, shared" {
					scope, dir = e.shared, ScopeShared
				}
				e.plane.scopes = []*Scope{scope}
				e.plane.publish(scope, map[string]string{"a.md": "A\n", "z.md": "z\n"})
				e.looks(2)
				if word == "conflict" {
					e.write("personal/a.md", "mine\n")
					e.plane.publish(scope, map[string]string{"a.md": "B\n", "z.md": "z\n"})
					e.looks(1)
				} else {
					e.uncertainAt(scope, "a.md", "mine\n")
				}
				at := e.path(dir + "/a.md")
				if err := c.do(at); err != nil {
					t.Fatal(err)
				}
				refused := func(when string, sides ...bool) {
					t.Helper()
					was, seen := e.ledger(scope), stands(t, at)
					for _, mine := range sides {
						_, err := ResolveIn(context.Background(), e.stateDir, dir, "a.md", mine)
						if err == nil || !strings.Contains(err.Error(), "nothing is changed") {
							t.Errorf("%s, --mine %v: %v", when, mine, err)
						}
						if now := stands(t, at); now != seen {
							t.Errorf("%s, --mine %v: there is %s, was %s", when, mine, now, seen)
						}
						if now := e.ledger(scope); !reflect.DeepEqual(now, was) {
							t.Errorf("%s, --mine %v: the record is %+v, was %+v", when, mine, now, was)
						}
					}
				}
				refused("before the next look", true, false)
				e.someLooks(1)
				if how == "a directory" {
					// The Worker listed it: it is no file of this PC, which is
					// a side to choose (X20-2). The other would need its name.
					refused("after the next look", false)
					if _, err := ResolveIn(context.Background(), e.stateDir, dir, "a.md", true); err != nil {
						t.Error(err)
					}
					if l := e.ledger(scope); len(l.Conflicts)+len(l.Uncertain) != 0 || !strings.HasPrefix(stands(t, at), "d") {
						t.Errorf("in conflict %v, uncertain %v, there is %s", l.Conflicts, l.Uncertain, stands(t, at))
					}
					return
				}
				if !c.read {
					refused("after the next look", true, false)
					return
				}
				if _, err := ResolveIn(context.Background(), e.stateDir, dir, "a.md", false); err != nil {
					t.Fatal(err)
				}
				want := "A\n"
				if word == "conflict" {
					want = "B\n"
				}
				e.holds(dir+"/a.md", want)
			})
		}
	}
}

// stands says what is at a name, for a comparison: its kind and mode, and
// what it holds or names where that can be read.
func stands(t *testing.T, at string) string {
	t.Helper()
	info, err := os.Lstat(at)
	if errors.Is(err, os.ErrNotExist) {
		return "nothing"
	} else if err != nil {
		t.Fatal(err)
	}
	holds, _ := os.ReadFile(at)
	to, _ := os.Readlink(at)
	return info.Mode().String() + " " + quote(string(holds)) + " " + to
}

// Codex R16-H1, the other side of it: a conflict whose file could not be read
// at the last look is not resolved on what was read before, once it can be
// read again.
func TestR21ResolveWaitsForTheLookThatReadsTheFile(t *testing.T) {
	t.Parallel()
	e := unreadConflict(t)
	e.looks(1)
	if err := errors.Join(os.Chmod(e.path("personal/a.md"), 0o644), os.Remove(e.path("personal/a.md"))); err != nil {
		t.Fatal(err)
	}
	// Nothing is there, as when it was read last.
	for _, mine := range []bool{true, false} {
		if err := Resolve(context.Background(), e.stateDir, "a.md", mine); err == nil {
			t.Errorf("--mine %v was taken for what the status said it could not read", mine)
		}
	}
	e.looks(1)
	if err := Resolve(context.Background(), e.stateDir, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/a.md", "X\n")
	e.nothingPublished()
}

// What the refusal says of the way out is so, on both PCs. Whoever moves
// away what stands at the path has nothing there: --mine is then a removal,
// for the other PCs too, and --theirs writes what the configuration has. Where
// the configuration has no file there is nothing to say of either.
func TestR21TheWayOutThatResolveNames(t *testing.T) {
	t.Parallel()
	const hint = "While nothing is here, --mine removes the file for the other PCs too, and --theirs writes what the configuration has"
	for name, c := range map[string]struct {
		theirs, mine bool
		here, there  string
	}{
		"mine":                             {theirs: true, mine: true},
		"theirs":                           {theirs: true, here: "B\n", there: "B\n"},
		"mine, the configuration has none": {mine: true},
		"theirs, where the configuration has none": {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.plane.publish(e.personal, map[string]string{"a.md": "A\n", "z.md": "z\n"})
			e.looks(2)
			other := e.peer()
			other.looks(2)
			e.write("personal/a.md", "mine\n")
			next := map[string]string{"z.md": "z\n"}
			if c.theirs {
				next["a.md"] = "B\n"
			}
			e.plane.publish(e.personal, next)
			e.looks(1)
			at := e.path("personal/a.md")
			if err := errors.Join(os.Remove(at), os.Mkdir(at, 0o755)); err != nil {
				t.Fatal(err)
			}
			err := Resolve(context.Background(), e.stateDir, "a.md", c.mine)
			if err == nil || strings.Contains(err.Error(), hint) != c.theirs {
				t.Fatalf("resolve says %v", err)
			}
			if err := os.Rename(at, e.path("away")); err != nil {
				t.Fatal(err)
			}
			e.looks(1)
			err = Resolve(context.Background(), e.stateDir, "a.md", c.mine)
			if over := !c.theirs; err != nil && !over {
				t.Fatal(err)
			} else if over && len(e.ledger(e.personal).Conflicts) != 0 {
				t.Errorf("neither PC has a file and the conflict stays: %v", err)
			}
			e.looks(3)
			other.looks(2)
			if here, there := fileHoldsOrNone(e.path("personal"), "a.md"), fileHoldsOrNone(other.path("personal"), "a.md"); here != c.here || there != c.there {
				t.Errorf("here is %q and there %q, want %q and %q", here, there, c.here, c.there)
			}
		})
	}
}
