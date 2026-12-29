//go:build darwin || linux

package configsync

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// Once the record on the disk lets go of the paths, a command that made files ones of
// their own is done: what fails after that is no failure of what was asked, and a stop
// takes nothing back. What is left of it the Worker ends (desk.release).
func TestR26OnceTheRecordSaysItTheCommandIsDone(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"recorded", "unlink", "the journal"} {
		for _, stopped := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, stopped %v", what, stopped), func(t *testing.T) {
				t.Parallel()
				if what == "the journal" && (stopped || os.Geteuid() == 0) {
					t.Skip("a directory that is shut stops nobody, or not root")
				}
				e := takenBack(t, false, renamed("n.md", "a.md"))
				e.looks(2)
				dir := e.recordsOf(e.personal)
				t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
				hit := false
				_, err := e.commanded(func(step, _ string) error {
					if what == "the journal" && step == "recorded" {
						hit = true
						return os.Chmod(dir, 0o500) // the journal cannot be removed
					}
					if step != what || hit {
						return nil
					}
					if hit = true; stopped {
						panic(crash{})
					}
					return errors.New("the disk said no")
				}, func(d *desk) error {
					added, err := d.add([]string{"a.md"}, false)
					if err == nil && !slices.Equal(added.Own, []string{"a.md"}) {
						t.Errorf("it says %+v", added)
					}
					return err
				})
				if !hit || (err != nil) != stopped {
					t.Fatalf("the step is reached %v, the command says %v", hit, err)
				}
				if err := os.Chmod(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				if e.ledger(e.personal).Held["a.md"] {
					t.Error("a.md is held, and the command said it was added")
				}
				e.does(renamed("a.md", "b.md"))
				e.restart()
				e.looks(5)
				if got := e.sentOf()["b.md"]; got != "taken back\n" || e.journalLeft(e.personal) {
					t.Errorf("published %q, the journal is left %v", got, e.journalLeft(e.personal))
				}
			})
		}
	}
}

// Whatever the user does with the file between a stop of the command and the next
// look, nothing of it goes out, and nothing of what was written is lost: it is saved
// in place, by a rename, closed, moved, or given another name; the same under the other
// name of the file, which is in the staging directory meanwhile; or it is gone from
// there (Codex R18-H2; ADR-037, rule B).
func TestR26WhatIsDoneAfterACommandWasStopped(t *testing.T) {
	t.Parallel()
	at, by, out := "personal/a.md", "personal/"+withdrawnDir+"/n.md", "personal/"+tmpDir+"/0"
	does := map[string]func(e *env) error{
		"nothing":                   func(*env) error { return nil },
		"saved in place":            func(e *env) error { e.write(at, "MINE taken back\n"); return nil },
		"saved by a rename":         func(e *env) error { saveByRename(e.t, e.path(at), "MINE taken back\n"); return nil },
		"closed":                    func(e *env) error { return os.Chmod(e.path(at), 0o200) },
		"moved":                     renamed("a.md", "b.md"),
		"another name":              linked("a.md", "b.md"),
		"written by its other name": func(e *env) error { e.write(by, "MINE taken back\n"); return nil },
		"the other name is deleted": func(e *env) error { return os.Remove(e.path(by)) },
		"gone from the staging":     func(e *env) error { return os.Remove(e.path(out)) },
		"deleted":                   func(e *env) error { return os.Remove(e.path(at)) },
	}
	for name, do := range does {
		for _, step := range []string{"rename", "after", "record"} {
			t.Run(name+", stopped at "+step, func(t *testing.T) {
				t.Parallel()
				e, want := takenBack(t, false, renamed("n.md", "a.md")), "taken back\n"
				e.looks(2)
				hit, _ := e.commanded(func(s, p string) error {
					if s == step && (p == "a.md" || s == "record") {
						panic(crash{})
					}
					return nil
				}, func(d *desk) error { _, err := d.add([]string{"a.md"}, false); return err })
				if !hit {
					t.Fatalf("the step %q is not reached", step)
				}
				if err := do(e); err != nil {
					t.Fatal(err)
				}
				e.restart()
				e.looks(3)
				_ = os.Chmod(e.path(at), 0o644)
				if e.journalLeft(e.personal) {
					t.Errorf("the journal is left: %q", e.asked(e.personal).Waiting)
				}
				if name == "nothing" || name == "written by its other name" {
					// It is as before the command: one file of two names, held. It is marked
					// where what the exchange took out was written before anything was read
					// there: a save found after a stop (J3).
					here, herr := os.Stat(e.path(at))
					kept, kerr := os.Stat(e.path(by))
					if l := e.ledger(e.personal); herr != nil || kerr != nil || !os.SameFile(here, kept) || !l.Held["a.md"] || l.marks("a.md") != (name != "nothing" && step == "after") {
						t.Errorf("a.md and the Worker's name of it: %v, %v; held %v, marked %v", herr, kerr, e.heldNow(), e.unsure(e.personal))
					}
				}
				if err := os.Rename(e.path(at), e.path("personal/last.md")); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
				e.looks(5)
				// (Saved by a rename it is another file, and without the Worker's name
				// nothing knows it: the hold is of the name then, and under another one it
				// goes out, as it does without the command: ADR-016, 2.)
				if got := e.sentWith("taken back"); got != nil && name != "saved by a rename" && name != "the other name is deleted" {
					t.Errorf("published at %v; held %v, marked %v", got, e.heldNow(), e.unsure(e.personal))
				}
				if strings.Contains(name, "saved") || strings.Contains(name, "written") {
					want = "MINE taken back\n"
				}
				if !slices.ContainsFunc(slices.Collect(maps.Values(filesBelow(t, e.path("personal")))), func(text string) bool { return text == want }) {
					t.Errorf("%q is nowhere", want)
				}
			})
		}
	}
}

// filesBelow is what each file below dir holds, by its name.
func filesBelow(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			raw, rerr := os.ReadFile(p)
			out[strings.TrimPrefix(p, dir+"/")], err = string(raw), rerr
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

// Who waits is asked of every name that is there, and the answer is the one of the
// rule, whatever the record names and whatever stands there. The rule is written here
// a second time, from the names of one file outwards: another name of it is held, in
// conflict, uncertain or below what is uncertain, in any case; or lies too deep below
// what is held; or is kept, but for what a revision removed (R19-H1). The record may be of
// before what is there now: what is held and is not there as itself is held under its name
// in any case and below it, and so is what is in conflict; a directory at a held name says
// that only until a look has listed it (R20: nobody can ask too early), and what else is
// there does so only where the last look saw that very file, or knew the other (R22); a file
// of the revision never does (R21). Not so a file of the
// revision: that is there for itself.
func TestR26WhoWaitsIsAskedOfEveryName(t *testing.T) {
	t.Parallel()
	seed := rand.Uint64()
	r := rand.New(rand.NewPCG(seed, 0))
	same := func(a, b string) bool { return strings.EqualFold(a, b) }
	dirs := []string{"", "a", "a/b", "A", "c", strings.TrimSuffix(strings.Repeat("d/", configspec.MaxDepth), "/"), asideDir + "/1-0", withdrawnDir, removedDir + "/1"}
	found := map[string]int{}
	for n := range 150 {
		dir := t.TempDir()
		root, err := os.OpenRoot(dir)
		if err != nil {
			t.Fatal(err)
		}
		tr := tree{root: root}
		// A few files, each with up to three names, and a link where a directory was.
		for range 5 {
			first := ""
			for range 1 + r.IntN(3) {
				at := filepath.Join(dir, dirs[r.IntN(len(dirs))], string("fgh"[r.IntN(3)]))
				if _, err := os.Lstat(at); err == nil {
					continue
				}
				err := os.MkdirAll(filepath.Dir(at), 0o755)
				if err == nil && first == "" {
					err = os.WriteFile(at, nil, 0o644)
				} else if err == nil {
					err = os.Link(first, at)
				}
				if err != nil {
					t.Fatal(err)
				}
				first = at
			}
		}
		if err := os.Symlink("a", filepath.Join(dir, "l")); err != nil {
			t.Fatal(err)
		}
		both := n%4 == 0 && !insensitive(t) // a name that waits is there, and another case of it, a link
		for _, at := range []string{"a/f", "A/f"} {
			at = filepath.Join(dir, at)
			if _, err := os.Lstat(at); both && err != nil {
				if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, nil, 0o644)); err != nil {
					t.Fatal(err)
				}
			}
		}
		if at := filepath.Join(dir, "A/also"); both {
			if err := os.Link(filepath.Join(dir, "A/f"), at); err != nil {
				t.Fatal(err)
			}
		}
		files := map[string]string{} // by the name on the disk, which file it is
		for p := range filesBelow(t, dir) {
			info, err := os.Lstat(filepath.Join(dir, p))
			if err != nil {
				t.Fatal(err)
			}
			files[p] = fileID(info)
		}
		names := append(slices.Sorted(maps.Keys(files)), "a", "a/b", "A/B", "F", "a/G", strings.TrimSuffix(strings.Repeat("d/", configspec.MaxDepth), "/"), "gone", "gone/f")
		if r.IntN(4) == 0 {
			names = append(names, "l/f", "l/x", "l/b/f")
		}
		// (A name of the record that is there in another case is another matter: r21.)
		names = slices.DeleteFunc(names, func(p string) bool {
			info, err := os.Lstat(filepath.Join(dir, p))
			return err == nil && info.Mode().IsRegular() && files[p] == "" && !strings.HasPrefix(p, "l/")
		})
		word := func() string { return names[r.IntN(len(names))] }
		l := ledger{Held: map[string]bool{word(): true, word(): true}, Conflicts: map[string]conflict{word(): {}}, Uncertain: map[string]conflict{word(): {}}, Why: map[string]string{}}
		if both {
			l.Held["a/f"] = true
		}
		l.Files = map[string]string{}
		for p := range files {
			if r.IntN(5) == 0 {
				l.Files[p] = "of the revision"
			}
		}
		if r.IntN(5) == 0 {
			l.Files["l"] = "of the revision" // and a link is there
		}
		stands := map[string]fs.FileMode{} // by the very name
		if err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			stands[strings.TrimPrefix(p, dir+"/")] = d.Type()
			return err
		}); err != nil {
			t.Fatal(err)
		}
		for p := range l.Held {
			if stands[p].IsDir() && r.IntN(2) == 0 {
				l.Why[p] = whyCase // a look has listed it
			}
		}
		// What the last look saw at some of the names it held, and beside them: the same as
		// is there now, or others.
		tr.ids, tr.last = map[string]string{}, map[string]sighting{}
		maps.Copy(tr.ids, files)
		for p := range l.Held {
			was := sighting{ids: map[string]string{}}
			for q, id := range files {
				if was.ids[q] = id; r.IntN(3) == 0 {
					was.ids[q] = "another"
				}
			}
			switch r.IntN(4) {
			case 0:
				continue // nothing is remembered
			case 1:
				was.ids[p] = "another"
			}
			tr.last[p] = was
		}
		other := func(p, q string) bool { // q is not what waits by p, though both are there
			was, any := tr.last[p]
			if any && (was.ids[p] == files[p] || was.ids[q] == files[q]) {
				found["another file than the one that waits"]++
				return true
			}
			return false
		}
		waits := func(q string) string {
			below := func(p string) bool {
				return same(p, q) || len(q) > len(p) && q[len(p)] == '/' && same(p, q[:len(p)])
			}
			for p := range l.Held {
				is, any := stands[p]
				if p == q || below(p) && (strings.Count(q, "/") >= configspec.MaxDepth || l.Files[q] == "" && (!any || is.IsDir() && l.Why[p] != whyCase || !is.IsDir() && (l.Files[p] != "" || !other(p, q)))) {
					return "held"
				}
			}
			for p := range l.Conflicts {
				if is, any := stands[p]; !is.IsDir() && below(p) && p != q && l.Files[p]+l.Files[q] == "" && (!any || !other(p, q)) {
					found["another name than the one in conflict"]++
					return "held"
				}
			}
			for p := range l.Uncertain {
				if same(p, q) || len(q) > len(p) && q[len(p)] == '/' && same(p, q[:len(p)]) {
					return "uncertain"
				}
			}
			if _, conflicting := l.Conflicts[q]; conflicting {
				return "in conflict"
			}
			if strings.HasPrefix(q, asideDir+"/") && !strings.HasPrefix(q, removedDir+"/") {
				return "kept"
			}
			return ""
		}
		masked := false
		for _, words := range []map[string]bool{l.Held, keys(l.Conflicts), l.waiting()} {
			for p := range words {
				masked = masked || strings.HasPrefix(p, "l/")
			}
		}
		who := tr.whoWaits(&l)
		for p, i := range files {
			info, err := os.Lstat(filepath.Join(dir, p))
			if err != nil {
				t.Fatal(err)
			}
			_, name, err := tr.besides(p, nil, who)
			why := ""
			for q, j := range files {
				if i == j && p != q && why == "" {
					why = waits(q)
				}
			}
			if why == "" && masked && namesOf(info) > 1 {
				why = "nobody can tell"
				if err != nil {
					name = why
				}
			} else if err != nil {
				t.Errorf("seed %d, tree %d: %s: %v", seed, n, p, err)
			}
			if (name != "") != (why != "") {
				t.Errorf("seed %d, tree %d: %s: another name of it that waits: %q; by the rule: %q (held %v, in conflict %v, uncertain %v, files %v)",
					seed, n, p, name, why, l.Held, keys(l.Conflicts), l.waiting(), files)
			}
			found[why]++
		}
		root.Close()
	}
	want := []string{"", "held", "uncertain", "in conflict", "another name than the one in conflict", "kept", "nobody can tell"}
	if !insensitive(t) {
		want = append(want, "another file than the one that waits")
	}
	for _, why := range want {
		if found[why] == 0 {
			t.Errorf("no file is there for %q: %v", why, found)
		}
	}
}

// A directory nobody may list leaves the question open where a name that waits is on
// the way to it, is it, or is below it, in any case, and where it is one of the kept
// ones; and nowhere else: another keeps no file back. And nothing is asked at all of a
// file that has one name.
func TestR26ADirectoryNobodyMayListCountsWhereANameWaits(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root lists every directory")
	}
	for _, c := range []struct {
		shut, word string
		open       bool
	}{
		{"a/shut", "a/shut", true}, {"a/shut", "a", true}, {"a/shut", "a/shut/b/f", true}, {"a/shut", "A/Shut", true},
		{"a/shut", "", false}, {"a/shut", "a/f", false}, {"a/shut", "a/shut.md", false}, {"a/shut", "b/shut/f", false},
		{withdrawnDir + "/shut", "", true}, {removedDir + "/shut", "", false}, {tmpDir, "", false},
	} {
		for _, where := range []string{"held", "in conflict", "uncertain", "held, entered but not listed"} {
			t.Run(fmt.Sprintf("%s, %s %s", flat(c.shut), flat(c.word), where), func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				root, err := os.OpenRoot(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				shut, mode := filepath.Join(dir, c.shut), os.FileMode(0)
				if err := errors.Join(os.MkdirAll(shut, 0o755), os.WriteFile(filepath.Join(dir, "one"), nil, 0o644),
					os.WriteFile(filepath.Join(dir, "two"), nil, 0o644), os.Link(filepath.Join(dir, "two"), filepath.Join(dir, "three"))); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(shut, 0o755)
				var l ledger
				if where == "held, entered but not listed" {
					mode = 0o300 // a name in it can be asked for, and none be come by
				}
				if err := os.Chmod(shut, mode); err != nil {
					t.Fatal(err)
				}
				if c.word != "" {
					switch where {
					case "held", "held, entered but not listed":
						l.Held = map[string]bool{c.word: true}
					case "in conflict":
						l.Conflicts = map[string]conflict{c.word: {}}
					default:
						l.Uncertain = map[string]conflict{c.word: {}}
					}
				}
				tr := tree{root: root}
				if _, name, err := tr.besides("two", nil, tr.whoWaits(&l)); name != "" || (err != nil) != c.open {
					t.Errorf("another name that waits %q, %v; nobody can tell: want %v", name, err, c.open)
				}
				if _, name, err := tr.besides("one", nil, func() (map[string][]string, error) { panic("asked") }); name != "" || err != nil {
					t.Errorf("a file of one name: %q, %v", name, err)
				}
			})
		}
	}
}

// A file of an undone application that is still at the path it was made for is the
// user's only where the path really ended so. Where the undoing could not tell, or the
// file is one that was made one of its own, it is named with that path, as it is with
// any other name (nameless). A save that is still to go back is no ending.
func TestR26AFileLeftAtItsPathIsNamedWhereNobodyCanTell(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		word string
		st   step
		own  bool
		left bool
	}{
		{word: "ended"}, {word: "uncertain", st: step{Uncertain: true}, left: true}, {word: "in doubt", st: step{Doubt: true}, left: true},
		{word: "a save to go back", st: step{Doubt: true, Save: &object{}}}, {word: "one of its own", own: true, left: true},
	} {
		for _, names := range [][]string{{"at.md"}, {"at.md", "other.md"}, {"other.md"}} {
			t.Run(c.word+", "+strings.Join(names, " and "), func(t *testing.T) {
				t.Parallel()
				dir := t.TempDir()
				root, err := os.OpenRoot(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer root.Close()
				if err := os.WriteFile(filepath.Join(dir, names[0]), []byte("two\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				for _, name := range names[1:] {
					if err := os.Link(filepath.Join(dir, names[0]), filepath.Join(dir, name)); err != nil {
						t.Fatal(err)
					}
				}
				tr := tree{root: root}
				id, err := tr.identity(names[0])
				if err != nil {
					t.Fatal(err)
				}
				st, ch := c.st, change{Path: "at.md", Before: "one", After: "two"}
				if c.own {
					ch.Before = ch.After
				}
				st.Own = []object{{ID: id, Sum: "two"}}
				want := names
				if !c.left && names[0] == "at.md" {
					want = names[1:]
				}
				got, err := tr.nameless(&journal{Changes: []change{ch}, Steps: map[string]*step{"at.md": &st}}, nil)
				if err != nil {
					t.Fatal(err)
				}
				var found []string
				for _, f := range got {
					found = append(found, f.names...)
				}
				if !slices.Equal(found, want) || len(got) > 1 {
					t.Errorf("found at %q, want %q", found, want)
				}
			})
		}
	}
}

// What comes to a marked path afterwards changes neither side of the mark, whichever
// of them the two sides of the later one resemble: only what the path holds, and where.
// So it never comes to look like a look's own mark, which ends by itself (R19-M1).
func TestR26AMarkKeepsTheTwoSidesItWasMadeWith(t *testing.T) {
	for _, later := range []conflict{{Base: "revision", Mine: "revision", Theirs: "revision"}, {Base: "revision", Mine: "revision"}, {Mine: "revision", Theirs: "revision"}} {
		for _, first := range []conflict{{Base: "before", Mine: "found", Theirs: "revision"}, {Base: "revision", Mine: "found", Theirs: "before"}} {
			l := ledger{Files: map[string]string{"a.md": "revision"}}
			l.mark(map[string]conflict{"a.md": first}, "here")
			l.mark(map[string]conflict{"a.md": later}, "there")
			want := first
			want.Mine, want.In = later.Mine, "there"
			if got := l.Uncertain["a.md"]; got != want {
				t.Errorf("%+v after %+v is %+v, want %+v", later, first, got, want)
			}
			if l.nothingToAsk(map[string]string{"a.md": "revision"}) || !l.marks("a.md") {
				t.Errorf("%+v after %+v: the mark ended without a word of the user", later, first)
			}
		}
	}
}
