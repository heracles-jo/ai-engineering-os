package configsync

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A look that fails, again and again, for a name that has nothing to do with
// a change does not keep the change back (it did for ever, since every age
// ended with it): it goes out as soon as it is old enough and a look that does
// not fail finds it a second time. Looks are 4 s apart here.
func TestR21AFailedLookKeepsNothingBack(t *testing.T) {
	t.Parallel()
	do := map[string]struct {
		do func(h *quietEnv)
		// by every how many looks one fails, and by which look it is out: the
		// first good one after 12 s, for a removal after 2 s.
		out map[int]int
	}{
		"an edit":    {func(h *quietEnv) { h.write("personal/notes.md", "edited\n") }, map[int]int{0: 4, 2: 5, 3: 4, 4: 5}},
		"a new file": {func(h *quietEnv) { h.write("personal/n.md", "new\n") }, map[int]int{0: 4, 2: 5, 3: 4, 4: 5}},
		"a removal":  {func(h *quietEnv) { h.remove("personal/notes.md") }, map[int]int{0: 2, 2: 3, 3: 2, 4: 2}},
	}
	for what, c := range do {
		for _, late := range []string{"in the walk", "after the walk"} {
			for every, by := range c.out {
				t.Run(what, func(t *testing.T) {
					t.Parallel()
					h := newQuietEnv(t)
					h.plane.publish(h.personal, map[string]string{"notes.md": "v1\n", "z/v.md": "V\n"})
					h.after(4 * time.Second)
					fails := false
					h.syncer.observe = func(call, p string) error {
						if fails && late == "in the walk" && p == "z/v.md" {
							return errors.New("input/output error")
						}
						return nil
					}
					h.syncer.fault = func(step, p string) error {
						if fails && late == "after the walk" && step == "read" {
							return errors.New("input/output error")
						}
						return nil
					}
					c.do(h)
					if late == "after the walk" {
						// Another file changes too, or nothing would be read.
						h.write("personal/z/other.md", "a program's\n")
					}
					out := 0
					for i := 1; i <= 15 && out == 0; i++ {
						fails = every > 0 && i%every == 0
						h.c.pass(4 * time.Second)
						if err := h.once(); (err != nil) != fails {
							t.Fatalf("look %d: %v, and it was to fail: %v", i, err, fails)
						}
						if len(h.plane.published) > 0 {
							out = i
						}
					}
					if late == "after the walk" && what == "a removal" {
						by = c.out[every] + 3 // it goes with the other file
					}
					if out == 0 || out > by {
						t.Errorf("%s, one look in %d fails %s: out at look %d, want %d", what, every, late, out, by)
					}
				})
			}
		}
	}
}

// What a look saw before it failed is told all the same, and what it did not
// come to is not made up: a file that is gone, or something else, in a
// directory it listed, does not keep its age, and a removed one that is there
// again is no removal that stayed.
func TestR21AFailedLookTellsWhatItListed(t *testing.T) {
	t.Parallel()
	move := func(from, to string) error { return os.Rename(from, to) }
	for what, c := range map[string]struct {
		first func(h *quietEnv)
		// meanwhile is there for the look that fails only.
		meanwhile, back func(at string) error
		path            string
		// ended says that the age of the change ends by it.
		ended bool
	}{
		"nothing": {path: "n.md"},
		"a new file is away": {path: "n.md", ended: true,
			meanwhile: func(at string) error { return move(at, at+".away") },
			back:      func(at string) error { return move(at+".away", at) }},
		"a directory stands in its place": {path: "n.md", ended: true,
			meanwhile: func(at string) error { return errors.Join(move(at, at+".away"), os.Mkdir(at, 0o755)) },
			back:      func(at string) error { return errors.Join(os.Remove(at), move(at+".away", at)) }},
		"a link stands in its place": {path: "n.md", ended: true,
			meanwhile: func(at string) error { return errors.Join(move(at, at+".away"), os.Symlink("n.md.away", at)) },
			back:      func(at string) error { return errors.Join(os.Remove(at), move(at+".away", at)) }},
		"its directory is away": {path: "d/n.md", ended: true,
			meanwhile: func(at string) error { return move(filepath.Dir(at), filepath.Dir(at)+".away") },
			back:      func(at string) error { return move(filepath.Dir(at)+".away", filepath.Dir(at)) }},
		"a file stands in the place of its directory": {path: "d/n.md", ended: true,
			meanwhile: func(at string) error {
				d := filepath.Dir(at)
				return errors.Join(move(d, d+".away"), os.WriteFile(d, nil, 0o644))
			},
			back: func(at string) error {
				d := filepath.Dir(at)
				return errors.Join(os.Remove(d), move(d+".away", d))
			}},
		"its directory cannot be listed": {path: "d/n.md", ended: true,
			meanwhile: func(at string) error { return os.Chmod(filepath.Dir(at), 0) },
			back:      func(at string) error { return os.Chmod(filepath.Dir(at), 0o755) }},
		"the directory of a removed file cannot be listed": {path: "d/r.md", ended: true,
			first: func(h *quietEnv) {
				h.plane.publish(h.personal, map[string]string{"notes.md": "v1\n", "d/r.md": "r\n", "d/s.md": "s\n"})
				h.mustOnce()
				h.remove("personal/d/r.md")
			},
			meanwhile: func(at string) error { return os.Chmod(filepath.Dir(at), 0) },
			back:      func(at string) error { return os.Chmod(filepath.Dir(at), 0o755) }},
		"a removed file is there again": {path: "notes.md", ended: true,
			first:     func(h *quietEnv) { h.remove("personal/notes.md") },
			meanwhile: func(at string) error { return os.WriteFile(at, []byte("v1\n"), 0o644) },
			back:      os.Remove},
		"a directory stands at the name of a removed file": {path: "notes.md",
			first:     func(h *quietEnv) { h.remove("personal/notes.md") },
			meanwhile: func(at string) error { return os.Mkdir(at, 0o755) },
			back:      os.Remove},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			unlisted := strings.HasSuffix(what, "cannot be listed")
			if unlisted && os.Geteuid() == 0 {
				t.Skip("as root every directory can be listed")
			}
			h := newQuietEnv(t)
			h.write("personal/a.md", "its look fails\n")
			if c.first != nil {
				c.first(h)
			} else {
				h.write("personal/"+c.path, "new\n")
			}
			h.c.pass(4 * time.Second)
			h.mustOnce()
			was, ok := h.syncer.ages[h.personal.ID][c.path]
			if !ok {
				t.Fatal("the change has no age")
			}
			at := h.path("personal/" + c.path)
			if c.meanwhile != nil {
				if err := c.meanwhile(at); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(filepath.Dir(at), 0o755) })
			}
			// The first name of all: the walk has listed the top, and comes to
			// nothing else. What is in d it says only where d itself is not
			// what it was.
			h.syncer.observe = func(_, p string) error {
				if p == "a.md" && !unlisted || p == "z.md" {
					return errors.New("input/output error")
				}
				return nil
			}
			if unlisted {
				h.write("personal/z.md", "after d\n")
			}
			h.c.pass(4 * time.Second)
			if err := h.once(); err == nil {
				t.Fatal("the look did not fail")
			}
			h.syncer.observe = nil
			if now, kept := h.syncer.ages[h.personal.ID][c.path]; kept == c.ended || kept && !now.since.Equal(was.since) {
				t.Errorf("the age is there: %v, since %v, was %v", kept, now.since, was.since)
			}
			if c.back != nil {
				if err := c.back(at); err != nil {
					t.Fatal(err)
				}
			}
			h.c.pass(4 * time.Second)
			h.mustOnce()
			if now := h.syncer.ages[h.personal.ID][c.path]; now.since.Equal(was.since) == c.ended && c.path != "notes.md" {
				t.Errorf("at the next look the age is since %v, was %v", now.since, was.since)
			}
		})
	}
}
