//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// ordinaryR25 are the ways a published file gets another name, or goes and comes back,
// in ordinary use. None of them needs a command, and none takes longer than it did
// (owner decision 29, third text, 1 and 3): a removal waits for its user only where the
// file was seen at a name that waits, which is one that is held or uncertain
// ('config status' says "held back" or "uncertain" of it). A new file that is only
// young, or that a rule keeps back, is none. The directory has files that wait in it,
// one of them with the content of the file that is renamed.
var ordinaryR25 = map[string]struct {
	do []func(e *env) error // a second apart
	// gone and new are what the revision that follows has not, and has.
	gone []string
	new  map[string]string
	at   int // the second, from the first step, at which it goes out; 0 for nothing
}{
	"renamed":                      {do: []func(e *env) error{renamed("q.md", "new.md")}, gone: []string{"q.md"}, new: map[string]string{"new.md": "Q\n"}, at: 13},
	"moved to a new directory":     {do: []func(e *env) error{madeDir("n"), renamed("q.md", "n/q.md")}, gone: []string{"q.md"}, new: map[string]string{"n/q.md": "Q\n"}, at: 14},
	"moved to one that is there":   {do: []func(e *env) error{renamed("q.md", "d/q.md")}, gone: []string{"q.md"}, new: map[string]string{"d/q.md": "Q\n"}, at: 13},
	"renamed twice":                {do: []func(e *env) error{renamed("q.md", "new.md"), renamed("new.md", "newer.md")}, gone: []string{"q.md"}, new: map[string]string{"newer.md": "Q\n"}, at: 14},
	"renamed by case":              {do: []func(e *env) error{renamed("q.md", "Q.md")}, gone: []string{"q.md"}, new: map[string]string{"Q.md": "Q\n"}, at: 13},
	"saved by a rename":            {do: []func(e *env) error{wroteR25("q.tmp", "saved\n", "q.md")}, new: map[string]string{"q.md": "saved\n"}, at: 13},
	"moved aside, saved, deleted":  {do: []func(e *env) error{renamed("q.md", "q.md~"), wroteR25("q.tmp", "saved\n", "q.md"), func(e *env) error { return os.Remove(e.path("personal/q.md~")) }}, new: map[string]string{"q.md": "saved\n"}, at: 14},
	"away and back":                {do: []func(e *env) error{renamed("q.md", "new.md"), renamed("new.md", "q.md")}},
	"away and back, two looks":     {do: []func(e *env) error{renamed("q.md", "new.md"), nil, renamed("new.md", "q.md")}},
	"out of the directory, back":   {do: []func(e *env) error{renamed("q.md", "../q.md"), renamed("../q.md", "q.md")}},
	"onto a held name, back":       {do: []func(e *env) error{renamed("q.md", "h.md"), renamed("h.md", "q.md")}},
	"onto a held name, back later": {do: []func(e *env) error{renamed("q.md", "h.md"), nil, nil, nil, renamed("h.md", "q.md")}},
	"a directory renamed":          {do: []func(e *env) error{renamed("many", "most")}, gone: manyR25("many"), new: maps.Collect(mapsOfR25("most")), at: 13},
	"a directory renamed by case":  {do: []func(e *env) error{renamed("many", "Many")}, gone: manyR25("many"), new: maps.Collect(mapsOfR25("Many")), at: 13},
}

func madeDir(p string) func(e *env) error {
	return func(e *env) error { return os.Mkdir(e.path("personal/"+p), 0o755) }
}

func wroteR25(tmp, text, over string) func(e *env) error {
	return func(e *env) error {
		return errors.Join(os.WriteFile(e.path("personal/"+tmp), []byte(text), 0o644), renamed(tmp, over)(e))
	}
}

func manyR25(dir string) (out []string) {
	for i := range 200 {
		out = append(out, fmt.Sprintf("%s/%d/f%03d.md", dir, i%7, i))
	}
	return out
}

func mapsOfR25(dir string) func(yield func(string, string) bool) {
	return func(yield func(string, string) bool) {
		for i, p := range manyR25(dir) {
			if !yield(p, fmt.Sprintf("%d\n", i)) {
				return
			}
		}
	}
}

func TestR25AnOrdinaryRenameNeedsNobody(t *testing.T) {
	t.Parallel()
	for name, c := range ordinaryR25 {
		base := map[string]string{"notes.md": "v1\n", "q.md": "Q\n", "d/k.md": "K\n", "z.md": "z\n"}
		maps.Insert(base, mapsOfR25("many"))
		want := maps.Clone(base)
		for _, p := range c.gone {
			delete(want, p)
		}
		maps.Copy(want, c.new)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			q := newQuietEnv(t)
			held := []string{"away/h.md", "away/q.md"}
			q.write("personal/h.md", "held\n")
			q.write("personal/copy.md", "Q\n")
			l := q.ledger(q.personal)
			l.Held = map[string]bool{"h.md": true, "copy.md": true} // here before the Worker
			if held = []string{"copy.md", "h.md"}; l.forged(q.recordsOf(q.personal)) != nil {
				t.Fatal("the record is not saved")
			}
			q.plane.publish(q.personal, base)
			q.after(time.Second)
			q.after(time.Second)
			if got := q.heldNow(); !slices.Equal(got, held) {
				t.Fatalf("held %v", got)
			}
			out := 0
			for second := range 40 {
				if second < len(c.do) && c.do[second] != nil {
					q.does(c.do[second])
				}
				q.after(time.Second)
				if n := len(q.plane.published); n == 1 && out == 0 {
					out = second
				}
				back := name == "onto a held name, back later" && second < len(c.do)
				if u := q.unsure(q.personal); len(u) != 0 && !back {
					t.Fatalf("after %d s, marked %v", second, u)
				}
			}
			if at := c.at; at == 0 {
				q.nothingPublished()
			} else if got := q.sentOf(); len(q.plane.published) != 1 || !maps.Equal(got, want) {
				t.Errorf("%d revisions, the last with %d files, want one with %d", len(q.plane.published), len(got), len(want))
			} else if out > at {
				t.Errorf("it went out after %d s, want %d at the latest", out, at)
			} else {
				t.Logf("it went out after %d s", out)
			}
			if name != "onto a held name, back" && name != "onto a held name, back later" {
				if got := q.heldNow(); !slices.Equal(got, held) {
					t.Errorf("held %v in the end, want %v", got, held)
				}
			}
		})
		// The same while no Worker runs.
		t.Run(name+", while the Worker is off", func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h.md", "held\n")
			e.write("personal/copy.md", "Q\n")
			e.plane.publish(e.personal, base)
			e.looks(3)
			for _, do := range c.do {
				if do != nil {
					e.does(do)
				}
			}
			e.restart()
			e.looks(4)
			if got := e.sentOf(); c.at == 0 && len(got) != 0 || c.at != 0 && (len(e.plane.published) != 1 || !maps.Equal(got, want)) {
				t.Errorf("%d revisions, the last with %d files, want one with %d", len(e.plane.published), len(got), len(want))
			}
			if u := e.unsure(e.personal); len(u) != 0 {
				t.Errorf("marked %v", u)
			}
		})
	}
	_ = filepath.Join
}
