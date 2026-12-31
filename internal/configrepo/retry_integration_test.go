//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// keeping is a database that says what becomes of a revision: that it is about to
// be written, about to be kept, and that it was kept. What the last one returns is
// the answer to that, as when a connection is lost: the one that asked cannot
// know.
type keeping struct {
	tenant.Beginner
	written, ends func()
	kept          func() error
}

var errAnswerLost = errors.New("the connection to the database was lost")

func (k *keeping) Begin(ctx context.Context) (pgx.Tx, error) {
	tx, err := k.Beginner.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &keptTx{Tx: tx, of: k}, nil
}

type keptTx struct {
	pgx.Tx
	of    *keeping
	wrote bool
}

func (t *keptTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(sql, "INSERT INTO config_revisions") {
		t.wrote = true
		if t.of.written != nil {
			t.of.written()
		}
	}
	return t.Tx.QueryRow(ctx, sql, args...)
}

func (t *keptTx) Commit(ctx context.Context) error {
	if t.wrote && t.of.ends != nil {
		t.of.ends()
	}
	err := t.Tx.Commit(ctx)
	if err == nil && t.wrote && t.of.kept != nil {
		return t.of.kept()
	}
	return err
}

// way is one way for a revision to be made, sent as its client sends it again:
// the same bytes, on the same head and, over REST, with the same key.
type way struct {
	send func(context.Context, *Service) (Revision, error)
	// commit is what is published, where that is known before; byKey says
	// that a request that was answered gets its answer again.
	commit string
	byKey  bool
	// waits is a commit that waits already and is not sent again.
	waits string
}

// ways are the four of them, for a scope of alice with three revisions, and the
// key of the scope: the console, a Worker, a rollback and a Worker's rollback.
func (f *fixture) ways(alice tenant.Scope) ([]way, RepoKey) {
	f.t.Helper()
	own, _ := f.scopes(alice)
	c := newClient(f.t)
	first, _, head := f.three(alice, own.ID, c)
	c.revision(map[string]string{"a.md": "the next\n"})
	bundle, peer := c.bundle(head.GitCommit), f.worker(alice, "pc")
	in := PublishInput{ScopeID: own.ID, ExpectedParent: head.ID, ManifestHash: c.manifestHash(), GitCommit: c.git("rev-parse", "HEAD")}
	back := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
	published, restored := mutation(in), rollbackMutation(back)
	return []way{
		{commit: in.GitCommit, byKey: true, send: func(ctx context.Context, svc *Service) (Revision, error) {
			// Its answer is the publication's: an upload publishes nothing.
			_, sent := svc.Upload(ctx, alice, own.ID, bytes.NewReader(bundle))
			rev, _, err := svc.Publish(ctx, alice, published, in)
			if sent != nil && errors.Is(err, ErrUnknownCommit) {
				return Revision{}, sent
			}
			return rev, err
		}},
		{commit: in.GitCommit, send: func(ctx context.Context, svc *Service) (Revision, error) {
			return svc.WorkerPublish(ctx, peer, own.ID, head.ID, bytes.NewReader(bundle))
		}},
		{byKey: true, send: func(ctx context.Context, svc *Service) (Revision, error) {
			rev, _, err := svc.Rollback(ctx, alice, restored, back)
			return rev, err
		}},
		{send: func(ctx context.Context, svc *Service) (Revision, error) {
			return svc.WorkerRollback(ctx, peer, own.ID, head.ID, first.Seq)
		}},
	}, RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
}

// made counts what says that a revision was made: its rows, and the records of
// the audit log.
func (f *fixture) made(alice tenant.Scope, k RepoKey) [2]int {
	f.t.Helper()
	return [2]int{len(f.revisions(alice, k.ScopeID)), len(f.audits(alice, "config.published")) + len(f.audits(alice, "config.rolled_back"))}
}

// A scan that failed, ran out of time, had no turn or did not come to the end of
// every file publishes nothing, whichever way the revision comes: no row, no
// record of one, nothing in the repository, and no refusal either. The same
// request is taken when the scan works.
func TestNothingIsPublishedWithoutAWholeScan(t *testing.T) {
	scans := map[string]struct {
		with func(*Store) (back func())
		want string
	}{
		"it fails": {func(s *Store) func() { return scansBy(s, &fakeScanner{err: ErrScanner}) }, telemetry.CodeScanFailed},
		"it runs out of time": {func(s *Store) func() {
			return scansBy(s, &fakeScanner{err: telemetry.WithCode(ErrScanner, telemetry.CodeScanTimeout)})
		}, telemetry.CodeScanTimeout},
		"it does not come to the end": {func(s *Store) func() {
			return scansBy(s, &without{not: func(_ string, x finding) bool { return x.Rule == endRule }})
		}, telemetry.CodeScanFailed},
		"it comes to the end of all but one": {func(s *Store) func() {
			return scansBy(s, &without{not: func(dir string, x finding) bool {
				return x.Rule == endRule && dir != scanNamed && strings.Contains(x.File, "000000")
			}})
		}, telemetry.CodeScanFailed},
		"it has no turn": {func(s *Store) func() {
			was := still(s).turnWait
			s.turnWait = time.Millisecond
			for range cap(s.checks) {
				s.checks <- struct{}{}
			}
			return func() {
				for range cap(s.checks) {
					<-s.checks
				}
				s.turnWait = was
			}
		}, telemetry.Class(ErrBusy)},
	}
	for i, name := range []string{"the console", "a Worker", "a rollback", "a Worker's rollback", "what waited over a restart"} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			alice := f.user("alice")
			ways, key := f.ways(alice)
			svc, d := f.svc, ways[i%len(ways)]
			if name == "what waited over a restart" {
				svc, d = f.waitedOverARestart(alice, key)
			}
			was, repository := f.made(alice, key), looksLike(f.store.repoDir(key))
			for how, c := range scans {
				back := c.with(svc.store)
				_, err := d.send(ctx, svc)
				back()
				if err == nil || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) || telemetry.Class(err) != c.want {
					t.Errorf("%s: answered %v", how, err)
				}
				if got := f.made(alice, key); got != was {
					t.Errorf("%s: %v revisions and records, and there were %v", how, got, was)
				}
				if fmt.Sprint(looksLike(f.store.repoDir(key))) != fmt.Sprint(repository) {
					t.Errorf("%s: the repository is not what it was", how)
				}
			}
			if got := f.audits(alice, "config.rejected"); len(got) != 0 {
				t.Errorf("audited %q", got)
			}
			if rev, err := d.send(ctx, svc); err != nil || rev.Seq != 4 || f.made(alice, key) != [2]int{was[0] + 1, was[1] + 1} {
				t.Errorf("once the scan works: %+v, %v", rev, err)
			}
		})
	}
}

// scansBy has s scan with another scanner, until back is called.
func scansBy(s *Store, by scanner) (back func()) {
	was := still(s).scanner
	s.scanner = by
	return func() { still(s).scanner = was }
}

// waitedOverARestart is the next process, and the publication of a commit that
// the one before had checked.
func (f *fixture) waitedOverARestart(alice tenant.Scope, k RepoKey) (*Service, way) {
	f.t.Helper()
	head := f.revisions(alice, k.ScopeID)[0]
	c := newClient(f.t)
	f.follow(c, alice, k.ScopeID, head)
	c.revision(map[string]string{"a.md": "it waited\n"})
	staged, err := f.upload(alice, k.ScopeID, c, &head)
	if err != nil {
		f.t.Fatal(err)
	}
	svc, _ := f.restarted()
	in := PublishInput{ScopeID: k.ScopeID, ExpectedParent: head.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	m := mutation(in)
	return svc, way{commit: in.GitCommit, waits: in.GitCommit, byKey: true, send: func(ctx context.Context, svc *Service) (Revision, error) {
		rev, _, err := svc.Publish(ctx, alice, m, in)
		return rev, err
	}}
}

// What fails here is not told as a refusal, by any way a revision comes, and the
// client sends the same again. That makes one revision: when the first try had
// come to nothing, and when it had made it and only its answer was lost. A
// request with a key gets that revision, however often it asks; a Worker is told
// that the head moved, and follows it.
func TestWhatIsSentAgainIsPublishedOnce(t *testing.T) {
	const noRoom = `case "$*" in *"index-pack --stdin --fix-thin"*) cat >/dev/null; echo 'fatal: write error: No space left on device' >&2; exit 128;; esac`
	const killed = `case "$*" in *"index-pack --stdin --fix-thin"*) kill -9 $$;; esac`
	for name, c := range map[string]struct {
		// fails has the next try fail, until back is called.
		fails func(t *testing.T, f *fixture, svc *Service, k RepoKey, d way) (back func())
		// waits: only of a commit that waits.
		waits, made bool
		want        string
	}{
		"git has no room": {want: telemetry.CodeGitFailed, fails: func(t *testing.T, f *fixture, _ *Service, _ RepoKey, _ way) func() {
			return gitIs(t, f.store, noRoom)
		}},
		"git is killed": {want: telemetry.CodeGitFailed, fails: func(t *testing.T, f *fixture, _ *Service, _ RepoKey, _ way) func() {
			return gitIs(t, f.store, killed)
		}},
		"it is taken away as it is published": {waits: true, want: telemetry.CodeGitFailed, fails: func(t *testing.T, f *fixture, _ *Service, k RepoKey, d way) func() {
			var once sync.Once
			when(t, f.store, "read", f.store.stagedObjects(k, d.commit), func(string) {
				once.Do(func() { f.store.Discard(k, d.commit) })
			})
			return func() {}
		}},
		"it is published and the answer is lost": {made: true, want: telemetry.Class(errAnswerLost), fails: func(_ *testing.T, f *fixture, svc *Service, _ RepoKey, _ way) func() {
			svc.db = &keeping{Beginner: f.db.App, kept: func() error { return errAnswerLost }}
			return func() { svc.db = f.db.App }
		}},
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			still(f.store).scanner = &fakeScanner{}
			for i, who := range []string{"the console", "a Worker", "a rollback", "a Worker's rollback"} {
				if c.waits && i > 1 {
					continue // the commit of a rollback does not wait
				}
				t.Run(who, func(t *testing.T) {
					alice := f.user(fmt.Sprint("alice ", i))
					ways, key := f.ways(alice)
					d := ways[i]
					was := f.made(alice, key)
					one := [2]int{was[0] + 1, was[1] + 1}

					back := c.fails(t, f, f.svc, key, d)
					_, err := d.send(ctx, f.svc)
					back()
					if err == nil || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) || errors.Is(err, ErrParentMismatch) || telemetry.Class(err) != c.want {
						t.Errorf("the first try was answered %v (%s)", err, telemetry.Class(err))
					}
					if got := f.made(alice, key); got != was && !c.made || got != one && c.made {
						t.Errorf("after the first try there are %v revisions and records; there were %v", got, was)
					}

					var kept Revision
					for try := 2; try <= 4; try++ {
						rev, err := d.send(ctx, f.svc)
						switch {
						case d.byKey || try == 2 && !c.made:
							if err != nil || rev.Seq != 4 || kept.ID != (tenant.ID{}) && rev.ID != kept.ID {
								t.Errorf("try %d: %+v, %v", try, rev, err)
							}
							kept = rev
						case !errors.Is(err, ErrParentMismatch):
							t.Errorf("try %d: %+v, %v", try, rev, err)
						}
						if got := f.made(alice, key); got != one {
							t.Errorf("after try %d there are %v revisions and records; there were %v", try, got, was)
						}
					}
					if head := f.revisions(alice, key.ScopeID)[0]; d.commit != "" && head.GitCommit != d.commit {
						t.Errorf("the head is %+v", head)
					}
					if got := f.audits(alice, "config.rejected"); len(got) != 0 {
						t.Errorf("audited %q", got)
					}
				})
			}
		})
	}
}

// abreast is a database in which requests wait for each other: each at the
// transaction whose number its context names, until all are there.
type abreast struct {
	tenant.Beginner
	missing sync.WaitGroup
}

type abreastKey struct{}

type begun struct{ at, n int }

func (a *abreast) Begin(ctx context.Context) (pgx.Tx, error) {
	if b, ok := ctx.Value(abreastKey{}).(*begun); ok {
		if b.n++; b.n == b.at {
			a.missing.Done()
			a.missing.Wait()
		}
	}
	return a.Beginner.Begin(ctx)
}

// The same publication comes twice, and the second is past every question that is
// asked at its upload: two answers in a row are lost and nothing is uploaded again,
// or two requests are under way and both commits are there, checked, before either
// is published. One revision comes of it, and one record.
func TestASecondPublicationPastItsUpload(t *testing.T) {
	f := setup(t)
	// One for each scan: a fakeScanner counts, and here two of them scan at once.
	still(f.store).scanner = scannerFunc(func(dir string) ([]finding, error) {
		return (&fakeScanner{}).scan(ctx, dir, "")
	})

	// next is a scope of its own with two commits of one change on its head, as a
	// Worker makes a commit for each try.
	type next struct {
		alice    tenant.Scope
		key      RepoKey
		peer     WorkerPeer
		in       [2]PublishInput
		bundles  [2][]byte
		back     RollbackInput
		was, one [2]int
	}
	users := 0
	begin := func(t *testing.T) next {
		users++
		alice := f.user(fmt.Sprint("alice ", users))
		own, _ := f.scopes(alice)
		c := newClient(t)
		first, _, head := f.three(alice, own.ID, c)
		n := next{alice: alice, key: RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}, peer: f.worker(alice, "pc"),
			back: RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID, TargetSeq: first.Seq}}
		c.revision(map[string]string{"a.md": "the next\n"})
		for i := range n.in {
			if i > 0 {
				c.git("commit", "--quiet", "--amend", "-m", "the same once more")
			}
			n.bundles[i] = c.bundle(head.GitCommit)
			n.in[i] = PublishInput{ScopeID: own.ID, ExpectedParent: head.ID, ManifestHash: c.manifestHash(), GitCommit: c.git("rev-parse", "HEAD")}
		}
		if n.in[0].GitCommit == n.in[1].GitCommit || n.in[0].ManifestHash != n.in[1].ManifestHash {
			t.Fatalf("not two commits of one change: %+v", n.in)
		}
		n.was = f.made(alice, n.key)
		n.one = [2]int{n.was[0] + 1, n.was[1] + 1}
		return n
	}
	upload := func(t *testing.T, n next, which int) {
		if _, err := f.svc.Upload(ctx, n.alice, n.key.ScopeID, bytes.NewReader(n.bundles[which])); err != nil {
			t.Fatal(err)
		}
	}

	for name, sameKey := range map[string]bool{"with its key": true, "with another key": false} {
		t.Run("two answers are lost, "+name, func(t *testing.T) {
			n := begin(t)
			upload(t, n, 0)
			m := mutation(n.in[0])
			for try := 1; try <= 3; try++ {
				if !sameKey {
					m = mutation(n.in[0])
				}
				svc := f.svc
				if try < 3 {
					svc.db = &keeping{Beginner: f.db.App, kept: func() error { return errAnswerLost }}
				}
				rev, _, err := svc.Publish(ctx, n.alice, m, n.in[0])
				svc.db = f.db.App
				t.Logf("try %d: revision %d, %v", try, rev.Seq, err)
				switch {
				case try == 1:
					if telemetry.Class(err) != telemetry.Class(errAnswerLost) {
						t.Errorf("the first answer was not lost: %v", err)
					}
				case sameKey && (err != nil || rev.GitCommit != n.in[0].GitCommit), !sameKey && !errors.Is(err, ErrParentMismatch):
					t.Errorf("try %d: %+v, %v", try, rev, err)
				}
				if got := f.made(n.alice, n.key); got != n.one {
					t.Errorf("after try %d there are %v revisions and records; there were %v", try, got, n.was)
				}
			}
		})
	}

	type request func(context.Context) (Revision, error)
	publish := func(n next, which int, m tenant.Mutation) request {
		return func(ctx context.Context) (Revision, error) {
			rev, _, err := f.svc.Publish(ctx, n.alice, m, n.in[which])
			return rev, err
		}
	}
	worker := func(n next, which int) request {
		return func(ctx context.Context) (Revision, error) {
			return f.svc.WorkerPublish(ctx, n.peer, n.key.ScopeID, n.in[which].ExpectedParent, bytes.NewReader(n.bundles[which]))
		}
	}
	rollback := func(n next, m tenant.Mutation) request {
		return func(ctx context.Context) (Revision, error) {
			rev, _, err := f.svc.Rollback(ctx, n.alice, m, RollbackInput{ScopeID: n.key.ScopeID, ExpectedParent: n.back.ExpectedParent, TargetID: n.back.TargetID})
			return rev, err
		}
	}
	workerRollback := func(n next) request {
		return func(ctx context.Context) (Revision, error) {
			return f.svc.WorkerRollback(ctx, n.peer, n.key.ScopeID, n.back.ExpectedParent, n.back.TargetSeq)
		}
	}
	for name, c := range map[string]struct {
		// publishes is the number of the transaction that publishes.
		publishes int
		// answered is how many of the two are answered with the revision; zero
		// where it is one or both: a rollback made in the same second is the
		// same commit.
		answered int
		requests func(t *testing.T, n next) [2]request
	}{
		"one commit, one key": {1, 2, func(t *testing.T, n next) [2]request {
			upload(t, n, 0)
			m := mutation(n.in[0])
			return [2]request{publish(n, 0, m), publish(n, 0, m)}
		}},
		"one commit, two keys": {1, 1, func(t *testing.T, n next) [2]request {
			upload(t, n, 0)
			return [2]request{publish(n, 0, mutation(n.in[0])), publish(n, 0, mutation(n.in[0]))}
		}},
		"two commits": {1, 1, func(t *testing.T, n next) [2]request {
			upload(t, n, 0)
			upload(t, n, 1)
			return [2]request{publish(n, 0, mutation(n.in[0])), publish(n, 1, mutation(n.in[1]))}
		}},
		"one commit of a Worker": {2, 2, func(_ *testing.T, n next) [2]request {
			return [2]request{worker(n, 0), worker(n, 0)}
		}},
		"two commits of a Worker": {2, 1, func(_ *testing.T, n next) [2]request {
			return [2]request{worker(n, 0), worker(n, 1)}
		}},
		"a rollback, one key": {2, 2, func(_ *testing.T, n next) [2]request {
			m := rollbackMutation(n.back)
			return [2]request{rollback(n, m), rollback(n, m)}
		}},
		"a rollback, two keys": {2, 1, func(_ *testing.T, n next) [2]request {
			return [2]request{rollback(n, rollbackMutation(n.back)), rollback(n, rollbackMutation(n.back))}
		}},
		"a Worker's rollback": {2, 0, func(_ *testing.T, n next) [2]request {
			return [2]request{workerRollback(n), workerRollback(n)}
		}},
	} {
		t.Run("both at once, "+name, func(t *testing.T) {
			n := begin(t)
			requests := c.requests(t, n)
			gate := &abreast{Beginner: f.db.App}
			gate.missing.Add(len(requests))
			f.svc.db = gate
			defer func() { f.svc.db = f.db.App }()

			var revs [2]Revision
			var errs [2]error
			var at [2]begun
			var both sync.WaitGroup
			for i, send := range requests {
				at[i].at = c.publishes
				both.Go(func() {
					revs[i], errs[i] = send(context.WithValue(ctx, abreastKey{}, &at[i]))
					if at[i].n < at[i].at {
						gate.missing.Done() // it never came: the other is not to wait
					}
				})
			}
			both.Wait()
			t.Logf("answers: %v", errs)

			head, answered := f.revisions(n.alice, n.key.ScopeID)[0], 0
			for i, err := range errs {
				if at[i].n < at[i].at {
					t.Errorf("request %d did not come to its publication: %v", i, err)
				}
				switch {
				case err == nil && revs[i].ID == head.ID:
					answered++
				case !errors.Is(err, ErrParentMismatch):
					t.Errorf("request %d: %+v, %v", i, revs[i], err)
				}
			}
			if answered == 0 || c.answered != 0 && answered != c.answered {
				t.Errorf("%d are answered with the revision: %v", answered, errs)
			}
			if got := f.made(n.alice, n.key); got != n.one {
				t.Errorf("there are %v revisions and records; there were %v", got, n.was)
			}
		})
	}
}

// paused is a database in which a request waits at one of its transactions: at the
// one whose number its context says, when it is there, until it may go on.
type paused struct{ tenant.Beginner }

type pausedKey struct{}

type pause struct {
	at, n       int
	there, goOn chan struct{}
}

func (p paused) Begin(ctx context.Context) (pgx.Tx, error) {
	if b, ok := ctx.Value(pausedKey{}).(*pause); ok {
		if b.n++; b.n == b.at {
			close(b.there)
			<-b.goOn
		}
	}
	return p.Beginner.Begin(ctx)
}

// A Worker's commit is there, and has waited longest of eight. One more comes
// before it is published: it is forgotten, and the Worker is told that it is not
// found. What the Worker sends then is another commit of the same change. That is
// the one revision: a call that brought the first one, and only now goes on,
// publishes nothing, whether that is before the other one comes or after, and
// neither does the first one when it is sent once more.
func TestWhatLostItsPlaceIsNotPublishedLater(t *testing.T) {
	for name, before := range map[string]bool{"a call goes on before the other one comes": true, "a call goes on after it": false} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			still(f.store).scanner = scannerFunc(func(dir string) ([]finding, error) {
				return (&fakeScanner{}).scan(ctx, dir, "")
			})
			now := time.Now()
			still(f.store).now = func() time.Time { return now }
			f.svc.db = paused{f.db.App}

			alice := f.user("alice")
			own, _ := f.scopes(alice)
			c := newClient(t)
			_, _, head := f.three(alice, own.ID, c)
			peer, key := f.worker(alice, "pc"), RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
			c.revision(map[string]string{"a.md": "the next\n"})
			var bundles [2][]byte
			var commits [2]string
			for i := range bundles {
				if i > 0 {
					c.git("commit", "--quiet", "--amend", "-m", "the same once more")
				}
				bundles[i], commits[i] = c.bundle(head.GitCommit), c.git("rev-parse", "HEAD")
			}
			others := newClient(t)
			f.follow(others, alice, own.ID, head)
			comes := func(n int) {
				now = now.Add(time.Second)
				others.revision(map[string]string{"theirs.md": fmt.Sprintf("%d\n", n)})
				others.git("reset", "--quiet", "--soft", head.GitCommit)
				others.git("commit", "--quiet", "-m", fmt.Sprint("theirs ", n))
				if _, err := f.upload(alice, own.ID, others, &head); err != nil {
					t.Fatal(err)
				}
			}
			type answer struct {
				rev Revision
				err error
			}
			// sends has the commit come, and what it returns has it published.
			sends := func(which int) func() answer {
				h := &pause{at: 2, there: make(chan struct{}), goOn: make(chan struct{})}
				got := make(chan answer, 1)
				go func() {
					rev, err := f.svc.WorkerPublish(context.WithValue(ctx, pausedKey{}, h), peer, own.ID, head.ID, bytes.NewReader(bundles[which]))
					got <- answer{rev, err}
				}()
				select {
				case <-h.there:
				case a := <-got:
					t.Fatalf("it did not come to its publication: %+v", a)
				}
				return func() answer { close(h.goOn); return <-got }
			}
			was := f.made(alice, key)

			earlier := sends(0)
			for n := range 7 {
				comes(n)
			}
			this := sends(0)
			comes(7)
			if a := this(); !errors.Is(a.err, ErrUnknownCommit) {
				t.Errorf("it is answered %+v, %v", a.rev, a.err)
			}
			if before {
				if a := earlier(); !errors.Is(a.err, ErrUnknownCommit) {
					t.Errorf("the call that goes on is answered %+v, %v", a.rev, a.err)
				}
			}
			if got := f.made(alice, key); got != was {
				t.Errorf("there are %v revisions and records; there were %v", got, was)
			}
			if a := sends(1)(); a.err != nil || a.rev.GitCommit != commits[1] || a.rev.Seq != head.Seq+1 {
				t.Errorf("the other one is answered %+v, %v", a.rev, a.err)
			}
			if !before {
				if a := earlier(); !errors.Is(a.err, ErrParentMismatch) {
					t.Errorf("the call that goes on is answered %+v, %v", a.rev, a.err)
				}
			}
			if _, err := f.svc.WorkerPublish(ctx, peer, own.ID, head.ID, bytes.NewReader(bundles[0])); !errors.Is(err, ErrParentMismatch) {
				t.Errorf("the first one, sent once more, is answered %v", err)
			}
			if got := f.made(alice, key); got != [2]int{was[0] + 1, was[1] + 1} || f.revisions(alice, own.ID)[0].GitCommit != commits[1] {
				t.Errorf("there are %v revisions and records; there were %v", got, was)
			}
		})
	}
}

// gitIs puts a script before the git of s, until back is called.
func gitIs(t *testing.T, s *Store, script string) (back func()) {
	t.Helper()
	was := still(s).git.exec.Path
	asGit(t, s, script)
	return func() { still(s).git.exec.Path = was }
}

// A client that leaves, or a call whose time is over, ends its request wherever
// that is. Then the revision was made or it was not, and never half: a row has its
// record and its commit in the repository. What waits in the scope goes on waiting,
// also when it is what the request was about. Sent again, the same request ends
// with one revision, whether or not the first try had made it.
func TestARequestThatIsGivenUp(t *testing.T) {
	for at, c := range map[string]struct {
		// leaves has the client leave there.
		leaves func(t *testing.T, f *fixture, svc *Service, leave func()) (back func())
		made   bool
	}{
		"at the scan": {leaves: func(t *testing.T, f *fixture, svc *Service, leave func()) func() {
			leaks, err := findGitleaks(filepath.Join(f.root, "scanner"))
			if err != nil {
				t.Fatal(err)
			}
			return scansBy(svc.store, &watched{scanner: leaks, before: leave})
		}},
		"at the trial of the commit": {leaves: func(t *testing.T, _ *fixture, svc *Service, leave func()) func() {
			when(t, svc.store, "read", "", func(string) { leave() })
			return func() {}
		}},
		"with its objects in the repository": {leaves: func(t *testing.T, _ *fixture, svc *Service, leave func()) func() {
			when(t, svc.store, "carried", "", func(string) { leave() })
			return func() {}
		}},
		"as the revision is written": {leaves: func(_ *testing.T, f *fixture, svc *Service, leave func()) func() {
			svc.db = &keeping{Beginner: f.db.App, written: leave}
			return func() { svc.db = f.db.App }
		}},
		"before it is kept": {leaves: func(_ *testing.T, f *fixture, svc *Service, leave func()) func() {
			svc.db = &keeping{Beginner: f.db.App, ends: leave}
			return func() { svc.db = f.db.App }
		}},
		"once it is kept": {made: true, leaves: func(_ *testing.T, f *fixture, svc *Service, leave func()) func() {
			svc.db = &keeping{Beginner: f.db.App, kept: func() error { leave(); return nil }}
			return func() { svc.db = f.db.App }
		}},
	} {
		t.Run(at, func(t *testing.T) {
			for i, who := range []string{"the console", "a Worker", "a rollback", "a Worker's rollback", "what waited over a restart"} {
				t.Run(who, func(t *testing.T) {
					f := setup(t)
					still(f.store).scanner = &fakeScanner{}
					alice := f.user("alice")
					ways, key := f.ways(alice)
					// Another configuration of a client waits in the scope.
					head := f.revisions(alice, key.ScopeID)[0]
					other := newClient(t)
					f.follow(other, alice, key.ScopeID, head)
					other.revision(map[string]string{"other.md": "other\n"})
					waits, err := f.upload(alice, key.ScopeID, other, &head)
					if err != nil {
						t.Fatal(err)
					}
					svc, d := f.svc, way{}
					if i < len(ways) {
						d = ways[i]
					} else {
						svc, d = f.waitedOverARestart(alice, key)
					}
					was := f.made(alice, key)
					one := [2]int{was[0] + 1, was[1] + 1}

					first, leave := context.WithCancel(ctx)
					defer leave()
					back := c.leaves(t, f, svc, leave)
					_, err = d.send(first, svc)
					back()
					if first.Err() == nil {
						t.Fatal("the client did not leave")
					}
					if violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) || errors.Is(err, ErrParentMismatch) || (err == nil) != c.made {
						t.Errorf("the first try ended with %v", err)
					}
					if got := f.made(alice, key); got != was && !c.made || got != one && c.made {
						t.Errorf("after the first try there are %v revisions and records; there were %v", got, was)
					}
					for name, commit := range map[string]string{"the other one": waits.Commit, "what the request is about": d.waits} {
						if _, err := svc.store.Staged(key, commit); commit != "" && err != nil && !(c.made && commit == d.waits) {
							t.Errorf("%s does not wait any more: %v", name, err)
						}
					}

					var kept Revision
					for try := 2; try <= 3; try++ {
						rev, err := d.send(ctx, svc)
						switch {
						case d.byKey || try == 2 && !c.made:
							if err != nil || rev.Seq != 4 || kept.ID != (tenant.ID{}) && rev.ID != kept.ID {
								t.Errorf("try %d: %+v, %v", try, rev, err)
							}
							kept = rev
						case !errors.Is(err, ErrParentMismatch):
							t.Errorf("try %d: %+v, %v", try, rev, err)
						}
						if got := f.made(alice, key); got != one {
							t.Errorf("after try %d there are %v revisions and records; there were %v", try, got, was)
						}
					}
					if now := f.revisions(alice, key.ScopeID)[0]; d.commit != "" && now.GitCommit != d.commit {
						t.Errorf("the head is %+v", now)
					} else if _, err := svc.store.git.run(ctx, view{gitDir: svc.store.repoDir(key)}, nil, "rev-list", "--objects", now.GitCommit); err != nil {
						t.Errorf("the repository does not hold the revision: %v", err)
					}
					if _, err := svc.store.Staged(key, waits.Commit); err != nil {
						t.Errorf("the other one does not wait any more: %v", err)
					}
					if got := f.audits(alice, "config.rejected"); len(got) != 0 {
						t.Errorf("audited %q", got)
					}
				})
			}
		})
	}
}
