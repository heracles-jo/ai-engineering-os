//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// What the mutants of round 23 lived through: each of these is a condition of the code that
// no other test needed.

// What a command names, and what it says it did, where another name waits too.
func TestReport23WhatACommandNames(t *testing.T) {
	t.Parallel()
	caseCounts(t)
	start := func(t *testing.T) *row23 {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.held("h.md")
		return r
	}
	t.Run("both names, before a look has seen the second", func(t *testing.T) {
		r := start(t)
		r.wr("H.md", "MINE\n")
		r.cmd("add", "h.md", "H.md")
		r.looks(5)
		if len(r.errs) > 0 || !slices.Equal(r.let, []string{"H.md", "h.md"}) || r.sentOf()["H.md"] != "MINE\n" {
			t.Errorf("added %v, %v; sent %v; %s", r.let, r.errs, r.sentOf(), r.statusLines())
		}
	})
	t.Run("--theirs of a name whose file is not put here", func(t *testing.T) {
		r := start(t)
		r.peer("H.md", "PEER\n")
		r.looks(3)
		r.cmd("theirs", "H.md")
		if len(r.errs) != 1 || !strings.Contains(r.errs[0], "it is not put while h.md waits") || r.peerIsThere("H.md") || !slices.Equal(r.heldNow(), []string{"h.md"}) {
			t.Errorf("%v; put there: %v", r.errs, r.peerIsThere("H.md"))
		}
	})
	t.Run("--mine of a name where nothing is", func(t *testing.T) {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.held("H.md")
		l := r.ledger(r.personal)
		must23(t, r.mark(r.personal, map[string]conflict{"h.md": {}}, &l))
		r.looks(2)
		did, err := ResolveIn(context.Background(), r.stateDir, "personal", "h.md", true)
		r.looks(3)
		if err != nil || did.Beside != "" || !slices.Equal(r.heldNow(), []string{"H.md"}) {
			t.Errorf("--mine h.md, where nothing is: beside %q, %v; %s", did.Beside, err, r.statusLines())
		}
		r.nothingPublished()
	})
}

// Directories that were held as ones nobody could list, and can be listed now: 'add --all'
// adds none before its user was shown what is in it, and nothing that waits by the name of one
// it left out, and says why. By its name one is added, and no file of the revision is said to
// be: that waits for nobody.
func TestReport23AddOfDirectoriesThatCanBeListedAgain(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	start := func(t *testing.T) *row23 {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.wr("k/s.md", "SECRET\n")
		if !insensitive(t) {
			r.wr("K/n.md", "SECRET\n")
		}
		r.sh("k", 0o300)
		r.peer()
		r.looks(2)
		return r
	}
	t.Run("all", func(t *testing.T) {
		r := start(t)
		r.sh("k", 0o755)
		r.cmd("all")
		said := strings.Join(r.errs, "\n")
		if len(r.let) > 0 || !strings.Contains(said, "k is not added: it can be listed again, and nobody was shown k/s.md") {
			t.Errorf("added %v, %s", r.let, said)
		}
		if !insensitive(t) && !strings.Contains(said, "K/n.md is not added: k waits by the same name") {
			t.Errorf("nothing is said of K/n.md: %s", said)
		}
		r.looks(4)
		r.nothingPublished()
	})
	t.Run("a file of the revision in it", func(t *testing.T) {
		r := start(t)
		r.sh("k", 0o755)
		if !insensitive(t) {
			r.rm("K/n.md")
		}
		r.looks(2)
		r.cmd("add", "k/s.md")
		r.looks(4)
		if r.let = nil; r.sentOf()["k/s.md"] == "" || !r.ledger(r.personal).Held["k"] {
			t.Fatalf("not what this asks about: %v, %s", r.sentOf(), r.statusLines())
		}
		r.cmd("add", "k")
		if len(r.errs) > 0 || !slices.Equal(r.let, []string{"k/"}) {
			t.Errorf("added %v, %v", r.let, r.errs)
		}
	})
}

// A directory stands where a file in conflict was. --mine of the name ends the conflict, also
// where the last look could not list it; and what is in it then, and no look has seen, waits.
func TestReport23MineOfAConflictWhereADirectoryIs(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	for _, shut := range []bool{false, true} {
		r := &row23{env: newEnv(t)}
		r.plane.scopes = []*Scope{r.personal}
		r.conflict("d")
		r.rm("d")
		r.wr("d/a.md", "SECRET\n")
		if shut {
			r.sh("d", 0o300)
		}
		r.looks(2)
		r.sh("d", 0o755)
		r.conflicting(r.personal, "d")
		r.cmd("mine", "d")
		r.let = nil
		r.looks(5)
		if len(r.errs) > 0 || len(r.ledger(r.personal).Conflicts) > 0 || !slices.Contains(r.heldNow(), "d/a.md") || r.publishes("SECRET") {
			t.Errorf("not listed %v: %v; %s", shut, r.errs, r.statusLines())
		}
	}
}

// M23-1, where the look that fails saw both names: q.md is linked to the name that waits and
// removed after that look. What that look saw is forgotten with it, or the two names would be
// those of one file, of which one was removed.
func TestReport23ALinkAndALookThatFails(t *testing.T) {
	t.Parallel()
	mayListAll(t)
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.wr("h.md", "held\n")
	r.peer("q.md", "Q\n")
	r.looks(3)
	r.rm("h.md")
	must23(t, os.Link(r.path("personal/q.md"), r.path("personal/h.md")))
	r.wr("n.md", "for the record to change\n")
	dir := r.recordsOf(r.personal)
	must23(t, os.Chmod(dir, 0o500))
	err := r.once()
	must23(t, os.Chmod(dir, 0o700))
	if err == nil {
		t.Fatal("the look did not fail")
	}
	r.rm("q.md")
	r.someLooks(6)
	if of := r.sentOf(); of != nil && of["q.md"] == "" || !r.ledger(r.personal).marks("q.md") {
		t.Errorf("sent %v; %s", of, r.statusLines())
	}
}

// R23-L1, where the look at the new directory fails after it surveyed that: nothing of the
// old one is remembered then either.
func TestReport23AnotherDirectoryIsAnotherMemoryAfterItsSurvey(t *testing.T) {
	t.Parallel()
	surveyed := false
	for n := 1; n < 100; n++ {
		e := newEnv(t)
		e.plane.scopes = []*Scope{e.personal}
		e.plane.publish(e.personal, map[string]string{"z.md": "z\n", "q.md": "Q\n"})
		e.looks(3)
		old := map[string]bool{}
		for _, s := range e.syncer.last[e.personal.ID] {
			old[s.id] = true
		}
		must23(t, os.Rename(e.path("personal"), e.path("old")))
		was, dir := e.ledger(e.personal).Dir, e.recordsOf(e.personal)
		calls, hit := 0, false
		unsyncedDirs.Delete(dir)
		syncFaults.Store(dir, func() error {
			if calls++; calls != n {
				return nil
			}
			hit = true
			return errors.New("the disk said no")
		})
		_ = e.once()
		syncFaults.Delete(dir)
		if !hit {
			break
		}
		root, err := os.OpenRoot(e.path("personal"))
		must23(t, err)
		mark, err := tree{root: root}.mark()
		must23(t, errors.Join(err, root.Close()))
		if mark == "" || mark == was {
			continue // it is a new directory to the next look too
		}
		surveyed = true
		for p, s := range e.syncer.last[e.personal.ID] {
			if old[s.id] {
				t.Errorf("flush %d: of %s the file of the old directory is remembered", n, p)
			}
		}
	}
	if !surveyed {
		t.Error("no look failed after the directory was marked")
	}
}

// A revision changes its side of a conflict of two files that were made apart, and the look
// stops after the record of it: that is a conflict still, with the side of this revision
// (Codex R16-H1).
func TestReport23AConflictOfTwoNewFilesHasTheOtherSideOfItsRevision(t *testing.T) {
	t.Parallel()
	r := &row23{env: newEnv(t)}
	r.plane.scopes = []*Scope{r.personal}
	r.held("c.md")
	r.peer("c.md", "PEER\n")
	r.looks(3)
	r.conflicting(r.personal, "c.md")
	r.peer("c.md", "PEER 2\n")
	r.endsAfterTheRecord(r.rev, "it stops")
	l := r.ledger(r.personal)
	if c, conflicting := l.Conflicts["c.md"]; !conflicting || c.Theirs != sha256Hex([]byte("PEER 2\n")) || c.Mine != sha256Hex([]byte("SECRET\n")) {
		t.Errorf("the record says %+v (held %v)", c, l.Held)
	}
}

// What a look said of a name stays while the name is held on, and goes with a new hold; and a
// record made of another shares none of it.
func TestReport23AHoldAndTheReasonOfTheLook(t *testing.T) {
	t.Parallel()
	l := ledger{Held: map[string]bool{"h.md": true}, Why: map[string]string{"h.md": whyHeld, "n.md": whyUnsafe}}
	next := l.carry()
	next.Held = maps.Clone(l.Held)
	next.hold("h.md")
	next.hold("n.md")
	if want := map[string]string{"h.md": whyHeld}; !maps.Equal(next.Why, want) {
		t.Errorf("the reasons are %v, not %v", next.Why, want)
	}
	if want := map[string]string{"h.md": whyHeld, "n.md": whyUnsafe}; !maps.Equal(l.Why, want) {
		t.Errorf("the record it was made of says %v", l.Why)
	}
}
