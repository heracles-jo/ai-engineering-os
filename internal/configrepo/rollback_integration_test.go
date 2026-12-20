//go:build integration

package configrepo

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func rollbackMutation(in RollbackInput) tenant.Mutation {
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	return tenant.Mutation{
		Key: hex.EncodeToString(raw), Method: "POST", Path: "/v1/config/scopes/" + tenant.FormatID(in.ScopeID) + "/rollback",
		BodyHash: sha256.Sum256([]byte(tenant.FormatID(in.ExpectedParent) + tenant.FormatID(in.TargetID) + fmt.Sprint(in.TargetSeq))),
	}
}

// three publishes three revisions to a scope: the basic files, then one
// changed and one added, then one removed.
func (f *fixture) three(s tenant.Scope, scopeID tenant.ID, c *client) (first, second, third Revision) {
	f.t.Helper()
	c.revision(basic)
	first = f.publish(s, scopeID, c, nil)
	c.revision(map[string]string{
		"claude/settings.json": "{\n  \"theme\": \"light\"\n}\n",
		"shared/notes.md":      "# Notes\n",
		"codex/config.toml":    "model = \"x\"\n",
	})
	second = f.publish(s, scopeID, c, &first)
	c.revision(map[string]string{
		"claude/settings.json": "{\n  \"theme\": \"light\"\n}\n",
		"codex/config.toml":    "model = \"x\"\n",
	})
	third = f.publish(s, scopeID, c, &second)
	return first, second, third
}

// staged returns the names of what waits in the staging of a scope.
func (f *fixture) staged(s tenant.Scope, scopeID tenant.ID) []string {
	f.t.Helper()
	entries, err := os.ReadDir(f.store.stagingDir(RepoKey{TenantID: s.TenantID, ScopeID: scopeID}))
	if err != nil && !os.IsNotExist(err) {
		f.t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// same reports whether two revisions are one, read twice.
func same(a, b Revision) bool {
	return a.ID == b.ID && a.TenantID == b.TenantID && a.ScopeID == b.ScopeID && a.Seq == b.Seq && a.ParentID == b.ParentID &&
		a.GitCommit == b.GitCommit && a.ManifestHash == b.ManifestHash && a.PolicyVersion == b.PolicyVersion && a.KeyID == b.KeyID &&
		bytes.Equal(a.Signature, b.Signature) && a.CreatedBy == b.CreatedBy && a.CreatedAt.Equal(b.CreatedAt) && a.RestoresSeq == b.RestoresSeq
}

// ADR-017: a rollback makes what an earlier revision holds the next
// revision. It is signed and recorded like any other, says which revision
// it restores, and removes nothing.
func TestRollbackMakesTheNextRevision(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	first, second, third := f.three(alice, own.ID, c)

	in := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: first.ID}
	rev, replayed, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
	if err != nil || replayed {
		t.Fatalf("Rollback: replayed=%v err=%v (%+v)", replayed, err, violationsOf(err))
	}
	if rev.Seq != 4 || rev.ParentID != third.ID || rev.RestoresSeq != 1 || rev.ManifestHash != first.ManifestHash ||
		rev.PolicyVersion != PolicyVersion || rev.CreatedBy != alice.UserID || rev.TenantID != alice.TenantID || rev.ScopeID != own.ID {
		t.Fatalf("the revision: %+v", rev)
	}
	if rev.GitCommit == first.GitCommit || rev.ID == first.ID || !f.svc.Verify(KindUser, rev) || f.svc.Verify(KindTenant, rev) {
		t.Fatalf("the revision is not a new one of this scope, signed: %+v", rev)
	}
	// The line is as it was, with one more.
	got := f.revisions(alice, own.ID)
	if len(got) != 4 || !same(got[0], rev) || !same(got[1], third) || !same(got[2], second) || !same(got[3], first) {
		t.Fatalf("revisions: %+v", got)
	}
	if head, _ := f.scopes(alice); head.Head == nil || !same(*head.Head, rev) {
		t.Fatalf("the head: %+v", head.Head)
	}
	// The repository follows, and nothing waits.
	key := RepoKey{TenantID: alice.TenantID, ScopeID: own.ID}
	if head, err := f.store.Head(ctx, key); err != nil || head != rev.GitCommit {
		t.Fatalf("the repository's branch: %q, %v", head, err)
	}
	if left := f.staged(alice, own.ID); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
	// What a Worker would be sent is the files of the first revision.
	worker := f.worker(alice, "laptop")
	pack, err := f.svc.WorkerPack(ctx, worker, own.ID, rev.GitCommit)
	if err != nil {
		t.Fatal(err)
	}
	has := unpack(t, pack)
	for _, object := range []string{
		rev.GitCommit, c.git("rev-parse", first.GitCommit+"^{tree}"),
		c.git("rev-parse", first.GitCommit+":shared/notes.md"), c.git("rev-parse", first.GitCommit+":"+ManifestPath),
	} {
		if !has(object) {
			t.Errorf("the pack lacks %s", object)
		}
	}
	if has(c.git("rev-parse", third.GitCommit+":codex/config.toml")) || has(third.GitCommit) {
		t.Error("the pack holds what the restored revision does not")
	}
	// One record for a revision: three were published, one rolled back.
	if n := len(f.audits(alice, "config.published")); n != 3 {
		t.Fatalf("%d publications audited", n)
	}
	want := fmt.Sprintf("config_scope:%s seq:4 commit:%s manifest:%s restores_seq:1", tenant.FormatID(own.ID), rev.GitCommit, rev.ManifestHash)
	if audits := f.audits(alice, "config.rolled_back"); !reflect.DeepEqual(audits, []string{want}) {
		t.Fatalf("audits: %q\nwant    %q", audits, want)
	}

	// Named by its number, and on the new head: forward again.
	in = RollbackInput{ScopeID: own.ID, ExpectedParent: rev.ID, TargetSeq: 3}
	again, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
	if err != nil || again.Seq != 5 || again.ParentID != rev.ID || again.RestoresSeq != 3 || again.ManifestHash != third.ManifestHash {
		t.Fatalf("a rollback by number: %+v, %v", again, err)
	}
	// A revision a rollback made can be restored like any other.
	in = RollbackInput{ScopeID: own.ID, ExpectedParent: again.ID, TargetID: rev.ID}
	back, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
	if err != nil || back.Seq != 6 || back.RestoresSeq != 4 || back.ManifestHash != first.ManifestHash {
		t.Fatalf("a rollback to a rollback: %+v, %v", back, err)
	}
}

// ADR-017, decisions 1 and 2: on the head the caller saw only, to a
// revision of the scope only, and only when something changes.
func TestRollbackRefuses(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "Acme")
	own, shared := f.scopes(org)
	c := newClient(t)
	first, second, third := f.three(org, own.ID, c)
	sc := newClient(t)
	sc.revision(map[string]string{"shared.md": "s\n"})
	sharedFirst := f.publish(org, shared.ID, sc, nil)
	sc.revision(map[string]string{"shared.md": "s2\n"})
	sharedSecond := f.publish(org, shared.ID, sc, &sharedFirst)
	// A fourth revision with the files of the first.
	c.revision(basic)
	fourth := f.publish(org, own.ID, c, &third)
	var unknown tenant.ID
	if _, err := rand.Read(unknown[:]); err != nil {
		t.Fatal(err)
	}

	var input *tenant.InputError
	is := func(target error) func(error) bool {
		return func(err error) bool { return errors.Is(err, target) }
	}
	for name, tt := range map[string]struct {
		in   RollbackInput
		want func(error) bool
	}{
		"a head that is not the head":    {RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: second.ID}, is(ErrParentMismatch)},
		"no head named":                  {RollbackInput{ScopeID: own.ID, TargetID: second.ID}, is(ErrParentMismatch)},
		"a stale head, unknown revision": {RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: unknown}, is(ErrParentMismatch)},
		"a revision nobody has":          {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetID: unknown}, is(ErrUnknownRevision)},
		"a number nobody has":            {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetSeq: 5}, is(ErrUnknownRevision)},
		"a revision of another scope":    {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetID: sharedFirst.ID}, is(ErrUnknownRevision)},
		"the other scope, its own head":  {RollbackInput{ScopeID: shared.ID, ExpectedParent: sharedSecond.ID, TargetID: first.ID}, is(ErrUnknownRevision)},
		"the head itself":                {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetID: fourth.ID}, is(ErrNothingToRestore)},
		"the head itself, by number":     {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetSeq: 4}, is(ErrNothingToRestore)},
		"a revision with the same files": {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID, TargetID: first.ID}, is(ErrNothingToRestore)},
		"no revision named":              {RollbackInput{ScopeID: own.ID, ExpectedParent: fourth.ID}, func(err error) bool { return errors.As(err, &input) }},
		"a scope nobody has":             {RollbackInput{ScopeID: unknown, ExpectedParent: fourth.ID, TargetID: first.ID}, is(tenant.ErrNotFound)},
	} {
		rev, replayed, err := f.svc.Rollback(ctx, org, rollbackMutation(tt.in), tt.in)
		if !tt.want(err) || replayed || rev.Seq != 0 {
			t.Errorf("%s: %+v, replayed=%v, %v", name, rev, replayed, err)
		}
	}
	// A scope without a revision has nothing to restore.
	bob := f.user("bob")
	bobOwn, _ := f.scopes(bob)
	in := RollbackInput{ScopeID: bobOwn.ID, TargetSeq: 1}
	if _, _, err := f.svc.Rollback(ctx, bob, rollbackMutation(in), in); !errors.Is(err, ErrUnknownRevision) {
		t.Errorf("a scope without revisions: %v", err)
	}
	// Nothing was made, recorded or left waiting.
	if got := f.revisions(org, own.ID); len(got) != 4 {
		t.Fatalf("%d revisions of the own scope", len(got))
	}
	if got := f.revisions(org, shared.ID); len(got) != 2 {
		t.Fatalf("%d revisions of the shared scope", len(got))
	}
	if audits := f.audits(org, "config.rolled_back"); len(audits) != 0 {
		t.Fatalf("audits: %q", audits)
	}
	if left := append(f.staged(org, own.ID), f.staged(org, shared.ID)...); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
}

// ADR-017, decision 2: the same request again is answered as it was,
// although by now it would be refused: the head is the revision it made.
func TestRollbackIsIdempotent(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	first, second, third := f.three(alice, own.ID, c)

	in := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: first.ID}
	m := rollbackMutation(in)
	rev, replayed, err := f.svc.Rollback(ctx, alice, m, in)
	if err != nil || replayed {
		t.Fatalf("Rollback: %v %v", replayed, err)
	}
	again, replayed, err := f.svc.Rollback(ctx, alice, m, in)
	if err != nil || !replayed {
		t.Fatalf("the same request again: %v %v", replayed, err)
	}
	if !same(again, rev) || again.Seq != 4 || again.RestoresSeq != 1 || !f.svc.Verify(KindUser, again) {
		t.Fatalf("replayed %+v, first %+v", again, rev)
	}
	if got := f.revisions(alice, own.ID); len(got) != 4 {
		t.Fatalf("%d revisions", len(got))
	}
	if audits := f.audits(alice, "config.rolled_back"); len(audits) != 1 {
		t.Fatalf("audits: %q", audits)
	}
	// The same key for another request is refused.
	other := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: second.ID}
	changed := m
	changed.BodyHash = rollbackMutation(other).BodyHash
	if _, _, err := f.svc.Rollback(ctx, alice, changed, other); !errors.Is(err, tenant.ErrKeyReused) {
		t.Fatalf("the key for another request: %v", err)
	}
	// The same request under a new key is a new request, and a late one.
	if _, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in); !errors.Is(err, ErrParentMismatch) {
		t.Fatalf("the request under a new key: %v", err)
	}
	// A request that was refused is not remembered.
	late := RollbackInput{ScopeID: own.ID, ExpectedParent: rev.ID, TargetSeq: 4}
	if _, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(late), late); !errors.Is(err, ErrNothingToRestore) {
		t.Fatalf("the head itself: %v", err)
	}
	if left := f.staged(alice, own.ID); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
	// A key that is not one is refused, and what was made for it is not kept.
	bad := RollbackInput{ScopeID: own.ID, ExpectedParent: rev.ID, TargetID: second.ID}
	short := rollbackMutation(bad)
	short.Key = "short"
	var input *tenant.InputError
	if _, _, err := f.svc.Rollback(ctx, alice, short, bad); !errors.As(err, &input) {
		t.Fatalf("a key that is too short: %v", err)
	}
	if left := f.staged(alice, own.ID); len(left) != 0 {
		t.Fatalf("staging holds %v after a refused request", left)
	}
	if got := f.revisions(alice, own.ID); len(got) != 4 {
		t.Fatalf("%d revisions", len(got))
	}
}

// ADR-017, decision 4 (the user's decision D23): whoever may publish to a
// scope may roll it back, and nobody else.
func TestWhoMayRollBack(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "Acme")
	bob := f.join(org, f.user("bob"), authz.Member)
	carol := f.join(org, f.user("carol"), authz.Admin)
	eve := f.user("eve")
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)

	sc := newClient(t)
	sharedFirst, _, sharedThird := f.three(org, shared.ID, sc)
	bc := newClient(t)
	bobFirst, _, bobThird := f.three(bob, bobOwn.ID, bc)

	try := func(who tenant.Scope, scopeID tenant.ID, head, target Revision) (Revision, error) {
		in := RollbackInput{ScopeID: scopeID, ExpectedParent: head.ID, TargetID: target.ID}
		rev, _, err := f.svc.Rollback(ctx, who, rollbackMutation(in), in)
		return rev, err
	}
	// The shared scope: not a member, who reads it.
	if _, err := try(bob, shared.ID, sharedThird, sharedFirst); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("a member rolls the shared scope back: %v", err)
	}
	// A member's own scope: nobody but the member, whatever their role.
	for name, who := range map[string]tenant.Scope{"the owner of the organization": org, "an admin": carol} {
		if _, err := try(who, bobOwn.ID, bobThird, bobFirst); !errors.Is(err, tenant.ErrNotFound) {
			t.Errorf("%s rolls a member's own scope back: %v", name, err)
		}
	}
	// Somebody of another tenant reaches neither.
	for name, scopeID := range map[string]tenant.ID{"the shared scope": shared.ID, "a member's scope": bobOwn.ID} {
		if _, err := try(eve, scopeID, sharedThird, sharedFirst); !errors.Is(err, tenant.ErrNotFound) {
			t.Errorf("a stranger rolls %s back: %v", name, err)
		}
	}
	// A role that does not allow publishing does not allow this.
	readOnly, err := NewService(f.db.App, noPublish{}, f.store, f.signer, nil)
	if err != nil {
		t.Fatal(err)
	}
	in := RollbackInput{ScopeID: bobOwn.ID, ExpectedParent: bobThird.ID, TargetID: bobFirst.ID}
	if _, _, err := readOnly.Rollback(ctx, bob, rollbackMutation(in), in); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("under a policy without publishing: %v", err)
	}
	if n := len(f.revisions(org, shared.ID)) + len(f.revisions(bob, bobOwn.ID)); n != 6 {
		t.Fatalf("%d revisions after the refusals, want 6", n)
	}
	if left := append(f.staged(org, shared.ID), f.staged(org, bobOwn.ID)...); len(left) != 0 {
		t.Fatalf("staging holds %v: a refused caller had the server make a commit", left)
	}

	// Who may: an admin for the shared scope, the member for their own.
	rev, err := try(carol, shared.ID, sharedThird, sharedFirst)
	if err != nil || rev.Seq != 4 || rev.CreatedBy != carol.UserID || rev.RestoresSeq != 1 || !f.svc.Verify(KindTenant, rev) {
		t.Fatalf("an admin rolls the shared scope back: %+v, %v", rev, err)
	}
	rev, err = try(bob, bobOwn.ID, bobThird, bobFirst)
	if err != nil || rev.Seq != 4 || rev.CreatedBy != bob.UserID || !f.svc.Verify(KindUser, rev) {
		t.Fatalf("a member rolls their own scope back: %+v, %v", rev, err)
	}
	// Each is recorded once, for its scope.
	for who, scopeID := range map[tenant.Scope]tenant.ID{carol: shared.ID, bob: bobOwn.ID} {
		n := 0
		for _, target := range f.audits(who, "config.rolled_back") {
			if strings.HasPrefix(target, "config_scope:"+tenant.FormatID(scopeID)+" seq:4 ") && strings.HasSuffix(target, " restores_seq:1") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d records of the rollback of scope %s", n, tenant.FormatID(scopeID))
		}
	}
}

// noPublish reads and publishes nowhere.
type noPublish struct{}

func (noPublish) Allow(role string, action authz.Action) bool {
	return action == authz.ConfigRead
}

// ADR-017, decision 3 (the user's decision D24): what the rules of now
// refuse is not restored, whoever asks, and that it was refused is audited.
func TestRollbackChecksByTheRulesOfNow(t *testing.T) {
	f := setup(t)
	scan := &laterScanner{}
	f.store.scanner = scan
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	c.revision(map[string]string{"a.md": "one\nthe " + laterMarker + " project\n", "b.md": "b\n"})
	first := f.publish(alice, own.ID, c, nil)
	c.revision(map[string]string{"b.md": "b\n"})
	second := f.publish(alice, own.ID, c, &first)
	c.revision(map[string]string{"b.md": "b\nmore\n"})
	third := f.publish(alice, own.ID, c, &second)

	scan.strict.Store(true)
	in := RollbackInput{ScopeID: own.ID, ExpectedParent: third.ID, TargetID: first.ID}
	m := rollbackMutation(in)
	_, _, err := f.svc.Rollback(ctx, alice, m, in)
	if got := violationsOf(err); len(got) != 1 || got[0] != (Violation{Rule: "secret.later-rule", Path: "a.md", Line: 2}) {
		t.Fatalf("a revision today's rules refuse: %v, violations %+v", err, got)
	}
	// The same from a Worker.
	worker := f.worker(alice, "laptop")
	_, err = f.svc.WorkerRollback(ctx, worker, own.ID, third.ID, 1)
	if got := violationsOf(err); len(got) != 1 || got[0].Rule != "secret.later-rule" {
		t.Fatalf("the same from a Worker: %v", err)
	}
	if got := f.revisions(alice, own.ID); len(got) != 3 {
		t.Fatalf("%d revisions", len(got))
	}
	if left := f.staged(alice, own.ID); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
	// Audited by rule, without a path or a line.
	audits := f.audits(alice, "config.rejected")
	want := "config_scope:" + tenant.FormatID(own.ID) + " rules:secret.later-rule"
	if !reflect.DeepEqual(audits, []string{want, want}) {
		t.Fatalf("audits: %q", audits)
	}
	// A refusal is not remembered under the key: once the rule is gone
	// the same request restores.
	scan.strict.Store(false)
	rev, replayed, err := f.svc.Rollback(ctx, alice, m, in)
	if err != nil || replayed || rev.Seq != 4 || rev.RestoresSeq != 1 {
		t.Fatalf("the same request under rules that allow it: %+v, %v, %v", rev, replayed, err)
	}
}

// Two rollbacks of one head, and a rollback against a publication: one of
// the three makes the next revision and the others are told the head moved.
func TestConcurrentRollbacksHaveOneWinner(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	first, second, third := f.three(alice, own.ID, c)

	head := third
	for round := range 3 {
		c.revision(map[string]string{"round.md": fmt.Sprint(round, "\n")})
		staged, err := f.upload(alice, own.ID, c, &head)
		if err != nil {
			t.Fatal(err)
		}
		pub := PublishInput{ScopeID: own.ID, ExpectedParent: head.ID, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit}
		attempts := []func() (Revision, error){
			func() (Revision, error) {
				in := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetID: first.ID}
				rev, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
				return rev, err
			},
			func() (Revision, error) {
				in := RollbackInput{ScopeID: own.ID, ExpectedParent: head.ID, TargetSeq: second.Seq}
				rev, _, err := f.svc.Rollback(ctx, alice, rollbackMutation(in), in)
				return rev, err
			},
			func() (Revision, error) {
				rev, _, err := f.svc.Publish(ctx, alice, mutation(pub), pub)
				return rev, err
			},
		}
		revs, errs := make([]Revision, len(attempts)), make([]error, len(attempts))
		var wg sync.WaitGroup
		for i, attempt := range attempts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				revs[i], errs[i] = attempt()
			}()
		}
		wg.Wait()
		won := -1
		for i, err := range errs {
			switch {
			case err == nil && won < 0:
				won = i
			case err == nil:
				t.Fatalf("round %d: two of the three made revision %d", round, revs[i].Seq)
			case !errors.Is(err, ErrParentMismatch):
				t.Fatalf("round %d, attempt %d: %v", round, i, err)
			}
		}
		if won < 0 {
			t.Fatalf("round %d: nobody won: %v", round, errs)
		}
		got := f.revisions(alice, own.ID)
		if len(got) != 4+round || got[0].ID != revs[won].ID || got[0].ParentID != head.ID {
			t.Fatalf("round %d: %d revisions, head %+v", round, len(got), got[0])
		}
		head = got[0]
		// The client follows the head, so that its next commit is built on it.
		f.follow(c, alice, own.ID, head)
	}
}

// follow makes the client's branch the commit of a revision, as a client
// that fetched the head would have it.
func (f *fixture) follow(c *client, s tenant.Scope, scopeID tenant.ID, head Revision) {
	f.t.Helper()
	repo := f.store.repoDir(RepoKey{TenantID: s.TenantID, ScopeID: scopeID})
	c.git("fetch", "--quiet", repo, "main")
	c.git("reset", "--quiet", "--hard", head.GitCommit)
}

// ADR-017, decisions 4 and 8: a Worker rolls back its owner's own scope and
// no other, the revision names the Worker, and the database takes that name
// only with the Worker's certificate.
func TestAWorkerRollsBackItsOwnersOwnScope(t *testing.T) {
	f := setup(t)
	alice, bobHome := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bob := f.join(org, bobHome, authz.Member)
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	worker, aliceWorker := f.worker(bob, "bob's laptop"), f.worker(org, "alice's laptop")
	id := tenant.FormatID(worker.WorkerID)

	bc := newClient(t)
	first, _, third := f.three(bob, bobOwn.ID, bc)
	sc := newClient(t)
	_, _, sharedThird := f.three(org, shared.ID, sc)

	// The history as a Worker reads it: its owner's, and the shared one.
	list, next, err := f.svc.WorkerRevisions(ctx, worker, bobOwn.ID, tenant.ID{}, 2)
	if err != nil || len(list) != 2 || list[0].ID != third.ID || next == (tenant.ID{}) {
		t.Fatalf("the newest two: %+v, next %v, %v", list, next, err)
	}
	list, next, err = f.svc.WorkerRevisions(ctx, worker, bobOwn.ID, next, 2)
	if err != nil || len(list) != 1 || list[0].ID != first.ID || next != (tenant.ID{}) {
		t.Fatalf("the rest: %+v, next %v, %v", list, next, err)
	}
	if list, _, err := f.svc.WorkerRevisions(ctx, worker, shared.ID, tenant.ID{}, 10); err != nil || len(list) != 3 {
		t.Fatalf("the shared scope's: %d, %v", len(list), err)
	}
	if _, _, err := f.svc.WorkerRevisions(ctx, aliceWorker, bobOwn.ID, tenant.ID{}, 10); !errors.Is(err, tenant.ErrNotFound) {
		t.Fatalf("another member's Worker reads a member's history: %v", err)
	}
	if _, _, err := f.svc.WorkerRevisions(ctx, worker, tenant.ID{}, tenant.ID{}, 10); !errors.Is(err, tenant.ErrNotFound) {
		t.Fatalf("no scope named: %v", err)
	}

	// Where a Worker does not roll back.
	var input *tenant.InputError
	is := func(target error) func(error) bool {
		return func(err error) bool { return errors.Is(err, target) }
	}
	forged := func(change func(*WorkerPeer)) WorkerPeer {
		p := worker
		change(&p)
		return p
	}
	for name, tt := range map[string]struct {
		p     WorkerPeer
		scope tenant.ID
		head  tenant.ID
		seq   int64
		want  func(error) bool
	}{
		"the shared scope, a member's Worker":    {worker, shared.ID, sharedThird.ID, 1, is(authz.ErrForbidden)},
		"the shared scope, the owner's Worker":   {aliceWorker, shared.ID, sharedThird.ID, 1, is(authz.ErrForbidden)},
		"another member's scope":                 {aliceWorker, bobOwn.ID, third.ID, 1, is(tenant.ErrNotFound)},
		"a head that is not the head":            {worker, bobOwn.ID, first.ID, 2, is(ErrParentMismatch)},
		"a number nobody has":                    {worker, bobOwn.ID, third.ID, 9, is(ErrUnknownRevision)},
		"the head itself":                        {worker, bobOwn.ID, third.ID, 3, is(ErrNothingToRestore)},
		"no number":                              {worker, bobOwn.ID, third.ID, 0, func(err error) bool { return errors.As(err, &input) }},
		"a certificate that is not the Worker's": {forged(func(p *WorkerPeer) { p.Fingerprint = aliceWorker.Fingerprint }), bobOwn.ID, third.ID, 1, denied},
		"no certificate":                         {forged(func(p *WorkerPeer) { p.Fingerprint = [32]byte{} }), bobOwn.ID, third.ID, 1, denied},
		"a Worker nobody has":                    {forged(func(p *WorkerPeer) { p.WorkerID = tenant.ID{9} }), bobOwn.ID, third.ID, 1, func(err error) bool { return err != nil }},
	} {
		if rev, err := f.svc.WorkerRollback(ctx, tt.p, tt.scope, tt.head, tt.seq); !tt.want(err) || rev.Seq != 0 {
			t.Errorf("%s: %+v, %v", name, rev, err)
		}
	}
	if n := len(f.revisions(bob, bobOwn.ID)) + len(f.revisions(org, shared.ID)); n != 6 {
		t.Fatalf("%d revisions after the refusals, want 6", n)
	}
	if left := append(f.staged(org, bobOwn.ID), f.staged(org, shared.ID)...); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}

	// Its owner's own scope.
	rev, err := f.svc.WorkerRollback(ctx, worker, bobOwn.ID, third.ID, 1)
	if err != nil || rev.Seq != 4 || rev.ParentID != third.ID || rev.RestoresSeq != 1 || rev.ManifestHash != first.ManifestHash ||
		rev.CreatedBy != bob.UserID || !f.svc.Verify(KindUser, rev) {
		t.Fatalf("a Worker's rollback: %+v, %v (%+v)", rev, err, violationsOf(err))
	}
	// In its owner's name, with the Worker named: in the record and in the row.
	audits := f.audits(bob, "config.rolled_back")
	if len(audits) != 1 || !strings.HasSuffix(audits[0], " restores_seq:1 worker:"+id) || !strings.Contains(audits[0], "commit:"+rev.GitCommit) {
		t.Fatalf("audits: %q", audits)
	}
	if got := f.publishers(bobOwn.ID); !reflect.DeepEqual(got, []string{"", "", "", id}) {
		t.Fatalf("the rows name %q", got)
	}
	// With a certificate that was revoked since, nothing.
	f.revoke(worker.Fingerprint)
	if rev, err := f.svc.WorkerRollback(ctx, worker, bobOwn.ID, rev.ID, 2); !denied(err) || rev.Seq != 0 {
		t.Fatalf("with a revoked certificate: %+v, %v", rev, err)
	}
	if got := f.revisions(bob, bobOwn.ID); len(got) != 4 {
		t.Fatalf("%d revisions", len(got))
	}
	if left := f.staged(org, bobOwn.ID); len(left) != 0 {
		t.Fatalf("staging holds %v", left)
	}
}

// Migration 00009: what a revision says it restores is an earlier revision
// of the same scope, and is written once.
func TestWhatARevisionRestoresInTheDatabase(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	c := newClient(t)
	first, second, _ := f.three(alice, own.ID, c)

	insert := func(seq int64, restores any) error {
		_, err := f.exec(alice, `INSERT INTO config_revisions (tenant_id, scope_id, seq, parent_seq, git_commit, manifest_hash, policy_version, key_id, signature, created_by, restores_seq)
			VALUES ($1, $2, $3, $4, $5, $6, '1', $7, $8, $9, $10)`,
			alice.TenantID, own.ID, seq, seq-1, strings.Repeat("5", 40), make([]byte, 32), f.signer.KeyID(), make([]byte, 64), alice.UserID, restores)
		return err
	}
	code := func(err error) string {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return pgErr.Code
		}
		return ""
	}
	for name, tt := range map[string]struct {
		err  error
		want string
	}{
		"itself":                   {insert(4, 4), "23514"},
		"a later revision":         {insert(4, 5), "23514"},
		"revision 0":               {insert(4, 0), "23503"},
		"a number below the first": {insert(4, -1), "23503"},
	} {
		if got := code(tt.err); got != tt.want {
			t.Errorf("a revision that restores %s: %v (SQLSTATE %q), want %s", name, tt.err, got, tt.want)
		}
	}
	// What was written stays.
	for name, sql := range map[string]string{
		"change what a revision restores": `UPDATE config_revisions SET restores_seq = 1 WHERE id = $1`,
		"clear what a revision restores":  `UPDATE config_revisions SET restores_seq = NULL WHERE id = $1`,
	} {
		if _, err := f.exec(alice, sql, second.ID); code(err) != "42501" {
			t.Errorf("%s: %v, want permission denied", name, err)
		}
	}
	// What row security allows a member with SQL to do is, as before, add
	// the next revision in their own name, unsigned: now also one that
	// says it restores an earlier one. It does not verify.
	if err := insert(4, 1); err != nil {
		t.Fatalf("a revision that restores an earlier one, by SQL: %v", err)
	}
	got := f.revisions(alice, own.ID)
	if len(got) != 4 || got[0].RestoresSeq != 1 || got[3].ID != first.ID || got[3].RestoresSeq != 0 || f.svc.Verify(KindUser, got[0]) {
		t.Fatalf("revisions: %+v", got)
	}
}
