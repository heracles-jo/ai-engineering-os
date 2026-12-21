//go:build integration

package configrepo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestRevisionFiles(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "team")
	bob := f.join(org, f.user("bob"), "member")
	own, shared := f.scopes(org)
	_, second, third := f.three(org, own.ID, newClient(t))
	for _, tc := range []struct {
		rev   Revision
		count int
	}{{second, 3}, {third, 2}} {
		files, err := f.svc.RevisionFiles(ctx, org, own.ID, tc.rev.ID)
		if err != nil || len(files) != tc.count {
			t.Fatalf("revision %d: %v, %d files", tc.rev.Seq, err, len(files))
		}
	}
	for _, tc := range []struct {
		caller tenant.Scope
		id     tenant.ID
	}{{bob, own.ID}, {alice, own.ID}, {org, shared.ID}} {
		if files, err := f.svc.RevisionFiles(ctx, tc.caller, tc.id, second.ID); !errors.Is(err, tenant.ErrNotFound) || files != nil {
			t.Fatalf("wrong scope: %v", err)
		}
	}
	c := newClient(t)
	c.revision(basic)
	rev := f.publish(org, shared.ID, c, nil)
	if _, err := f.svc.RevisionFiles(ctx, bob, shared.ID, rev.ID); err != nil {
		t.Fatal(err)
	}
}

// alterRevision changes one row of config_revisions as the owner of the
// table: the application cannot (TestRevisionsAreImmutableInTheDatabase).
func (f *fixture) alterRevision(sql string, args ...any) {
	f.t.Helper()
	f.asOwner([]string{"config_revisions"}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, sql, args...)
		if err == nil && tag.RowsAffected() != 1 {
			err = fmt.Errorf("%d rows changed", tag.RowsAffected())
		}
		return err
	})
}

// unverified asks for the files of a revision that must be refused by
// that check, and for nothing of it to be given.
func (f *fixture) unverified(name string, svc *Service, caller tenant.Scope, rev Revision, check string) {
	f.t.Helper()
	files, err := svc.RevisionFiles(ctx, caller, rev.ScopeID, rev.ID)
	if !errors.Is(err, ErrRevisionUnverified) || !strings.HasSuffix(err.Error(), ": "+check) || files != nil {
		f.t.Fatalf("%s: err = %v with %d files, want a refusal by the %s check", name, err, len(files), check)
	}
}

// resign puts a changed row in the place of a revision of a user's own
// scope, signed by the real key: what only somebody with the key and the
// table could do. The row verifies, so a test of the manifest does not stop
// at the signature.
func (f *fixture) resign(s tenant.Scope, rev Revision) {
	f.t.Helper()
	record, err := rev.Record(KindUser)
	if err != nil {
		f.t.Fatal(err)
	}
	f.alterRevision(`UPDATE config_revisions SET manifest_hash = $1, policy_version = $2, signature = $3 WHERE id = $4`,
		record.ManifestHash[:], rev.PolicyVersion, f.signer.Sign(record), rev.ID)
	for _, stored := range f.revisions(s, rev.ScopeID) {
		if stored.ID == rev.ID && (stored.ManifestHash != rev.ManifestHash || stored.PolicyVersion != rev.PolicyVersion || !f.svc.Verify(KindUser, stored)) {
			f.t.Fatalf("the changed row of revision %d does not verify: the test would stop at the signature", rev.Seq)
		}
	}
}

// logged returns a service on the fixture's store and key, over db, and
// what it writes to its log.
func (f *fixture) logged(db tenant.Beginner) (*Service, *bytes.Buffer) {
	f.t.Helper()
	var out bytes.Buffer
	svc, err := NewService(db, authz.RolePolicy{}, f.store, f.signer, slog.New(slog.NewTextHandler(&out, nil)))
	if err != nil {
		f.t.Fatal(err)
	}
	return svc, &out
}

// The list is of a revision this control plane signed. A row whose
// signature does not verify is not read from the repository at all.
func TestRevisionFilesNeedTheSignature(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))

	// A control plane that never had the key the revision was signed with.
	keys, err := InitKeys(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stranger, err := NewService(f.db.App, authz.RolePolicy{}, f.store, keys, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.unverified("a key this control plane does not have", stranger, alice, second, "signature")

	// The row as it is but for one bit of its signature. Its commit and
	// its manifest hash are still those of the repository: nothing but
	// the signature says that the row is not the one that was made.
	forged := append([]byte(nil), second.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, second.ID)
	f.unverified("another signature", f.svc, alice, second, "signature")

	// The revision next to it is read as before.
	if files, err := f.svc.RevisionFiles(ctx, alice, own.ID, third.ID); err != nil || len(files) != 2 {
		t.Fatalf("an untouched revision: %v, %d files", err, len(files))
	}
	// The refusal is on record once, however often it was made: the
	// scope, the number and the check.
	want := fmt.Sprintf("config_scope:%s seq:2 check:signature", tenant.FormatID(own.ID))
	if got := f.audits(alice, "config.unverified"); len(got) != 1 || got[0] != want {
		t.Fatalf("audit records: %q, want one of %q", got, want)
	}
}

// The list is read from the manifest the signature covers. A row that
// verifies, for a commit that holds another manifest, gives nothing.
func TestRevisionFilesNeedTheSignedManifest(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))

	// The third revision's commit, said to hold the manifest of the second.
	other := third
	other.ManifestHash = second.ManifestHash
	f.resign(alice, other)
	f.unverified("the manifest of another revision", f.svc, alice, third, "manifest_hash")

	// The second revision's own manifest, said to be written under rules
	// that it does not name.
	rules := second
	rules.PolicyVersion = second.PolicyVersion + "0"
	f.resign(alice, rules)
	f.unverified("a manifest of other rules", f.svc, alice, second, "manifest_format")

	// One record for each: asking again for either adds none.
	f.unverified("the manifest of another revision, again", f.svc, alice, third, "manifest_hash")
	f.unverified("a manifest of other rules, again", f.svc, alice, second, "manifest_format")
	scope := tenant.FormatID(own.ID)
	want := []string{"config_scope:" + scope + " seq:3 check:manifest_hash", "config_scope:" + scope + " seq:2 check:manifest_format"}
	if got := f.audits(alice, "config.unverified"); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("audit records: %q, want %q", got, want)
	}
}

// A member's own scope is the member's alone: the owner and an admin of
// the tenant do not read its files, and nobody of another tenant does.
func TestRevisionFilesOfAMembersOwnScope(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "team")
	bob := f.join(org, f.user("bob"), authz.Member)
	carol := f.join(org, f.user("carol"), authz.Admin)
	dave := f.join(org, f.user("dave"), authz.Member)
	own, _ := f.scopes(bob)
	c := newClient(t)
	c.revision(basic)
	rev := f.publish(bob, own.ID, c, nil)
	if files, err := f.svc.RevisionFiles(ctx, bob, own.ID, rev.ID); err != nil || len(files) != len(basic) {
		t.Fatalf("the member: %v, %d files", err, len(files))
	}
	elsewhere := f.org(f.user("erin"), "elsewhere")
	others := map[string]tenant.Scope{
		"the owner of the tenant": org, "an admin": carol, "another member": dave, "the owner of another tenant": elsewhere,
	}
	for name, caller := range others {
		if files, err := f.svc.RevisionFiles(ctx, caller, own.ID, rev.ID); !errors.Is(err, tenant.ErrNotFound) || files != nil {
			t.Errorf("%s: err = %v with %d files, want not found", name, err, len(files))
		}
	}
	// Nobody who was refused is in the audit log for it: nothing was refused by a check.
	if got := f.audits(org, "config.unverified"); len(got) != 0 {
		t.Fatalf("audit records: %q", got)
	}

	// A revision that does not verify is as absent to them as one that
	// does: they learn nothing of the check, and leave no record of it.
	forged := append([]byte(nil), rev.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, rev.ID)
	for name, caller := range others {
		for range 2 {
			if files, err := f.svc.RevisionFiles(ctx, caller, own.ID, rev.ID); !errors.Is(err, tenant.ErrNotFound) || files != nil {
				t.Errorf("%s, of a revision that does not verify: err = %v with %d files, want not found", name, err, len(files))
			}
		}
	}
	for name, s := range map[string]tenant.Scope{"the member's tenant": org, "the other tenant": elsewhere} {
		if got := f.audits(s, "config.unverified"); len(got) != 0 {
			t.Fatalf("audit records of %s: %q", name, got)
		}
	}
	// The member is told, and that is the one record.
	f.unverified("the member", f.svc, bob, rev, "signature")
	if got := f.audits(org, "config.unverified"); len(got) != 1 {
		t.Fatalf("audit records after the member asked: %q", got)
	}
}

// A refusal is recorded once for a tenant, a scope, a number and a check:
// whoever reads it again, and however many read it at once, the audit log
// does not grow. A reader cannot fill it.
func TestARefusalIsRecordedOnce(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "team")
	bob := f.join(org, f.user("bob"), authz.Member)
	_, shared := f.scopes(org)
	c := newClient(t)
	c.revision(basic)
	first := f.publish(org, shared.ID, c, nil)
	c.revision(map[string]string{"shared/notes.md": "# Notes\n"})
	second := f.publish(org, shared.ID, c, &first)
	for _, rev := range []Revision{first, second} {
		forged := append([]byte(nil), rev.Signature...)
		forged[0] ^= 1
		f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, rev.ID)
	}
	target := func(rev Revision) string {
		return fmt.Sprintf("config_scope:%s seq:%d check:signature", tenant.FormatID(shared.ID), rev.Seq)
	}

	// Many at once, the owner and a member who cannot publish there.
	const readers = 24
	var wg sync.WaitGroup
	start := make(chan struct{})
	failed := make(chan string, readers)
	for i := range readers {
		caller := org
		if i%2 == 1 {
			caller = bob
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			files, err := f.svc.RevisionFiles(ctx, caller, shared.ID, first.ID)
			if !errors.Is(err, ErrRevisionUnverified) || files != nil {
				failed <- fmt.Sprintf("err = %v with %d files", err, len(files))
			}
		}()
	}
	close(start)
	wg.Wait()
	close(failed)
	for problem := range failed {
		t.Errorf("a reader at once: %s", problem)
	}
	if got := f.audits(org, "config.unverified"); len(got) != 1 || got[0] != target(first) {
		t.Fatalf("audit records after %d readers at once: %q, want one of %q", readers, got, target(first))
	}

	// Again and again, by either of them.
	for range 5 {
		f.unverified("the member, again", f.svc, bob, first, "signature")
		f.unverified("the owner, again", f.svc, org, first, "signature")
	}
	if got := f.audits(org, "config.unverified"); len(got) != 1 {
		t.Fatalf("audit records after the same readers asked again: %q", got)
	}

	// Another revision is another record, and it too is one.
	for range 3 {
		f.unverified("the next revision", f.svc, bob, second, "signature")
	}
	if got := f.audits(org, "config.unverified"); len(got) != 2 || got[0] != target(first) || got[1] != target(second) {
		t.Fatalf("audit records: %q, want %q and %q", got, target(first), target(second))
	}
	// Nothing of it is in another tenant.
	if got := f.audits(alice, "config.unverified"); len(got) != 0 {
		t.Fatalf("audit records of the owner's personal tenant: %q", got)
	}
}

// waiting returns how many sessions of the test's database wait for a lock.
func (f *fixture) waiting() (n int) {
	f.t.Helper()
	if err := f.db.Owner.QueryRow(ctx,
		`SELECT count(*) FROM pg_locks WHERE NOT granted AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// The record of a refusal waits on the database without a place among the
// packs, which every tenant shares: with the audit log out of reach, a
// Worker of another tenant is served its pack. And it does not wait for
// long: a reader is refused within the record's own limit.
func TestARefusalIsRecordedWithoutAPlaceAmongThePacks(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))
	other := third
	other.ManifestHash = second.ManifestHash
	f.resign(alice, other)
	forged := append([]byte(nil), second.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, second.ID)

	bob := f.user("bob")
	bobOwn, _ := f.scopes(bob)
	c := newClient(t)
	c.revision(basic)
	bobRev := f.publish(bob, bobOwn.ID, c, nil)
	worker := f.worker(bob, "laptop")

	// A pool of the test's own, of a size that is said here: a connection
	// for each reader that can be at the record at once, and room beside
	// them. The fixture's pool is as large as the machine has processors
	// (four at the least), and with four the Worker below would wait for a
	// connection, not for a place: that is the database's limit, which
	// this test is not about (ADR-023, limit 9).
	sized := f.db.App.Config()
	sized.MaxConns = maxPacks + 2
	pool, err := pgxpool.NewWithConfig(ctx, sized)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	// lock keeps everybody from reading or writing the audit log until
	// the transaction it returns is over.
	var held pgx.Tx
	lock := func() {
		t.Helper()
		var err error
		if held, err = f.db.Owner.Begin(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := held.Exec(ctx, `LOCK TABLE audit_log IN ACCESS EXCLUSIVE MODE`); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		if held != nil {
			held.Rollback(ctx)
		}
	}()
	type answer struct {
		files []ManifestEntry
		err   error
		took  time.Duration
	}
	const patience = 30 * time.Second

	// The place. Here the record may wait for as long as the audit log is
	// out of reach, so that nothing depends on how fast the machine is.
	patient, patientLog := f.logged(pool)
	patient.unverifiedWait = 10 * time.Minute
	lock()
	began := time.Now()
	answers := make(chan answer, maxPacks)
	for range maxPacks {
		go func() {
			files, err := patient.RevisionFiles(ctx, alice, own.ID, third.ID)
			answers <- answer{files, err, time.Since(began)}
		}()
	}
	// All of them are at the record: one waits for the table, the others
	// for the one.
	for f.waiting() != maxPacks {
		if time.Since(began) > patience {
			t.Fatalf("%d sessions wait for a lock after %v, want %d", f.waiting(), time.Since(began), maxPacks)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if places := len(f.store.packs); places != 0 {
		t.Errorf("%d places among the packs are held while the refusals wait to be recorded", places)
	}
	soon, cancel := context.WithTimeout(ctx, patience/2)
	pack, err := patient.WorkerPack(soon, worker, bobOwn.ID, bobRev.GitCommit)
	cancel()
	if err != nil || len(pack) == 0 {
		t.Errorf("the pack of another tenant's Worker meanwhile: %v, %d bytes", err, len(pack))
	}
	// The audit log is back: each of them has its answer, and what all of
	// them waited to record is recorded once.
	if err := held.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	for range maxPacks {
		select {
		case a := <-answers:
			if !errors.Is(a.err, ErrRevisionUnverified) || !strings.HasSuffix(a.err.Error(), ": manifest_hash") || a.files != nil {
				t.Errorf("a reader: err = %v with %d files", a.err, len(a.files))
			}
		case <-time.After(patience):
			t.Fatalf("a reader has no answer %v after asking, with the audit log back", time.Since(began))
		}
	}
	scope := tenant.FormatID(own.ID)
	if got := f.audits(alice, "config.unverified"); len(got) != 1 || got[0] != "config_scope:"+scope+" seq:3 check:manifest_hash" || patientLog.Len() != 0 {
		t.Fatalf("audit records of the %d who waited: %q, and the log:\n%s", maxPacks, got, patientLog)
	}

	// The limit, which is the service's own: with the audit log out of
	// reach again a reader is refused once that long has passed, and not
	// before.
	svc, log := f.logged(pool)
	lock()
	began = time.Now()
	refused := make(chan answer, 1)
	go func() {
		files, err := svc.RevisionFiles(ctx, alice, own.ID, second.ID)
		refused <- answer{files, err, time.Since(began)}
	}()
	select {
	case a := <-refused:
		if !errors.Is(a.err, ErrRevisionUnverified) || !strings.HasSuffix(a.err.Error(), ": signature") || a.files != nil {
			t.Errorf("a reader: err = %v with %d files", a.err, len(a.files))
		}
		if a.took < unverifiedAuditWait {
			t.Errorf("a reader was answered after %v: the record was not waited for", a.took)
		}
	case <-time.After(unverifiedAuditWait + patience):
		t.Fatalf("a reader has no answer %v after asking: the record has no limit of its own", time.Since(began))
	}
	if got := log.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, `msg="a revision that does not verify was not audited"`) || !strings.Contains(got, "check=signature reason=timeout\n") {
		t.Errorf("the log of a record that was not made in time:\n%s", got)
	}
	// Nothing was recorded of it, and the next refusal is.
	if err := held.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.audits(alice, "config.unverified"); len(got) != 1 {
		t.Fatalf("audit records of what could not be recorded: %q", got)
	}
	f.unverified("once the audit log is back", svc, alice, second, "signature")
	if got := f.audits(alice, "config.unverified"); len(got) != 2 || got[1] != "config_scope:"+scope+" seq:2 check:signature" {
		t.Fatalf("audit records once the audit log is back: %q", got)
	}
}

// failingAudit is a database whose transactions cannot be begun from the
// n-th on.
type failingAudit struct {
	tenant.Beginner
	mu    sync.Mutex
	after int
	err   error
}

func (d *failingAudit) Begin(ctx context.Context) (pgx.Tx, error) {
	d.mu.Lock()
	d.after--
	fail := d.after < 0
	d.mu.Unlock()
	if fail {
		return nil, d.err
	}
	return d.Beginner.Begin(ctx)
}

// repeatable is a database whose transactions read from the snapshot taken
// at their first statement: what a role or a database set to repeatable
// read by default would give.
type repeatable struct{ pool *pgxpool.Pool }

func (d repeatable) Begin(ctx context.Context) (pgx.Tx, error) {
	return d.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
}

// A refusal that cannot be recorded is a refusal still: no file list is
// given. The log says that it was not recorded and what kind of failure it
// was, and nothing of what the failure's text holds.
func TestARefusalThatIsNotRecordedIsARefusal(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, third := f.three(alice, own.ID, newClient(t))
	forged := append([]byte(nil), second.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, second.ID)
	other := third
	other.ManifestHash = second.ManifestHash
	f.resign(alice, other)

	const path, content = "/srv/aeos/config/claude/settings.json", "theme-is-a-secret"
	for _, tc := range []struct {
		name   string
		err    error
		reason string
	}{
		{"an error of any kind", fmt.Errorf("open %s: %s", path, content), "other"},
		{"an error of the database", fmt.Errorf("tenant: audit: %w", &pgconn.PgError{Code: "42501", Message: content, Detail: path, Where: path}), "sqlstate_42501"},
		{"an error of the database with a code that is none", &pgconn.PgError{Code: path, Message: content}, "other"},
		{"the limit of time", fmt.Errorf("%s: %w", path, context.DeadlineExceeded), "timeout"},
	} {
		for _, refused := range []struct {
			rev   Revision
			check string
		}{{second, "signature"}, {third, "manifest_hash"}} {
			// The first transaction reads the revision; the record is the second.
			svc, log := f.logged(&failingAudit{Beginner: f.db.App, after: 1, err: tc.err})
			f.unverified(tc.name, svc, alice, refused.rev, refused.check)
			want := fmt.Sprintf(`level=ERROR msg="a revision that does not verify was not audited" scope=%s seq=%d check=%s reason=%s`,
				tenant.FormatID(own.ID), refused.rev.Seq, refused.check, tc.reason)
			if got := log.String(); !strings.Contains(got, want+"\n") || strings.Contains(got, path) || strings.Contains(got, content) || strings.Count(got, "\n") != 1 {
				t.Errorf("%s, %s: the log is\n%swant one line ending in\n%s", tc.name, refused.check, got, want)
			}
		}
	}
	// "Once" rests on the record's transaction seeing what was committed
	// while it waited for its turn. In one that does not, nothing is
	// recorded, and the log says why (ADR-023, decision 8).
	for _, refused := range []struct {
		rev   Revision
		check string
	}{{second, "signature"}, {third, "manifest_hash"}} {
		svc, log := f.logged(repeatable{f.db.App})
		f.unverified("a transaction of repeatable read", svc, alice, refused.rev, refused.check)
		if got := log.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, fmt.Sprintf("seq=%d check=%s reason=isolation\n", refused.rev.Seq, refused.check)) {
			t.Errorf("a transaction of repeatable read, %s: the log is\n%s", refused.check, got)
		}
	}
	if got := f.audits(alice, "config.unverified"); len(got) != 0 {
		t.Fatalf("audit records: %q", got)
	}
	// The same revisions with a database that works, in the transaction it
	// gives when nothing is asked of it: recorded.
	f.unverified("a database that works", f.svc, alice, second, "signature")
	f.unverified("a database that works", f.svc, alice, third, "manifest_hash")
	if got := f.audits(alice, "config.unverified"); len(got) != 2 {
		t.Fatalf("audit records with a database that works: %q", got)
	}
}

// leaving is a database whose reader stops waiting as the n-th
// transaction begins.
type leaving struct {
	tenant.Beginner
	after int
	leave context.CancelFunc
}

func (d *leaving) Begin(ctx context.Context) (pgx.Tx, error) {
	if d.after--; d.after < 0 {
		d.leave()
	}
	return d.Beginner.Begin(ctx)
}

// The record is of the revision, not of the reader's patience: a reader who
// is gone by the time it is written does not undo it.
func TestARefusalIsRecordedThoughTheReaderLeft(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	own, _ := f.scopes(alice)
	_, second, _ := f.three(alice, own.ID, newClient(t))
	forged := append([]byte(nil), second.Signature...)
	forged[0] ^= 1
	f.alterRevision(`UPDATE config_revisions SET signature = $1 WHERE id = $2`, forged, second.ID)

	reader, leave := context.WithCancel(ctx)
	defer leave()
	// The first transaction reads the revision; the record is the second.
	svc, log := f.logged(&leaving{Beginner: f.db.App, after: 1, leave: leave})
	files, err := svc.RevisionFiles(reader, alice, own.ID, second.ID)
	if !errors.Is(err, ErrRevisionUnverified) || files != nil {
		t.Fatalf("err = %v with %d files", err, len(files))
	}
	if reader.Err() == nil {
		t.Fatal("the reader did not leave: the test did not reach the record")
	}
	if got := f.audits(alice, "config.unverified"); len(got) != 1 || log.Len() != 0 {
		t.Fatalf("audit records: %q, and the log:\n%s", got, log)
	}
}
