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
