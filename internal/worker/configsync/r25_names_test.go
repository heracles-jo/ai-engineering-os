//go:build darwin || linux

package configsync

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
)

// secretR25 is what a file that waits holds, in lines another PC's edit joins with.
func secretR25(id string) string { return "SECRET " + id + "\n" + linesR25 }

// Nothing of a file goes out while another name of it waits (besides; owner decision
// 31, boundary 5; Codex R15-H5, R18-H1; Claude M18-1). Each reason there is to wait ×
// a new name and one of the revision × what is written, and under which name × an
// edit of another PC that would join with it × a start of the Worker in between. Every
// cell is a pair of files in one directory, so what one waits for is no other's. The
// file is at the second name by a hard link; of one that was taken back also by a
// rename, since the Worker has a name of its own on it. (A file of the user's that is
// renamed has the one name, and what holds for that: ADR-016, decision 2.) Then the
// user says of each second name what is to become of it, and that is so for this name
// alone.
func TestR25NothingOfAFileGoesOutWhileAnotherNameOfItWaits(t *testing.T) {
	t.Parallel()
	type cell struct {
		id, at, by string // the second name, and the name that waits
		how, write string
		agreed     bool
	}
	var cells []cell
	for _, how := range []string{"held", "in conflict", "uncertain", "kept", "taken back", "taken back, renamed"} {
		for _, agreed := range []bool{false, true} {
			for _, write := range []string{"as it is", "written there", "written here", "saved by a rename"} {
				id := fmt.Sprintf("c%02d", len(cells))
				cells = append(cells, cell{id, "t/" + id + ".md", "w/" + id + ".md", how, write, agreed})
			}
		}
	}
	for _, start := range []bool{false, true} {
		for _, edited := range []bool{false, true} {
			t.Run(fmt.Sprintf("a start %v, edited elsewhere %v", start, edited), func(t *testing.T) {
				t.Parallel()
				cells := slices.Clone(cells)
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				base, taken, theirs := map[string]string{"z.md": "z\n"}, map[string]string{}, map[string]string{}
				for i, c := range cells {
					if c.agreed {
						base[c.at] = linesR25
						if edited {
							theirs[c.at] = linesR25 + "PEER\n"
						}
					}
					switch c.how {
					case "held":
						e.write("personal/"+c.by, secretR25(c.id))
					case "in conflict":
						base[c.by], theirs[c.by] = "here before\n", "theirs\n"
					case "uncertain":
						base[c.by] = "here before\n"
					case "kept":
						cells[i].by = asideDir + "/1-0/" + c.id + ".md"
					default:
						taken[c.by] = secretR25(c.id)
						cells[i].by = "u/" + c.id + ".md"
					}
				}
				e.plane.publish(e.personal, base)
				e.looks(2)
				next := maps.Clone(base)
				maps.Copy(next, taken)
				e.plane.publish(e.personal, next)
				if !e.crashAt("record", "") {
					t.Fatal("not stopped")
				}
				for p := range taken {
					e.does(func(e *env) error { return os.MkdirAll(e.path("personal/u"), 0o755) }, renamed(p, "u/"+filepath.Base(p)))
				}
				e.plane.publish(e.personal, base)
				e.restart()
				e.looks(2)
				l := e.ledger(e.personal)
				if l.Uncertain == nil {
					l.Uncertain = map[string]conflict{}
				}
				for _, c := range cells {
					switch c.how {
					case "in conflict", "kept":
						e.write("personal/"+c.by, secretR25(c.id))
					case "uncertain":
						e.write("personal/"+c.by, secretR25(c.id))
						l.Uncertain[c.by] = conflict{Base: l.Files[c.by], Theirs: l.Files[c.by]}
					}
				}
				if err := l.forged(e.recordsOf(e.personal)); err != nil {
					t.Fatal(err)
				}
				// The conflicts come to be, before a second look would send the edits.
				first := maps.Clone(base)
				for _, c := range cells {
					if c.how == "in conflict" {
						first[c.by] = theirs[c.by]
					}
				}
				e.plane.publish(e.personal, first)
				e.looks(1)
				for _, c := range cells {
					e.does(func(e *env) error { return os.MkdirAll(e.path("personal/t"), 0o755) })
					if c.how == "taken back, renamed" {
						e.does(renamed(c.by, c.at))
					} else {
						e.does(linked(c.by, c.at))
					}
					switch c.write {
					case "written there":
						by := c.by
						if c.how == "taken back, renamed" {
							by = withdrawnDir + "/w/" + c.id + ".md"
						}
						e.write("personal/"+by, "THERE\n"+secretR25(c.id))
					case "written here":
						e.write("personal/"+c.at, "HERE\n"+secretR25(c.id))
					}
				}
				e.plane.publish(e.personal, with(first, "z.md", "z2\n"))
				maps.Copy(first, theirs)
				if start {
					e.restart()
				}
				e.plane.publish(e.personal, first)
				e.looks(1)
				for _, c := range cells {
					// (Before a look has seen it, a save by a rename is a file of the
					// user's own, as a copy is.)
					if c.write == "saved by a rename" {
						saveByRename(t, e.path("personal/"+c.at), "SAVED\n"+secretR25(c.id))
					}
				}
				e.write("personal/new.md", "ordinary\n")
				e.looks(5)
				if got := e.sentOf()["new.md"]; got != "ordinary\n" {
					t.Errorf("an ordinary file waits with them: %q", got)
				}
				check := func(when string, may func(p, text string) bool) {
					t.Helper()
					for i := range e.plane.published {
						for p, text := range e.plane.sentFiles(t, i) {
							if strings.Contains(text, "SECRET") && !may(p, text) {
								t.Errorf("%s: revision %d has %s: %.24q", when, i, p, text)
							}
						}
					}
				}
				check("unasked", func(string, string) bool { return false })
				l = e.ledger(e.personal)
				for _, c := range cells {
					if _, conflicting := l.Conflicts[c.at]; !conflicting && !l.marks(c.at) && !l.Held[c.at] {
						t.Errorf("%+v: %s does not wait: %q", c, c.at, l.Why[c.at])
					}
				}
				// The user says of each what is to become of it.
				goes, stays := map[string]string{}, map[string]string{}
				for i, c := range cells {
					other := ""
					if c.how != "taken back, renamed" {
						other = fileHolds(t, e.path("personal/"+c.by))
					}
					var err error
					switch mine := i%2 == 0 || !c.agreed; {
					case !mine:
						err = Resolve(context.Background(), e.stateDir, c.at, false)
						stays[c.at] = first[c.at]
					case l.Held[c.at]:
						_, err = Add(context.Background(), e.stateDir, []string{c.at}, false)
						goes[c.at] = fileHolds(t, e.path("personal/"+c.at))
					default:
						err = Resolve(context.Background(), e.stateDir, c.at, true)
						goes[c.at] = fileHolds(t, e.path("personal/"+c.at))
					}
					if err != nil {
						t.Fatalf("%+v: %v", c, err)
					}
					if other != "" && fileHolds(t, e.path("personal/"+c.by)) != other {
						t.Errorf("%+v: the file at %s is another", c, c.by)
					}
				}
				e.looks(5)
				check("asked", func(p, text string) bool { return goes[p] == text })
				sent, l := e.sentOf(), e.ledger(e.personal)
				for p, text := range goes {
					if sent[p] != text {
						t.Errorf("asked for, %s is published as %.24q, want %.24q", p, sent[p], text)
					}
				}
				for p, text := range stays {
					e.holds("personal/"+p, text)
				}
				for _, c := range cells {
					_, conflicting := l.Conflicts[c.by]
					if waits := conflicting || l.marks(c.by) || l.Held[c.by]; !waits && c.how != "kept" && c.how != "taken back, renamed" {
						t.Errorf("%+v: %s waits no more", c, c.by)
					}
				}
			})
		}
	}
}

// Where what waits cannot all be looked at, nobody can tell of a file with a second
// name whether that is one of them. Its change is not sent, and it alone waits; the
// status says of the file that it is not sent and, of the kept directory, what cannot
// be read (Claude L18-5). Once it can be, the change goes out as any.
func TestR25WhatCannotBeAskedWaits(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads every directory")
	}
	for name, shut := range map[string]string{"in the kept directory": asideDir + "/1-0", "where a file is held": "h"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			e.write("personal/h/held.md", "held\n")
			e.plane.publish(e.personal, map[string]string{"k.md": "K\n", "z.md": "z\n"})
			e.looks(2)
			e.write("personal/"+asideDir+"/1-0/kept.md", "kept\n")
			for _, p := range []string{"k.md", "new.md"} {
				if p == "new.md" {
					e.write("personal/new.md", "")
				}
				if err := os.Link(e.path("personal/"+p), filepath.Join(e.outsideDir(), p)); err != nil {
					t.Fatal(err)
				}
				e.write("personal/"+p, "written, with a backup outside\n")
			}
			e.write("personal/z.md", "written, with no other name\n")
			at := e.path("personal/" + shut)
			if err := os.Chmod(at, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(at, 0o755) })
			e.looks(4)
			sent, why := e.sentOf(), e.unsynced()
			if sent["z.md"] != "written, with no other name\n" || sent["k.md"] != "K\n" || sent["new.md"] != "" {
				t.Errorf("published %q", sent)
			}
			if why["k.md"] != whyUnsafe || why["new.md"] != whyUnsafe || len(e.unsure(e.personal)) != 0 {
				t.Errorf("not sent %v, marked %v", why, e.unsure(e.personal))
			}
			said := false
			for _, k := range e.asked(e.personal).Kept {
				said = said || k.At == at && k.Unread
			}
			if said != (shut != "h") {
				t.Errorf("the status says of what is kept: %+v", e.asked(e.personal).Kept)
			}
			if err := os.Chmod(at, 0o755); err != nil {
				t.Fatal(err)
			}
			e.looks(3)
			if sent := e.sentOf(); sent["k.md"] != sent["new.md"] || sent["k.md"] != "written, with a backup outside\n" {
				t.Errorf("then published %q", sent)
			}
		})
	}
}

// A directory that waits by its own name, since the survey does not see into it: what
// is in it waits by that name. Nobody may list it, and nobody can tell of a file with
// a second name whether that is in there; or it lies too deep, and the file is found.
// Either way nothing of it goes out, also after a start (Claude L19-1).
func TestR25NothingGoesOutOfADirectoryThatWaitsByItsName(t *testing.T) {
	t.Parallel()
	deep := strings.Repeat("d/", configspec.MaxDepth-1) + "d"
	for name, dir := range map[string]string{"nobody may list it": "h", "it lies too deep": deep} {
		for _, again := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, a start %v", name, again), func(t *testing.T) {
				t.Parallel()
				shut := dir == "h"
				if shut && os.Geteuid() == 0 {
					t.Skip("root reads every directory")
				}
				e := newEnv(t)
				e.plane.scopes = []*Scope{e.personal}
				at := e.path("personal/" + dir)
				for _, p := range []string{"one.md", "two.md"} {
					e.write("personal/"+dir+"/"+p, "waits\n")
				}
				open := func() {}
				if shut {
					for _, p := range []string{"one.md", "two.md"} {
						if err := os.Link(at+"/"+p, filepath.Join(e.outsideDir(), p)); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.Chmod(at, 0); err != nil {
						t.Fatal(err)
					}
					open = func() { _ = os.Chmod(at, 0o755) }
					t.Cleanup(open)
				}
				e.plane.publish(e.personal, map[string]string{"k.md": "K\n", "z.md": "z\n"})
				e.looks(2)
				if why := e.unsynced(); why[dir] == "" {
					t.Fatalf("the directory does not wait: %v", why)
				}
				from := at
				if shut {
					from = e.outsideDir()
				}
				if err := os.Remove(e.path("personal/k.md")); err != nil {
					t.Fatal(err)
				}
				for p, of := range map[string]string{"k.md": "one.md", "new.md": "two.md"} {
					if err := os.Link(from+"/"+of, e.path("personal/"+p)); err != nil {
						t.Fatal(err)
					}
				}
				e.write("personal/z.md", "with no other name\n")
				e.looks(1)
				if again {
					e.restart()
				}
				e.looks(4)
				sent, why := e.sentOf(), e.unsynced()
				if sent["z.md"] != "with no other name\n" || sent["k.md"] != "K\n" || sent["new.md"] != "" {
					t.Errorf("published %q", sent)
				}
				if why["k.md"] == "" && len(e.unsure(e.personal)) == 0 || why["new.md"] == "" {
					t.Errorf("not sent %v, marked %v", why, e.unsure(e.personal))
				}
				// Once it can be looked into, each file waits by its own names.
				open()
				e.looks(3)
				sent, why = e.sentOf(), e.unsynced()
				if sent["k.md"] != "K\n" || sent["new.md"] != "" || why["new.md"] != whyHeld || len(e.unsure(e.personal)) != 1 {
					t.Errorf("then published %q, not sent %v, marked %v", sent, why, e.unsure(e.personal))
				}
			})
		}
	}
}

// What waits by its name and is no such directory keeps nothing else: a link, whatever
// it leads to, and a directory the survey does list, in the place of a file that waits.
func TestR25WhatWaitsByItsNameKeepsNothingElse(t *testing.T) {
	t.Parallel()
	for name, stands := range map[string]func(e *env) error{
		"a link to a file":        func(e *env) error { return os.Symlink("z.md", e.path("personal/h.md")) },
		"a link to nothing":       func(e *env) error { return os.Symlink("none", e.path("personal/h.md")) },
		"a link out of the scope": func(e *env) error { return os.Symlink(e.outsideDir(), e.path("personal/h.md")) },
		"a directory in the place of a file": func(e *env) error {
			e.write("personal/h.md", "waits\n")
			return nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			if err := os.MkdirAll(e.path("personal"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := stands(e); err != nil {
				t.Fatal(err)
			}
			e.plane.publish(e.personal, map[string]string{"k.md": "K\n", "z.md": "z\n"})
			e.looks(2)
			if name == "a directory in the place of a file" {
				if err := os.Remove(e.path("personal/h.md")); err != nil {
					t.Fatal(err)
				}
				e.write("personal/h.md/in.md", "")
				e.looks(1)
				e.write("personal/h.md/new.md", "new\n")
				if err := os.Link(e.path("personal/h.md/new.md"), e.path("personal/other.md")); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Link(e.path("personal/k.md"), filepath.Join(e.outsideDir(), "k.md")); err != nil {
				t.Fatal(err)
			}
			e.write("personal/k.md", "written, with a backup outside\n")
			e.looks(4)
			sent := e.sentOf()
			if sent["k.md"] != "written, with a backup outside\n" || len(e.unsure(e.personal)) != 0 {
				t.Errorf("published %q, marked %v, not sent %v", sent, e.unsure(e.personal), e.unsynced())
			}
			if name == "a directory in the place of a file" && (sent["other.md"] != "new\n" || sent["h.md/new.md"] != "new\n") {
				t.Errorf("published %q, not sent %v", sent, e.unsynced())
			}
		})
	}
}

// The user moved a file while the Worker's version of it was at its path, and that
// revision is taken back: the file waits under its new name, and the old path is the
// user's to decide, or its removal would go out alone (Claude L18-2). Also where the
// recovery is stopped at any step.
func TestR25AStopWhileAMovedVersionIsTakenBack(t *testing.T) {
	t.Parallel()
	base := map[string]string{"q.md": "Q\n", "z.md": "z\n"}
	if stops := eachStop(t, "personal", func(t *testing.T, stop func(e *env)) {
		named := false
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, base)
		e.looks(2)
		e.plane.publish(e.personal, with(base, "q.md", "cancelled\n"))
		if !e.crashAt("record", "") {
			t.Fatal("not stopped")
		}
		e.does(renamed("q.md", "new.md"))
		e.plane.publish(e.personal, base)
		e.restart()
		e.stopAt(func(step, _ string) error {
			// The name the Worker makes is what tells the next start that nothing is
			// left to look for: by then the mark is on the disk.
			if named = named || step == "link"; step == "link" && !e.ledger(e.personal).marks("q.md") {
				t.Error("the Worker makes its name for the file before q.md is marked")
			}
			stop(e)
			return nil
		})
		e.restart()
		e.looks(4)
		e.waitsForItsUser("q.md", "new.md")
		if _, err := os.Lstat(e.path("personal/" + withdrawnDir + "/q.md")); err != nil {
			t.Errorf("the Worker has no name for it: %v (a link was asked for %v)", err, named)
		}
		if e.journalLeft(e.personal) {
			t.Error("a journal is left")
		}
	}); stops < 6 {
		t.Errorf("%d stops: the test does not run what it names", stops)
	}
}

// What is asked of a file is asked of the one that is read: another that takes its
// place between the two, though it holds the same, is another name of what waits, and
// neither goes out nor is joined.
func TestR25TheFileThatIsReadIsTheOneThatWasAskedOf(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"read", "merge"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			mine := "MINE\n" + linesR25
			e.write("personal/h.md", mine)
			e.plane.publish(e.personal, map[string]string{"k.md": linesR25})
			e.looks(2)
			e.write("personal/k.md", mine) // a copy, which is the user's own
			if step == "merge" {
				e.plane.publish(e.personal, map[string]string{"k.md": linesR25 + "PEER\n"})
			}
			done := false
			e.syncer.fault = func(at, p string) error {
				if at == step && p == "k.md" {
					done = true
					return linked("h.md", "k.md")(e)
				}
				return nil
			}
			e.someLooks(1)
			e.syncer.fault = nil
			if !done {
				t.Fatal("the step is not reached: the test does not run what it names")
			}
			l := e.ledger(e.personal)
			if step == "read" && l.Why["k.md"] != reason(whyMoving) {
				t.Errorf("the look that read another file says %v", l.Why)
			}
			if r := e.last(e.personal); step == "merge" && r.Reason != "apply.changed_meanwhile" {
				t.Errorf("the look that read another file reports %+v", r)
			}
			e.someLooks(4)
			e.nothingPublished()
			l = e.ledger(e.personal)
			if _, conflicting := l.Conflicts["k.md"]; !conflicting && !l.marks("k.md") {
				t.Errorf("k.md does not wait: %v", l.Why)
			}
		})
	}
}
