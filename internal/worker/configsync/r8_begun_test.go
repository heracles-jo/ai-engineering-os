//go:build darwin || linux

package configsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A journal whose beginning failed after it told of a keeping stays
// (started, Codex R5-M1 in the eighth review). The invariant, for every
// run that wrote the head of a journal, whoever runs it (an application,
// files written again, a command): it ends with the journal concluded, or
// it passes the one recovery from the disk (stopped) and its error says
// the record was read again. No caller comes back with a journal left
// that it did not hand to that recovery, and none goes on with what it
// held of the record before. (The application did so; files written
// again and the command returned the beginning's error as it was.)

// leftStaging puts a staging directory with one file into the directory
// of sc, as a stop without a journal leaves it.
func (e *env) leftStaging(sc *Scope) {
	e.t.Helper()
	e.write(kindDirs[sc.Kind]+"/"+tmpDir+"/0", "left\n")
}

// failingBeginning makes the beginning of the next journal in the records
// of sc fail after its keeping was recorded and flushed: the flush of the
// log that follows (the new staging directory's record) fails, once, or
// every flush from then on while still is true. note is the seam of the
// tree that is to begin.
func (e *env) failingBeginning(sc *Scope, still *bool) (note func(step, p string) error, failed *bool) {
	e.t.Helper()
	state := filepath.Join(e.stateDir, ledgerDir, sc.ID)
	noted, syncs := false, 0
	failed = new(bool)
	logSyncFaults.Store(state, func() error {
		if !noted {
			return nil
		}
		// The first flush after the record of the keeping is the
		// keeping's own.
		if syncs++; syncs == 2 || (syncs > 2 && *still) {
			*failed = true
			return errors.New("the log could not be flushed")
		}
		return nil
	})
	e.t.Cleanup(func() { logSyncFaults.Delete(state) })
	return func(step, p string) error {
		if step == "note" && strings.HasPrefix(p, asideDir+"/") {
			noted = true
		}
		return nil
	}, failed
}

// deskOf is the desk of the commands at the scope of kind.
func (e *env) deskOf(kind string) *desk {
	e.t.Helper()
	root, unlock, err := lockState(context.Background(), e.stateDir)
	if err != nil {
		e.t.Fatal(err)
	}
	d, err := openLocked(context.Background(), root, kind)
	if err != nil {
		unlock()
		e.t.Fatal(err)
	}
	closer := d.closer
	d.closer = func() { closer(); unlock() }
	return d
}

// The command (config resolve --theirs of a path that waits), in either
// scope. The failure: nothing is resolved, the mark stays, the path holds
// what it held, what was left is kept, and the error says that and what
// to do (unresolved). Where the disk works again at once, the recovery the command
// hands the journal to ends it (the journal is gone); where it does not,
// the journal stays, the next command is told that an application did not
// end, and the Worker's next start ends it. After either, the command,
// given again, resolves the path (the normal path).
func TestR8ACommandWhoseBeginningFailedHandsItsJournalToTheRecovery(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"user", "tenant"} {
		for _, lasting := range []bool{false, true} {
			name := kindDirs[kind] + ", the disk works again at once"
			if lasting {
				name = kindDirs[kind] + ", the disk keeps failing"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				e := r5Both(t)
				sc, in := e.personal, ScopePersonal
				if kind == "tenant" {
					sc, in = e.shared, ScopeShared
				}
				at := kindDirs[kind] + "/a.md"
				e.uncertainAt(sc, "a.md", "unknown\n")
				e.leftStaging(sc)
				still := lasting
				note, failed := e.failingBeginning(sc, &still)
				d := e.deskOf(kind)
				d.t.fault = note
				ctx := context.Background()
				var cmdErr error
				if stopDesk(d, func() { cmdErr = d.resolve(ctx, "a.md", false, false, true) }) {
					t.Fatal("the command stopped")
				}
				if !*failed || cmdErr == nil {
					t.Fatalf("the beginning did not fail as the test says (failed %v): %v", *failed, cmdErr)
				}
				// The failure path.
				if !errors.Is(cmdErr, errStateReread) {
					t.Fatalf("the command came back with a journal it did not hand to the recovery: %v", cmdErr)
				}
				for _, want := range []string{"a.md is not resolved", "'config status'", asideDir, "run the Worker"} {
					if !strings.Contains(cmdErr.Error(), want) {
						t.Fatalf("the error does not say %q: %v", want, cmdErr)
					}
				}
				e.holds(at, "unknown\n")
				e.waits(sc, "a.md")
				if got := keptAside(t, e.path(kindDirs[kind])); len(got) != 1 || got[0] != "left\n" {
					t.Fatalf("what was left in the staging directory: kept %q", got)
				}
				if left := e.journalLeft(sc); left != lasting {
					t.Fatalf("the journal is left: %v (the disk keeps failing: %v): %v", left, lasting, cmdErr)
				}
				if lasting {
					if ruleOf(cmdErr) != "apply.not_undone" {
						t.Fatalf("the journal stays, and the error is not apply.not_undone: %v", cmdErr)
					}
					// Another command meanwhile: refused, nothing changed.
					if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", false); err == nil || !strings.Contains(err.Error(), "an application did not end") {
						t.Fatalf("a command while the journal is left: %v", err)
					}
					e.holds(at, "unknown\n")
					// The restart and the recovery: the disk works again.
					still = false
					e.restart()
					for range 3 {
						_ = e.once()
					}
					if e.journalLeft(sc) {
						t.Fatal("the Worker's start did not end the journal the command left")
					}
				}
				e.holds(at, "unknown\n")
				e.waits(sc, "a.md")
				if got := keptAside(t, e.path(kindDirs[kind])); len(got) != 1 {
					t.Fatalf("kept after the recovery: %q", got)
				}
				if _, err := os.Lstat(e.path(kindDirs[kind] + "/" + tmpDir)); err == nil {
					t.Fatal("a staging directory is left after the journal went")
				}
				// The normal path: the command, given again.
				logSyncFaults.Delete(filepath.Join(e.stateDir, ledgerDir, sc.ID))
				if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", false); err != nil {
					t.Fatal(err)
				}
				e.holds(at, "A\n")
				if e.stillWaits(sc, "a.md") {
					t.Fatal("the path still waits after it was resolved")
				}
			})
		}
	}
}

// Files written again (Syncer.settle, the shared directory: b.md went
// missing), with a staging directory left that the look's own recovery did
// not see (it came there since). The failure: the run hands its journal to
// the recovery, and its error says the record was read again, so the look
// writes nothing it held before; the file is not written by a run that
// did not begin. Then the restart: the journal, if it stayed, is ended,
// and the file is written again.
func TestR8FilesWrittenAgainWhoseBeginningFailedHandTheirJournalToTheRecovery(t *testing.T) {
	t.Parallel()
	for _, lasting := range []bool{false, true} {
		name := "the disk works again at once"
		if lasting {
			name = "the disk keeps failing"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			e.plane.scopes = []*Scope{e.shared}
			sc := e.shared
			e.remove("shared/b.md")
			e.leftStaging(sc)
			still := lasting
			note, failed := e.failingBeginning(sc, &still)
			ctx := context.Background()
			dir := filepath.Join(e.stateDir, ledgerDir, sc.ID)
			root, err := os.OpenRoot(e.path("shared"))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			l := e.onDisk(sc)
			r := repo{git: e.syncer.git, dir: filepath.Join(dir, repoDir)}
			_, runErr := e.syncer.settle(ctx, dir, tree{root: root, fault: note}, r, &l, func() error { return nil })
			if !*failed || runErr == nil {
				t.Fatalf("the beginning did not fail as the test says (failed %v): %v", *failed, runErr)
			}
			if !errors.Is(runErr, errStateReread) {
				t.Fatalf("the run came back with a journal it did not hand to the recovery: %v", runErr)
			}
			if left := e.journalLeft(sc); left != lasting {
				t.Fatalf("the journal is left: %v (the disk keeps failing: %v): %v", left, lasting, runErr)
			}
			if lasting && ruleOf(runErr) != "apply.not_undone" {
				t.Fatalf("the journal stays, and the error is not apply.not_undone: %v", runErr)
			}
			if got := fileHolds(t, e.path("shared/b.md")); got != "" {
				t.Fatalf("a run that did not begin wrote b.md: %q", got)
			}
			if got := keptAside(t, e.path("shared")); len(got) != 1 || got[0] != "left\n" {
				t.Fatalf("what was left in the staging directory: kept %q", got)
			}
			// The restart, the recovery, and the normal path after it.
			still = false
			e.restart()
			for range 3 {
				_ = e.once()
			}
			if e.journalLeft(sc) {
				t.Fatal("the Worker's start did not end the journal")
			}
			e.holds("shared/b.md", "b1\n")
			if got := keptAside(t, e.path("shared")); len(got) != 1 {
				t.Fatalf("kept after the recovery: %q", got)
			}
		})
	}
}

// The journal of no change (tree.keepLeft: a staging directory found with
// no journal is kept whole under a journal that tells only of the
// keeping) is a journal like any other for everything on the Syncer's
// side that meets one. Left on the disk (the flush of the kept names
// failed): the scope reports the failure and is not followed further in
// that look, the commands refuse and change nothing, the status is still
// read, nothing kept is lost; the next start flushes and ends it, and the
// scope is followed as before.
func TestR8AJournalOfNoChangeIsAJournalToEveryReader(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"user", "tenant"} {
		t.Run(kindDirs[kind], func(t *testing.T) {
			t.Parallel()
			e := r5Both(t)
			e.flushes()
			sc, in := e.personal, ScopePersonal
			if kind == "tenant" {
				sc, in = e.shared, ScopeShared
			}
			e.plane.scopes = []*Scope{sc}
			at := kindDirs[kind] + "/a.md"
			e.uncertainAt(sc, "a.md", "unknown\n")
			e.leftStaging(sc)
			failing := true
			e.syncer.fault = func(step, p string) error {
				if failing && step == "flushdir" && strings.HasPrefix(p, asideDir) {
					return errors.New("the directory could not be flushed")
				}
				return nil
			}
			if err := e.once(); err == nil {
				t.Fatal("the look said nothing of the keeping it could not flush")
			}
			j := e.journalOf(sc)
			if j == nil || len(j.Changes) != 0 || j.Kind != "put" || len(j.Kept) == 0 {
				t.Fatalf("the journal left: %+v: the test does not run what it names", j)
			}
			if got := e.last(sc); !got.Failed || got.Reason != "apply.not_undone" {
				t.Fatalf("the scope reports %+v", got)
			}
			ctx := context.Background()
			for _, mine := range []bool{false, true} {
				if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", mine); err == nil || !strings.Contains(err.Error(), "an application did not end") {
					t.Fatalf("mine %v, with the journal left: %v", mine, err)
				}
			}
			if st, err := ReadStatus(e.stateDir); err != nil || len(st) == 0 {
				t.Fatalf("the status with the journal left: %+v, %v", st, err)
			}
			e.holds(at, "unknown\n")
			e.waits(sc, "a.md")
			// The restart and the recovery.
			failing = false
			e.restart()
			for range 3 {
				_ = e.once()
			}
			if e.journalLeft(sc) {
				t.Fatal("the next start did not end the journal of no change")
			}
			if got := keptAside(t, e.path(kindDirs[kind])); len(got) != 1 || got[0] != "left\n" {
				t.Fatalf("kept: %q", got)
			}
			e.holds(at, "unknown\n")
			if got := e.last(sc); got.Failed {
				t.Fatalf("the scope still reports a failure: %+v", got)
			}
			// The normal path again.
			if _, err := ResolveIn(ctx, e.stateDir, in, "a.md", false); err != nil {
				t.Fatal(err)
			}
			e.holds(at, "A\n")
		})
	}
}
