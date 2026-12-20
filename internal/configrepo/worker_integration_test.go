//go:build integration

package configrepo

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var workerTables = []string{"workers", "worker_certificates"}

// worker makes an enrolled Worker of owner with one certificate, as
// enrollment leaves it, and returns it as the gateway would name it.
func (f *fixture) worker(owner tenant.Scope, name string) WorkerPeer {
	f.t.Helper()
	p := WorkerPeer{TenantID: owner.TenantID, OwnerUserID: owner.UserID}
	f.asOwner(workerTables, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO workers (tenant_id, owner_user_id, name) VALUES ($1, $2, $3) RETURNING id`,
			owner.TenantID, owner.UserID, name).Scan(&p.WorkerID); err != nil {
			return err
		}
		return nil
	})
	p.Fingerprint = f.certificate(p)
	return p
}

// certificate records one more certificate of the Worker and returns its
// fingerprint.
func (f *fixture) certificate(p WorkerPeer) (fingerprint [32]byte) {
	f.t.Helper()
	random := func(n int) []byte {
		raw := make([]byte, n)
		if _, err := rand.Read(raw); err != nil {
			f.t.Fatal(err)
		}
		return raw
	}
	copy(fingerprint[:], random(32))
	f.asOwner(workerTables, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO worker_certificates (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
			 VALUES ($1, $2, $3, $4, $5, $6, now() - interval '1 hour', now() + interval '1 day')`,
			fingerprint[:], p.TenantID, p.WorkerID, random(16), random(32), random(32))
		return err
	})
	return fingerprint
}

func (f *fixture) revoke(fingerprint [32]byte) {
	f.t.Helper()
	f.asOwner(workerTables, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE worker_certificates SET revoked_at = now() WHERE fingerprint = $1`, fingerprint[:])
		return err
	})
}

// states returns what the Workers said, as s sees it.
func (f *fixture) states(s tenant.Scope, workers ...WorkerPeer) map[tenant.ID][]WorkerState {
	f.t.Helper()
	ids := make([]tenant.ID, len(workers))
	for i, w := range workers {
		ids[i] = w.WorkerID
	}
	out, err := f.svc.WorkerStates(ctx, s, ids)
	if err != nil {
		f.t.Fatalf("WorkerStates: %v", err)
	}
	return out
}

func (f *fixture) stateRows() int {
	f.t.Helper()
	var n int
	f.asOwner([]string{"worker_config_states"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM worker_config_states`).Scan(&n)
	})
	return n
}

// unpack puts a pack into an empty repository and returns a function that
// says whether the repository holds an object.
func unpack(t *testing.T, pack []byte) func(object string) bool {
	t.Helper()
	if rule := configspec.InspectPack(bufio.NewReader(bytes.NewReader(pack))); rule != "" {
		t.Fatalf("the pack breaks %s", rule)
	}
	git, err := gitexec.Find()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if _, err := git.Run(ctx, gitexec.View{}, nil, "init", "--bare", "--quiet", dir); err != nil {
		t.Fatal(err)
	}
	repo := gitexec.View{GitDir: dir}
	if _, err := git.Run(ctx, repo, bytes.NewReader(pack), "index-pack", "--stdin", "--fsck-objects"); err != nil {
		t.Fatalf("git does not take the pack: %v", err)
	}
	return func(object string) bool {
		ok, err := git.OK(ctx, repo, "cat-file", "-e", object)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
}

// A Worker reads what its owner reads, and of the repository only the
// commits that are revisions.
func TestAWorkerReadsAsItsOwner(t *testing.T) {
	f := setup(t)
	alice, bobHome, carol := f.user("alice"), f.user("bob"), f.user("carol")
	org := f.org(alice, "acme")
	bob := f.join(org, bobHome, "member")
	aliceOwn, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)

	ac, bc, sc := newClient(t), newClient(t), newClient(t)
	ac.revision(map[string]string{"alice.md": "alice's\n"})
	aliceRev := f.publish(org, aliceOwn.ID, ac, nil)
	firstCommit := bc.revision(basic)
	bobFirst := f.publish(bob, bobOwn.ID, bc, nil)
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n", "shared/notes.md": basic["shared/notes.md"], "new.md": "new\n"})
	bobSecond := f.publish(bob, bobOwn.ID, bc, &bobFirst)
	sc.revision(map[string]string{"shared.md": "ours\n"})
	sharedRev := f.publish(org, shared.ID, sc, nil)

	worker := f.worker(bob, "bob's laptop")
	scopes, err := f.svc.WorkerScopes(ctx, worker)
	if err != nil {
		t.Fatal(err)
	}
	if len(scopes) != 2 || scopes[0].ID != bobOwn.ID || scopes[0].Head == nil || scopes[0].Head.ID != bobSecond.ID ||
		scopes[1].ID != shared.ID || scopes[1].Head == nil || scopes[1].Head.ID != sharedRev.ID {
		t.Fatalf("the Worker's scopes: %+v", scopes)
	}
	for _, sc := range scopes {
		if !f.svc.Verify(*sc.Head) {
			t.Fatalf("the head of the %s scope does not verify", sc.Kind)
		}
		if _, known := f.svc.SigningKeys()[sc.Head.KeyID]; !known {
			t.Fatalf("the key of the %s scope's head is not among the keys", sc.Kind)
		}
	}

	// A revision comes whole and without its history.
	pack, err := f.svc.WorkerPack(ctx, worker, bobOwn.ID, bobSecond.GitCommit)
	if err != nil {
		t.Fatal(err)
	}
	has := unpack(t, pack)
	if !has(bobSecond.GitCommit) || !has(bobSecond.GitCommit+":claude/settings.json") || !has(bobSecond.GitCommit+":"+ManifestPath) ||
		!has(bobSecond.GitCommit+":shared/notes.md") || !has(bobSecond.GitCommit+":new.md") {
		t.Fatal("the pack does not hold the revision whole")
	}
	if has(firstCommit) {
		t.Fatal("the pack holds the revision before it")
	}
	// An older revision of the scope can be asked for too: a Worker
	// that lost its repository restores what it follows.
	if pack, err := f.svc.WorkerPack(ctx, worker, bobOwn.ID, bobFirst.GitCommit); err != nil || !unpack(t, pack)(firstCommit) {
		t.Fatalf("the first revision: %v", err)
	}
	if pack, err := f.svc.WorkerPack(ctx, worker, shared.ID, sharedRev.GitCommit); err != nil || !unpack(t, pack)(sharedRev.GitCommit+":shared.md") {
		t.Fatalf("the shared revision: %v", err)
	}

	// A commit that waits to be published is no revision.
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"waiting\"}\n"})
	staged, err := f.upload(bob, bobOwn.ID, bc, &bobSecond)
	if err != nil {
		t.Fatal(err)
	}
	other := f.worker(carol, "carol's laptop")
	orgWorker := f.worker(org, "alice's laptop")
	for name, tt := range map[string]struct {
		peer    WorkerPeer
		scopeID tenant.ID
		commit  string
		want    error
	}{
		"another member's own scope":       {worker, aliceOwn.ID, aliceRev.GitCommit, tenant.ErrNotFound},
		"an owner asks for a member's own": {orgWorker, bobOwn.ID, bobSecond.GitCommit, tenant.ErrNotFound},
		"a commit of another scope":        {worker, bobOwn.ID, sharedRev.GitCommit, ErrUnknownCommit},
		"a commit that only waits":         {worker, bobOwn.ID, staged.Commit, ErrUnknownCommit},
		"a commit nobody has":              {worker, bobOwn.ID, strings.Repeat("12", 20), ErrUnknownCommit},
		"a ref":                            {worker, bobOwn.ID, "HEAD", ErrUnknownCommit},
		"a Worker of another tenant":       {other, shared.ID, sharedRev.GitCommit, tenant.ErrNotFound},
		"a scope nobody has":               {worker, tenant.ID{9}, sharedRev.GitCommit, tenant.ErrNotFound},
	} {
		if pack, err := f.svc.WorkerPack(ctx, tt.peer, tt.scopeID, tt.commit); !errors.Is(err, tt.want) || pack != nil {
			t.Errorf("%s: %d bytes, %v; want %v", name, len(pack), err, tt.want)
		}
	}

	// A commit that is in the repository and is no revision, as a
	// publish that stopped half way could leave: it is not served.
	git, err := gitexec.Find()
	if err != nil {
		t.Fatal(err)
	}
	repo := gitexec.View{GitDir: f.store.repoDir(RepoKey{TenantID: bob.TenantID, ScopeID: bobOwn.ID})}
	out, err := git.Run(ctx, repo, nil, "-c", "user.name=x", "-c", "user.email=x@example.invalid",
		"commit-tree", bobSecond.GitCommit+"^{tree}", "-p", bobSecond.GitCommit, "-m", "not a revision")
	if err != nil {
		t.Fatal(err)
	}
	orphan := strings.TrimSpace(string(out))
	if ok, err := git.OK(ctx, repo, "cat-file", "-e", orphan+"^{commit}"); err != nil || !ok {
		t.Fatalf("the test's commit is not in the repository: %v", err)
	}
	if pack, err := f.svc.WorkerPack(ctx, worker, bobOwn.ID, orphan); !errors.Is(err, ErrUnknownCommit) || pack != nil {
		t.Fatalf("a commit of the repository that is no revision: %d bytes, %v", len(pack), err)
	}

	// A Worker is held to the policy as its owner is: under one that
	// lets nobody read configuration, it lists, fetches and reports
	// nothing, and nobody reads what Workers said.
	strict, err := NewService(f.db.App, noConfigRead{}, f.store, f.signer, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := strict.WorkerScopes(ctx, worker); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("list under a policy that forbids reading: %v", err)
	}
	if pack, err := strict.WorkerPack(ctx, worker, bobOwn.ID, bobSecond.GitCommit); !errors.Is(err, authz.ErrForbidden) || pack != nil {
		t.Errorf("fetch under a policy that forbids reading: %d bytes, %v", len(pack), err)
	}
	if err := strict.ReportWorker(ctx, worker, WorkerState{WorkerID: worker.WorkerID, ScopeID: bobOwn.ID, Status: StateApplied}); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("report under a policy that forbids reading: %v", err)
	}
	if _, err := strict.WorkerStates(ctx, bob, []tenant.ID{worker.WorkerID}); !errors.Is(err, authz.ErrForbidden) {
		t.Errorf("states under a policy that forbids reading: %v", err)
	}
	if n := f.stateRows(); n != 0 {
		t.Fatalf("%d states were recorded under a policy that forbids it", n)
	}

	// A Worker whose owner left the tenant reads nothing more.
	if err := tenant.RemoveMember(ctx, f.db.App, org, authz.RolePolicy{}, bob.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.WorkerScopes(ctx, worker); err == nil {
		t.Fatal("the Worker of a member who left still lists scopes")
	}
	if pack, err := f.svc.WorkerPack(ctx, worker, shared.ID, sharedRev.GitCommit); err == nil || pack != nil {
		t.Fatalf("the Worker of a member who left still fetches: %v", err)
	}
}

func TestAWorkerReportsWhereItStands(t *testing.T) {
	f := setup(t)
	alice, bobHome := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bob := f.join(org, bobHome, "member")
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	bc, sc := newClient(t), newClient(t)
	bc.revision(basic)
	first := f.publish(bob, bobOwn.ID, bc, nil)
	bc.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n"})
	second := f.publish(bob, bobOwn.ID, bc, &first)
	sc.revision(map[string]string{"shared.md": "ours\n"})
	sharedRev := f.publish(org, shared.ID, sc, nil)
	worker := f.worker(bob, "bob's laptop")
	id, own := tenant.FormatID(worker.WorkerID), tenant.FormatID(bobOwn.ID)

	report := func(st WorkerState) error {
		t.Helper()
		st.WorkerID = worker.WorkerID
		return f.svc.ReportWorker(ctx, worker, st)
	}
	must := func(st WorkerState) {
		t.Helper()
		if err := report(st); err != nil {
			t.Fatalf("ReportWorker(%+v): %v", st, err)
		}
	}
	wantAudits := func(action string, want ...string) {
		t.Helper()
		if got := f.audits(bob, action); !reflect.DeepEqual(got, want) && (len(got) != 0 || len(want) != 0) {
			t.Fatalf("%s audits:\n got  %q\n want %q", action, got, want)
		}
	}

	// A Worker that has applied nothing says so. That is a state, and
	// nothing to audit.
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied})
	wantAudits("config.applied")
	applied1 := "worker:" + id + " config_scope:" + own + " revision:" + tenant.FormatID(first.ID)
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID})
	wantAudits("config.applied", applied1)
	// Said again, and with another count of changed files: recorded, not
	// audited again.
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID})
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: first.ID, DriftCount: 2})
	wantAudits("config.applied", applied1)

	failed := "worker:" + id + " config_scope:" + own + " revision:" + tenant.FormatID(second.ID) + " reason:signature.invalid"
	refusal := WorkerState{ScopeID: bobOwn.ID, Status: StateFailed, AppliedRevisionID: first.ID, FailedRevisionID: second.ID, ReasonCode: "signature.invalid", DriftCount: 2}
	must(refusal)
	must(refusal)
	wantAudits("config.apply_failed", failed)
	wantAudits("config.applied", applied1)

	got := f.states(bob, worker)[worker.WorkerID]
	if len(got) != 1 || got[0].ReportedAt.IsZero() || time.Since(got[0].ReportedAt) > time.Minute {
		t.Fatalf("states: %+v", got)
	}
	got[0].ReportedAt = time.Time{}
	want := refusal
	want.WorkerID, want.Kind, want.AppliedSeq = worker.WorkerID, KindUser, 1
	if got[0] != want {
		t.Fatalf("the state:\n got  %+v\n want %+v", got[0], want)
	}

	applied2 := "worker:" + id + " config_scope:" + own + " revision:" + tenant.FormatID(second.ID)
	must(WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: second.ID})
	must(WorkerState{ScopeID: shared.ID, Status: StateApplied, AppliedRevisionID: sharedRev.ID})
	wantAudits("config.applied", applied1, applied2,
		"worker:"+id+" config_scope:"+tenant.FormatID(shared.ID)+" revision:"+tenant.FormatID(sharedRev.ID))
	wantAudits("config.apply_failed", failed)

	// Who sees what: the member both, the owner of the tenant only what
	// the Worker says of the shared scope, another Worker's states not at
	// all unless asked for.
	mine := f.states(bob, worker)[worker.WorkerID]
	if len(mine) != 2 || mine[0].Kind != KindUser || mine[0].AppliedSeq != 2 || mine[0].Status != StateApplied ||
		mine[0].FailedRevisionID != (tenant.ID{}) || mine[0].ReasonCode != "" || mine[0].DriftCount != 0 ||
		mine[1].Kind != KindTenant || mine[1].AppliedRevisionID != sharedRev.ID {
		t.Fatalf("the member sees %+v", mine)
	}
	theirs := f.states(org, worker)[worker.WorkerID]
	if len(theirs) != 1 || theirs[0].ScopeID != shared.ID {
		t.Fatalf("the owner of the tenant sees %+v", theirs)
	}
	if got := f.states(bob); len(got) != 0 {
		t.Fatalf("states of no Worker: %+v", got)
	}
	if got := f.states(alice, worker); len(got) != 0 {
		t.Fatalf("another tenant sees %+v", got)
	}

	rows := f.stateRows()
	for name, st := range map[string]WorkerState{
		"a status nobody knows":          {ScopeID: bobOwn.ID, Status: "pending"},
		"failed without a revision":      {ScopeID: bobOwn.ID, Status: StateFailed, ReasonCode: "a.b"},
		"failed without a reason":        {ScopeID: bobOwn.ID, Status: StateFailed, FailedRevisionID: second.ID},
		"applied with a reason":          {ScopeID: bobOwn.ID, Status: StateApplied, ReasonCode: "a.b"},
		"applied with a failed revision": {ScopeID: bobOwn.ID, Status: StateApplied, FailedRevisionID: second.ID},
		"a reason that is a sentence":    {ScopeID: bobOwn.ID, Status: StateFailed, FailedRevisionID: second.ID, ReasonCode: "open /home/bob/x: denied"},
		"fewer than no files":            {ScopeID: bobOwn.ID, Status: StateApplied, DriftCount: -1},
		"more files than a scope has":    {ScopeID: bobOwn.ID, Status: StateApplied, DriftCount: MaxDrift + 1},
	} {
		var input *tenant.InputError
		if err := report(st); !errors.As(err, &input) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, tt := range map[string]struct {
		st   WorkerState
		want error
	}{
		"a revision nobody has":            {WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: tenant.ID{9}}, ErrUnknownRevision},
		"a revision of another scope":      {WorkerState{ScopeID: bobOwn.ID, Status: StateApplied, AppliedRevisionID: sharedRev.ID}, ErrUnknownRevision},
		"a failed one of another scope":    {WorkerState{ScopeID: shared.ID, Status: StateFailed, FailedRevisionID: second.ID, ReasonCode: "a.b"}, ErrUnknownRevision},
		"a scope the owner does not reach": {WorkerState{ScopeID: f.ownScope(org).ID, Status: StateApplied}, tenant.ErrNotFound},
		"a scope nobody has":               {WorkerState{ScopeID: tenant.ID{9}, Status: StateApplied}, tenant.ErrNotFound},
	} {
		if err := report(tt.st); !errors.Is(err, tt.want) {
			t.Errorf("%s: %v, want %v", name, err, tt.want)
		}
	}
	if f.stateRows() != rows {
		t.Fatal("a report that was refused left a row")
	}
	wantAudits("config.apply_failed", failed)
}

func (f *fixture) ownScope(s tenant.Scope) Scope {
	own, _ := f.scopes(s)
	return own
}

func denied(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "42501"
}

// The database takes a state only with a certificate of the Worker that
// is not revoked, in the name of the Worker's owner (migration 00007).
func TestAStateNeedsTheWorkersCertificate(t *testing.T) {
	f := setup(t)
	alice, bobHome := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bob := f.join(org, bobHome, "member")
	_, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	worker := f.worker(bob, "bob's laptop")
	second := f.worker(bob, "bob's desktop")
	aliceWorker := f.worker(org, "alice's laptop")
	state := WorkerState{WorkerID: worker.WorkerID, ScopeID: shared.ID, Status: StateApplied}

	for name, forge := range map[string]func(p *WorkerPeer){
		"a fingerprint that is no certificate":       func(p *WorkerPeer) { p.Fingerprint = [32]byte{1, 2, 3} },
		"no fingerprint":                             func(p *WorkerPeer) { p.Fingerprint = [32]byte{} },
		"the certificate of another Worker":          func(p *WorkerPeer) { p.Fingerprint = second.Fingerprint },
		"the certificate of another member's Worker": func(p *WorkerPeer) { p.Fingerprint = aliceWorker.Fingerprint },
		"in the name of another member":              func(p *WorkerPeer) { p.OwnerUserID = org.UserID },
		"another Worker with its own certificate":    func(p *WorkerPeer) { p.Fingerprint, p.OwnerUserID = aliceWorker.Fingerprint, org.UserID },
	} {
		p := worker
		forge(&p)
		if err := f.svc.ReportWorker(ctx, p, state); !denied(err) {
			t.Errorf("%s: %v, want the database to refuse the row", name, err)
		}
	}
	if n := f.stateRows(); n != 0 {
		t.Fatalf("%d states were written without the Worker's certificate", n)
	}

	if err := f.svc.ReportWorker(ctx, worker, state); err != nil {
		t.Fatal(err)
	}
	// A newer certificate of the same Worker writes the same row.
	renewed := worker
	renewed.Fingerprint = f.certificate(worker)
	state.DriftCount = 1
	if err := f.svc.ReportWorker(ctx, renewed, state); err != nil {
		t.Fatalf("with a newer certificate: %v", err)
	}
	f.revoke(worker.Fingerprint)
	state.DriftCount = 2
	if err := f.svc.ReportWorker(ctx, worker, state); !denied(err) {
		t.Fatalf("with a revoked certificate: %v", err)
	}
	if got := f.states(bob, worker)[worker.WorkerID]; len(got) != 1 || got[0].DriftCount != 1 {
		t.Fatalf("after the refused update: %+v", got)
	}

	// By SQL, as the member the Worker belongs to and as the owner of the
	// tenant: no row without a certificate, no row moved, none deleted.
	insert := `INSERT INTO worker_config_states (tenant_id, worker_id, scope_id, status, cert_fingerprint) VALUES ($1, $2, $3, 'applied', $4)`
	for name, who := range map[string]tenant.Scope{"the member": bob, "the owner of the tenant": org} {
		if _, err := f.exec(who, insert, org.TenantID, second.WorkerID, shared.ID, second.Fingerprint[:]); !denied(err) {
			t.Errorf("%s inserted a state: %v", name, err)
		}
		if n, err := f.exec(who, `UPDATE worker_config_states SET drift_count = 9 WHERE worker_id = $1`, worker.WorkerID); err == nil && n != 0 {
			t.Errorf("%s changed a state", name)
		}
		for what, sql := range map[string]string{
			"delete":           `DELETE FROM worker_config_states`,
			"move to a Worker": `UPDATE worker_config_states SET worker_id = '` + tenant.FormatID(second.WorkerID) + `'`,
			"move to a scope":  `UPDATE worker_config_states SET scope_id = '` + tenant.FormatID(bobOwn.ID) + `'`,
			"move to a tenant": `UPDATE worker_config_states SET tenant_id = '` + tenant.FormatID(alice.TenantID) + `'`,
		} {
			if _, err := f.exec(who, sql); !denied(err) {
				t.Errorf("%s, %s: %v", name, what, err)
			}
		}
	}
	if got := f.states(bob, worker)[worker.WorkerID]; len(got) != 1 || got[0].DriftCount != 1 || got[0].ScopeID != shared.ID {
		t.Fatalf("the state after the attempts: %+v", got)
	}

	// What the table itself refuses, whoever writes.
	bc := newClient(t)
	bc.revision(basic)
	rev := f.publish(bob, bobOwn.ID, bc, nil)
	for name, row := range map[string]string{
		"a revision of another scope": `($1, $2, $3, '` + tenant.FormatID(rev.ID) + `', 'applied', NULL, NULL, 0, $4)`,
		"failed without a reason":     `($1, $2, $3, NULL, 'failed', NULL, NULL, 0, $4)`,
		"applied with a reason":       `($1, $2, $3, NULL, 'applied', NULL, 'a.b', 0, $4)`,
		"a reason that is a sentence": `($1, $2, $3, NULL, 'applied', NULL, 'Not A Code', 0, $4)`,
		"a status nobody knows":       `($1, $2, $3, NULL, 'pending', NULL, NULL, 0, $4)`,
		"fewer than no files":         `($1, $2, $3, NULL, 'applied', NULL, NULL, -1, $4)`,
		"a fingerprint cut short":     `($1, $2, $3, NULL, 'applied', NULL, NULL, 0, substring($4::bytea from 1 for 8))`,
	} {
		err := pgx.BeginFunc(ctx, f.db.Owner, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `ALTER TABLE worker_config_states NO FORCE ROW LEVEL SECURITY`); err != nil {
				t.Fatal(err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO worker_config_states
				(tenant_id, worker_id, scope_id, applied_revision_id, status, failed_revision_id, reason_code, drift_count, cert_fingerprint)
				VALUES `+row, org.TenantID, second.WorkerID, shared.ID, second.Fingerprint[:])
			return err
		})
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || (pg.Code != "23503" && pg.Code != "23514") {
			t.Errorf("%s: %v, want a constraint to refuse it", name, err)
		}
	}
}

// as runs one statement as s, with a certificate presented or none (""),
// and returns how many rows it touched.
func (f *fixture) as(s tenant.Scope, cert string, sql string, args ...any) (int64, error) {
	var affected int64
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, cert); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, sql, args...)
		affected = tag.RowsAffected()
		return err
	})
	return affected, err
}

func (f *fixture) visibleStates(s tenant.Scope, cert string) int {
	f.t.Helper()
	var n int
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, cert); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM worker_config_states`).Scan(&n)
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return n
}

func hexOf(fingerprint [32]byte) string { return hex.EncodeToString(fingerprint[:]) }

// Each condition of the policies of migration 00007, alone: every case
// below is refused by one condition and by nothing else.
func TestStatePoliciesOneByOne(t *testing.T) {
	f := setup(t)
	alice, bobHome, carol := f.user("alice"), f.user("bob"), f.user("carol")
	org := f.org(alice, "acme")
	bob := f.join(org, bobHome, "member")
	aliceOwn, shared := f.scopes(org)
	bobOwn, _ := f.scopes(bob)
	worker, second := f.worker(bob, "bob's laptop"), f.worker(bob, "bob's desktop")
	revoked := f.certificate(second)
	f.revoke(revoked)

	insert := `INSERT INTO worker_config_states (tenant_id, worker_id, scope_id, status, cert_fingerprint) VALUES ($1, $2, $3, 'applied', $4)`
	if n, err := f.as(bob, hexOf(worker.Fingerprint), insert, org.TenantID, worker.WorkerID, shared.ID, worker.Fingerprint[:]); err != nil || n != 1 {
		t.Fatalf("with the Worker's certificate, as its owner: %d rows, %v", n, err)
	}
	if n, err := f.as(bob, hexOf(worker.Fingerprint), insert, org.TenantID, worker.WorkerID, bobOwn.ID, worker.Fingerprint[:]); err != nil || n != 1 {
		t.Fatalf("for the owner's own scope: %d rows, %v", n, err)
	}
	for name, tt := range map[string]struct {
		who   tenant.Scope
		cert  [32]byte
		w     WorkerPeer
		scope tenant.ID
		named [32]byte
	}{
		"the row names another certificate than the one presented": {bob, second.Fingerprint, second, shared.ID, worker.Fingerprint},
		"a revoked certificate":                               {bob, revoked, second, shared.ID, revoked},
		"another member presents the Worker's certificate":    {org, second.Fingerprint, second, shared.ID, second.Fingerprint},
		"a scope the owner does not reach":                    {bob, second.Fingerprint, second, aliceOwn.ID, second.Fingerprint},
		"the certificate of another Worker of the same owner": {bob, worker.Fingerprint, second, shared.ID, worker.Fingerprint},
		"a member of another tenant":                          {carol, second.Fingerprint, second, shared.ID, second.Fingerprint},
	} {
		if _, err := f.as(tt.who, hexOf(tt.cert), insert, org.TenantID, tt.w.WorkerID, tt.scope, tt.named[:]); !denied(err) {
			t.Errorf("insert, %s: %v", name, err)
		}
	}
	// The same row with nothing wrong is taken, so each refusal above is
	// of what the case names.
	if n, err := f.as(bob, hexOf(second.Fingerprint), insert, org.TenantID, second.WorkerID, shared.ID, second.Fingerprint[:]); err != nil || n != 1 {
		t.Fatalf("the second Worker's own state: %d rows, %v", n, err)
	}

	update := `UPDATE worker_config_states SET drift_count = drift_count + 1 WHERE worker_id = $1 AND scope_id = $2`
	if n, err := f.as(bob, hexOf(worker.Fingerprint), update, worker.WorkerID, shared.ID); err != nil || n != 1 {
		t.Fatalf("update with the Worker's certificate: %d rows, %v", n, err)
	}
	renewed := f.certificate(worker)
	if n, err := f.as(bob, hexOf(renewed), `UPDATE worker_config_states SET drift_count = drift_count + 1, cert_fingerprint = $3 WHERE worker_id = $1 AND scope_id = $2`,
		worker.WorkerID, shared.ID, renewed[:]); err != nil || n != 1 {
		t.Fatalf("update with a newer certificate of the Worker: %d rows, %v", n, err)
	}
	f.revoke(renewed)
	for name, tt := range map[string]struct {
		who  tenant.Scope
		cert string
	}{
		"no certificate":                      {bob, ""},
		"a revoked certificate":               {bob, hexOf(renewed)},
		"the certificate of another Worker":   {bob, hexOf(second.Fingerprint)},
		"another member with the certificate": {org, hexOf(worker.Fingerprint)},
		"a member of another tenant":          {carol, hexOf(worker.Fingerprint)},
		"a certificate nobody has":            {bob, hexOf([32]byte{9})},
	} {
		if n, err := f.as(tt.who, tt.cert, update, worker.WorkerID, shared.ID); err != nil || n != 0 {
			t.Errorf("update, %s: %d rows, %v", name, n, err)
		}
	}
	// A row cannot be left naming a certificate that was not presented.
	if _, err := f.as(bob, hexOf(worker.Fingerprint), `UPDATE worker_config_states SET cert_fingerprint = $3 WHERE worker_id = $1 AND scope_id = $2`,
		worker.WorkerID, shared.ID, second.Fingerprint[:]); !denied(err) {
		t.Errorf("update to another certificate: %v", err)
	}
	var drift int
	f.asOwner([]string{"worker_config_states"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT drift_count FROM worker_config_states WHERE worker_id = $1 AND scope_id = $2`, worker.WorkerID, shared.ID).Scan(&drift)
	})
	if drift != 2 {
		t.Fatalf("the row was updated %d times, want the two that were allowed", drift)
	}

	// The states of the Workers asked for, and of no other.
	if got := f.states(bob, worker); len(got) != 1 || len(got[worker.WorkerID]) != 2 {
		t.Fatalf("the states of one Worker: %+v", got)
	}
	if got := f.states(bob, worker, second); len(got) != 2 || len(got[second.WorkerID]) != 1 {
		t.Fatalf("the states of both Workers: %+v", got)
	}

	// Reading: through the scope, whatever certificate is presented.
	for name, tt := range map[string]struct {
		who  tenant.Scope
		cert string
		want int
	}{
		"the member sees the states of his Workers on both scopes": {bob, "", 3},
		"the owner of the tenant sees those of the shared scope":   {org, "", 2},
		"and no more with the Worker's certificate":                {org, hexOf(worker.Fingerprint), 2},
		"another tenant sees none":                                 {carol, hexOf(worker.Fingerprint), 0},
		"nor does the member in his own tenant":                    {bobHome, "", 0},
	} {
		if got := f.visibleStates(tt.who, tt.cert); got != tt.want {
			t.Errorf("%s: %d rows, want %d", name, got, tt.want)
		}
	}
}

// noConfigRead is the policy of the server with reading configuration
// taken from every role.
type noConfigRead struct{ authz.RolePolicy }

func (p noConfigRead) Allow(role string, action authz.Action) bool {
	return action != authz.ConfigRead && p.RolePolicy.Allow(role, action)
}
