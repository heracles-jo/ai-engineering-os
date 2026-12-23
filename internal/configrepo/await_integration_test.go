//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

type noticeDB struct {
	tenant.Beginner
	beforeCommit func()
}

func (db noticeDB) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := db.Beginner.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return noticeTx{tx, db.beforeCommit}, nil
}

type noticeTx struct {
	pgx.Tx
	beforeCommit func()
}

func (tx noticeTx) Commit(ctx context.Context) error {
	tx.beforeCommit()
	return tx.Tx.Commit(ctx)
}

func TestAwaitNoticeAfterCommit(t *testing.T) {
	f := setup(t)
	org := f.org(f.user("alice"), "acme")
	own, _ := f.scopes(org)
	c := newClient(t)
	c.revision(basic)
	staged, err := f.upload(org, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}

	// No receiver can drain the buffered notice before we check it.
	// At Commit entry the transaction callback has finished, but another
	// connection still cannot see the revision.
	wake, stop := f.svc.heads.subscribe(org.TenantID, []Scope{own})
	defer stop()
	checked := false
	f.svc.db = noticeDB{f.svc.db, func() {
		checked = true
		if len(wake) != 0 {
			t.Error("publication woke the waiter before commit")
		}
	}}
	in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if _, replayed, err := f.svc.Publish(t.Context(), org, mutation(in), in); err != nil || replayed {
		t.Fatalf("Publish: replayed=%v err=%v", replayed, err)
	}
	if !checked || len(wake) != 1 {
		t.Fatalf("commit checked %v, notices after publication %d", checked, len(wake))
	}
}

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
	bob := f.join(org, f.user("bob"), authz.Member)
	bobOwn, _ := f.scopes(bob)
	other := f.org(f.user("carol"), "other")
	_, otherShared := f.scopes(other)
	common := newClient(t)
	common.revision(basic)
	await("shared scope", func() Revision {
		// The waiter is still in its second read. Check its buffer before
		// the real shared notice can coalesce with a stray one.
		key := RepoKey{TenantID: reader.TenantID, ScopeID: shared.ID}
		assertAsleep := func(publication string) {
			t.Helper()
			waiters := f.svc.heads.waiters[key]
			if len(waiters) != 1 {
				t.Fatalf("expected one subscribed Worker, got %d", len(waiters))
			}
			for wake := range waiters {
				if len(wake) != 0 {
					t.Fatalf("%s woke the Worker", publication)
				}
			}
		}
		f.publish(bob, bobOwn.ID, common, nil)
		assertAsleep("another member's personal publication")
		f.publish(other, otherShared.ID, common, nil)
		assertAsleep("another tenant's shared publication")
		return f.publish(org, shared.ID, common, nil)
	})
}
