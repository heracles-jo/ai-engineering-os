package configrepo

import (
	"context"
	"sync"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const awaitLimit = 20 * time.Second

// headNotifier tells a waiter to read again. A single buffered notice
// covers any number of publications to either scope while it reads.
type headNotifier struct {
	mu      sync.Mutex
	waiters map[RepoKey]map[chan struct{}]struct{}
}

func (n *headNotifier) subscribe(tenantID tenant.ID, scopes []Scope) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.waiters == nil {
		n.waiters = make(map[RepoKey]map[chan struct{}]struct{})
	}
	for _, sc := range scopes {
		key := RepoKey{TenantID: tenantID, ScopeID: sc.ID}
		if n.waiters[key] == nil {
			n.waiters[key] = make(map[chan struct{}]struct{})
		}
		n.waiters[key][ch] = struct{}{}
	}
	return ch, func() {
		n.mu.Lock()
		defer n.mu.Unlock()
		for _, sc := range scopes {
			key := RepoKey{TenantID: tenantID, ScopeID: sc.ID}
			delete(n.waiters[key], ch)
			if len(n.waiters[key]) == 0 {
				delete(n.waiters, key)
			}
		}
	}
}

func (n *headNotifier) notify(key RepoKey) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for ch := range n.waiters[key] {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func headsDiffer(scopes []Scope, seen map[tenant.ID]tenant.ID) bool {
	if len(scopes) != len(seen) {
		return true
	}
	for _, sc := range scopes {
		var head tenant.ID
		if sc.Head != nil {
			head = sc.Head.ID
		}
		if id, ok := seen[sc.ID]; !ok || id != head {
			return true
		}
	}
	return false
}

// WorkerAwait returns a hint to call ListConfig (ADR-034). Only the
// owner's scopes are read or subscribed to, never ids from the request.
func (s *Service) WorkerAwait(ctx context.Context, p WorkerPeer, seen map[tenant.ID]tenant.ID) (bool, error) {
	return s.heads.await(ctx, p, seen, awaitLimit, s.WorkerScopes)
}

func (n *headNotifier) await(ctx context.Context, p WorkerPeer, seen map[tenant.ID]tenant.ID, limit time.Duration,
	read func(context.Context, WorkerPeer) ([]Scope, error)) (bool, error) {
	wait, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	var wake <-chan struct{}
	for {
		scopes, err := read(wait, p)
		if wait.Err() != nil {
			return false, ctx.Err() // nil at our own limit
		}
		if err != nil {
			return false, err
		}
		if headsDiffer(scopes, seen) {
			return true, nil
		}
		if wake == nil {
			// Read again after subscribing: a commit before subscription
			// is visible then, and one during that read leaves a notice.
			var unsubscribe func()
			wake, unsubscribe = n.subscribe(p.TenantID, scopes)
			defer unsubscribe()
			continue
		}
		select {
		case <-wait.Done():
			return false, ctx.Err()
		case <-wake:
		}
	}
}
