//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// X16-4 as a class. A file the user gave another case, by its own name or
// that of the directory above it, is here, whether names that differ in case
// are one name or two: the record says so of every word it has of the name, and
// what another PC does to it meets a file that is here. So, whatever two revisions
// of another PC do to it one after the other, whenever the renaming comes and
// however often the Worker looks between:
//
//   - what they removed is not published again, and is still here, held;
//   - what they changed is in conflict, with what this PC has and what both
//     started from, and is not published;
//   - what they left as it was goes with the renaming, or waits with it;
//   - no file goes as removed that nobody removed.
//
// The cells of one order of things are directories of one PC: nothing one
// directory's names do reaches another's, and an engine for each cell cost the
// package minutes.
func TestR16AFileUnderAnotherCaseIsHere(t *testing.T) {
	t.Parallel()
	for _, when := range []string{"before both", "after the first came out", "after the first was applied"} {
		for _, between := range []int{0, 1, 3} {
			t.Run(fmt.Sprintf("renamed %s, %d looks", when, between), func(t *testing.T) {
				t.Parallel()
				r16Renamed(t, when, between)
			})
		}
	}
}

// r16Cell is a directory with a file v.md that changes case here, itself or by
// the directory's name, and what two revisions do to it.
type r16Cell struct {
	dir, file     string // the directory and the file here, after the renaming
	was           string // the file's path before it
	edited        bool
	first, second string
	here          string // what it holds here, "" once it is gone
	removed       bool   // the other PC removed it, last
}

func r16Cells(between int) []*r16Cell {
	var out []*r16Cell
	for _, renamed := range []string{"dir", "file"} {
		for _, edited := range []bool{false, true} {
			for _, first := range []string{"changed", "removed", "left"} {
				for _, second := range []string{"changed", "removed", "as it was", "left", "as here"} {
					if first == "left" && second == "left" || second == "as here" && !edited || first == "removed" && second == "left" && between == 3 {
						continue
					}
					dir := fmt.Sprintf("dir%02d", len(out))
					c := &r16Cell{dir: dir, file: "V.md", was: dir + "/v.md", edited: edited, first: first, second: second}
					if renamed == "dir" {
						c.dir, c.file = strings.ToUpper(dir), "v.md"
					}
					out = append(out, c)
				}
			}
		}
	}
	return out
}

func r16Renamed(t *testing.T, when string, between int) {
	e, cells, blind := newEnv(t), r16Cells(between), caseBlind(t)
	e.plane.scopes = []*Scope{e.personal}
	files := map[string]string{"z.md": "z 0\n"}
	for _, c := range cells {
		files[c.was], files[path.Dir(c.was)+"/k.md"] = "V\n", "K\n"
	}
	e.plane.publish(e.personal, files)
	e.looks(2)
	n := 0
	comes := func(act func(*r16Cell) string) {
		n++
		// The other PC has what the head has, spelled as it is there.
		files = maps.Clone(e.r16Head(files))
		files["z.md"] = fmt.Sprintf("z %d\n", n)
		for _, c := range cells {
			at := r16Find(files, c.was)
			if at == "" {
				at = path.Dir(r16Find(files, path.Dir(c.was)+"/k.md")) + "/v.md"
			}
			what := act(c)
			switch what {
			case "changed":
				files[at] = fmt.Sprintf("theirs %d\n", n)
			case "removed":
				delete(files, at)
			case "as it was":
				files[at] = "V\n"
			case "as here":
				files[at] = "mine\n"
			}
			c.removed = what == "removed" || c.removed && what == "left"
		}
		e.plane.publish(e.personal, files)
	}
	rename := func() {
		for _, c := range cells {
			c.here = fileHoldsOrNone(e.path("personal"), c.was)
			if dir := path.Dir(c.was); c.dir != dir {
				e.recase(dir, c.dir)
			} else if c.here != "" {
				e.recase(c.was, dir+"/"+c.file)
			}
			if c.edited && c.here != "" {
				c.here = "mine\n"
				e.write("personal/"+c.dir+"/"+c.file, c.here)
			}
		}
	}
	if when == "before both" {
		rename()
	}
	comes(func(c *r16Cell) string { return c.first })
	if when == "after the first was applied" {
		e.looks(1)
	}
	if when != "before both" {
		rename()
	}
	e.looks(between)
	comes(func(c *r16Cell) string { return c.second })
	e.looks(5)
	head, l := e.r16Head(files), e.ledger(e.personal)
	for _, c := range cells {
		at := c.dir + "/" + c.file
		t.Run(fmt.Sprintf("%s to %s, edited %v, there %s then %s", c.was, at, c.edited, c.first, c.second), func(t *testing.T) {
			in := head[r16Find(head, c.was)]
			if c.removed && in != "" {
				t.Errorf("removed there, and published again: %q", in)
			}
			if !c.removed && in == "" {
				t.Error("nobody removed it, and it is gone from the head")
			}
			if r16Find(head, path.Dir(c.was)+"/k.md") == "" {
				t.Error("the file beside it is gone from the head")
			}
			if c.here == "" {
				return // applied before the renaming: nothing of it is here
			}
			switch got := fileHoldsOrNone(e.path("personal"), at); {
			case got == c.here:
			case got == in && between == 3:
				// The renaming had gone out before the second revision came,
				// which was made on it and applied.
				if _, conflicting := l.Conflicts[at]; conflicting || l.Held[at] {
					t.Errorf("applied, and it waits: %v, %v", l.Held, l.Conflicts)
				}
				return
			default:
				t.Fatalf("here it holds %q, want %q", got, c.here)
			}
			if c.first == "removed" && when != "after the first was applied" && between > 0 {
				// It was held when the removal came. What another PC adds at
				// the former name is not written through it; what it adds at
				// the name the file has now meets a held file: in place, or in
				// conflict.
				if _, conflicting := l.Conflicts[at]; !l.Held[at] && !conflicting && in != c.here {
					t.Errorf("it does not wait: %v, %v", l.Held, l.Why[at])
				}
				return
			}
			said, conflicting := l.Conflicts[c.was]
			mine := sha256Hex([]byte(c.here))
			if !blind {
				mine = absent // the former name is another, and holds nothing
			}
			if conflicting && (said.Mine != mine || said.Base == absent) {
				t.Errorf("the conflict says %+v, and %q is here", said, c.here)
			}
			if held := l.Held[at]; held != c.removed {
				t.Errorf("held %v, removed there %v: %v", held, c.removed, l.Why[at])
			}
			if in != c.here && !c.removed && !conflicting {
				t.Errorf("the head has %q and here is %q, and it is no conflict: %v", in, c.here, l.Why[at])
			}
		})
	}
}

// r16Find is the name files has p by, in any case: "" where it has none.
func r16Find(files map[string]string, p string) string {
	for q := range files {
		if strings.EqualFold(p, q) {
			return q
		}
	}
	return ""
}

// r16Head is what the head of the personal scope holds; last is what the
// other PC made of it.
func (e *env) r16Head(last map[string]string) map[string]string {
	for i, s := range e.plane.published {
		if s.commit == e.personal.Head.GitCommit {
			return e.plane.sentFiles(e.t, i)
		}
	}
	return last
}

// Letters outside ASCII can be the other case of one in it (the Kelvin sign
// U+212A of "k", U+017F of "s"), and a file system can take more for one name
// than letters that differ in case (APFS: "ss" and "ß", "fi" and U+FB01). A
// file given such a name, which no revision may have, is not gone either: its
// former name is not removed from the other PCs, the status names it, and what
// is held, or was removed elsewhere, does not go once the name is given back.
// Nor does what was held by such a name and has the plain one now.
func TestR16AFileUnderANameTheFileSystemTakesForItsOwnIsNotGone(t *testing.T) {
	t.Parallel()
	for _, names := range [][2]string{
		{"ss.md", "\u00df.md"}, {"fi.md", "\ufb01.md"}, {"s.md", "\u017f.md"}, {"k.md", "\u212a.md"},
		{"\u017f.md", "s.md"}, {"\u212a.md", "k.md"},
	} {
		for _, was := range []string{"held", "agreed", "removed there"} {
			from, to := names[0], names[1]
			if was != "held" && from[0] >= utf8.RuneSelf {
				continue // no revision has the name
			}
			t.Run(fmt.Sprintf("%+q to %+q, %s", from, to, was), func(t *testing.T) {
				t.Parallel()
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				files := map[string]string{"a.md": "A\n"}
				if was == "held" {
					e.write("personal/"+from, "V\n")
				} else {
					files[from] = "V\n"
				}
				e.plane.publish(e.personal, files)
				e.looks(2)
				if _, err := os.Lstat(e.path("personal/" + to)); err != nil {
					t.Skip("another name here")
				}
				waits := func(l ledger, p string) bool {
					_, conflicting := l.Conflicts[p]
					return conflicting || l.Held[p]
				}
				e.recase(from, to)
				if was == "removed there" {
					e.plane.publish(e.personal, map[string]string{"a.md": "A\n"})
				}
				e.looks(4)
				e.nothingPublished()
				if l := e.ledger(e.personal); l.Why[from] == "" && !waits(l, from) && !waits(l, to) {
					t.Errorf("the record does not name it: held %v, %v", l.Held, l.Why)
				}
				e.recase(to, from)
				e.looks(4)
				e.nothingPublished()
				if l := e.ledger(e.personal); waits(l, from) != (was != "agreed") {
					t.Errorf("its name given back: held %v, conflicts %v, %v", l.Held, l.Conflicts, l.Why)
				}
			})
		}
	}
}

// What stands at a path that waits for the user is said alike in both scopes:
// a file under another case of its name is no file of that name.
func TestR16AMarkedPathUnderAnotherCase(t *testing.T) {
	t.Parallel()
	for _, sc := range []string{"personal", "shared"} {
		t.Run(sc, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			scope := e.personal
			if sc == "shared" {
				scope = e.shared
			}
			e.plane.scopes = []*Scope{scope}
			e.plane.publish(scope, map[string]string{"w.md": "W\n", "z.md": "z\n"})
			e.looks(2)
			e.uncertainAt(scope, "w.md", "mine\n")
			e.recase2(sc, "w.md", "W.md")
			e.looks(2)
			_, waiting := e.ledger(scope).shown()
			// (Where the two are names of two files, nothing is at the first.)
			if len(waiting) != 1 || waiting[0].NoFile != caseBlind(t) {
				t.Errorf("the status says %+v, and W.md stands there", waiting)
			}
			e.nothingPublished()
		})
	}
}

func (e *env) recase2(dir, from, to string) {
	e.t.Helper()
	between, at := e.path(dir+"/between"), e.path(dir+"/"+to)
	err := os.Rename(e.path(dir+"/"+from), between)
	if info, lerr := os.Lstat(at); lerr != nil || !info.IsDir() {
		err = errors.Join(err, os.Rename(between, at))
	} else {
		for _, p := range names(e.t, between) {
			err = errors.Join(err, os.Rename(filepath.Join(between, p), filepath.Join(at, p)))
		}
		err = errors.Join(err, os.Remove(between))
	}
	if err != nil {
		e.t.Fatal(err)
	}
}
