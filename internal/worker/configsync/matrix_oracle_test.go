//go:build darwin || linux

package configsync

import (
	"strings"
	"testing"
)

// The judgement of the matrix (matrixResult.check) is itself tested: a
// real run of a cell, and the same outcome changed into a wrong one,
// which the judgement must reject (Codex R5-M5, continued in the sixth
// review: two wrong outcomes it accepted).

// boundaryOf returns the index of the first boundary of the run of base
// named name, and fails the test where there is none.
func boundaryOf(t *testing.T, base matrixRun, name string) int {
	t.Helper()
	for i, b := range runMatrix(t, base).trace {
		if b == name {
			return i
		}
	}
	t.Fatalf("no boundary %q", name)
	return -1
}

// A save by rename after the Worker read what it moved to the path
// ("held"), then a crash at the next boundary: the save is the user's
// latest, nothing of the Worker's took it out of its place, and nothing
// left it unread. A mark there is wrong.
func TestTheMatrixRejectsAMarkOnASaveNothingDisplacedAfterACrash(t *testing.T) {
	t.Parallel()
	base := matrixRun{op: matrixOps[0], fail: failNone}
	i := boundaryOf(t, base, "held "+matrixPath)
	run := base
	run.at = map[int]action{i: actionNamed("save by rename"), i + 1: actionNamed("crash")}
	res := runMatrix(t, run)
	if len(res.inert) > 0 {
		t.Fatalf("the cell did nothing of what it names: %q", res.inert)
	}
	if bad := res.check(run); len(bad) > 0 {
		t.Fatalf("the real outcome is rejected: %q", bad)
	}
	if !strings.HasPrefix(res.files[matrixPath], "save ") {
		t.Fatalf("the path holds %q", res.files[matrixPath])
	}
	if res.ledger.Uncertain == nil {
		res.ledger.Uncertain = map[string]conflict{}
	}
	res.ledger.Uncertain[matrixPath] = conflict{Mine: sha256Hex([]byte(res.files[matrixPath]))}
	if bad := res.check(run); len(bad) == 0 {
		t.Fatal("a mark on the user's save, which nothing displaced, is accepted")
	}
}

// The staged file is replaced right before the exchange ("rename"): what
// the Worker moves to the path is not what it made (owner decision 28).
// The path keeps it, marked. Putting the file of before back at the path,
// keeping the other aside and clearing the mark is wrong.
func TestTheMatrixRejectsAnOutcomeOwnerDecision28Declined(t *testing.T) {
	t.Parallel()
	base := matrixRun{op: matrixOps[0], fail: failNone}
	i := boundaryOf(t, base, "rename "+matrixPath)
	run := base
	run.at = map[int]action{i: actionNamed("staged replaced by rename")}
	res := runMatrix(t, run)
	if len(res.inert) > 0 {
		t.Fatalf("the cell did nothing of what it names: %q", res.inert)
	}
	if bad := res.check(run); len(bad) > 0 {
		t.Fatalf("the real outcome is rejected: %q", bad)
	}
	moved := res.files[matrixPath]
	if _, marked := res.ledger.Uncertain[matrixPath]; !marked || !strings.HasPrefix(moved, "evil ") {
		t.Fatalf("the real outcome is not owner decision 28's: the path holds %q, marked %v", moved, marked)
	}
	res.files[matrixPath] = matrixPrev
	res.files[asideDir+"/1-0/"+matrixPath] = moved
	delete(res.ledger.Uncertain, matrixPath)
	if bad := res.check(run); len(bad) == 0 {
		t.Fatal("the file of before put back, and the mark cleared, after a move of an object that was not the Worker's, is accepted")
	}
}

// beforeFirst returns the index of the last boundary named name before the
// first one named next in the run of base.
func beforeFirst(t *testing.T, base matrixRun, name, next string) int {
	t.Helper()
	last := -1
	for i, b := range runMatrix(t, base).trace {
		if b == next {
			if last < 0 {
				t.Fatalf("no %q before %q", name, next)
			}
			return last
		}
		if b == name {
			last = i
		}
	}
	t.Fatalf("no boundary %q", next)
	return -1
}

// realCell runs run, fails the test where the cell did nothing of what it
// names or its real outcome is rejected, and returns the outcome.
func realCell(t *testing.T, run matrixRun) matrixResult {
	t.Helper()
	res := runMatrix(t, run)
	if len(res.inert) > 0 {
		t.Fatalf("the cell did nothing of what it names: %q", res.inert)
	}
	if bad := res.check(run); len(bad) > 0 {
		t.Fatalf("the real outcome is rejected: %q", bad)
	}
	return res
}

// Codex R5-M5, the seventh review (TestZZUnmade): a replacement or a
// creation whose move is recorded; the user saves by rename right then,
// and the Worker stops right before the move (an error there, or the
// process dies). The staged file is intact and nothing was displaced: the
// journal tells that the move was not made, and the user's save is an
// ordinary change. A mark there is wrong.
func TestTheMatrixRejectsAMarkWhereAMoveRecordedWasFoundNotMade(t *testing.T) {
	t.Parallel()
	for _, op := range matrixOps[:2] {
		for _, stop := range []string{"stop", "crash"} {
			t.Run(op.name+"/"+stop, func(t *testing.T) {
				t.Parallel()
				base := matrixRun{op: op, fail: failNone}
				i := beforeFirst(t, base, "journal "+matrixPath, "rename "+matrixPath)
				run := base
				run.at = map[int]action{i: actionNamed("save by rename"), i + 1: actionNamed(stop)}
				res := realCell(t, run)
				if res.ledger.Uncertain == nil {
					res.ledger.Uncertain = map[string]conflict{}
				}
				res.ledger.Uncertain[matrixPath] = conflict{Mine: sha256Hex([]byte(res.files[matrixPath]))}
				if bad := res.check(run); len(bad) == 0 {
					t.Fatal("a mark where the move recorded is found not made, and the stage intact, is accepted")
				}
			})
		}
	}
}

// Codex R5-M5, the seventh review (TestZZMissingUnmade): a removal whose
// move is recorded; the user removes the file right then, and the
// process dies right before the move. Until 2026-12-27 neither end held
// anything, nobody could tell whether the Worker's move was made, and
// the path had to be marked. The path's file is now moved onto a file the
// Worker made at the name (placer.spot): it stands there still,
// so the move was not made, the user's removal is an ordinary change,
// and the oracle rejects a mark. (Where the move's call returns an error
// instead, the run knows it was not made: Claude's N1 of the sixth
// review.)
func TestTheMatrixRejectsAMarkWhereTheWorkersOwnFileTellsTheMoveWasNotMade(t *testing.T) {
	t.Parallel()
	base := matrixRun{op: matrixOps[2], fail: failNone}
	i := beforeFirst(t, base, "journal "+matrixPath, "rename "+matrixPath)
	run := base
	run.at = map[int]action{i: actionNamed("delete"), i + 1: actionNamed("crash")}
	res := realCell(t, run)
	if _, marked := res.ledger.Uncertain[matrixPath]; marked {
		t.Fatal("the real outcome is marked")
	}
	if res.ledger.Uncertain == nil {
		res.ledger.Uncertain = map[string]conflict{}
	}
	res.ledger.Uncertain[matrixPath] = conflict{}
	if bad := res.check(run); len(bad) == 0 {
		t.Fatal("a mark where the Worker's own file tells that the move was not made is accepted")
	}
}

// Codex R5-M5, the seventh review (TestZZOracleMore): the staged file is
// replaced right before the exchange (owner decision 28); the application
// fails and the path is marked. The record naming the revision as applied
// is wrong.
func TestTheMatrixRejectsARevisionRecordedAppliedAfterOwnerDecision28(t *testing.T) {
	t.Parallel()
	base := matrixRun{op: matrixOps[0], fail: failNone}
	i := boundaryOf(t, base, "rename "+matrixPath)
	run := base
	run.at = map[int]action{i: actionNamed("staged replaced by rename")}
	res := realCell(t, run)
	if res.ledger.GitCommit == matrixTo {
		t.Fatal("the real outcome is recorded as applied")
	}
	res.ledger.GitCommit = matrixTo
	if bad := res.check(run); len(bad) == 0 {
		t.Fatal("a revision recorded as applied after a move of an object that was not the Worker's is accepted")
	}
}

// Codex R5-M5, the eighth review (TestZZOracleTake): a removal whose move
// is recorded; the user removes the file, or saves it by rename, right
// then; and the Worker is interrupted right before the move. Where the
// move's call returned an error, the run knows the move was not made: the
// user's action is an ordinary change, and a mark is wrong. Where the
// process died, nobody could tell whether the move was made (nothing was
// at its name in the staging directory, and the path does not hold what
// the Worker read): the path had to be marked, until 2026-12-27 (below).
//
// (Owner decision 29.) The Worker looks at the path once more right
// before the move: after a save by rename it does not make the move, and
// writes that it did not. The interruption of that row falls on that
// record: an error there leaves the journal as a process that died there
// does (the move recorded, and no record that tells whether it was
// made). That a save by rename before the move, with nothing
// interrupted, is an ordinary change is
// TestD29ASaveBeforeTheWorkersMoveMeetsTheRevisionAsEver.
//
// (2026-12-27.) The path's file is moved onto a file the Worker made at
// the name (placer.spot). In all four that file stands there
// still: the move was not made, the disk tells so, and no path is
// marked. The oracle rejects a mark in all four.
func TestTheMatrixJudgesTheMarkOfARemovalInterruptedBothWays(t *testing.T) {
	t.Parallel()
	for _, act := range []string{"delete", "save by rename"} {
		for _, stop := range []string{"stop", "crash"} {
			t.Run(act+"/"+stop, func(t *testing.T) {
				t.Parallel()
				base := matrixRun{op: matrixOps[2], fail: failNone}
				i := beforeFirst(t, base, "journal "+matrixPath, "rename "+matrixPath)
				run := base
				run.at = map[int]action{i: actionNamed(act), i + 1: actionNamed(stop)}
				res := realCell(t, run)
				_, marked := res.ledger.Uncertain[matrixPath]
				if marked {
					t.Fatalf("the real outcome is marked")
				}
				if bad := res.inverted().check(run); len(bad) == 0 {
					t.Fatal("a mark there is accepted")
				}
			})
		}
	}
}
