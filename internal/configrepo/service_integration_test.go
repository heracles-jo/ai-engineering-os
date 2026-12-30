//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

var ctx = context.Background()

type fixture struct {
	t      *testing.T
	db     *testdb.DB
	root   string
	store  *Store
	signer *Signer
	svc    *Service
}

// setup makes a service on a real database, git and gitleaks. Open, with its
// self-test, is left to the tests about it: once for each of these it is a
// good part of their time.
func setup(t *testing.T) *fixture {
	t.Helper()
	store := newRealStore(t)
	root := store.root
	signer, err := InitKeys(root)
	if err != nil {
		t.Fatal(err)
	}
	db := testdb.New(t)
	svc, err := NewService(db.App, authz.RolePolicy{}, store, signer, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, db: db, root: root, store: store, signer: signer, svc: svc}
}

func (f *fixture) user(name string) tenant.Scope {
	f.t.Helper()
	s, err := tenant.EnsurePersonalTenant(ctx, f.db.App, "local:"+name, name)
	if err != nil {
		f.t.Fatalf("user %s: %v", name, err)
	}
	return s
}

func (f *fixture) org(owner tenant.Scope, name string) tenant.Scope {
	f.t.Helper()
	s, err := tenant.CreateOrganization(ctx, f.db.App, owner.UserID, name)
	if err != nil {
		f.t.Fatalf("organization %s: %v", name, err)
	}
	return s
}

func (f *fixture) join(org, user tenant.Scope, role string) tenant.Scope {
	f.t.Helper()
	if err := tenant.AddMember(ctx, f.db.App, org, user.UserID, role); err != nil {
		f.t.Fatalf("join as %s: %v", role, err)
	}
	return tenant.Scope{TenantID: org.TenantID, UserID: user.UserID}
}

// scopes returns the caller's own scope and the shared one.
func (f *fixture) scopes(s tenant.Scope) (own, shared Scope) {
	f.t.Helper()
	list, err := f.svc.ListScopes(ctx, s)
	if err != nil {
		f.t.Fatalf("ListScopes: %v", err)
	}
	if len(list) != 2 || list[0].Kind != KindUser || list[1].Kind != KindTenant {
		f.t.Fatalf("scopes: %+v", list)
	}
	return list[0], list[1]
}

func (f *fixture) exec(s tenant.Scope, sql string, args ...any) (int64, error) {
	var affected int64
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		affected = tag.RowsAffected()
		return err
	})
	return affected, err
}

// asOwner runs fn as the table owner with row security lifted from tables,
// to inspect what the application cannot reach.
func (f *fixture) asOwner(tables []string, fn func(tx pgx.Tx) error) {
	f.t.Helper()
	err := pgx.BeginFunc(ctx, f.db.Owner, func(tx pgx.Tx) error {
		for _, table := range tables {
			if _, err := tx.Exec(ctx, "ALTER TABLE "+table+" NO FORCE ROW LEVEL SECURITY"); err != nil {
				return err
			}
		}
		if err := fn(tx); err != nil {
			return err
		}
		for _, table := range tables {
			if _, err := tx.Exec(ctx, "ALTER TABLE "+table+" FORCE ROW LEVEL SECURITY"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		f.t.Fatalf("as owner: %v", err)
	}
}

// audits returns the targets of the audit records of an action in the
// tenant of s, oldest first.
func (f *fixture) audits(s tenant.Scope, action string) []string {
	f.t.Helper()
	var out []string
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT target FROM audit_log WHERE tenant_id = $1 AND action = $2 ORDER BY id`, s.TenantID, action)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	if err != nil {
		f.t.Fatalf("read the audit log: %v", err)
	}
	return out
}

// mutation describes a publish request with a fresh Idempotency-Key.
func mutation(in PublishInput) tenant.Mutation {
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	return tenant.Mutation{
		Key: hex.EncodeToString(raw), Method: "POST", Path: "/v1/config/revisions",
		BodyHash: sha256.Sum256([]byte(tenant.FormatID(in.ScopeID) + tenant.FormatID(in.ExpectedParent) + in.ManifestHash + in.GitCommit)),
	}
}

// upload sends the client's tip, built on the commit of parent.
func (f *fixture) upload(s tenant.Scope, scopeID tenant.ID, c *client, parent *Revision) (Staged, error) {
	f.t.Helper()
	base := ""
	if parent != nil {
		base = parent.GitCommit
	}
	return f.svc.Upload(ctx, s, scopeID, bytes.NewReader(c.bundle(base)))
}

// publish uploads the client's tip and publishes it on parent.
func (f *fixture) publish(s tenant.Scope, scopeID tenant.ID, c *client, parent *Revision) Revision {
	f.t.Helper()
	staged, err := f.upload(s, scopeID, c, parent)
	if err != nil {
		f.t.Fatalf("Upload: %v (%+v)", err, violationsOf(err))
	}
	in := PublishInput{ScopeID: scopeID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if parent != nil {
		in.ExpectedParent = parent.ID
	}
	rev, replayed, err := f.svc.Publish(ctx, s, mutation(in), in)
	if err != nil || replayed {
		f.t.Fatalf("Publish: replayed=%v err=%v", replayed, err)
	}
	return rev
}

func (f *fixture) revisions(s tenant.Scope, scopeID tenant.ID) []Revision {
	f.t.Helper()
	items, _, err := f.svc.ListRevisions(ctx, s, scopeID, tenant.ID{}, tenant.MaxPageSize)
	if err != nil {
		f.t.Fatalf("ListRevisions: %v", err)
	}
	return items
}

func TestScopesAreMadeOnFirstUse(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, shared := f.scopes(alice)
	if own.OwnerUserID != alice.UserID || shared.OwnerUserID != (tenant.ID{}) || own.Head != nil || shared.Head != nil {
		t.Fatalf("scopes: %+v %+v", own, shared)
	}
	// The owner of a personal tenant publishes to both.
	if !own.CanPublish || !shared.CanPublish {
		t.Fatalf("canPublish: %v %v", own.CanPublish, shared.CanPublish)
	}
	// Asked again, they are the same scopes.
	again, againShared := f.scopes(alice)
	if again.ID != own.ID || againShared.ID != shared.ID {
		t.Fatal("the scopes changed")
	}

	org := f.org(alice, "Acme")
	bob := f.join(org, f.user("bob"), authz.Member)
	carol := f.join(org, f.user("carol"), authz.Admin)
	bobOwn, bobShared := f.scopes(bob)
	carolOwn, carolShared := f.scopes(carol)
	aliceOwn, aliceShared := f.scopes(org)
	if bobShared.ID != carolShared.ID || bobShared.ID != aliceShared.ID {
		t.Fatal("members of a tenant do not share its scope")
	}
	if bobOwn.ID == carolOwn.ID || bobOwn.ID == aliceOwn.ID || aliceOwn.ID == own.ID {
		t.Fatal("two people, or two tenants, share a scope of their own")
	}
	if !bobOwn.CanPublish || bobShared.CanPublish || !carolShared.CanPublish || !aliceShared.CanPublish {
		t.Fatalf("canPublish: member own=%v shared=%v, admin shared=%v, owner shared=%v",
			bobOwn.CanPublish, bobShared.CanPublish, carolShared.CanPublish, aliceShared.CanPublish)
	}
	// Someone who is not a member gets nothing, and no scope is made.
	stranger := tenant.Scope{TenantID: org.TenantID, UserID: f.user("dave").UserID}
	if _, err := f.svc.ListScopes(ctx, stranger); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("ListScopes as a stranger: %v", err)
	}
	// Three members and the shared scope: four rows, seen without row
	// security.
	var n int
	f.asOwner([]string{"config_scopes"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM config_scopes WHERE tenant_id = $1`, org.TenantID).Scan(&n)
	})
	if n != 4 {
		t.Fatalf("scopes of the organization: %d", n)
	}
}

func TestPublishSignsAndRecords(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	commit := c.revision(basic)

	first := f.publish(alice, own.ID, c, nil)
	if first.Seq != 1 || first.ParentID != (tenant.ID{}) || first.GitCommit != commit || first.ManifestHash != c.manifestHash() ||
		first.PolicyVersion != PolicyVersion || first.KeyID != f.signer.KeyID() || first.CreatedBy != alice.UserID ||
		first.TenantID != alice.TenantID || first.ScopeID != own.ID || first.CreatedAt.IsZero() {
		t.Fatalf("first revision: %+v", first)
	}
	if !f.svc.Verify(KindUser, first) {
		t.Fatal("the signature of the first revision does not verify")
	}
	// The signature says which kind of scope the revision is of
	// (ADR-016): shown as a revision of the shared scope it is none.
	if f.svc.Verify(KindTenant, first) {
		t.Fatal("a revision of a member's own scope verifies as one of the shared scope")
	}
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	if head, err := f.store.Head(ctx, key); err != nil || head != commit {
		t.Fatalf("the repository's head = %q, %v", head, err)
	}
	// Published, it no longer waits.
	if _, err := f.store.Staged(key, commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the published commit still waits: %v", err)
	}

	commit2 := c.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n"})
	second := f.publish(alice, own.ID, c, &first)
	if second.Seq != 2 || second.ParentID != first.ID || second.GitCommit != commit2 || !f.svc.Verify(KindUser, second) {
		t.Fatalf("second revision: %+v", second)
	}
	// A signature is for one revision: changed in any field it fails.
	forged := second
	forged.Seq = 3
	if f.svc.Verify(KindUser, forged) {
		t.Fatal("a changed revision verifies")
	}
	forged = second
	forged.KeyID = "sha256:" + strings.Repeat("0", 64)
	if f.svc.Verify(KindUser, forged) {
		t.Fatal("a revision of an unknown key verifies")
	}

	got := f.revisions(alice, own.ID)
	if len(got) != 2 || got[0].ID != second.ID || got[1].ID != first.ID || !bytes.Equal(got[0].Signature, second.Signature) ||
		got[0].ParentID != first.ID || !got[0].CreatedAt.Equal(second.CreatedAt) {
		t.Fatalf("revisions: %+v", got)
	}
	own, _ = f.scopes(alice)
	if own.Head == nil || own.Head.ID != second.ID {
		t.Fatalf("head: %+v", own.Head)
	}

	audits := f.audits(alice, "config.published")
	if len(audits) != 2 || !strings.Contains(audits[1], "seq:2") || !strings.Contains(audits[1], commit2) {
		t.Fatalf("audit: %v", audits)
	}

	// After the key is replaced, new revisions carry the new key and the
	// old ones still verify.
	rotated, err := RotateKey(f.root)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSigner(f.root)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := NewService(f.db.App, authz.RolePolicy{}, f.store, loaded, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.svc = svc
	c.revision(map[string]string{"a.md": "3\n"})
	third := f.publish(alice, own.ID, c, &second)
	if third.KeyID != rotated.KeyID() || third.KeyID == first.KeyID {
		t.Fatalf("key of the third revision: %s", third.KeyID)
	}
	for _, r := range f.revisions(alice, own.ID) {
		if !svc.Verify(KindUser, r) {
			t.Fatalf("revision %d does not verify after the key was replaced", r.Seq)
		}
	}
}

// AT-008: stale parent publish 409.
func TestPublishIsCompareAndSwap(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	pc1, pc2 := newClient(t), newClient(t)
	pc1.revision(basic)
	first := f.publish(alice, own.ID, pc1, nil)

	// The second machine starts from the first revision.
	pc2.git("pull", "--quiet", pc1.dir, "main")

	// Both change it. The first machine publishes.
	pc1.revision(map[string]string{"a.md": "from the first machine\n"})
	second := f.publish(alice, own.ID, pc1, &first)

	// The second machine uploads what it built on the old head: refused
	// already there, because the server knows the head.
	pc2.revision(map[string]string{"a.md": "from the second machine\n"})
	if _, err := f.upload(alice, own.ID, pc2, &first); !errors.Is(err, ErrParentMismatch) {
		t.Fatalf("an upload built on a stale head: %v", err)
	}

	// Had it uploaded before the first machine published, its publish is
	// refused: here the commit is staged directly, as that order leaves it.
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	staged, err := f.store.Receive(ctx, key, first.GitCommit, bytes.NewReader(pc2.bundle(first.GitCommit)))
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range map[string]PublishInput{
		"saying the head it was built on":   {ScopeID: own.ID, ExpectedParent: first.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit},
		"saying the head that is there now": {ScopeID: own.ID, ExpectedParent: second.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit},
		"saying there is no head":           {ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit},
		"saying a revision that is not one": {ScopeID: own.ID, ExpectedParent: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit},
	} {
		if _, _, err := f.svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrParentMismatch) {
			t.Fatalf("a stale publish, %s: %v", name, err)
		}
	}
	// The other half of the comparison: a commit that is built on the
	// head, from a client that believes the head is something else. The
	// client's belief is what expectedParent states, and it must be right.
	pc3 := newClient(t)
	pc3.git("pull", "--quiet", pc1.dir, "main")
	pc3.revision(map[string]string{"a.md": "from a third machine\n"})
	onHead, err := f.store.Receive(ctx, key, second.GitCommit, bytes.NewReader(pc3.bundle(second.GitCommit)))
	if err != nil {
		t.Fatal(err)
	}
	for name, parent := range map[string]tenant.ID{"an older revision": first.ID, "no revision": {}, "not a revision": own.ID} {
		in := PublishInput{ScopeID: own.ID, ExpectedParent: parent, ManifestHash: onHead.ManifestHash, GitCommit: onHead.Commit}
		if _, _, err := f.svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrParentMismatch) {
			t.Fatalf("a commit on the head, expecting %s: %v", name, err)
		}
	}
	// Nothing changed: the head is the first machine's revision.
	got := f.revisions(alice, own.ID)
	if len(got) != 2 || got[0].ID != second.ID {
		t.Fatalf("revisions after refused publishes: %d", len(got))
	}
	if head, _ := f.store.Head(ctx, key); head != second.GitCommit {
		t.Fatalf("the repository's head moved to %s", head)
	}

	// The second machine takes the head, puts its change on it and
	// publishes.
	pc2.git("reset", "--quiet", "--hard", first.GitCommit)
	pc2.git("pull", "--quiet", pc1.dir, "main")
	pc2.revision(map[string]string{"a.md": "from the second machine\n"})
	third := f.publish(alice, own.ID, pc2, &second)
	if third.Seq != 3 || third.ParentID != second.ID {
		t.Fatalf("third revision: %+v", third)
	}
}

// Many publications at once on one head: one is accepted.
func TestConcurrentPublishHasOneWinner(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	base := newClient(t)
	base.revision(basic)
	first := f.publish(alice, own.ID, base, nil)

	const n = 6
	inputs := make([]PublishInput, n)
	for i := range inputs {
		c := newClient(t)
		c.git("pull", "--quiet", base.dir, "main")
		c.revision(map[string]string{"a.md": strings.Repeat("x", i+1) + "\n"})
		staged, err := f.upload(alice, own.ID, c, &first)
		if err != nil {
			t.Fatal(err)
		}
		inputs[i] = PublishInput{ScopeID: own.ID, ExpectedParent: first.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	}
	results := make([]error, n)
	revisions := make([]Revision, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range inputs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			revisions[i], _, results[i] = f.svc.Publish(ctx, alice, mutation(inputs[i]), inputs[i])
		}()
	}
	close(start)
	wg.Wait()

	winner := -1
	for i, err := range results {
		switch {
		case err == nil && winner == -1:
			winner = i
		case err == nil:
			t.Fatalf("publications %d and %d were both accepted", winner, i)
		case !errors.Is(err, ErrParentMismatch):
			t.Fatalf("publication %d: %v", i, err)
		}
	}
	if winner == -1 {
		t.Fatal("no publication was accepted")
	}
	got := f.revisions(alice, own.ID)
	if len(got) != 2 || got[0].ID != revisions[winner].ID || got[0].Seq != 2 || got[0].GitCommit != inputs[winner].GitCommit {
		t.Fatalf("revisions: %+v", got)
	}
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	if head, _ := f.store.Head(ctx, key); head != inputs[winner].GitCommit {
		t.Fatalf("the repository's head is %s, the database's is %s", head, inputs[winner].GitCommit)
	}
}

func TestPublishIsIdempotent(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(basic)
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	m := mutation(in)
	first, replayed, err := f.svc.Publish(ctx, alice, m, in)
	if err != nil || replayed {
		t.Fatalf("Publish: %v %v", replayed, err)
	}
	// The same request again is answered with the same revision, although
	// by now it would be refused: the head moved and the commit is gone
	// from staging.
	again, replayed, err := f.svc.Publish(ctx, alice, m, in)
	if err != nil || !replayed {
		t.Fatalf("the same request again: %v %v", replayed, err)
	}
	if again.ID != first.ID || again.Seq != 1 || !bytes.Equal(again.Signature, first.Signature) || !again.CreatedAt.Equal(first.CreatedAt) || !f.svc.Verify(KindUser, again) {
		t.Fatalf("replayed %+v, first %+v", again, first)
	}
	if got := f.revisions(alice, own.ID); len(got) != 1 {
		t.Fatalf("%d revisions", len(got))
	}
	// The same key for another request is refused.
	other := in
	other.ExpectedParent = first.ID
	changed := m
	changed.BodyHash = mutation(other).BodyHash
	if _, _, err := f.svc.Publish(ctx, alice, changed, other); !errors.Is(err, tenant.ErrKeyReused) {
		t.Fatalf("the key for another request: %v", err)
	}
	// The same request without the key is a new request.
	if _, _, err := f.svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrParentMismatch) {
		t.Fatalf("the request under a new key: %v", err)
	}
}

func TestPublishRefuses(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	commit := c.revision(basic)
	staged, err := f.upload(alice, own.ID, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	good := PublishInput{ScopeID: own.ID, ManifestHash: staged.ManifestHash, GitCommit: commit}
	var input *tenant.InputError
	for name, tt := range map[string]struct {
		change func(in *PublishInput)
		check  func(err error) bool
	}{
		"a commit that was not uploaded": {func(in *PublishInput) { in.GitCommit = strings.Repeat("1", 40) }, func(err error) bool { return errors.Is(err, ErrUnknownCommit) }},
		"another manifest hash":          {func(in *PublishInput) { in.ManifestHash = strings.Repeat("0", 64) }, func(err error) bool { return errors.Is(err, ErrManifestMismatch) }},
		"a commit id that is not one":    {func(in *PublishInput) { in.GitCommit = "main" }, func(err error) bool { return errors.As(err, &input) }},
		"a commit id in upper case":      {func(in *PublishInput) { in.GitCommit = strings.ToUpper(commit) }, func(err error) bool { return errors.As(err, &input) }},
		"a manifest hash that is short":  {func(in *PublishInput) { in.ManifestHash = "abcd" }, func(err error) bool { return errors.As(err, &input) }},
		"a scope that is not there":      {func(in *PublishInput) { in.ScopeID = alice.UserID }, func(err error) bool { return errors.Is(err, tenant.ErrNotFound) }},
	} {
		in := good
		tt.change(&in)
		if _, _, err := f.svc.Publish(ctx, alice, mutation(in), in); !tt.check(err) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A commit that waited too long is gone.
	still(f.store).now = fixedClock(staged.ExpiresAt())
	if _, _, err := f.svc.Publish(ctx, alice, mutation(good), good); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("an expired commit: %v", err)
	}
	if got := f.revisions(alice, own.ID); len(got) != 0 {
		t.Fatalf("%d revisions after refused publishes", len(got))
	}
}

// A member's own scope is theirs alone; the shared scope is the owners' and
// admins' to change and everyone's to read.
func TestWhoMayReadAndPublish(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "Acme")
	bob := f.join(org, f.user("bob"), authz.Member)
	carol := f.join(org, f.user("carol"), authz.Admin)
	bobOwn, shared := f.scopes(bob)
	f.scopes(carol)

	bobPC := newClient(t)
	bobPC.revision(basic)
	bobFirst := f.publish(bob, bobOwn.ID, bobPC, nil)

	adminPC := newClient(t)
	adminPC.revision(map[string]string{"shared/AGENTS.md": "# Team rules\n"})
	sharedFirst := f.publish(carol, shared.ID, adminPC, nil)

	// Everyone in the tenant reads the shared scope.
	for name, s := range map[string]tenant.Scope{"member": bob, "admin": carol, "owner": org} {
		if got := f.revisions(s, shared.ID); len(got) != 1 || got[0].ID != sharedFirst.ID {
			t.Fatalf("the shared scope as %s: %+v", name, got)
		}
	}
	// A member does not publish to it.
	memberPC := newClient(t)
	memberPC.git("pull", "--quiet", adminPC.dir, "main")
	memberPC.revision(map[string]string{"shared/AGENTS.md": "# My rules\n"})
	if _, err := f.upload(bob, shared.ID, memberPC, &sharedFirst); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a member uploads to the shared scope: %v", err)
	}
	// Not even what an admin uploaded.
	adminPC.revision(map[string]string{"shared/AGENTS.md": "# Team rules 2\n"})
	staged, err := f.upload(carol, shared.ID, adminPC, &sharedFirst)
	if err != nil {
		t.Fatal(err)
	}
	in := PublishInput{ScopeID: shared.ID, ExpectedParent: sharedFirst.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	if _, _, err := f.svc.Publish(ctx, bob, mutation(in), in); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a member publishes to the shared scope: %v", err)
	}
	// The owner does.
	if _, _, err := f.svc.Publish(ctx, org, mutation(in), in); err != nil {
		t.Fatalf("the owner publishes what the admin uploaded: %v", err)
	}

	// Bob's own scope: nobody else, whatever their role, reads it or
	// writes to it. To them it is not there.
	for name, s := range map[string]tenant.Scope{"admin": carol, "owner": org} {
		if _, _, err := f.svc.ListRevisions(ctx, s, bobOwn.ID, tenant.ID{}, 10); !errors.Is(err, tenant.ErrNotFound) {
			t.Fatalf("%s lists a member's own scope: %v", name, err)
		}
		if _, err := f.upload(s, bobOwn.ID, bobPC, nil); !errors.Is(err, tenant.ErrNotFound) {
			t.Fatalf("%s uploads to a member's own scope: %v", name, err)
		}
		in := PublishInput{ScopeID: bobOwn.ID, ExpectedParent: bobFirst.ID, ManifestHash: bobFirst.ManifestHash, GitCommit: bobFirst.GitCommit}
		if _, _, err := f.svc.Publish(ctx, s, mutation(in), in); !errors.Is(err, tenant.ErrNotFound) {
			t.Fatalf("%s publishes to a member's own scope: %v", name, err)
		}
		list, err := f.svc.ListScopes(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		for _, sc := range list {
			if sc.ID == bobOwn.ID {
				t.Fatalf("%s is shown a member's own scope", name)
			}
		}
		// And not with SQL either: row security hides the rows.
		var n int
		err = tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM config_revisions WHERE scope_id = $1) + (SELECT count(*) FROM config_scopes WHERE id = $1)`, bobOwn.ID).Scan(&n)
		})
		if err != nil || n != 0 {
			t.Fatalf("%s reads %d rows of a member's own scope with SQL: %v", name, n, err)
		}
	}

	// Another tenant: the same person in their personal tenant does not
	// reach the organization's scopes, nor the other way round.
	for name, s := range map[string]tenant.Scope{"bob in his own tenant": f.user("bob"), "someone else": f.user("eve")} {
		for _, id := range []tenant.ID{bobOwn.ID, shared.ID} {
			if _, _, err := f.svc.ListRevisions(ctx, s, id, tenant.ID{}, 10); !errors.Is(err, tenant.ErrNotFound) {
				t.Fatalf("%s lists a scope of another tenant: %v", name, err)
			}
			if _, err := f.upload(s, id, bobPC, nil); !errors.Is(err, tenant.ErrNotFound) {
				t.Fatalf("%s uploads to a scope of another tenant: %v", name, err)
			}
		}
	}
	// A scope in the URL with a tenant one is not a member of.
	stranger := tenant.Scope{TenantID: org.TenantID, UserID: f.user("eve").UserID}
	if _, _, err := f.svc.ListRevisions(ctx, stranger, shared.ID, tenant.ID{}, 10); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a stranger lists the shared scope: %v", err)
	}
	if _, err := f.upload(stranger, shared.ID, bobPC, nil); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a stranger uploads: %v", err)
	}

	// A member who is removed loses their own scope too.
	if err := tenant.RemoveMember(ctx, f.db.App, org, authz.RolePolicy{}, bob.UserID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.ListRevisions(ctx, bob, bobOwn.ID, tenant.ID{}, 10); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a removed member lists their scope: %v", err)
	}
	// An admin who becomes a member no longer publishes to the shared scope.
	if err := tenant.ChangeRole(ctx, f.db.App, org, authz.RolePolicy{}, carol.UserID, authz.Member); err != nil {
		t.Fatal(err)
	}
	if _, shared := f.scopes(carol); shared.CanPublish {
		t.Fatal("a former admin may still publish to the shared scope")
	}
	adminPC.revision(map[string]string{"shared/AGENTS.md": "# Team rules 3\n"})
	head := f.revisions(org, shared.ID)[0]
	if _, err := f.upload(carol, shared.ID, adminPC, &head); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a former admin uploads to the shared scope: %v", err)
	}
}

// 비밀·기기 경로가 든 revision 거부 (AT-008), through the service.
func TestUploadRefusesAndAudits(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	token := fakeToken()
	c := newClient(t)
	commit := c.revision(map[string]string{
		"codex/config.toml": "token = \"" + token + "\"\n",
		"claude/paths.json": "{\"cwd\": \"/Users/alice/secret-project\"}\n",
	})
	_, err := f.upload(alice, own.ID, c, nil)
	var rejection *RejectedError
	if !errors.As(err, &rejection) {
		t.Fatalf("got %v", err)
	}
	var sawSecret, sawPath bool
	for _, v := range rejection.Violations {
		sawSecret = sawSecret || (strings.HasPrefix(v.Rule, "secret.") && v.Path == "codex/config.toml" && v.Line == 1)
		sawPath = sawPath || (v.Rule == "content.device_path" && v.Path == "claude/paths.json" && v.Line == 1)
	}
	if !sawSecret || !sawPath {
		t.Fatalf("violations: %+v", rejection.Violations)
	}
	// The refused commit cannot be published.
	in := PublishInput{ScopeID: own.ID, ManifestHash: c.manifestHash(), GitCommit: commit}
	if _, _, err := f.svc.Publish(ctx, alice, mutation(in), in); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("a refused commit is published: %v", err)
	}
	if got := f.revisions(alice, own.ID); len(got) != 0 {
		t.Fatal("a refused commit became a revision")
	}
	// The refusal is on record: which rules, and nothing of the content.
	audits := f.audits(alice, "config.rejected")
	if len(audits) != 1 || !strings.Contains(audits[0], "content.device_path") || !strings.Contains(audits[0], "secret.") ||
		!strings.Contains(audits[0], tenant.FormatID(own.ID)) {
		t.Fatalf("audit: %v", audits)
	}
	if strings.Contains(audits[0], token) || strings.Contains(audits[0], "secret-project") || strings.Contains(audits[0], "config.toml") {
		t.Fatalf("the audit record repeats content: %v", audits)
	}
	// With the secret and the path taken out it is accepted: a new commit,
	// not one on top of the refused one, whose content would still be in
	// the history.
	c = newClient(t)
	c.revision(map[string]string{
		"codex/config.toml": "token_env = \"CODEX_TOKEN\"\n",
		"claude/paths.json": "{\"cwd\": \"~/project\"}\n",
	})
	if rev := f.publish(alice, own.ID, c, nil); rev.Seq != 1 {
		t.Fatalf("revision %+v", rev)
	}
}

// The line of revisions cannot be bent with SQL, by the application role
// under any scope.
func TestRevisionsAreImmutableInTheDatabase(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(basic)
	first := f.publish(alice, own.ID, c, nil)
	c.revision(map[string]string{"a.md": "2\n"})
	second := f.publish(alice, own.ID, c, &first)

	denied := func(name, sql string, args ...any) {
		t.Helper()
		_, err := f.exec(alice, sql, args...)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Fatalf("%s: %v, want permission denied", name, err)
		}
	}
	denied("change a revision", `UPDATE config_revisions SET git_commit = $1 WHERE id = $2`, strings.Repeat("0", 40), first.ID)
	denied("move a revision", `UPDATE config_revisions SET seq = 9 WHERE id = $1`, second.ID)
	denied("remove a revision", `DELETE FROM config_revisions WHERE id = $1`, second.ID)
	denied("empty the table", `TRUNCATE config_revisions`)
	denied("change a scope", `UPDATE config_scopes SET kind = 'tenant', owner_user_id = NULL WHERE id = $1`, own.ID)
	denied("remove a scope", `DELETE FROM config_scopes WHERE id = $1`, own.ID)
	denied("date a revision", `INSERT INTO config_revisions (tenant_id, scope_id, seq, parent_seq, git_commit, manifest_hash, policy_version, key_id, signature, created_by, created_at)
		VALUES ($1, $2, 3, 2, $3, $4, '1', $5, $6, $7, now() - interval '1 year')`,
		alice.TenantID, own.ID, strings.Repeat("3", 40), make([]byte, 32), f.signer.KeyID(), make([]byte, 64), alice.UserID)

	insert := func(seq int64, parent any, commit string, by tenant.ID) error {
		_, err := f.exec(alice, `INSERT INTO config_revisions (tenant_id, scope_id, seq, parent_seq, git_commit, manifest_hash, policy_version, key_id, signature, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, '1', $7, $8, $9)`,
			alice.TenantID, own.ID, seq, parent, commit, make([]byte, 32), f.signer.KeyID(), make([]byte, 64), by)
		return err
	}
	code := func(err error) string {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return pgErr.Code
		}
		return ""
	}
	fresh := strings.Repeat("4", 40)
	for name, tt := range map[string]struct {
		err  error
		want string
	}{
		"a second revision 2 (a fork)":         {insert(2, 1, fresh, alice.UserID), "23505"},
		"a revision that skips a number":       {insert(4, 3, fresh, alice.UserID), "23503"},
		"a revision that names another parent": {insert(3, 1, fresh, alice.UserID), "23514"},
		"a revision without a parent":          {insert(3, nil, fresh, alice.UserID), "23514"},
		"a revision far ahead, without parent": {insert(7, nil, fresh, alice.UserID), "23514"},
		"a first revision with a parent":       {insert(1, 0, fresh, alice.UserID), "23514"},
		"a revision 0":                         {insert(0, nil, fresh, alice.UserID), "23514"},
		"the commit of another revision":       {insert(3, 2, first.GitCommit, alice.UserID), "23505"},
		"a revision in another's name":         {insert(3, 2, fresh, f.user("bob").UserID), "42501"},
	} {
		if got := code(tt.err); got != tt.want {
			t.Errorf("%s: %v (SQLSTATE %q), want %s", name, tt.err, got, tt.want)
		}
	}
	// What row security allows a member with SQL to do is add the next
	// revision in their own name — unsigned. It does not verify.
	if err := insert(3, 2, fresh, alice.UserID); err != nil {
		t.Fatalf("the next revision by SQL: %v", err)
	}
	got := f.revisions(alice, own.ID)
	if len(got) != 3 || f.svc.Verify(KindUser, got[0]) || !f.svc.Verify(KindUser, got[1]) || !f.svc.Verify(KindUser, got[2]) {
		t.Fatalf("revisions: %d; the forged one verifies: %v", len(got), f.svc.Verify(KindUser, got[0]))
	}
	// Nothing was changed above.
	if got[2].GitCommit != first.GitCommit || got[1].Seq != 2 || got[1].GitCommit != second.GitCommit {
		t.Fatalf("revisions were changed: %+v", got)
	}

	// Another member cannot add to a scope that is not theirs, nor make a
	// scope for someone else, nor a second shared one.
	org := f.org(alice, "Acme")
	bob := f.join(org, f.user("bob"), authz.Member)
	aliceOwn, _ := f.scopes(org)
	_, err := f.exec(bob, `INSERT INTO config_revisions (tenant_id, scope_id, seq, git_commit, manifest_hash, policy_version, key_id, signature, created_by)
		VALUES ($1, $2, 1, $3, $4, '1', $5, $6, $7)`,
		org.TenantID, aliceOwn.ID, fresh, make([]byte, 32), f.signer.KeyID(), make([]byte, 64), bob.UserID)
	if code(err) != "42501" {
		t.Fatalf("a member adds to another's scope: %v", err)
	}
	_, err = f.exec(bob, `INSERT INTO config_scopes (tenant_id, kind, owner_user_id) VALUES ($1, 'user', $2)`, org.TenantID, f.user("eve").UserID)
	if code(err) != "42501" {
		t.Fatalf("a member makes a scope for someone else: %v", err)
	}
	_, err = f.exec(bob, `INSERT INTO config_scopes (tenant_id, kind) VALUES ($1, 'tenant')`, org.TenantID)
	if code(err) != "23505" {
		t.Fatalf("a second shared scope: %v", err)
	}
}

// The database decides the head. A repository whose branch disagrees is put
// right by the next publication, which never reads the branch.
func TestTheRepositoryFollowsTheDatabase(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	c := newClient(t)
	c.revision(basic)
	first := f.publish(alice, own.ID, c, nil)

	// A publication that stopped after its objects went in and before its
	// row was written leaves objects nobody refers to. The same commit is
	// then published as usual.
	c.revision(map[string]string{"a.md": "2\n"})
	staged, err := f.upload(alice, own.ID, c, &first)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Promote(ctx, key, staged); err != nil {
		t.Fatal(err)
	}
	// And the branch is wrong: it says the new commit although the
	// database does not have it.
	if err := f.store.SetHead(ctx, key, staged.Commit); err != nil {
		t.Fatal(err)
	}
	in := PublishInput{ScopeID: own.ID, ExpectedParent: first.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
	second, _, err := f.svc.Publish(ctx, alice, mutation(in), in)
	if err != nil {
		t.Fatalf("publish after an interrupted one: %v", err)
	}

	// The branch is lost altogether; the next publication restores it.
	if err := f.store.SetHead(ctx, key, ""); err != nil {
		t.Fatal(err)
	}
	c.revision(map[string]string{"a.md": "3\n"})
	third := f.publish(alice, own.ID, c, &second)
	if head, err := f.store.Head(ctx, key); err != nil || head != third.GitCommit {
		t.Fatalf("head = %q, %v", head, err)
	}
	// The history in the repository is the line in the database.
	out, err := f.store.git.run(ctx, view{gitDir: f.store.repoDir(key)}, nil, "rev-list", "refs/heads/main")
	if err != nil {
		t.Fatal(err)
	}
	want := third.GitCommit + "\n" + second.GitCommit + "\n" + first.GitCommit + "\n"
	if string(out) != want {
		t.Fatalf("history:\n%swant:\n%s", out, want)
	}
}

func TestListRevisionsPages(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, shared := f.scopes(alice)
	c := newClient(t)
	var all []Revision
	var parent *Revision
	for i := 0; i < 5; i++ {
		c.revision(map[string]string{"a.md": strings.Repeat("x", i+1) + "\n"})
		rev := f.publish(alice, own.ID, c, parent)
		all = append(all, rev)
		parent = &rev
	}
	var got []Revision
	after := tenant.ID{}
	for page := 0; ; page++ {
		items, next, err := f.svc.ListRevisions(ctx, alice, own.ID, after, 2)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, items...)
		if next == (tenant.ID{}) {
			if page != 2 || len(items) != 1 {
				t.Fatalf("last page %d has %d items", page, len(items))
			}
			break
		}
		if len(items) != 2 || next != items[1].ID {
			t.Fatalf("page %d: %d items", page, len(items))
		}
		after = next
	}
	if len(got) != 5 {
		t.Fatalf("%d revisions", len(got))
	}
	for i, r := range got {
		if r.ID != all[4-i].ID {
			t.Fatalf("position %d is revision %d", i, r.Seq)
		}
	}
	// A cursor from another scope lists nothing rather than everything.
	if items, _, err := f.svc.ListRevisions(ctx, alice, shared.ID, all[2].ID, 10); err != nil || len(items) != 0 {
		t.Fatalf("a cursor of another scope: %d items, %v", len(items), err)
	}
	if items, _, err := f.svc.ListRevisions(ctx, alice, own.ID, shared.ID, 10); err != nil || len(items) != 0 {
		t.Fatalf("a cursor that is not a revision: %d items, %v", len(items), err)
	}
	var input *tenant.InputError
	for _, limit := range []int{0, -1, tenant.MaxPageSize + 1} {
		if _, _, err := f.svc.ListRevisions(ctx, alice, own.ID, tenant.ID{}, limit); !errors.As(err, &input) {
			t.Fatalf("limit %d: %v", limit, err)
		}
	}
}
