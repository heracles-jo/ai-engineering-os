package configrepo

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestAwaitDifferentHeads(t *testing.T) {
	own, shared, head := tenant.ID{1}, tenant.ID{2}, tenant.ID{3}
	for name, seen := range map[string]map[tenant.ID]tenant.ID{
		"no scopes":           nil,
		"missing empty scope": {own: head},
		"extra scope":         {own: head, shared: {}, {4}: {}},
		"another empty scope": {own: head, {4}: {}},
		"new revision":        {own: {4}, shared: {}},
		"first revision":      {own: {}, shared: {}},
		"no revision":         {own: head, shared: head},
	} {
		t.Run(name, func(t *testing.T) {
			var n headNotifier
			reads := 0
			changed, err := n.await(t.Context(), WorkerPeer{}, seen, time.Second, func(context.Context, WorkerPeer) ([]Scope, error) {
				reads++
				return []Scope{{ID: own, Head: &Revision{ID: head}}, {ID: shared}}, nil
			})
			if err != nil || !changed || reads != 1 || n.waiters != nil {
				t.Fatalf("changed %v, error %v, reads %d, waiters %v", changed, err, reads, n.waiters)
			}
		})
	}
}

// Commit just after taking the snapshot, either before subscription or
// after subscription but before the waiter can receive.
func TestAwaitDoesNotLoseAPublication(t *testing.T) {
	for _, publishAt := range []int{1, 2} {
		var n headNotifier
		p := WorkerPeer{TenantID: tenant.ID{1}}
		key := RepoKey{TenantID: p.TenantID, ScopeID: tenant.ID{2}}
		reads := 0
		sc := Scope{ID: key.ScopeID}
		changed, err := n.await(t.Context(), p, map[tenant.ID]tenant.ID{sc.ID: {}}, time.Second, func(context.Context, WorkerPeer) ([]Scope, error) {
			snapshot := sc
			reads++
			if reads == publishAt {
				sc.Head = &Revision{ID: tenant.ID{3}}
				n.notify(key)
			}
			return []Scope{snapshot}, nil
		})
		if err != nil || !changed || reads != publishAt+1 || len(n.waiters) != 0 {
			t.Fatalf("published at read %d: changed %v, error %v, reads %d, waiters %v", publishAt, changed, err, reads, n.waiters)
		}
	}
}

func TestAwaitOnlyFollowedScopes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n headNotifier
		p := WorkerPeer{TenantID: tenant.ID{1}}
		own, shared := tenant.ID{2}, tenant.ID{3}
		seen := map[tenant.ID]tenant.ID{own: {}, shared: {}}
		reads := 0
		var head *Revision
		read := func(context.Context, WorkerPeer) ([]Scope, error) {
			reads++
			return []Scope{{ID: own}, {ID: shared, Head: head}}, nil
		}
		// Two Workers of the same owner. One will leave early.
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		for _, c := range []context.Context{ctx, t.Context()} {
			go func() {
				changed, err := n.await(c, p, seen, awaitLimit, read)
				if err != c.Err() || changed != (c.Err() == nil) {
					t.Errorf("changed %v, error %v, context %v", changed, err, c.Err())
				}
			}()
			synctest.Wait()
		}
		n.notify(RepoKey{TenantID: tenant.ID{4}, ScopeID: own})
		n.notify(RepoKey{TenantID: p.TenantID, ScopeID: tenant.ID{5}})
		synctest.Wait()
		if reads != 4 {
			t.Fatalf("unrelated publications reached a waiter: %d reads", reads)
		}
		cancel()
		synctest.Wait()
		// A stale notice only causes another read.
		n.notify(RepoKey{TenantID: p.TenantID, ScopeID: own})
		synctest.Wait()
		if reads != 5 || len(n.waiters) != 2 {
			t.Fatalf("after cancellation and stale notice: %d reads, waiters %v", reads, n.waiters)
		}
		head = &Revision{ID: tenant.ID{6}}
		n.notify(RepoKey{TenantID: p.TenantID, ScopeID: shared})
		synctest.Wait()
		if reads != 6 || len(n.waiters) != 0 {
			t.Fatalf("after publication: %d reads, waiters %v", reads, n.waiters)
		}
	})
}

func TestAwaitLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n headNotifier
		own := tenant.ID{2}
		start := time.Now()
		changed, err := n.await(t.Context(), WorkerPeer{}, map[tenant.ID]tenant.ID{own: {}}, awaitLimit, func(context.Context, WorkerPeer) ([]Scope, error) {
			return []Scope{{ID: own}}, nil
		})
		if err != nil || changed || time.Since(start) != 20*time.Second || len(n.waiters) != 0 {
			t.Fatalf("changed %v, error %v after %s, waiters %v", changed, err, time.Since(start), n.waiters)
		}
	})
}

func TestHeadNoticesCoalesce(t *testing.T) {
	var n headNotifier
	key := RepoKey{TenantID: tenant.ID{1}, ScopeID: tenant.ID{2}}
	wake, stop := n.subscribe(key.TenantID, []Scope{{ID: key.ScopeID}})
	defer stop()
	for range 100 {
		n.notify(key)
	}
	if len(wake) != 1 {
		t.Fatalf("%d notices for a slow waiter", len(wake))
	}
}
