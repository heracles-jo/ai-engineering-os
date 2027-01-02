//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// Two conditions of owner decision 38: a command ends no hold but of what it was told, and
// one that fails changes none, wherever it fails. The directory has everything that can
// wait at once; every file holds a text of its own.
type world38 struct {
	*row23
	before map[string]string // the words of the record, by name
	disk   map[string]string
	links  map[string]string // the names of one file
}

func words38(l ledger) map[string]string {
	out := map[string]string{}
	for p, held := range l.Held {
		if held {
			out[p] += "held "
		}
	}
	for p := range l.Conflicts {
		out[p] += "conflict "
	}
	for p := range l.Uncertain {
		out[p] += "uncertain "
	}
	return out
}

func newWorld38(t *testing.T) *world38 {
	t.Helper()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	waits := []string{"h.md", "d/h.md", "o.md", "p/o.md", "k/1.md", "k/2.md", "m/s.md"}
	if !insensitive(t) {
		waits = append(waits, "H.md", "D/h.md", "O/x.md")
	}
	for _, p := range waits {
		r.wr(p, "text of "+p+"\n")
	}
	must23(t, os.Link(r.path("personal/o.md"), r.path("personal/x.md")))
	r.wr("g/1.md", "text of g/1.md\n")
	r.wr("w1.md", "text of w1.md\n")
	must23(t, os.Remove(r.path("personal/k/1.md")))
	must23(t, os.Link(r.path("personal/w1.md"), r.path("personal/k/1.md")))
	r.sh("m", 0o300)
	r.sh("k", 0o300)
	r.sh("g", 0o300)
	r.peer("c.md", "BASE\n", "e.md", "BASE\n")
	r.looks(3)
	r.wr("c.md", "text of c.md\n")
	r.wr("e.md", "text of e.md\n")
	r.peer("e.md", "PEER\n")
	r.looks(2)
	l := r.ledger(r.personal)
	must23(t, r.mark(r.personal, map[string]conflict{"u.md": {}, "w": {}}, &l))
	r.wr("u.md", "text of u.md\n")
	r.wr("w/a.md", "text of w/a.md\n")
	r.sh("g", 0o755)
	r.looks(2)
	// And no look has seen this: a directory that can be listed again, with another name of
	// a file that waits; one more in a directory that was listed; and one that waits by another
	// case of its name.
	r.sh("k", 0o755)
	must23(t, os.Link(r.path("personal/w1.md"), r.path("personal/g/2.md")))
	if !insensitive(t) {
		r.mkdir("P")
		must23(t, os.Link(r.path("personal/w1.md"), r.path("personal/P/o.md")))
	}
	r.nothingPublished()
	return &world38{r, words38(r.ledger(r.personal)), r.filesHere(), r.linksHere()}
}

// linksHere are the names of each file that has more than one.
func (r *row23) linksHere() map[string]string {
	r.t.Helper()
	by, out := map[string][]string{}, map[string]string{}
	for _, p := range slices.Sorted(maps.Keys(r.filesHere())) {
		if info, err := os.Lstat(r.path("personal/" + p)); err == nil { // (not in m)
			by[fileID(info)] = append(by[fileID(info)], p)
		}
	}
	for _, names := range by {
		if len(names) > 1 {
			out[names[0]] = strings.Join(names, " ")
		}
	}
	return out
}

func (r *row23) filesHere() map[string]string {
	r.t.Helper()
	info, err := os.Stat(r.path("personal/m"))
	must23(r.t, err)
	must23(r.t, os.Chmod(r.path("personal/m"), 0o755))
	out := filesBelow(r.t, r.path("personal"))
	must23(r.t, os.Chmod(r.path("personal/m"), info.Mode().Perm()))
	maps.DeleteFunc(out, func(p, _ string) bool { return own29(p) })
	return out
}

// command38 is what a user says, and what that names: the paths, or a directory above.
type command38 struct {
	does  string
	names []string
}

func commands38(t *testing.T) []command38 {
	out := []command38{
		{"add", []string{"o.md"}}, {"add", []string{"x.md"}}, {"add", []string{"o.md", "x.md"}},
		{"add", []string{"d/h.md"}}, {"add", []string{"h.md"}}, {"add", []string{"p/o.md"}}, {"add", []string{"k"}}, {"add", []string{"g"}},
		{"add", []string{"m"}}, {"add", []string{"c.md"}}, {"add", []string{"u.md"}}, {"add", []string{"w/a.md"}},
		{"add", []string{"p/o.md", "nothing.md"}}, {"add", nil},
	}
	if !insensitive(t) {
		out = append(out, command38{"add", []string{"h.md", "H.md"}}, command38{"add", []string{"d/h.md", "D/h.md"}}, command38{"add", []string{"O/x.md"}}, command38{"add", []string{"p/o.md", "P/o.md"}})
	}
	for _, p := range []string{"c.md", "e.md", "u.md", "w", "w/a.md", "o.md", "h.md", "m"} {
		out = append(out, command38{"--mine", []string{p}}, command38{"--theirs", []string{p}})
	}
	return out
}

func (c command38) String() string {
	if c.names == nil {
		return c.does + " --all"
	}
	return c.does + " " + strings.Join(c.names, " ")
}

// covers says whether the command was told p.
func (c command38) covers(p string, before map[string]string) bool {
	if c.names == nil { // what the status showed as held: not what is in a directory nobody listed
		return before[p] == "held "
	}
	return slices.ContainsFunc(append(levels(p), p), func(at string) bool { return slices.Contains(c.names, at) })
}

func (c command38) run(d *desk) (did bool, err error) {
	if c.does == "add" {
		a, err := d.add(c.names, c.names == nil)
		return len(a.Paths) > 0, err // --all does the rest, and names what it left out
	}
	p := c.names[0]
	_, conflicting := d.l.Conflicts[p]
	waits := d.l.marks(p)
	if !waits && d.l.waits(p) {
		return false, errors.New("below a marked path") // as ResolveIn has it
	}
	_, err = d.resolve(context.Background(), p, c.does == "--mine", conflicting, waits)
	return err == nil, err
}

// says runs it at a desk where step is asked before each step.
func (w *world38) says(c command38, step func(string, string) error, before func() (after func())) (did bool) {
	w.t.Helper()
	_, err := w.commanded(step, func(d *desk) (err error) {
		defer before()()
		did, err = c.run(d)
		return err
	})
	w.t.Logf("%s: done %v, %v", c, did, err)
	return did
}

// nothingElse says that what the command was not told waits as before, is here as it was, and
// goes nowhere.
func (w *world38) nothingElse(c command38, did bool) {
	w.t.Helper()
	after := words38(w.ledger(w.personal))
	for p, words := range w.before {
		if told := did && c.covers(p, w.before); !told && after[p] != words {
			w.t.Errorf("%s waited as %q, and does now as %q", p, words, after[p])
		}
	}
	if links := w.linksHere(); !did && !maps.Equal(links, w.links) {
		w.t.Errorf("one file were %v, and are %v", w.links, links)
	}
	// And one that says it is done did what it was told, whatever failed meanwhile.
	if did && c.names != nil && !slices.ContainsFunc(c.names, func(p string) bool { return w.before[p] != "" && after[p] != w.before[p] }) {
		w.t.Errorf("done, it says, and %v waits as before: %v", c.names, after)
	}
	w.syncer = w.newSyncer()
	w.someLooks(5)
	sent := w.sentOf()
	here := w.filesHere()
	for p, text := range w.disk {
		if did && c.covers(p, w.before) {
			continue
		}
		// --theirs that failed after the exchange says so: the configuration's side may be
		// here already, and the path waits still. That is of the path it was told.
		if theirs := c.does == "--theirs" && c.covers(p, w.before); here[p] != text && !(theirs && here[p] == map[string]string{"e.md": "PEER\n"}[p]) {
			w.t.Errorf("%s held %q, and holds %q", p, text, here[p])
		}
	}
	for _, p := range w.sentWith("text of ") {
		if !did || !c.covers(p, w.before) {
			w.t.Errorf("%s goes out, and nobody said so: %v", p, sent)
		}
	}
}

// A command that is done ends what it was told, and of nothing else that it waits.
func TestDecision38ACommandEndsNoOtherHold(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, c := range commands38(t) {
		t.Run(c.String(), func(t *testing.T) {
			t.Parallel()
			w := newWorld38(t)
			w.nothingElse(c, w.says(c, func(string, string) error { return nil }, func() func() { return func() {} }))
		})
	}
}

// One that fails changes nothing that waits: refused, or stopped by an error at any step of
// what it does with the files, at any flush of a record, or because no record can be written.
func TestDecision38ACommandThatFailsChangesNoHold(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	said := errors.New("the disk said no")
	for _, c := range commands38(t) {
		for _, where := range []string{"a step", "a flush of the record", "a flush of the log", "nothing can be written"} {
			t.Run(c.String()+", "+where, func(t *testing.T) {
				t.Parallel()
				for n := 1; n < 200; n++ {
					ended := false
					t.Run(fmt.Sprint(n), func(t *testing.T) {
						w := newWorld38(t)
						dir := w.recordsOf(w.personal)
						calls, hit := 0, false
						at := func() error {
							if calls++; calls == n {
								hit = true
								return said
							}
							return nil
						}
						step := func(string, string) error { return nil }
						switch where {
						case "a step":
							step = func(string, string) error { return at() }
						case "a flush of the record":
							syncFaults.Store(dir, at)
						case "a flush of the log":
							logSyncFaults.Store(dir, at)
						case "nothing can be written":
							hit = true
						}
						unsyncedDirs.Delete(dir)
						did := w.says(c, step, func() func() {
							if where == "nothing can be written" {
								must23(t, os.Chmod(dir, 0o500))
							}
							return func() { must23(t, os.Chmod(dir, 0o700)) }
						})
						syncFaults.Delete(dir)
						logSyncFaults.Delete(dir)
						ended = !hit || where == "nothing can be written"
						w.nothingElse(c, did)
					})
					if ended {
						t.Logf("%d places to fail", n-1)
						break
					}
				}
			})
		}
	}
}
