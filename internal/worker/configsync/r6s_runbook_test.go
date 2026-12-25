//go:build darwin || linux

package configsync

import (
	"context"
	"slices"
	"testing"
)

// What the runbook says of a proposal sent and not answered when the path
// it changes is resolved since ('config resolve --theirs'): the command
// does not take the proposal back. It is sent again once its path waits
// for nothing, and may land: the revision after holds what was sent, and
// this PC's choice (here the scope's content, taken back) follows as the
// revision after that (ADR-037 B: what was sent is the content before).
func TestR6S9AProposalSentBeforeTheirsMayStillLand(t *testing.T) {
	t.Parallel()
	e := r5Unanswered(t) // a.md "proposed\n" sent, no answer
	if _, err := ResolveIn(context.Background(), e.stateDir, ScopePersonal, "a.md", false); err != nil {
		t.Fatal(err)
	}
	e.holds("personal/a.md", "A\n")
	e.plane.delay = nil
	e.restart()
	published := len(e.plane.published)
	e.someLooks(6)
	got := e.sentAt(published, "a.md")
	if !slices.Equal(got, []string{"proposed\n", "A\n"}) {
		t.Fatalf("published at a.md after --theirs: %q, want the proposal sent before, then this PC's choice", got)
	}
	e.holds("personal/a.md", "A\n")
}
