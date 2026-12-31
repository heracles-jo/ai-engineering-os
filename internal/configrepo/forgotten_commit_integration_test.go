//go:build integration

package configrepo

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// A commit that waits is forgotten an hour after it came, also when it is sent again: the one that
// waits stays, with its hour. Wherever in a call that sends it again the hour ends, the call
// publishes it, or says that there is no such commit; and then the same bundle sent once more is
// the next revision, one and no second. A Worker that is told so sends its changes at the next look
// (internal/worker/configsync, errLostItsPlace).
func TestACommitForgottenWhileAWorkerSendsItAgain(t *testing.T) {
	f := setup(t)
	bob := f.user("bob")
	own, _ := f.scopes(bob)
	worker := f.worker(bob, "bob's laptop")
	c := newClient(t)
	base, on := "", tenant.ID{}
	forgotten, at := 0, time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	for before := 0; ; before++ { // how often the store asks for the time before the hour ends
		if before > 50 {
			t.Fatal("the store never stops asking for the time")
		}
		at = at.Add(3 * time.Hour)
		f.store.now = fixedClock(at)
		c.revision(map[string]string{"n.md": fmt.Sprintf("%d\n", before)})
		bundle := c.bundle(base)
		// The sending before this one: the commit came, and was not published.
		staged, err := f.store.Receive(ctx, RepoKey{TenantID: bob.TenantID, ScopeID: own.ID}, base, bytes.NewReader(bundle))
		if err != nil {
			t.Fatal(err)
		}
		asked := 0
		f.store.now = func() time.Time {
			if asked++; asked > before {
				return staged.ExpiresAt()
			}
			return staged.ExpiresAt().Add(-time.Second)
		}
		rev, err := f.svc.WorkerPublish(ctx, worker, own.ID, on, bytes.NewReader(bundle))
		ended := asked <= before // the hour did not end within the call
		if errors.Is(err, ErrUnknownCommit) {
			forgotten++
			rev, err = f.svc.WorkerPublish(ctx, worker, own.ID, on, bytes.NewReader(bundle))
		}
		if err != nil || rev.GitCommit != staged.Commit || rev.Seq != int64(before)+1 || rev.ParentID != on {
			t.Fatalf("the hour ends after the time was asked for %d times: %+v, %v", before, rev, err)
		}
		base, on = rev.GitCommit, rev.ID
		if ended {
			break
		}
	}
	if forgotten == 0 {
		t.Error("the hour ended within no call so that the commit was forgotten: does a Worker still need to send again?")
	}
	t.Logf("forgotten within %d calls", forgotten)
}
