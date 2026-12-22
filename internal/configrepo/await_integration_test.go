//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestAwaitEveryPublication(t *testing.T) {
	f := setup(t)
	org := f.org(f.user("alice"), "acme")
	own, shared := f.scopes(org)
	reader, writer := f.worker(org, "reader"), f.worker(org, "writer")
	seen := map[tenant.ID]tenant.ID{own.ID: {}, shared.ID: {}}

	// Publish after the subscribed read has finished but before the
	// waiter receives. Only the notice can cause another read.
	await := func(name string, publish func() Revision) {
		t.Helper()
		var rev Revision
		reads := 0
		changed, err := f.svc.heads.await(t.Context(), reader, seen, awaitLimit, func(ctx context.Context, p WorkerPeer) ([]Scope, error) {
			scopes, err := f.svc.WorkerScopes(ctx, p)
			reads++
			if err == nil && reads == 2 {
				rev = publish()
			}
			return scopes, err
		})
		if err != nil || !changed || reads != 3 {
			t.Fatalf("%s: changed %v, error %v, reads %d", name, changed, err, reads)
		}
		if changed, err := f.svc.WorkerAwait(t.Context(), reader, seen); err != nil || !changed {
			t.Fatalf("%s before the wait: changed %v, error %v", name, changed, err)
		}
		seen[rev.ScopeID] = rev.ID
	}
	c := newClient(t)
	c.revision(basic)
	var first Revision
	await("REST publish", func() Revision {
		first = f.publish(org, own.ID, c, nil)
		return first
	})
	c.revision(map[string]string{"notes.md": "second\n"})
	await("Worker publish", func() Revision {
		rev, err := f.svc.WorkerPublish(ctx, writer, own.ID, first.ID, bytes.NewReader(c.bundle(first.GitCommit)))
		if err != nil {
			t.Fatal(err)
		}
		return rev
	})
	await("Worker rollback", func() Revision {
		rev, err := f.svc.WorkerRollback(ctx, writer, own.ID, seen[own.ID], 1)
		if err != nil {
			t.Fatal(err)
		}
		return rev
	})
	await("REST rollback", func() Revision {
		in := RollbackInput{ScopeID: own.ID, ExpectedParent: seen[own.ID], TargetSeq: 2}
		rev, _, err := f.svc.Rollback(ctx, org, rollbackMutation(in), in)
		if err != nil {
			t.Fatal(err)
		}
		return rev
	})
	common := newClient(t)
	common.revision(basic)
	await("shared scope", func() Revision { return f.publish(org, shared.ID, common, nil) })
}
