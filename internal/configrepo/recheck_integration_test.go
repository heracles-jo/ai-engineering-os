//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// restarted is the service of another process on the same store and
// database: the next one after a restart, or one beside the first.
func (f *fixture) restarted() (*Service, *watched) {
	f.t.Helper()
	store := newStoreOn(f.t, f.root, &fakeScanner{})
	seen := watch(store)
	svc, err := NewService(f.db.App, authz.RolePolicy{}, store, f.signer, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	return svc, seen
}

// What an earlier process checked and left waiting is not published on that
// check alone: this one checks it, by its own rules, before anything of it
// gets into the repository. What it refuses goes on waiting, and its time.
func TestWhatWaitedOverARestartIsCheckedBeforeItIsPublished(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	f.store.scanner = &without{not: func(_ string, x finding) bool { return x.Rule == "fake-token" }}

	c := newClient(t)
	c.revision(map[string]string{"a.md": "token: " + fakeToken() + "\n"})
	bad, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	good := newClient(t)
	good.revision(map[string]string{"a.md": "nothing\n"})
	fine, err := f.upload(alice, own.ID, good, nil)
	if err != nil {
		t.Fatal(err)
	}

	svc, seen := f.restarted()
	in := PublishInput{ScopeID: own.ID, ManifestHash: bad.ManifestHash, GitCommit: bad.Commit}
	for range 2 {
		_, _, err := svc.Publish(ctx, alice, mutation(in), in)
		if got := says(err); !slices.Equal(got, []string{"secret.fake-token a.md:1"}) {
			t.Fatalf("got %v, %v", got, err)
		}
	}
	if revs := f.revisions(alice, own.ID); len(revs) != 0 {
		t.Errorf("published: %v", revs)
	}
	if ok, err := f.store.isCommit(ctx, view{gitDir: f.store.repoDir(key)}, bad.Commit); err != nil || ok {
		t.Errorf("the repository has the commit: %v, %v", ok, err)
	}
	if got, err := svc.store.Staged(key, bad.Commit); err != nil || got != bad {
		t.Errorf("it waits as %+v, %v", got, err)
	}
	if got := f.audits(alice, "config.rejected"); len(got) != 2 || !strings.HasSuffix(got[0], " rules:secret.fake-token") {
		t.Errorf("audited %q", got)
	}

	// The other is published after one check of it, and an answer that is
	// given again needs none.
	seen.looks = nil
	in = PublishInput{ScopeID: own.ID, ManifestHash: fine.ManifestHash, GitCommit: fine.Commit}
	m := mutation(in)
	first, replayed, err := svc.Publish(ctx, alice, m, in)
	if err != nil || replayed || first.GitCommit != fine.Commit {
		t.Fatalf("got %+v, %v, %v", first, replayed, err)
	}
	if !slices.Equal(seen.looks, []string{scanNeutral, scanNamed}) {
		t.Errorf("looked at %v", seen.looks)
	}
	third, seen := f.restarted()
	if again, replayed, err := third.Publish(ctx, alice, m, in); err != nil || !replayed || again.ID != first.ID || seen.looks != nil {
		t.Errorf("got %+v, %v, %v after %v", again, replayed, err, seen.looks)
	}
}

// Nothing is checked for a request that is refused without it.
func TestARefusedPublicationChecksNothing(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc, seen := f.restarted()
	good := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	for name, c := range map[string]struct {
		as     tenant.Scope
		change func(*PublishInput)
		want   error
	}{
		"another user":     {bob, func(*PublishInput) {}, tenant.ErrNotFound},
		"another head":     {alice, func(in *PublishInput) { in.ExpectedParent = tenant.ID{1} }, ErrParentMismatch},
		"another manifest": {alice, func(in *PublishInput) { in.ManifestHash = strings.Repeat("0", 64) }, ErrManifestMismatch},
		"another commit":   {alice, func(in *PublishInput) { in.GitCommit = strings.Repeat("0", 40) }, ErrUnknownCommit},
	} {
		in := good
		c.change(&in)
		if _, _, err := svc.Publish(ctx, c.as, mutation(in), in); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	// Nor for one whose own check found something else than the record says.
	in := good
	in.checked = outcomeOf(staged)
	in.checked.parent = strings.Repeat("0", 40)
	if _, _, err := svc.Publish(ctx, alice, mutation(in), in); err == nil || errors.Is(err, errNotChecked) || !strings.Contains(err.Error(), "not what was checked") {
		t.Errorf("another check: got %v", err)
	}
	if seen.looks != nil {
		t.Errorf("looked at %v", seen.looks)
	}
}

// While a waiting commit is checked the scope is not held: another is
// published meanwhile, and then this one is behind.
func TestTheScopeIsFreeWhileAWaitingCommitIsChecked(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc, seen := f.restarted()
	var between Revision
	seen.before = func() {
		seen.before = nil
		other := newClient(t)
		other.revision(map[string]string{"b.md": "b\n"})
		between = f.publish(alice, own.ID, other, nil)
	}
	in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if _, _, err := svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrParentMismatch) {
		t.Errorf("got %v", err)
	}
	if revs := f.revisions(alice, own.ID); len(revs) != 1 || revs[0].ID != between.ID {
		t.Errorf("the scope has %v", revs)
	}
}

// What this process checked itself is not checked twice: an upload and its
// publication, a Worker's, and a rollback.
func TestWhatThisProcessCheckedIsNotCheckedTwice(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	seen := watch(f.store)
	once := func(what string) {
		t.Helper()
		if !slices.Equal(seen.looks, []string{scanNeutral, scanNamed}) {
			t.Errorf("%s: looked at %v", what, seen.looks)
		}
		seen.looks = nil
	}
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	first := f.publish(alice, own.ID, c, nil)
	once("a publication")
	c.revision(map[string]string{"a.md": "b\n"})
	second, err := f.svc.WorkerPublish(ctx, f.worker(alice, "pc"), own.ID, first.ID, strings.NewReader(string(c.bundle(first.GitCommit))))
	if err != nil {
		t.Fatal(err)
	}
	once("a Worker's")
	in := RollbackInput{ScopeID: own.ID, ExpectedParent: second.ID, TargetID: first.ID}
	if _, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in); err != nil {
		t.Fatal(err)
	}
	once("a rollback")
}

// The check of a waiting commit that cannot be done publishes nothing, and
// the commit waits for the next try.
func TestAWaitingCommitThatCannotBeCheckedWaits(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	svc, _ := f.restarted()
	works := svc.store.scanner
	svc.store.scanner = &without{not: func(string, finding) bool { return true }}
	in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if _, _, err := svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrScanner) || len(f.revisions(alice, own.ID)) != 0 {
		t.Fatalf("got %v", err)
	}
	still(svc.store).scanner = works
	if rev, _, err := svc.Publish(ctx, alice, mutation(in), in); err != nil || rev.GitCommit != staged.Commit {
		t.Errorf("got %+v, %v", rev, err)
	}
}

// atItsPlace is the context of a request, and calls there once, when the
// request has come to wait for its place among the checks. The request goes
// no further before that returns.
type atItsPlace struct {
	context.Context
	once  sync.Once
	there func()
}

func (c *atItsPlace) Done() <-chan struct{} {
	if pc, _, _, ok := runtime.Caller(1); ok && strings.HasSuffix(runtime.FuncForPC(pc).Name(), "(*Store).takeTurn") {
		c.once.Do(c.there)
	}
	return c.Context.Done()
}

// asked is a policy that is told of each question, and can refuse them all.
type asked struct {
	authz.RolePolicy
	first  func()
	refuse bool
}

func (a *asked) Allow(role string, action authz.Action) bool {
	if a.first != nil {
		a.first()
	}
	return !a.refuse && a.RolePolicy.Allow(role, action)
}

// Two requests ask to publish one commit that waited over a restart, and the
// first is answered while the second waits for its check or has it. The
// second is told what it would be told had it come after: the check it
// needed is not what decides that.
func TestTheSecondRequestForAWaitingCommit(t *testing.T) {
	f := setup(t)
	f.store.scanner = &without{not: func(_ string, x finding) bool { return x.Rule == "fake-token" }}
	never := func(string, finding) bool { return true }
	for i, c := range []struct {
		name string
		// scanned: the first is answered during the second's scan, not
		// while it waits for its place.
		scanned bool
		text    string
		change  func(svc *Service, policy *asked)
		again   func(m tenant.Mutation) tenant.Mutation
		want    error // nil: the first one's answer
		audits  int
	}{
		{name: "the same"},
		{name: "the key of the first with another body", want: tenant.ErrKeyReused,
			again: func(m tenant.Mutation) tenant.Mutation { m.BodyHash[0]++; return m }},
		{name: "another key", want: ErrParentMismatch,
			again: func(m tenant.Mutation) tenant.Mutation { m.Key += "2"; return m }},
		{name: "a role that was withdrawn", want: authz.ErrForbidden,
			change: func(_ *Service, policy *asked) { policy.refuse = true }},
		{name: "no place", change: func(svc *Service, _ *asked) {}},
		{name: "no place, with another key", want: ErrParentMismatch, change: func(svc *Service, _ *asked) {},
			again: func(m tenant.Mutation) tenant.Mutation { m.Key += "2"; return m }},
		{name: "a scan that fails", scanned: true,
			change: func(svc *Service, _ *asked) { svc.store.scanner.(*watched).scanner = &without{not: never} }},
		{name: "a scan that fails, with another key", scanned: true, want: ErrParentMismatch,
			change: func(svc *Service, _ *asked) { svc.store.scanner.(*watched).scanner = &without{not: never} },
			again:  func(m tenant.Mutation) tenant.Mutation { m.Key += "2"; return m }},
		// The rules of this process refuse what those of the first took. That
		// they do is audited, whatever the answer is.
		{name: "a scan that finds", scanned: true, text: fakeToken(), audits: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			alice := f.user(fmt.Sprintf("alice%d", i))
			own, _ := f.scopes(alice)
			w := newClient(t)
			w.revision(map[string]string{"a.md": fmt.Sprintf("%d %s\n", i, c.text)})
			staged, err := f.upload(alice, own.ID, w, nil)
			if err != nil {
				t.Fatal(err)
			}
			svc, seen := f.restarted()
			policy := &asked{}
			svc.policy = policy
			if strings.HasPrefix(c.name, "no place") {
				svc.store.turnWait = time.Nanosecond
				for range cap(svc.store.checks) {
					svc.store.checks <- struct{}{}
				}
			}
			in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
			m := mutation(in)
			second := m
			if c.again != nil {
				second = c.again(m)
			}
			var first Revision
			answered := func() {
				var replayed bool
				if first, replayed, err = f.svc.Publish(ctx, alice, m, in); err != nil || replayed {
					t.Errorf("the first: %v, %v", replayed, err)
				}
				if c.change != nil {
					c.change(svc, policy)
				}
			}
			held := &atItsPlace{Context: ctx, there: answered}
			if c.scanned {
				held.there = func() {}
				seen.before = func() { seen.before = nil; answered() }
			}
			got, replayed, err := svc.Publish(held, alice, second, in)
			if first.ID == (tenant.ID{}) {
				t.Fatal("the first was not sent while the second was held")
			}
			if c.want != nil {
				if !errors.Is(err, c.want) {
					t.Errorf("got %v, want %v", err, c.want)
				}
			} else if err != nil || !replayed || got.ID != first.ID {
				t.Errorf("got %+v, %v, %v, want the first one's", got, replayed, err)
			}
			if revs := f.revisions(alice, own.ID); len(revs) != 1 || revs[0].ID != first.ID {
				t.Errorf("the scope has %v", revs)
			}
			if got := f.audits(alice, "config.rejected"); len(got) != c.audits {
				t.Errorf("audited %q", got)
			}
		})
	}
}

// crowded has a store remember as many checks as it may, all of them longer
// than the next, and returns what adds one more: the next is then the one
// that is forgotten.
func crowded(s *Store) (another func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for n := range maxChecked {
		s.checked[scopedCommit{testKey, fmt.Sprintf("%040x", n)}] = outcome{until: s.now().Add(2 * StagingTTL)}
	}
	n := maxChecked
	return func() {
		n++
		k := scopedCommit{testKey, fmt.Sprintf("%040x", n)}
		s.remember(k.key, Staged{Commit: k.commit})
		s.mu.Lock()
		defer s.mu.Unlock()
		o := s.checked[k]
		o.until = o.until.Add(StagingTTL)
		s.checked[k] = o
	}
}

// One request checks once, whatever others are checked meanwhile: that the
// store no longer remembers its check does not make a second one, nor an
// answer.
func TestARequestChecksOnceWhateverIsForgotten(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	seen := watch(f.store)
	policy := &asked{first: crowded(f.store)}
	f.svc.policy = policy
	once := func(what string) {
		t.Helper()
		if !slices.Equal(seen.looks, []string{scanNeutral, scanNamed}) {
			t.Errorf("%s: looked at %v", what, seen.looks)
		}
		seen.looks = nil
	}
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	first, err := f.svc.WorkerPublish(ctx, f.worker(alice, "pc"), own.ID, tenant.ID{}, strings.NewReader(string(c.bundle(""))))
	if err != nil {
		t.Fatal(err)
	}
	once("a Worker's")
	c.revision(map[string]string{"a.md": "b\n"})
	second, err := f.svc.WorkerPublish(ctx, f.worker(alice, "pc2"), own.ID, first.ID, strings.NewReader(string(c.bundle(first.GitCommit))))
	if err != nil {
		t.Fatal(err)
	}
	once("the next")
	in := RollbackInput{ScopeID: own.ID, ExpectedParent: second.ID, TargetID: first.ID}
	third, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
	if err != nil {
		t.Fatal(err)
	}
	once("a rollback")
	fourth, err := f.svc.WorkerRollback(ctx, f.worker(alice, "pc3"), own.ID, third.ID, second.Seq)
	if err != nil {
		t.Fatal(err)
	}
	once("a Worker's rollback")

	// An upload is one request and its publication another: that one checks
	// what is forgotten, once.
	c = newClient(t)
	c.git("fetch", "--quiet", f.store.repoDir(RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}), "main")
	c.git("reset", "--quiet", "--hard", "FETCH_HEAD")
	c.revision(map[string]string{"a.md": "c\n"})
	staged, err := f.upload(alice, own.ID, c, &fourth)
	if err != nil {
		t.Fatal(err)
	}
	once("an upload")
	of := PublishInput{ScopeID: own.ID, ExpectedParent: fourth.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if rev, _, err := f.svc.Publish(ctx, alice, mutation(of), of); err != nil || rev.GitCommit != staged.Commit {
		t.Errorf("got %+v, %v", rev, err)
	}
	once("its publication")
}

// The record of a waiting commit that cannot be read just now: it is not
// published, it is not said to be unknown, and it is there when it can be
// read again.
func TestAWaitingCommitWhoseRecordCannotBeReadIsPublishedLater(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(map[string]string{"a.md": "a\n"})
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	again := unreadableRecord(t, f.store, RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}, staged.Commit)
	svc, _ := f.restarted()
	in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	m := mutation(in)
	if _, _, err := svc.Publish(ctx, alice, m, in); telemetry.Class(err) != telemetry.CodeStoreUnreadable || len(f.revisions(alice, own.ID)) != 0 {
		t.Fatalf("got %v", err)
	}
	again()
	if rev, _, err := svc.Publish(ctx, alice, m, in); err != nil || rev.GitCommit != staged.Commit {
		t.Errorf("got %+v, %v", rev, err)
	}
}

// The objects of a waiting commit are damaged. Its publication fails, and is
// not refused. The next upload of it replaces what waits, and that is
// published, whichever server gets it. A Worker uploads and publishes at once:
// its first try mends it.
func TestAPublicationThatFailedAndTheNextUpload(t *testing.T) {
	for name, c := range map[string]struct{ worker, restarted bool }{
		"by the console":                  {false, false},
		"by the console, and a restart":   {false, true},
		"by a Worker":                     {true, false},
		"by a Worker, and another server": {true, true},
	} {
		t.Run(name, func(t *testing.T) {
			f := setup(t)
			alice := f.user("alice")
			own, _ := f.scopes(alice)
			client := newClient(t)
			client.revision(map[string]string{"a.md": "a\n"})
			bundle, peer, svc := client.bundle(""), f.worker(alice, "pc"), f.svc
			staged, err := f.upload(alice, own.ID, client, nil)
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(f.store.stagingDir(RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}), staged.Commit)
			packs, _ := filepath.Glob(filepath.Join(dir, "objects", "pack", "*.pack"))
			if len(packs) != 1 || os.Remove(packs[0]) != nil {
				t.Fatalf("packs: %v", packs)
			}
			was := looksLike(dir)
			upload := func() {
				t.Helper()
				if c.worker {
					return // it does both at once
				}
				if _, err := svc.Upload(ctx, alice, own.ID, bytes.NewReader(bundle)); err != nil {
					t.Errorf("the upload: %v", err)
				}
			}
			publish := func() (Revision, error) {
				if c.worker {
					return svc.WorkerPublish(ctx, peer, own.ID, tenant.ID{}, bytes.NewReader(bundle))
				}
				in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
				rev, _, err := svc.Publish(ctx, alice, mutation(in), in)
				return rev, err
			}
			if !c.worker {
				if _, err := publish(); err == nil || violationsOf(err) != nil || errors.Is(err, ErrUnknownCommit) {
					t.Errorf("published, or refused: %v", err)
				}
				if fmt.Sprint(looksLike(dir)) != fmt.Sprint(was) {
					t.Error("what waits was changed")
				}
			}
			if c.restarted {
				svc, _ = f.restarted()
			}
			upload()
			if rev, err := publish(); err != nil || rev.GitCommit != staged.Commit {
				t.Errorf("after that: %+v, %v", rev, err)
			}
			if got := f.audits(alice, "config.rejected"); len(got) != 0 {
				t.Errorf("audited %q", got)
			}
		})
	}
}
