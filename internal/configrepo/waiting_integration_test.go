//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/dirlock"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// deadlines notes until when each transaction may last.
type deadlines struct {
	tenant.Beginner
	until []time.Time
}

func (d *deadlines) Begin(ctx context.Context) (pgx.Tx, error) {
	until, _ := ctx.Deadline()
	d.until = append(d.until, until)
	return d.Beginner.Begin(ctx)
}

// A rollback that is still waiting to be published at the last moment it has
// finds what it made, whoever sweeps (unfinished); and it has no more time
// than that.
func TestARollbackAtItsLastMoment(t *testing.T) {
	f := setup(t)
	db := f.svc.db
	for i, byWorker := range []bool{false, true} {
		alice := f.user([]string{"alice", "bob"}[i])
		own, _ := f.scopes(alice)
		first, _, head := f.three(alice, own.ID, newClient(t))
		began := time.Now()
		noted := &deadlines{Beginner: db}
		f.svc.db = noted
		still(f.store).step = func(step, _ string) {
			if step == "wait" {
				t.Error("it waits for the lock of staging")
			}
		}
		f.atItsPublication(func() {
			svc, _ := f.restarted()
			svc.store.now = fixedClock(began.Add(rollbackTimeout))
			svc.store.sweepAll()
		})
		var rev Revision
		var err error
		if byWorker {
			rev, err = f.svc.WorkerRollback(ctx, f.worker(alice, "pc"), own.ID, head.ID, first.Seq)
		} else {
			in := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
			rev, _, err = f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
		}
		f.svc.db = db
		still(f.store).step = func(string, string) {}
		if err != nil || rev.RestoresSeq != first.Seq {
			t.Errorf("got %+v, %v", rev, err)
		}
		if len(noted.until) < 2 {
			t.Errorf("%d transactions", len(noted.until))
		}
		for _, until := range noted.until {
			if until.IsZero() || until.After(time.Now().Add(rollbackTimeout)) {
				t.Errorf("a transaction may last until %v", until)
			}
		}
	}
}

// atItsPublication has there called once, when the next rollback of the
// service has made its commit and asks whether it may be published.
func (f *fixture) atItsPublication(there func()) {
	policy, questions := &asked{}, 0
	policy.first = func() {
		if questions++; questions == 2 {
			f.svc.policy = &asked{}
			there()
		}
	}
	f.svc.policy = policy
}

// A rollback that comes to nothing takes away what it made, and nothing
// else: not the same commit a client uploaded before it or meanwhile, and
// not what another rollback of the same second is about to publish
// (ADR-017, limit 9).
func TestARollbackThatFailsTakesNothingOfAnother(t *testing.T) {
	f := setup(t)
	for name, c := range map[string]struct{ before, byWorker bool }{
		"uploaded before":                  {before: true},
		"uploaded meanwhile":               {},
		"uploaded before a Worker's":       {before: true, byWorker: true},
		"uploaded meanwhile to a Worker's": {byWorker: true},
	} {
		t.Run(name, func(t *testing.T) {
			alice := f.user("alice " + name)
			own, _ := f.scopes(alice)
			w := newClient(t)
			first, second, third := f.three(alice, own.ID, w)
			// The key of a request that was answered.
			in := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: second.ID}
			used := rollbackMutation(in)
			head, _, err := f.svc.Rollback(ctx, alice, used, in)
			if err != nil {
				t.Fatal(err)
			}
			f.follow(w, alice, own.ID, head)

			at := time.Now().UTC().Truncate(time.Second)
			still(f.store).now = fixedClock(at)
			defer func() { still(f.store).now = time.Now }()
			made := w.restores(w.git("rev-parse", first.GitCommit+"^{tree}"), head.GitCommit, restoredFirst, at)
			upload := func() {
				if _, err := f.upload(alice, own.ID, w, &head); err != nil {
					t.Error(err)
				}
			}
			if c.before {
				upload()
			}
			f.atItsPublication(func() {
				if !c.before {
					upload()
				}
				if c.byWorker {
					other := newClient(t)
					f.follow(other, alice, own.ID, head)
					other.revision(map[string]string{"z.md": "z\n"})
					f.publish(alice, own.ID, other, &head)
				}
			})
			if c.byWorker {
				_, err = f.svc.WorkerRollback(ctx, f.worker(alice, "pc"), own.ID, head.ID, first.Seq)
				if !errors.Is(err, ErrParentMismatch) {
					t.Fatalf("the rollback: %v", err)
				}
			} else {
				in := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
				again := rollbackMutation(in)
				again.Key = used.Key
				if _, _, err = f.svc.Rollback(ctx, alice, again, in); !errors.Is(err, tenant.ErrKeyReused) {
					t.Fatalf("the rollback: %v", err)
				}
			}
			key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
			st, err := f.store.Staged(key, made)
			if err != nil {
				t.Fatalf("what the client uploaded: %v", err)
			}
			if !c.byWorker {
				in := PublishInput{ScopeID: own.ID, ExpectedParent: head.ID, ManifestHash: st.ManifestHash, GitCommit: st.Commit}
				if rev, _, err := f.svc.Publish(ctx, alice, mutation(in), in); err != nil || rev.GitCommit != made || rev.RestoresSeq != 0 {
					t.Errorf("published as %+v, %v", rev, err)
				}
			}
			if left := f.staged(alice, own.ID); c.byWorker != (len(left) == 1) {
				t.Errorf("staging holds %v", left)
			}
		})
	}

	t.Run("another rollback", func(t *testing.T) {
		alice := f.user("alice")
		own, _ := f.scopes(alice)
		w := newClient(t)
		first, second, third := f.three(alice, own.ID, w)
		in := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: second.ID}
		used := rollbackMutation(in)
		head, _, err := f.svc.Rollback(ctx, alice, used, in)
		if err != nil {
			t.Fatal(err)
		}
		still(f.store).now = fixedClock(time.Now())
		defer func() { still(f.store).now = time.Now }()
		in = RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
		f.atItsPublication(func() {
			fails := rollbackMutation(in)
			fails.Key = used.Key
			if _, _, err := f.svc.Rollback(ctx, alice, fails, in); !errors.Is(err, tenant.ErrKeyReused) {
				t.Errorf("the other: %v", err)
			}
		})
		rev, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
		if err != nil || rev.RestoresSeq != first.Seq || rev.ParentID != head.ID {
			t.Errorf("got %+v, %v", rev, err)
		}
		if left := f.staged(alice, own.ID); len(left) != 0 {
			t.Errorf("staging holds %v", left)
		}
	})
}

// An upload that waits in vain for the lock of its scope's staging directory
// is told that the server is busy, and the log says why: nothing else does.
func TestAnUploadThatWaitsForTheLockInVainIsLogged(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	w := newClient(t)
	w.revision(map[string]string{"a.md": "a\n"})
	var log bytes.Buffer
	f.svc.log = slog.New(slog.NewTextHandler(&log, nil))
	for name, upload := range map[string]func(context.Context) error{
		"a member's": func(ctx context.Context) error {
			_, err := f.svc.Upload(ctx, alice, own.ID, bytes.NewReader(w.bundle("")))
			return err
		},
		"a Worker's": func(ctx context.Context) error {
			_, err := f.svc.WorkerPublish(ctx, f.worker(alice, "pc"), own.ID, tenant.ID{}, bytes.NewReader(w.bundle("")))
			return err
		},
	} {
		log.Reset()
		ctx, cancel := context.WithCancel(ctx)
		var release func()
		still(f.store).step = func(step, staging string) {
			if step == "wait" {
				var err error
				if release, err = dirlock.Try(staging, stagingLock); err != nil {
					t.Error(err)
				}
				// While it waits: one that ended before did not wait, and
				// is not in the log.
				time.AfterFunc(500*time.Millisecond, cancel)
			}
		}
		err := upload(ctx)
		still(f.store).step = func(string, string) {}
		if release != nil {
			release()
		}
		cancel()
		if !errors.Is(err, ErrBusy) || !strings.Contains(log.String(), "scope="+tenant.FormatID(own.ID)) {
			t.Errorf("%s: %v, and the log says %q", name, err, log.String())
		}
		if left := f.staged(alice, own.ID); len(left) != 0 {
			t.Errorf("%s: staging holds %v", name, left)
		}
	}
}
