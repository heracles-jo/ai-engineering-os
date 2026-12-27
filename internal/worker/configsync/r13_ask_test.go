//go:build darwin || linux

package configsync

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

// When a thing was made is asked in many places, and has three answers that
// are not a time: the file system has none, asking failed, and another time
// than the one recorded. "None" is never written down as what a thing of the
// Worker's is known by (Codex R13-M3): a journal, a file or a directory with
// none beside its identity could never be shown to be the Worker's again.

// The file system tells the time of the scope's directory while it is asked
// whether the Worker can sync there, and none when the journal is begun. No
// journal is begun then, and nothing is moved: a stop right before the
// revision was recorded left a journal no recovery would take up, for good.
func TestR13NoJournalIsBegunWhereNothingSaysWhenTheDirectoryWasMade(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"personal", "shared"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			sc := e.shared
			if kind == "personal" {
				sc = e.personal
			}
			e.plane.scopes = []*Scope{sc}
			e.plane.publish(sc, map[string]string{"k.md": "K\n"})
			e.looks(2)
			e.plane.publish(sc, map[string]string{"k.md": "K\n", "n.md": "N\n"})
			e.restart()
			dir := e.path(kind)
			root, err := bornNamed(dir)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { bornOther.Delete(dir); probeSteps.Delete(dir) })
			asked := false
			probeSteps.Store(dir, func(step string) error {
				if step == "checked" {
					bornOther.Store(dir, func(b string) string {
						if b == root {
							asked = true
							return ""
						}
						return b
					})
				}
				return nil
			})
			stopped := e.stopAt(func(step, _ string) error {
				switch step {
				case "stage":
					bornOther.Delete(dir)
				case "record":
					panic(crash{})
				}
				return nil
			})
			bornOther.Delete(dir)
			probeSteps.Delete(dir)
			if !asked {
				t.Fatal("the directory was not asked again: the test does not run what it names")
			}
			if stopped || e.journalLeft(sc) {
				t.Errorf("a journal was begun (stopped %v, left %v)", stopped, e.journalLeft(sc))
			}
			if r := e.last(sc); !stopped && (!r.Failed || r.Reason != "apply.no_birth_time") {
				t.Errorf("the report: %+v; want failed, apply.no_birth_time", r)
			}
			// Told again, the revision goes in.
			e.restart()
			e.syncer.fault = nil
			e.someLooks(4)
			e.holds(kind+"/n.md", "N\n")
			if e.journalLeft(sc) || len(e.unsure(sc)) != 0 || len(e.plane.published) != 0 {
				t.Errorf("journal left %v, marked %v, %d publications", e.journalLeft(sc), e.unsure(sc), len(e.plane.published))
			}
		})
	}
}

// What the Worker makes and nothing says the time of is not written down as
// its own: a directory on the way to a path, a file staged, a file written
// again by an undoing.
func TestR13WhatIsMadeWithNoTimeIsNotRecordedAsTheWorkers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	bornOther.Store(dir, func(string) string { return "" })
	t.Cleanup(func() { bornOther.Delete(dir) })
	tr := tree{root: root, unsynced: true}
	d, err := tr.makeStaging()
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte("A\n"))
	sum := hex.EncodeToString(digest[:])
	changes := []change{{Path: "a.md", Before: absent, After: sum}}
	log := &memLog{}
	pl := &placer{t: tr, d: d, j: &journal{Changes: changes, Steps: map[string]*step{}}, log: log, last: map[string]string{}}
	defer pl.close()
	if err := pl.stage(changes, func(string) ([]byte, bool) { return []byte("A\n"), true }); !errors.Is(err, errNoBirth) {
		t.Errorf("staged: %v", err)
	}
	st := &step{}
	if h, err := pl.make("a.md", st, []byte("A\n"), sum); !errors.Is(err, errNoBirth) || h != nil {
		t.Errorf("written again: %v", err)
	}
	if len(st.Own) != 0 || pl.j.Steps["a.md"] != nil && len(pl.j.Steps["a.md"].Own) != 0 {
		t.Errorf("recorded as the Worker's: %+v, %+v", st.Own, pl.j.Steps["a.md"])
	}
	if err := pl.makeWay("d/x.md", nil, false); !errors.Is(err, errNoBirth) {
		t.Errorf("the directory: %v", err)
	}
	for _, e := range pl.j.Dirs {
		if e.kind() == dirMade {
			t.Errorf("recorded as made: %+v", e)
		}
	}
}
