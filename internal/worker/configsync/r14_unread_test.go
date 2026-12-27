//go:build darwin || linux

package configsync

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// Codex R14-H1: a revision was put in place in part, or whole, and the
// Worker stopped before it was recorded. While that is undone a file of it
// cannot be read once: asking when its directory was made fails, or nobody
// may read it. That says nothing of whose the file is. It was taken for a
// file of the user's (its content was not the one recorded), the journal
// ended, and the half of the revision was published as this PC's change,
// or stayed in the shared directory without a word.
func TestR14AFileThatCannotBeReadIsNobodysForIt(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		for _, what := range []string{"a new file", "a file replaced"} {
			for _, stop := range []string{"before the record", "right before it is taken back", "right after it was taken back"} {
				for _, how := range []string{"the time of its directory is not told once", "nobody may read it"} {
					t.Run(kind+", "+what+", "+stop+", "+how, func(t *testing.T) {
						t.Parallel()
						if how == "nobody may read it" && os.Geteuid() == 0 {
							t.Skip("as root every file can be read")
						}
						e := newEnv(t)
						sc := e.shared
						if kind == "personal" {
							sc = e.personal
						}
						e.plane.scopes = []*Scope{sc}
						first := map[string]string{"d/k.md": "K\n"}
						if what == "a file replaced" {
							first["d/a.md"] = "A1\n"
						}
						next := maps.Clone(first)
						next["d/a.md"] = "A\n"
						e.plane.publish(sc, first)
						e.looks(2)
						e.plane.publish(sc, next)
						if !e.crashAt("record", "") {
							t.Fatal("no stop before the revision was recorded")
						}
						if stop != "before the record" {
							e.restart()
							step, p := "rename", "d/a.md"
							if stop == "right after it was taken back" {
								step = "after"
							}
							if !e.crashAt(step, p) {
								t.Fatalf("no stop %s", stop)
							}
						}
						a := e.path(kind + "/d/a.md")
						e.plane.publish(sc, first)
						e.restart()
						e.syncer.fault = nil
						if how == "nobody may read it" {
							if _, err := os.Lstat(a); err == nil {
								if err := os.Chmod(a, 0); err != nil {
									t.Fatal(err)
								}
							}
						} else {
							asked := false
							e.syncer.fault = func(step, p string) error {
								if step == "undo" && p == "d/a.md" && !asked {
									asked = true
									failed := false
									e.unanswered(kind, func(string) bool {
										if failed {
											return false
										}
										failed = true
										return true
									})
								}
								return nil
							}
						}
						e.someLooks(3)
						bornOther.Delete(e.path(kind))
						if _, err := os.Lstat(a); err == nil {
							if err := os.Chmod(a, 0o644); err != nil {
								t.Fatal(err)
							}
						}
						e.someLooks(8)
						if n := len(e.plane.published); n != 0 {
							t.Errorf("published %v", e.plane.sentFiles(t, 0))
						}
						if e.journalLeft(sc) {
							t.Error("the journal is left")
						}
						got, u := fileHoldsOrNone(e.path(kind), "d/a.md"), e.unsure(sc)
						switch {
						case len(u) == 1 && u[0] == "d/a.md":
							if how != "nobody may read it" {
								t.Errorf("marked %v though it could be read the next time", u)
							}
						case len(u) != 0:
							t.Errorf("marked %v", u)
						case got != first["d/a.md"]:
							t.Errorf("d/a.md holds %q and is not marked, want %q", got, first["d/a.md"])
						}
					})
				}
			}
		}
	}
}

// A path that ends marked is looked at once more, for what it holds. Where
// that look fails for a reason that may pass the journal does not end: the
// mark would say of the path that it holds nothing the Worker can read.
func TestR14AJournalDoesNotEndOnAMarkedPathItCouldNotLookAt(t *testing.T) {
	t.Parallel()
	dir, records := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	tr := tree{root: root, unsynced: true}
	p := &placer{t: tr, j: &journal{Changes: []change{{Path: "a.md", After: "b"}}, Steps: map[string]*step{"a.md": {Doubt: true}}}, log: &memLog{}, last: map[string]string{}}
	defer p.close()
	bornOther.Store(dir, func(string) (string, error) { return "", errors.New("no answer") })
	t.Cleanup(func() { bornOther.Delete(dir) })
	l := &ledger{Version: ledgerVersion, Kind: "user"}
	var stays *errJournalStays
	if err := tr.conclude(p, records, l, nil, false); !errors.As(err, &stays) || !errors.Is(err, errBirthUnasked) {
		t.Fatalf("the look that failed: %v", err)
	}
	bornOther.Delete(dir)
	if err := tr.conclude(p, records, l, nil, false); err != nil {
		t.Fatal(err)
	}
	if got := l.Uncertain["a.md"].Mine; got != sha256Hex([]byte("mine\n")) {
		t.Errorf("the mark says %q", got)
	}
}

// The Worker's file at the path becomes one nobody may read right after the
// Worker looked at it: while an application is undone, and while a save that
// came out goes back. It is not the user's file for it: the path is marked,
// and nothing of the revision is published.
func TestR14AFileNobodyMayReadSinceTheLookIsNotTheUsers(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("as root every file can be read")
	}
	for _, while := range []string{"it is undone", "a save goes back"} {
		t.Run(while, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			e.plane.scopes = []*Scope{e.personal}
			first := map[string]string{"a.md": "A\n"}
			e.plane.publish(e.personal, first)
			e.looks(2)
			e.plane.publish(e.personal, map[string]string{"a.md": "B\n"})
			a := e.path("personal/a.md")
			from := "undo"
			if while == "it is undone" {
				if !e.crashAt("record", "") {
					t.Fatal("no stop before the revision was recorded")
				}
				e.plane.publish(e.personal, first)
				e.restart()
			} else {
				from = "after"
			}
			begun, saved, shut := false, false, false
			e.syncer.fault = func(step, p string) error {
				switch {
				case step == "rename" && while == "a save goes back" && !saved:
					saved = true
					x := filepath.Join(t.TempDir(), "x")
					if err := errors.Join(os.WriteFile(x, []byte("mine\n"), 0o644), os.Rename(x, a)); err != nil {
						t.Fatal(err)
					}
				case step == from && p == "a.md":
					begun = true
				case step == "journal" && p == "a.md" && begun && !shut:
					shut = true
					if got := fileHoldsOrNone(e.path("personal"), "a.md"); got != "B\n" {
						t.Fatalf("the path holds %q: the test does not run what it names", got)
					}
					if err := os.Chmod(a, 0); err != nil {
						t.Fatal(err)
					}
				}
				return nil
			}
			_ = e.once()
			if !shut {
				t.Fatal("nothing was recorded: the test does not run what it names")
			}
			e.syncer.fault = nil
			e.someLooks(2)
			if err := os.Chmod(a, 0o644); err != nil {
				t.Fatal(err)
			}
			e.someLooks(3)
			e.nothingPublished()
			if u := e.unsure(e.personal); len(u) != 1 {
				t.Errorf("marked %v; the path holds %q", u, fileHoldsOrNone(e.path("personal"), "a.md"))
			}
			if saved {
				if got := holdsUnder(t, e.path("personal"), "mine\n"); len(got) != 1 {
					t.Errorf("the save is at %v", got)
				}
			}
		})
	}
}
