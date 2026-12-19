//go:build integration

package configrepo

import (
	"bufio"
	"bytes"
	"crypto/rand"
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
