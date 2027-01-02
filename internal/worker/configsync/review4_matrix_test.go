// The matrix's own judgement, asked what the fourth review asked of it
// (Codex R4-M10). Run where the matrix runs.

//go:build darwin || linux

package configsync

import (
	"strings"
	"testing"
)

// Codex R4-M10: "I independently modified a matrix result in memory to
// remove the required uncertainty mark after a save at `after`. The oracle
// returned an empty defect list." The user writes the file in place right
// after the exchange, before the Worker read it there: the path is marked
// (owner decision 28), and a result that is the same but for the mark is
// a breach.
func TestR4CodexM10TheOracleSeesAMarkThatIsMissing(t *testing.T) {
	t.Parallel()
	run := matrixRun{op: matrixOps[0], fail: failNone, at: map[int]action{}, rec: map[int]action{}}
	probe := runMatrix(t, run)
	at := -1
	for i, b := range probe.trace {
		if b == "after "+matrixPath {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatalf("no boundary right after the move in %q", probe.trace)
	}
	run.at[at] = actionNamed("write in place")
	res := runMatrix(t, run)
	if bad := res.check(run); len(bad) > 0 {
		t.Fatalf("%s", strings.Join(bad, "; "))
	}
	if len(res.inert) > 0 {
		t.Fatalf("the case does not run what it names: %s", strings.Join(res.inert, "; "))
	}
	if !uncertainAt(res) {
		t.Fatal("a file written in place right after the exchange is not marked")
	}
	delete(res.ledger.Uncertain, matrixPath)
	if bad := res.check(run); len(bad) == 0 {
		t.Fatal("the oracle passes the same result with its mark taken out")
	}
}

// Codex R4-M10: "I also scheduled a `stop` action at the `rename`
// boundary. The action yielded no recovery trace, the application
// committed successfully, and the oracle reported no defect." The seam
// asked right before a move ends the run by any error now: a stop there
// (an error) fails the application, which is undone and not recorded as
// applied; a crash there leaves the journal, and a recovery follows. And a
// stop that ends no run makes its cell inert, which a named case fails by
// (reproduce).
func TestR4CodexM10AStopRightBeforeAMoveEndsTheRun(t *testing.T) {
	t.Parallel()
	for _, op := range matrixOps {
		for _, how := range []string{"stop", "crash"} {
			t.Run(op.name+"/"+how, func(t *testing.T) {
				t.Parallel()
				res := reproduce(t, op, failNone, boundary{at: "rename " + matrixPath, do: actionNamed(how)})
				if !res.stopped {
					t.Fatal("the run did not end there")
				}
				if res.ledger.GitCommit == matrixTo {
					t.Fatal("the application is recorded as applied")
				}
				if how == "crash" && len(res.recTrace) == 0 {
					t.Fatal("no recovery followed the crash")
				}
			})
		}
	}
}
