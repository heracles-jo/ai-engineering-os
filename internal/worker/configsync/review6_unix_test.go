// The reproductions of the pre-review check of round 6 (not a reviewer of
// this PR) that use the helpers built for darwin and linux.

//go:build darwin || linux

package configsync

import (
	"errors"
	"os"
	"testing"
)

// Pre-review check C1. The directory of a file to be removed is moved away
// and an empty one made in its place right after the Worker pinned the file
// (at the "place" boundary), before it took the directory's identity: the
// check of Codex R5-M2 then compared the new directory with itself, the
// revision was recorded as applied and the user's new directory removed.
// The identity is the one of the directory the file was pinned in.
func TestR6C1AParentSwappedRightAfterThePinIsNoRemoval(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t, map[string]string{"d/a.md": "A\n", "b.md": "b1\n"}, map[string]string{"b.md": "b2\n"})
	hit := false
	e.syncer.fault = func(step, p string) error {
		if step == "place" && p == "d/a.md" && !hit {
			hit = true
			if err := os.Rename(e.path("personal/d"), e.path("personal/other")); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(e.path("personal/d"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	}
	_ = e.once()
	if !hit {
		t.Fatal("the directory was not swapped: the test does not run what it names")
	}
	e.holds("personal/other/a.md", "A\n")
	if fi, err := os.Stat(e.path("personal/d")); err != nil || !fi.IsDir() {
		t.Fatalf("the directory the user made is gone: %v", err)
	}
	if l := e.onDisk(e.personal); l.RevisionID != one.ID {
		t.Fatalf("the record names %s: the revision is recorded as applied", l.RevisionID)
	}
	if r := e.last(e.personal); !r.Failed || r.Reason != "apply.changed_meanwhile" {
		t.Fatalf("reported %+v", r)
	}
}

// Pre-review check MUT-A (a test gap, no behaviour change). J1: before each
// exchange, exclusive rename or take-out of a path the journal's log was
// flushed after the last record naming that path. Without the batch flush
// of commitAll the whole package passed; this test fails then, for a
// path replaced, one removed and one new. (Written by the check's
// verifier; taken over here.)
func TestR6MutAEveryMoveFollowsAFlushOfItsRecord(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t,
		map[string]string{"a.md": "A\n", "gone.md": "g\n"},
		map[string]string{"a.md": "B\n", "new.md": "n\n"})
	tick, lastFlush := 0, -1
	lastRec := map[string]int{}
	moved := map[string]bool{}
	e.syncer.flushed = func() { tick++; lastFlush = tick }
	e.syncer.fault = func(step, p string) error {
		switch step {
		case "journal":
			tick++
			lastRec[p] = tick
		case "rename":
			if r, ok := lastRec[p]; ok {
				moved[p] = true
				if lastFlush < r {
					t.Errorf("%s was moved before the record naming it was flushed", p)
				}
			}
		}
		return nil
	}
	e.mustOnce()
	e.syncer.fault, e.syncer.flushed = nil, nil
	for _, p := range []string{"a.md", "gone.md", "new.md"} {
		if !moved[p] {
			t.Errorf("no move of %s was seen: %v", p, moved)
		}
	}
	if l := e.onDisk(e.personal); l.GitCommit != two.GitCommit {
		t.Fatalf("the revision was not applied")
	}
}

// Pre-review check MUT-H (a test gap). J5: the record of the revision is
// installed and the flush of the directory's names after it fails; the
// disk says the revision is applied (advance's errStateReread branch).
// The look reports it applied, with no failure, and the scope is not
// stalled: the test of Codex R5-H4 A restarts the Worker before it looks,
// which drops the stall, so it passed without that branch. (Written by
// the check's verifier; taken over here.)
func TestR6MutHARecordOnDiskThenAFlushFailedIsNoFailure(t *testing.T) {
	t.Parallel()
	e, _, two := atFirstOwn(t, map[string]string{"a.md": "A\n"}, map[string]string{"a.md": "A\n", "added.md": "new\n"})
	failed := e.failFlush(e.personal, func() bool { return e.onDisk(e.personal).GitCommit == two.GitCommit })
	reports := len(e.plane.reports)
	_ = e.once()
	if !*failed {
		t.Fatal("no flush followed the record of the revision: the test does not run what it names")
	}
	if _, stalled := e.syncer.stalled[e.personal.ID]; stalled {
		t.Errorf("the scope is stalled after an applied revision")
	}
	sent := false
	for _, r := range e.plane.reports[reports:] {
		if r.ScopeID != e.personal.ID {
			continue
		}
		sent = true
		if r.Failed || r.AppliedRevisionID != two.ID {
			t.Errorf("reported for an applied revision: %+v", r)
		}
	}
	if !sent {
		t.Error("the look sent no report of the scope")
	}
}

// Pre-review check MUT-L (a test gap). J6: once a flush of the journal's
// log failed, the placer records and moves nothing more (placer.broken):
// what the log holds at its end is not known. The undoing of an
// application that failed at its record meets a failing flush of the log;
// no record is written, and nothing moved, after it in that look. No seam
// made the log's flush fail before (logSyncFaults). The looks after take
// the journal up from the disk and end with the record and the directory
// of one revision.
func TestR6MutLAFailedFlushOfTheLogStopsTheMoves(t *testing.T) {
	t.Parallel()
	e, one, _ := atFirstOwn(t,
		map[string]string{"a.md": "A\n", "b.md": "b\n", "c.md": "c\n"},
		map[string]string{"a.md": "A2\n", "b.md": "b2\n", "c.md": "c2\n"})
	dir := e.recordsOf(e.personal)
	recorded, undoing, flushFailed, after := false, false, false, []string{}
	logSyncFaults.Store(dir, func() error {
		if undoing && !flushFailed {
			flushFailed = true
			return errors.New("the journal's log could not be flushed")
		}
		return nil
	})
	t.Cleanup(func() { logSyncFaults.Delete(dir) })
	e.syncer.fault = func(step, p string) error {
		switch {
		case step == "record" && !recorded:
			recorded = true
			return errors.New("the disk said no")
		case step == "undo":
			undoing = true
		}
		if flushFailed {
			switch step {
			case "journal", "rename", "link", "unlink", "aside", "kept":
				after = append(after, step+" "+p)
			}
		}
		return nil
	}
	_ = e.once()
	if !flushFailed {
		t.Fatal("no flush of the log failed in the undoing: the test does not run what it names")
	}
	if len(after) > 0 {
		t.Fatalf("recorded or moved after the log's flush failed: %v", after)
	}
	e.syncer.fault = nil
	logSyncFaults.Delete(dir)
	e.someLooks(4)
	if e.journalLeft(e.personal) {
		t.Fatal("the journal is still there")
	}
	l := e.onDisk(e.personal)
	want := map[string]string{"a.md": "A\n", "b.md": "b\n", "c.md": "c\n"}
	if l.RevisionID != one.ID {
		want = map[string]string{"a.md": "A2\n", "b.md": "b2\n", "c.md": "c2\n"}
	}
	for p, content := range want {
		e.holds("personal/"+p, content)
	}
}
