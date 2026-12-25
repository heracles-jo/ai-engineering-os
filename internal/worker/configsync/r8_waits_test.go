//go:build darwin || linux

package configsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// What an operator sees of a path that waits for its way (ADR-037 W4), as
// docs/runbooks/RECOVERY.md "윗 directory가 바뀌어 기다리는 경로" tells
// it: each statement of that item is held to the code here. The Worker
// placed its file, somebody changed a directory above it, and the record
// of the revision failed (Codex R8-H1's steps; the engine's tests hold the
// invariants, this one the runbook).
func TestR8WhatAnOperatorSeesOfAPathThatWaitsForItsWay(t *testing.T) {
	t.Parallel()
	for _, change := range []wayChange{wayChanges[0], wayChanges[2]} {
		t.Run(change.name, func(t *testing.T) {
			t.Parallel()
			e, one, two, _ := wayStart(t, wayOps[0])
			var logs bytes.Buffer
			e.syncer.log = slog.New(slog.NewJSONHandler(&logs, nil))
			personal := e.path("personal")
			state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
			done := false
			e.syncer.fault = func(step, p string) error {
				if step != "record" || done {
					return nil
				}
				done = true
				if err := change.do(personal); err != nil {
					t.Fatal(err)
				}
				return errors.New("the record could not be written")
			}
			_ = e.once()
			e.syncer.fault = nil
			staged := func() []string {
				entries, err := os.ReadDir(filepath.Join(personal, tmpDir))
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, entry := range entries {
					names = append(names, entry.Name())
				}
				return names
			}
			first := staged()
			for range 3 {
				_ = e.once()
			}
			// The scope: failed, apply.not_undone, at the revision before.
			if got := e.last(e.personal); !got.Failed || got.Reason != "apply.not_undone" || got.AppliedRevisionID != one.ID {
				t.Fatalf("the scope reports %+v", got)
			}
			// The log: the lines the runbook names, and the class.
			for _, line := range []string{
				`"msg":"an application could not be undone"`,
				`"msg":"an application did not end; undoing it"`,
				`"msg":"a scope was not followed this time"`,
				`"errorClass":"internal"`,
			} {
				if !strings.Contains(logs.String(), line) {
					t.Fatalf("the log has no %s:\n%s", line, logs.String())
				}
			}
			// The status: the path waits. The journal: its last record of
			// the path says unproven.
			st, err := ReadStatus(e.stateDir)
			if err != nil || len(st) != 1 || len(st[0].Uncertain) != 1 || st[0].Uncertain[0].Path != wayPath {
				t.Fatalf("the status: %+v, %v", st, err)
			}
			raw, err := os.ReadFile(filepath.Join(state, logFile))
			if err != nil {
				t.Fatal(err)
			}
			var last record
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
				var r record
				if err := json.Unmarshal([]byte(line), &r); err != nil {
					t.Fatal(err)
				}
				if r.Path == wayPath {
					last = r
				}
			}
			if last.Step == nil || !last.Step.Unproven || len(last.Step.Ways) != 2 {
				t.Fatalf("the journal's last record of the path: %+v", last.Step)
			}
			// The commands: refused, with what to do.
			for _, mine := range []bool{false, true} {
				if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, wayPath, mine); err == nil || !strings.Contains(err.Error(), "an application did not end; run the Worker") {
					t.Fatalf("mine %v: %v", mine, err)
				}
			}
			// Nothing is moved, deleted or published while it waits: the
			// staging directory holds what it held, and the journal stays.
			if now := staged(); len(first) == 0 || !slices.Equal(now, first) {
				t.Fatalf("the staging directory held %q and holds %q", first, now)
			}
			if !e.journalLeft(e.personal) {
				t.Fatal("the journal is gone while the path waits")
			}
			if some, _ := e.publishedHolds("B\n"); some || len(e.plane.published) != 0 {
				t.Fatalf("published while the path waits: %d", len(e.plane.published))
			}
			// The directory is given back: the next recovery ends it by
			// itself. The path holds what it held before the revision, and
			// still waits; the revision is applied beside it.
			if err := change.back(personal); err != nil {
				t.Fatal(err)
			}
			for range 4 {
				_ = e.once()
			}
			if e.journalLeft(e.personal) {
				t.Fatal("the directory is back, and the journal stays")
			}
			if _, err := os.Lstat(filepath.Join(personal, tmpDir)); err == nil {
				t.Fatal("the staging directory stays after the journal went")
			}
			e.holds("personal/"+wayPath, "A\n")
			e.waits(e.personal, wayPath)
			if got := e.last(e.personal); got.Failed || got.AppliedRevisionID != two.ID {
				t.Fatalf("after the directory is back the scope reports %+v", got)
			}
			// The user ends the mark: the revision's file.
			if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, wayPath, false); err != nil {
				t.Fatal(err)
			}
			e.holds("personal/"+wayPath, "B\n")
			if e.stillWaits(e.personal, wayPath) {
				t.Fatal("the path waits after it was resolved")
			}
		})
	}
}

// The same item's way (나): the directory cannot be given back, a person
// reconciled, and the journal's two files are removed by hand with the
// Worker stopped; the record is kept. The runbook says of what follows:
// the staging directory that is left is kept whole (nothing in it is
// deleted: the path's earlier file is there), the path's mark is still in
// the record, so the path is neither published nor written over, and
// 'config resolve' ends it.
func TestR8AJournalDroppedByHandAfterAPathWaitedLosesNothingStaged(t *testing.T) {
	t.Parallel()
	e, _, _, _ := wayStart(t, wayOps[0])
	personal := e.path("personal")
	state := filepath.Join(e.stateDir, ledgerDir, e.personal.ID)
	change, done := wayChanges[0], false
	e.syncer.fault = func(step, p string) error {
		if step != "record" || done {
			return nil
		}
		done = true
		if err := change.do(personal); err != nil {
			t.Fatal(err)
		}
		return errors.New("the record could not be written")
	}
	_ = e.once()
	e.syncer.fault = nil
	_ = e.once()
	if !e.journalLeft(e.personal) || !e.stillWaits(e.personal, wayPath) {
		t.Fatal("the path does not wait: the test does not run what it names")
	}
	for _, name := range []string{journalFile, logFile} {
		if err := os.Remove(filepath.Join(state, name)); err != nil {
			t.Fatal(err)
		}
	}
	e.restart()
	for range 4 {
		_ = e.once()
	}
	if _, err := os.Lstat(filepath.Join(personal, tmpDir)); err == nil {
		t.Fatal("the staging directory was not kept aside")
	}
	if got := keptAside(t, personal); !slices.Contains(got, "A\n") {
		t.Fatalf("the path's earlier file is not among what was kept: %q", got)
	}
	e.waits(e.personal, wayPath)
	e.holds("personal/"+wayPath, "B\n")
	if n := len(e.plane.published); n != 0 {
		t.Fatalf("%d commits were published with the path waiting", n)
	}
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, wayPath, false); err != nil {
		t.Fatal(err)
	}
	if e.stillWaits(e.personal, wayPath) {
		t.Fatal("the path waits after it was resolved")
	}
}
