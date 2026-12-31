//go:build integration

package configrepo

import (
	"bytes"
	"errors"
	"fmt"
	"sync"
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

// Two uploads of one Worker under way at once, of other changes on one revision: the first call was
// cut off on the way and goes on here, and what the user saved since was sent after it. Whichever
// of the two is done first, and wherever in the one the other comes, one is the next revision and
// the other is told that its parent is no longer the head, also when it is sent again. What the
// Worker then makes of the rest, on that revision, is the one after it (ADR-037 B).
func TestTwoUploadsOfAWorkerAtOnce(t *testing.T) {
	f := setup(t)
	f.store.scanner = &fakeScanner{}
	bob := f.user("bob")
	own, _ := f.scopes(bob)
	worker := f.worker(bob, "bob's laptop")
	c := newClient(t)
	real, policy := f.store.now, f.svc.policy
	base := c.revision(map[string]string{"n.md": "0\n"})
	rev, err := f.svc.WorkerPublish(ctx, worker, own.ID, tenant.ID{}, bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatal(err)
	}
	on, seq, landed := rev.ID, rev.Seq, map[string]int{}
	// The at-th place in the one upload at which the other comes: a few of its 36, of
	// which 21 let the one sent first land first.
	for at := 1; at < 100; at += (at + 1) / 2 {
		files := []map[string]string{
			{"n.md": fmt.Sprintf("%d\n", at)},                            // sent first
			{"n.md": fmt.Sprintf("%d\n", at), "more.md": "since then\n"}, // sent after it
		}
		var commits [2]string
		var bundles [2][]byte
		for i := range files {
			c.git("update-ref", "refs/heads/main", base)
			commits[i] = c.revision(files[i])
			bundles[i] = c.bundle(base)
		}
		send := func(i int) (Revision, error) {
			return f.svc.WorkerPublish(ctx, worker, own.ID, on, bytes.NewReader(bundles[i]))
		}
		var revs [2]Revision
		var errs [2]error
		done, came := make(chan struct{}), 0
		var mu sync.Mutex
		place := func() {
			mu.Lock()
			came++
			now := came == at
			mu.Unlock()
			if !now {
				return
			}
			go func() { defer close(done); revs[1], errs[1] = send(1) }()
			select {
			case <-done:
			case <-time.After(300 * time.Millisecond): // it waits for what the first one holds
			}
		}
		f.store.now = func() time.Time { place(); return real() }
		f.svc.policy = &asked{first: place}
		revs[0], errs[0] = send(0)
		mu.Lock()
		over := came < at
		mu.Unlock()
		if over {
			break // the first upload has no such place
		}
		<-done
		f.store.now, f.svc.policy = real, policy
		won, lost := 0, 1
		if errs[0] != nil {
			won, lost = 1, 0
		}
		landed[[]string{"the one sent first", "the one sent after it"}[won]]++
		if rev := revs[won]; errs[won] != nil || rev.GitCommit != commits[won] || rev.Seq != seq+1 || rev.ParentID != on {
			t.Fatalf("place %d: %+v, %v", at, rev, errs[won])
		}
		if !errors.Is(errs[lost], ErrParentMismatch) {
			t.Fatalf("place %d: the later one: %+v, %v", at, revs[lost], errs[lost])
		}
		if rev, err := send(lost); !errors.Is(err, ErrParentMismatch) {
			t.Fatalf("place %d: the later one sent again: %+v, %v", at, rev, err)
		}
		base, on, seq = revs[won].GitCommit, revs[won].ID, seq+1
		if won == 0 { // the rest: more.md is not published yet
			c.git("update-ref", "refs/heads/main", base)
			next := c.revision(files[1])
			rev, err := f.svc.WorkerPublish(ctx, worker, own.ID, on, bytes.NewReader(c.bundle(base)))
			if err != nil || rev.GitCommit != next || rev.Seq != seq+1 || rev.ParentID != on {
				t.Fatalf("place %d: the rest: %+v, %v", at, rev, err)
			}
			base, on, seq = rev.GitCommit, rev.ID, seq+1
		}
		if n := len(f.revisions(bob, own.ID)); n != int(seq) {
			t.Fatalf("place %d: %d revisions, want %d", at, n, seq)
		}
	}
	t.Logf("landed first: %v", landed)
	if len(landed) != 2 {
		t.Error("the test does not come to both orders")
	}
}
