//go:build integration

package enrollment

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

var (
	ctx   = context.Background()
	roles = authz.RolePolicy{}
)

type fixture struct {
	t   *testing.T
	db  *testdb.DB
	dir string // the CA directory
	ca  *Authority
	svc *Service
}

func setup(t *testing.T) *fixture {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "ca")
	ca, err := InitAuthority(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	db := testdb.New(t)
	svc, err := NewService(db.App, ca, roles)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, db: db, dir: dir, ca: ca, svc: svc}
}

// used reports whether the code has been used up.
func (f *fixture) used(code Code) bool {
	f.t.Helper()
	hash, ok := codeHash(code.Code)
	if !ok {
		f.t.Fatal("not a code")
	}
	var used bool
	f.asOwner([]string{"worker_enrollment_codes"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT used_at IS NOT NULL FROM worker_enrollment_codes WHERE code_hash = $1`, hash).Scan(&used)
	})
	return used
}

// record writes a registry row for a certificate signed outside Enroll, as
// a member with SQL access could: row security allows it for any Worker of
// the tenant in scope.
func (f *fixture) record(s tenant.Scope, workerID tenant.ID, key *ecdsa.PrivateKey, name Identity) *x509.Certificate {
	f.t.Helper()
	req := mustRequest(f.t, key)
	issued, err := f.ca.issue(req, name, time.Now())
	if err != nil {
		f.t.Fatal(err)
	}
	issuer := f.ca.Fingerprint()
	if _, err := f.exec(s,
		`INSERT INTO worker_certificates (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now() + interval '6 days')`,
		issued.Fingerprint[:], s.TenantID, workerID, issued.Serial, req.KeyHash[:], issuer[:], issued.NotBefore); err != nil {
		f.t.Fatalf("record a certificate: %v", err)
	}
	return mustParse(f.t, issued.DER)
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

func (f *fixture) code(s tenant.Scope, name string) Code {
	f.t.Helper()
	code, err := f.svc.IssueCode(ctx, s, name)
	if err != nil {
		f.t.Fatalf("IssueCode(%q): %v", name, err)
	}
	return code
}

// enrolled is a Worker as the machine holds it: its record, its certificate
// and the key that never left it.
type enrolled struct {
	Worker
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func (e enrolled) tls() *tls.Certificate {
	return &tls.Certificate{Certificate: [][]byte{e.cert.Raw}, PrivateKey: e.key}
}

func (f *fixture) enroll(s tenant.Scope, name string) enrolled {
	f.t.Helper()
	return f.enrollWith(f.svc, s, name)
}

// enrollWith enrolls through svc, which may hold another CA than f.svc.
func (f *fixture) enrollWith(svc *Service, s tenant.Scope, name string) enrolled {
	f.t.Helper()
	key := newKey(f.t)
	got, err := svc.Enroll(ctx, f.code(s, name).Code, signingRequest(f.t, key, nil))
	if err != nil {
		f.t.Fatalf("Enroll(%q): %v", name, err)
	}
	return enrolled{Worker: got.Worker, cert: mustParse(f.t, got.Certificate.DER), key: key}
}

func (f *fixture) count(s tenant.Scope, sql string, args ...any) int {
	f.t.Helper()
	var n int
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error { return tx.QueryRow(ctx, sql, args...).Scan(&n) })
	if err != nil {
		f.t.Fatalf("count %q: %v", sql, err)
	}
	return n
}

// exec runs one statement as the application in scope s.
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
// to arrange or inspect what the application cannot reach.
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

// expireCodes makes every waiting code look an hour old.
func (f *fixture) expireCodes() {
	f.t.Helper()
	f.asOwner([]string{"worker_enrollment_codes"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE worker_enrollment_codes
			 SET created_at = created_at - interval '1 hour', expires_at = expires_at - interval '1 hour'
			 WHERE used_at IS NULL`)
		return err
	})
}

func (f *fixture) revoke(s tenant.Scope, id tenant.ID) Worker {
	f.t.Helper()
	worker, replayed, err := f.svc.Revoke(ctx, s, revocation(id), id)
	if err != nil || replayed {
		f.t.Fatalf("Revoke: replayed=%v err=%v", replayed, err)
	}
	return worker
}

// revocation describes a revoke request with a fresh Idempotency-Key.
func revocation(id tenant.ID) tenant.Mutation {
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		panic(err)
	}
	return tenant.Mutation{
		Key: "key-" + hex.EncodeToString(raw), Method: "POST",
		Path: "/v1/workers/" + tenant.FormatID(id) + "/revoke", BodyHash: sha256.Sum256(nil),
	}
}

func wantIs(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: err = %v, want %v", what, err, want)
	}
}

func wantInput(t *testing.T, what string, err error, field string) {
	t.Helper()
	var input *tenant.InputError
	if !errors.As(err, &input) || input.Field != field {
		t.Fatalf("%s: err = %v, want an input error on %s", what, err, field)
	}
}

// wantSQL checks the SQLSTATE and, when constraint is not empty, the
// constraint the database refused with.
func wantSQL(t *testing.T, what string, err error, code, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code || (constraint != "" && pgErr.ConstraintName != constraint) {
		t.Fatalf("%s: err = %v, want SQLSTATE %s %s", what, err, code, constraint)
	}
}

const (
	denied         = "42501" // insufficient privilege, or a row security policy
	checkViolation = "23514"
)

// Acceptance: a one-time code is refused when reused and when expired.
func TestEnrollmentCodeWorksOnce(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	workers := func() int { return f.count(alice, `SELECT count(*) FROM workers`) }

	before := time.Now()
	code := f.code(alice, "  laptop ")
	if code.ExpiresAt.Before(before.Add(CodeTTL-time.Minute)) || code.ExpiresAt.After(time.Now().Add(CodeTTL+time.Second)) {
		t.Fatalf("the code expires at %s, want %s from now", code.ExpiresAt, CodeTTL)
	}
	if CodeTTL != 10*time.Minute {
		t.Fatalf("CodeTTL = %s; the Worker specification says 10 minutes", CodeTTL)
	}
	// Only the hash is stored, and the code is in no audit record.
	hash, ok := codeHash(code.Code)
	if !ok {
		t.Fatalf("the issued code does not parse")
	}
	f.asOwner([]string{"worker_enrollment_codes", "audit_log"}, func(tx pgx.Tx) error {
		var stored, leaked int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM worker_enrollment_codes WHERE code_hash = $1`, hash).Scan(&stored); err != nil {
			return err
		}
		plain := strings.ReplaceAll(code.Code, "-", "")
		if err := tx.QueryRow(ctx,
			`SELECT (SELECT count(*) FROM worker_enrollment_codes c WHERE c::text ILIKE '%' || $1 || '%' OR c::text ILIKE '%' || $2 || '%')
			      + (SELECT count(*) FROM audit_log a WHERE a::text ILIKE '%' || $1 || '%' OR a::text ILIKE '%' || $2 || '%')`,
			code.Code, plain).Scan(&leaked); err != nil {
			return err
		}
		if stored != 1 || leaked != 0 {
			t.Errorf("rows with the hash = %d, rows with the code in clear = %d; want 1 and 0", stored, leaked)
		}
		return nil
	})

	first := newKey(t)
	got, err := f.svc.Enroll(ctx, code.Code, signingRequest(t, first, nil))
	if err != nil {
		t.Fatalf("Enroll: %v", err)
	}
	w := got.Worker
	if w.Name != "laptop" || w.TenantID != alice.TenantID || w.OwnerUserID != alice.UserID || w.Status != StatusActive || w.RevokedAt != nil {
		t.Fatalf("the worker = %+v", w)
	}
	cert := mustParse(t, got.Certificate.DER)
	if id, ok := identityOf(cert); !ok || id != (Identity{TenantID: alice.TenantID, WorkerID: w.ID}) {
		t.Fatalf("the certificate names %+v", id)
	}
	if !verifies(f.ca, cert, time.Now()) || string(got.CABundlePEM) != string(f.ca.BundlePEM()) {
		t.Fatal("the certificate does not verify under the CA, or the bundle is not the CA's")
	}
	if w.CertFingerprint != hex.EncodeToString(got.Certificate.Fingerprint[:]) || w.CertNotAfter == nil || !w.CertNotAfter.Equal(cert.NotAfter) {
		t.Fatalf("the worker reports certificate %s until %v", w.CertFingerprint, w.CertNotAfter)
	}
	if left := time.Until(cert.NotAfter); left > CertificateLifetime || left < CertificateLifetime-time.Minute {
		t.Fatalf("the certificate is valid for %s, want %s", left, CertificateLifetime)
	}

	// Used once, in any spelling.
	for _, spelling := range []string{code.Code, strings.ToUpper(code.Code), strings.ReplaceAll(code.Code, "-", ""), " " + code.Code + " "} {
		_, err := f.svc.Enroll(ctx, spelling, signingRequest(t, newKey(t), nil))
		wantIs(t, "a used code", err, ErrInvalidCode)
	}
	// A code is accepted in any case, with or without separators.
	loose := f.code(alice, "desktop")
	if _, err := f.svc.Enroll(ctx, " "+strings.ToUpper(strings.ReplaceAll(loose.Code, "-", " "))+" ", signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatalf("a code typed in upper case with spaces: %v", err)
	}

	// Expired.
	late := f.code(alice, "late")
	f.expireCodes()
	_, err = f.svc.Enroll(ctx, late.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "an expired code", err, ErrInvalidCode)

	// Never issued, or not a code at all.
	_, unknownHash, err := newCode()
	if err != nil {
		t.Fatal(err)
	}
	unknown, _, _ := newCode()
	_ = unknownHash
	for _, bad := range []string{unknown, "", "abcd", "abcd-efgh", strings.Repeat("a", 64), code.Code + "a", "'; DROP TABLE workers; --"} {
		_, err := f.svc.Enroll(ctx, bad, signingRequest(t, newKey(t), nil))
		wantIs(t, fmt.Sprintf("code %q", bad), err, ErrInvalidCode)
	}
	if n := workers(); n != 2 {
		t.Fatalf("%d workers after the refusals, want 2", n)
	}

	// A request that fails does not use up the code.
	retry := f.code(alice, "retry")
	_, err = f.svc.Enroll(ctx, retry.Code, "not a signing request")
	wantInput(t, "a bad signing request", err, "csr")
	_, err = f.svc.Enroll(ctx, retry.Code, signingRequest(t, first, nil))
	wantIs(t, "a key that already has a certificate", err, ErrKeyReused)
	if n := workers(); n != 2 {
		t.Fatalf("%d workers after the failed requests, want 2", n)
	}
	if _, err := f.svc.Enroll(ctx, retry.Code, signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatalf("the code after two failed requests: %v", err)
	}

	for action, want := range map[string]int{"worker.enrollment_code_issued": 4, "worker.enrolled": 3} {
		if got := f.count(alice, `SELECT count(*) FROM audit_log WHERE action = $1 AND actor_user_id = $2`, action, alice.UserID); got != want {
			t.Errorf("audit records %s = %d, want %d", action, got, want)
		}
	}
}

// Several Workers presenting one code at the same moment: one is enrolled.
func TestOneCodeEnrollsOneWorkerUnderRace(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	const rounds, clients = 6, 8
	for round := 0; round < rounds; round++ {
		code := f.code(alice, fmt.Sprintf("round-%d", round))
		requests := make([]string, clients)
		for i := range requests {
			requests[i] = signingRequest(t, newKey(t), nil)
		}
		errs := make([]error, clients)
		var wg sync.WaitGroup
		for i := range requests {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = f.svc.Enroll(ctx, code.Code, requests[i])
			}()
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			if err == nil {
				ok++
			} else {
				wantIs(t, "a losing request", err, ErrInvalidCode)
			}
		}
		if ok != 1 {
			t.Fatalf("round %d: %d of %d requests with one code were enrolled", round, ok, clients)
		}
	}
	if n := f.count(alice, `SELECT count(*) FROM workers`); n != rounds {
		t.Fatalf("%d workers, want %d", n, rounds)
	}
	if n := f.count(alice, `SELECT count(*) FROM worker_certificates`); n != rounds {
		t.Fatalf("%d certificates, want %d", n, rounds)
	}
}

func TestEnrollmentCodeLimits(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bobOrg := f.join(org, bob, "member")
	mine := func(s tenant.Scope) int {
		return f.count(s, `SELECT count(*) FROM worker_enrollment_codes WHERE tenant_id = $1 AND user_id = $2`, s.TenantID, s.UserID)
	}

	var codes []Code
	for i := 0; i < MaxLiveCodes; i++ {
		codes = append(codes, f.code(org, fmt.Sprintf("w%d", i)))
	}
	_, err := f.svc.IssueCode(ctx, org, "one too many")
	wantIs(t, "a sixth waiting code", err, ErrTooManyCodes)
	// The limit is per member and per tenant.
	f.code(bobOrg, "bob's")
	f.code(alice, "alice's own tenant")

	// A used code makes room, and dead codes are cleared on the way.
	if _, err := f.svc.Enroll(ctx, codes[0].Code, signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatal(err)
	}
	f.code(org, "after one was used")
	if n := mine(org); n != MaxLiveCodes {
		t.Fatalf("alice has %d code rows in the organization, want %d (the used one cleared)", n, MaxLiveCodes)
	}
	// Expired codes do not count either.
	f.expireCodes()
	f.code(org, "after they expired")
	if n := mine(org); n != 1 {
		t.Fatalf("alice has %d code rows after expiry, want 1", n)
	}
	if n := mine(bobOrg); n != 1 {
		t.Fatalf("bob has %d code rows; another member's dead codes are not alice's to clear", n)
	}

	// Asked for in parallel, the limit still holds.
	f.expireCodes()
	const parallel = 12
	errs := make([]error, parallel)
	var wg sync.WaitGroup
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = f.svc.IssueCode(ctx, org, fmt.Sprintf("p%d", i))
		}()
	}
	wg.Wait()
	issued := 0
	for _, err := range errs {
		if err == nil {
			issued++
		} else {
			wantIs(t, "a request over the limit", err, ErrTooManyCodes)
		}
	}
	if issued != MaxLiveCodes || mine(org) != MaxLiveCodes {
		t.Fatalf("%d codes issued in parallel, %d rows; want %d", issued, mine(org), MaxLiveCodes)
	}

	// Names.
	f.expireCodes()
	for name, bad := range map[string]string{
		"empty": "", "blank": " \t ", "too long": strings.Repeat("가", 101), "control character": "lap\x00top",
		"newline": "lap\ntop", "invalid UTF-8": "lap\xfftop",
	} {
		_, err := f.svc.IssueCode(ctx, org, bad)
		wantInput(t, "name "+name, err, "name")
	}
	f.code(org, strings.Repeat("가", 100))

	// Who may ask.
	outsider := tenant.Scope{TenantID: org.TenantID, UserID: f.user("erin").UserID}
	_, err = f.svc.IssueCode(ctx, outsider, "planted")
	wantIs(t, "someone who is not a member", err, authz.ErrForbidden)
	closed, err := NewService(f.db.App, f.ca, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = closed.IssueCode(ctx, org, "no policy")
	wantIs(t, "an owner without a policy", err, authz.ErrForbidden)
	if _, err := NewService(f.db.App, nil, roles); err == nil {
		t.Fatal("a service without a CA was created")
	}

	// The database holds the lifetime and the issuer, whoever writes.
	raw := sha256.Sum256([]byte("direct"))
	_, err = f.exec(org,
		`INSERT INTO worker_enrollment_codes (code_hash, tenant_id, user_id, worker_name, expires_at)
		 VALUES ($1, $2, $3, 'long', now() + interval '11 minutes')`, raw[:], org.TenantID, org.UserID)
	wantSQL(t, "a code valid for 11 minutes", err, checkViolation, "worker_enrollment_codes_ttl")
	_, err = f.exec(org,
		`INSERT INTO worker_enrollment_codes (code_hash, tenant_id, user_id, worker_name, expires_at)
		 VALUES ($1, $2, $3, 'for bob', now() + interval '5 minutes')`, raw[:], org.TenantID, bob.UserID)
	wantSQL(t, "a code in another member's name", err, denied, "")
	_, err = f.exec(org, `UPDATE worker_enrollment_codes SET expires_at = now() + interval '5 minutes'`)
	wantSQL(t, "extending a code", err, denied, "")
	// A member cannot see or clear another member's codes.
	if n := f.count(bobOrg, `SELECT count(*) FROM worker_enrollment_codes WHERE user_id <> $1`, bob.UserID); n != 0 {
		t.Fatalf("bob sees %d codes of other members", n)
	}
	if n, err := f.exec(bobOrg, `DELETE FROM worker_enrollment_codes`); err != nil || n != 1 {
		// bob's own expired code is his to clear; nothing of alice's goes with it.
		t.Fatalf("bob deleting codes: %d rows, %v; want only his own expired one", n, err)
	}
	if n := mine(org); n != 1 {
		t.Fatalf("alice has %d code rows after bob's delete, want 1", n)
	}
	if n, err := f.exec(org, `DELETE FROM worker_enrollment_codes`); err != nil || n != 0 {
		t.Fatalf("deleting a live code: %d rows, %v; want none", n, err)
	}
}

// A code stops working when its issuer loses the right to enroll.
func TestCodeOfSomeoneWhoLeft(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bobOrg := f.join(org, bob, "member")

	code := f.code(bobOrg, "bob's laptop")
	if err := tenant.RemoveMember(ctx, f.db.App, org, roles, bob.UserID); err != nil {
		t.Fatal(err)
	}
	_, err := f.svc.Enroll(ctx, code.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "the code of a removed member", err, ErrInvalidCode)
	if f.used(code) {
		t.Fatal("the refusal used the code up")
	}

	suspended := f.code(org, "alice's laptop")
	if n, err := f.exec(org, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, org.TenantID); err != nil || n != 1 {
		t.Fatalf("suspend: %d, %v", n, err)
	}
	_, err = f.svc.Enroll(ctx, suspended.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "a code of a suspended tenant", err, ErrInvalidCode)
	if f.used(suspended) {
		t.Fatal("the refusal used the code up")
	}

	// A closed tenant, and a disabled user in a tenant that is active.
	dave, erin := f.user("dave"), f.user("erin")
	closedCode, disabledCode := f.code(dave, "dave's"), f.code(erin, "erin's")
	f.asOwner([]string{"tenants", "users"}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE tenants SET status = 'closed' WHERE id = $1`, dave.TenantID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE users SET status = 'disabled' WHERE id = $1`, erin.UserID)
		return err
	})
	_, err = f.svc.Enroll(ctx, closedCode.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "a code of a closed tenant", err, ErrInvalidCode)
	_, err = f.svc.Enroll(ctx, disabledCode.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "a code of a disabled user", err, ErrInvalidCode)
	if f.used(closedCode) || f.used(disabledCode) {
		t.Fatal("a refusal used a code up")
	}
	// The code is good again when its issuer is.
	f.asOwner([]string{"users"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE users SET status = 'active' WHERE id = $1`, erin.UserID)
		return err
	})
	if _, err := f.svc.Enroll(ctx, disabledCode.Code, signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatalf("the code after its issuer was enabled again: %v", err)
	}

	var enrolledWorkers int
	f.asOwner([]string{"workers"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM workers`).Scan(&enrolledWorkers)
	})
	if enrolledWorkers != 1 {
		t.Fatalf("%d workers were enrolled, want only erin's", enrolledWorkers)
	}
	// A Worker learns nothing about the issuer: a role that may not enroll
	// is an invalid code too, not a 403.
	carol := f.user("carol")
	carolCode := f.code(carol, "carol's")
	closed, err := NewService(f.db.App, f.ca, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = closed.Enroll(ctx, carolCode.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "a code whose issuer's role may not enroll", err, ErrInvalidCode)
	// The refusal did not use the code up.
	if _, err := f.svc.Enroll(ctx, carolCode.Code, signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatalf("the code after a refusal: %v", err)
	}
}

// Acceptance: a revoked certificate is refused. VerifyPeer is the check a
// connection goes through.
func TestVerifyPeer(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bobOrg := f.join(org, bob, "member")
	// The reason is the whole sentence and nothing more: it is what the
	// gateway's log says of the refusal.
	rejected := func(what string, cert *x509.Certificate, why reason) {
		t.Helper()
		peer, err := f.svc.VerifyPeer(ctx, cert)
		if !errors.Is(err, ErrCertificateRejected) || RejectionReason(err) != string(why) || err.Error() != ErrCertificateRejected.Error()+": "+string(why) || peer != (Peer{}) {
			t.Fatalf("%s: peer = %+v, err = %v; want a rejection saying %q", what, peer, err, why)
		}
	}
	accepted := func(what string, e enrolled) {
		t.Helper()
		peer, err := f.svc.VerifyPeer(ctx, e.cert)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		want := Peer{
			Identity: Identity{TenantID: e.TenantID, WorkerID: e.ID}, OwnerUserID: e.OwnerUserID,
			Fingerprint: sha256.Sum256(e.cert.Raw), NotAfter: e.cert.NotAfter,
		}
		if peer != want {
			t.Fatalf("%s: peer = %+v, want %+v", what, peer, want)
		}
	}

	laptop, desktop := f.enroll(alice, "laptop"), f.enroll(alice, "desktop")
	accepted("an enrolled worker", laptop)
	accepted("another enrolled worker", desktop)

	// Revoked.
	revoked := f.revoke(alice, laptop.ID)
	if revoked.Status != StatusRevoked || revoked.RevokedAt == nil {
		t.Fatalf("revoked worker = %+v", revoked)
	}
	rejected("a revoked worker", laptop.cert, reasonRevoked)
	accepted("the worker that was not revoked", desktop)
	// A certificate recorded for the Worker after it was revoked. The
	// database lets a member write that row; the Worker's status refuses it.
	late := f.record(alice, laptop.ID, newKey(t), Identity{TenantID: alice.TenantID, WorkerID: laptop.ID})
	rejected("a new certificate of a revoked worker", late, reasonRevoked)

	// One certificate revoked on its own, with its Worker still active.
	single := f.enroll(alice, "single")
	if n, err := f.exec(alice, `UPDATE worker_certificates SET revoked_at = now() WHERE fingerprint = $1`, sha256Of(single.cert.Raw)); err != nil || n != 1 {
		t.Fatalf("revoking one certificate: %d rows, %v", n, err)
	}
	rejected("a revoked certificate of an active worker", single.cert, reasonRevoked)
	accepted("after another worker's certificate was revoked", desktop)

	// Signed by this CA, but never recorded: a stolen CA key alone is not enough.
	unrecorded, err := f.ca.issue(mustRequest(t, newKey(t)), Identity{TenantID: alice.TenantID, WorkerID: desktop.ID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	rejected("a certificate that was never recorded", mustParse(t, unrecorded.DER), reasonUnknown)

	// Signed by another CA, for a real worker.
	stranger, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	forged, err := stranger.issue(mustRequest(t, newKey(t)), Identity{TenantID: alice.TenantID, WorkerID: desktop.ID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	rejected("a certificate of another CA", mustParse(t, forged.DER), reasonUntrusted)
	rejected("the CA certificate itself", f.ca.cert, reasonNoWorker)
	rejected("no certificate", nil, reasonNone)

	// Recorded, but for another worker than the one it names.
	misnamed := f.record(alice, desktop.ID, newKey(t), Identity{TenantID: alice.TenantID, WorkerID: single.ID})
	rejected("a certificate recorded for another worker", misnamed, reasonMisnamed)
	// Recorded for the right Worker, but naming another tenant.
	elsewhere := f.record(alice, desktop.ID, newKey(t), Identity{TenantID: org.TenantID, WorkerID: desktop.ID})
	rejected("a certificate that names another tenant", elsewhere, reasonMisnamed)
	accepted("the worker those rows were recorded for", desktop)

	// Past its validity period, by the certificate and by the registry.
	f.svc.Now = func() time.Time { return time.Now().Add(CertificateLifetime + time.Minute) }
	rejected("a certificate after its period", desktop.cert, reasonUntrusted)
	f.svc.Now = func() time.Time { return time.Now().Add(-time.Hour) }
	rejected("a certificate before its period", desktop.cert, reasonUntrusted)
	f.svc.Now = nil
	accepted("with the clock back", desktop)
	old := f.enroll(alice, "old")
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`UPDATE worker_certificates
			 SET not_before = not_before - interval '8 days', not_after = not_after - interval '8 days', issued_at = issued_at - interval '8 days'
			 WHERE fingerprint = $1`, sha256Of(old.cert.Raw))
		return err
	})
	rejected("a certificate the registry holds as expired", old.cert, reasonExpired)

	// The owner is no longer a member, or the tenant or the owner is not active.
	bobs := f.enroll(bobOrg, "bob's")
	accepted("a member's worker", bobs)
	if err := tenant.RemoveMember(ctx, f.db.App, org, roles, bob.UserID); err != nil {
		t.Fatal(err)
	}
	rejected("the worker of a removed member", bobs.cert, reasonOwnerGone)
	// Known limit (ADR-011): removal blocks the Worker without revoking it,
	// so the same certificate works again if the member is added back.
	f.join(org, bob, "member")
	accepted("the worker of a member who was added back", bobs)
	if err := tenant.RemoveMember(ctx, f.db.App, org, roles, bob.UserID); err != nil {
		t.Fatal(err)
	}
	rejected("the worker of a member removed again", bobs.cert, reasonOwnerGone)

	shared := f.enroll(org, "shared")
	accepted("the owner's worker in the organization", shared)
	if _, err := f.exec(org, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, org.TenantID); err != nil {
		t.Fatal(err)
	}
	rejected("a worker of a suspended tenant", shared.cert, reasonOwnerGone)
	accepted("a worker of another tenant of the same owner", desktop)

	f.asOwner([]string{"users"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE users SET status = 'disabled' WHERE id = $1`, alice.UserID)
		return err
	})
	rejected("a worker of a disabled user", desktop.cert, reasonOwnerGone)

	// When the check cannot be made the answer is an error, not a pass,
	// and not a rejection either.
	gone, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := f.svc.VerifyPeer(gone, desktop.cert); err == nil || errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("with the database unreachable: err = %v, want an error that is not a rejection", err)
	}
}

func sha256Of(raw []byte) []byte {
	sum := sha256.Sum256(raw)
	return sum[:]
}

// Acceptance: a revoked certificate cannot connect. A real mutual TLS
// handshake, with VerifyPeer where the gateway will put it (P1-001B).
func TestRevokedCertificateCannotConnect(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop, desktop := f.enroll(alice, "laptop"), f.enroll(alice, "desktop")

	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	var lastRefusal error
	var mu sync.Mutex
	server.TLS = &tls.Config{
		MinVersion: tls.VersionTLS13,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  f.ca.Pool(),
		VerifyConnection: func(state tls.ConnectionState) error {
			_, err := f.svc.VerifyPeer(ctx, state.PeerCertificates[0])
			mu.Lock()
			lastRefusal = err
			mu.Unlock()
			return err
		},
	}
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	connect := func(cert *tls.Certificate) error {
		config := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13}
		if cert != nil {
			// Send the certificate whatever CAs the server names.
			config.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) { return cert, nil }
		}
		client := &http.Client{Transport: &http.Transport{TLSClientConfig: config, DisableKeepAlives: true}, Timeout: 10 * time.Second}
		resp, err := client.Get(server.URL)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			return fmt.Errorf("status %d", resp.StatusCode)
		}
		return nil
	}

	if err := connect(laptop.tls()); err != nil {
		t.Fatalf("an enrolled worker cannot connect: %v", err)
	}
	if err := connect(nil); err == nil {
		t.Fatal("a client without a certificate connected")
	}

	f.revoke(alice, laptop.ID)
	if err := connect(laptop.tls()); err == nil {
		t.Fatal("a revoked worker connected")
	}
	mu.Lock()
	if !errors.Is(lastRefusal, ErrCertificateRejected) || !strings.Contains(lastRefusal.Error(), "revoked") {
		t.Fatalf("the server refused with %v, want a revocation", lastRefusal)
	}
	mu.Unlock()
	if err := connect(desktop.tls()); err != nil {
		t.Fatalf("the worker that was not revoked cannot connect: %v", err)
	}

	// A certificate of another CA, and one this CA signed but never recorded.
	stranger, err := InitAuthority(filepath.Join(t.TempDir(), "ca"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for name, ca := range map[string]*Authority{"another CA": stranger, "this CA, unrecorded": f.ca} {
		key := newKey(t)
		issued, err := ca.issue(mustRequest(t, key), Identity{TenantID: alice.TenantID, WorkerID: desktop.ID}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := connect(&tls.Certificate{Certificate: [][]byte{issued.DER}, PrivateKey: key}); err == nil {
			t.Fatalf("a certificate of %s connected", name)
		}
	}
	// The right certificate with the wrong key: the handshake itself fails.
	if err := connect(&tls.Certificate{Certificate: [][]byte{desktop.cert.Raw}, PrivateKey: newKey(t)}); err == nil {
		t.Fatal("a certificate without its key connected")
	}
}

// Decision (2026-12-19): a member sees and revokes their own Workers; an
// owner or admin sees and revokes every Worker of the tenant.
func TestWorkerVisibilityAndRevocation(t *testing.T) {
	f := setup(t)
	alice, bob, carol, dave := f.user("alice"), f.user("bob"), f.user("carol"), f.user("dave")
	org := f.org(alice, "acme")
	bobOrg, carolOrg, daveOrg := f.join(org, bob, "admin"), f.join(org, carol, "member"), f.join(org, dave, "member")

	c1, c2 := f.enroll(carolOrg, "carol-1"), f.enroll(carolOrg, "carol-2")
	d1 := f.enroll(daveOrg, "dave-1")
	a1 := f.enroll(org, "alice-1")
	personal := f.enroll(carol, "carol-home")

	names := func(s tenant.Scope) string {
		t.Helper()
		workers, next, err := f.svc.List(ctx, s, tenant.ID{}, 50)
		if err != nil || next != (tenant.ID{}) {
			t.Fatalf("List: next=%v err=%v", next, err)
		}
		var out []string
		for _, w := range workers {
			if w.TenantID != s.TenantID {
				t.Fatalf("a worker of another tenant was listed: %+v", w)
			}
			out = append(out, w.Name)
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	for who, tt := range map[string]struct {
		scope tenant.Scope
		want  string
	}{
		"member carol":           {carolOrg, "carol-1,carol-2"},
		"member dave":            {daveOrg, "dave-1"},
		"admin bob":              {bobOrg, "alice-1,carol-1,carol-2,dave-1"},
		"owner alice":            {org, "alice-1,carol-1,carol-2,dave-1"},
		"carol in her own":       {carol, "carol-home"},
		"dave in his own tenant": {dave, ""},
	} {
		if got := names(tt.scope); got != tt.want {
			t.Errorf("%s sees %q, want %q", who, got, tt.want)
		}
	}

	// Pages, in id order, carrying the newest certificate.
	var paged []Worker
	after := tenant.ID{}
	for page := 0; ; page++ {
		workers, next, err := f.svc.List(ctx, bobOrg, after, 3)
		if err != nil || len(workers) > 3 || page > 2 {
			t.Fatalf("page %d: %d workers, %v", page, len(workers), err)
		}
		paged = append(paged, workers...)
		if after = next; next == (tenant.ID{}) {
			break
		}
	}
	if len(paged) != 4 || !sort.SliceIsSorted(paged, func(i, j int) bool { return string(paged[i].ID[:]) < string(paged[j].ID[:]) }) {
		t.Fatalf("paging returned %d workers, or out of order", len(paged))
	}
	for _, w := range paged {
		if w.ID == c1.ID && (w.CertFingerprint != hex.EncodeToString(sha256Of(c1.cert.Raw)) || w.CertNotAfter == nil || !w.CertNotAfter.Equal(c1.cert.NotAfter)) {
			t.Fatalf("the listed certificate of carol-1 = %s until %v", w.CertFingerprint, w.CertNotAfter)
		}
	}
	for _, limit := range []int{0, -1, tenant.MaxPageSize + 1} {
		_, _, err := f.svc.List(ctx, org, tenant.ID{}, limit)
		wantInput(t, fmt.Sprintf("limit %d", limit), err, "limit")
	}

	accepted := func(e enrolled) bool { _, err := f.svc.VerifyPeer(ctx, e.cert); return err == nil }

	// A member cannot revoke, or learn of, a Worker that is not theirs.
	_, _, err := f.svc.Revoke(ctx, carolOrg, revocation(d1.ID), d1.ID)
	wantIs(t, "a member revoking another member's worker", err, tenant.ErrNotFound)
	_, _, err = f.svc.Revoke(ctx, carolOrg, revocation(a1.ID), a1.ID)
	wantIs(t, "a member revoking the owner's worker", err, tenant.ErrNotFound)
	_, _, err = f.svc.Revoke(ctx, carolOrg, revocation(tenant.ID{7}), tenant.ID{7})
	wantIs(t, "a worker that does not exist", err, tenant.ErrNotFound)
	// Nor one of another tenant, even their own.
	_, _, err = f.svc.Revoke(ctx, carolOrg, revocation(personal.ID), personal.ID)
	wantIs(t, "a worker of another tenant", err, tenant.ErrNotFound)
	_, _, err = f.svc.Revoke(ctx, alice, revocation(c1.ID), c1.ID)
	wantIs(t, "an organization's worker from a personal tenant", err, tenant.ErrNotFound)
	for _, e := range []enrolled{c1, c2, d1, a1, personal} {
		if !accepted(e) {
			t.Fatalf("worker %s is refused after revocations that were themselves refused", e.Name)
		}
	}
	if n := f.count(org, `SELECT count(*) FROM workers WHERE status = 'active' AND revoked_at IS NULL`); n != 4 {
		t.Fatalf("%d active workers in the organization after refused revocations, want 4", n)
	}
	if n := f.count(org, `SELECT count(*) FROM audit_log WHERE action = 'worker.revoked'`); n != 0 {
		t.Fatalf("%d revocations were recorded for requests that were refused", n)
	}

	// Their own they may, and the request can be repeated.
	request := revocation(c1.ID)
	first, replayed, err := f.svc.Revoke(ctx, carolOrg, request, c1.ID)
	if err != nil || replayed || first.Status != StatusRevoked || first.RevokedAt == nil || first.ID != c1.ID {
		t.Fatalf("carol revoking her own: %+v replayed=%v err=%v", first, replayed, err)
	}
	again, replayed, err := f.svc.Revoke(ctx, carolOrg, request, c1.ID)
	if err != nil || !replayed || again.ID != first.ID || again.Status != StatusRevoked || !again.RevokedAt.Equal(*first.RevokedAt) {
		t.Fatalf("the same request again: %+v replayed=%v err=%v", again, replayed, err)
	}
	changed := request
	changed.BodyHash = sha256.Sum256([]byte("{}"))
	_, _, err = f.svc.Revoke(ctx, carolOrg, changed, c1.ID)
	wantIs(t, "the same key with another body", err, tenant.ErrKeyReused)
	// A new request for a revoked Worker changes nothing.
	later, replayed, err := f.svc.Revoke(ctx, bobOrg, revocation(c1.ID), c1.ID)
	if err != nil || replayed || !later.RevokedAt.Equal(*first.RevokedAt) {
		t.Fatalf("revoking a revoked worker: %+v replayed=%v err=%v", later, replayed, err)
	}
	if accepted(c1) || !accepted(c2) {
		t.Fatal("after carol revoked carol-1: carol-1 is accepted, or carol-2 is not")
	}

	// An admin and the owner may revoke anyone's.
	if w := f.revoke(bobOrg, d1.ID); w.Status != StatusRevoked || accepted(d1) {
		t.Fatalf("the admin revoking dave's: %+v", w)
	}
	if w := f.revoke(org, c2.ID); w.Status != StatusRevoked || accepted(c2) {
		t.Fatalf("the owner revoking carol's: %+v", w)
	}
	if !accepted(a1) || !accepted(personal) {
		t.Fatal("a worker nobody revoked is refused")
	}

	// One audit record per revocation, in the name of who did it.
	for who, tt := range map[string]struct {
		actor tenant.ID
		want  int
	}{"carol": {carol.UserID, 1}, "bob": {bob.UserID, 1}, "alice": {alice.UserID, 1}, "dave": {dave.UserID, 0}} {
		if got := f.count(org, `SELECT count(*) FROM audit_log WHERE action = 'worker.revoked' AND actor_user_id = $1`, tt.actor); got != tt.want {
			t.Errorf("%s has %d worker.revoked records, want %d", who, got, tt.want)
		}
	}
	if got := f.count(org, `SELECT count(*) FROM workers WHERE status = 'revoked' AND revoked_by IS NOT NULL AND revoked_at IS NOT NULL`); got != 3 {
		t.Errorf("%d workers are recorded as revoked, want 3", got)
	}

	// Without a membership, nothing; and no replay of an earlier result.
	outsider := tenant.Scope{TenantID: org.TenantID, UserID: f.user("erin").UserID}
	_, _, err = f.svc.List(ctx, outsider, tenant.ID{}, 10)
	wantIs(t, "an outsider listing", err, authz.ErrForbidden)
	_, _, err = f.svc.Revoke(ctx, outsider, revocation(a1.ID), a1.ID)
	wantIs(t, "an outsider revoking", err, authz.ErrForbidden)
	if err := tenant.RemoveMember(ctx, f.db.App, org, roles, carol.UserID); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.svc.Revoke(ctx, carolOrg, request, c1.ID)
	wantIs(t, "a removed member repeating her request", err, authz.ErrForbidden)
	_, _, err = f.svc.List(ctx, carolOrg, tenant.ID{}, 10)
	wantIs(t, "a removed member listing", err, authz.ErrForbidden)
	if !accepted(a1) {
		t.Fatal("the owner's worker is refused")
	}
}

// What the database itself holds, whatever the application does.
func TestDatabaseGuardsWorkers(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bobOrg := f.join(org, bob, "member")
	laptop := f.enroll(org, "laptop")
	f.enroll(bobOrg, "bob's")
	f.code(org, "waiting")
	fingerprint := sha256Of(laptop.cert.Raw)

	// No table has a column that could hold a private key or a code.
	want := map[string]string{
		"workers":                 "created_at,enrollment_trace,id,name,owner_user_id,revoked_at,revoked_by,status,tenant_id",
		"worker_enrollment_codes": "code_hash,created_at,expires_at,tenant_id,used_at,user_id,worker_id,worker_name",
		"worker_certificates":     "fingerprint,issued_at,issuer_fingerprint,not_after,not_before,public_key_hash,renewed_from,revoked_at,serial,tenant_id,worker_id",
	}
	for table, columns := range want {
		var got string
		if err := f.db.Owner.QueryRow(ctx,
			`SELECT string_agg(column_name, ',' ORDER BY column_name) FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = $1`, table).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != columns {
			t.Errorf("%s has columns %s, want %s", table, got, columns)
		}
	}

	// Another tenant, and no scope at all, reach nothing.
	stranger := f.user("erin")
	for _, scope := range []tenant.Scope{stranger, {}, {TenantID: org.TenantID}, {UserID: alice.UserID}, {TenantID: org.TenantID, UserID: stranger.UserID}} {
		for _, table := range []string{"workers", "worker_enrollment_codes", "worker_certificates"} {
			if n := f.count(scope, `SELECT count(*) FROM `+table); n != 0 {
				t.Errorf("scope %+v sees %d rows of %s", scope, n, table)
			}
		}
		_, err := f.exec(scope,
			`INSERT INTO workers (tenant_id, id, owner_user_id, name) VALUES ($1, uuidv7(), $2, 'planted')`, org.TenantID, alice.UserID)
		wantSQL(t, fmt.Sprintf("scope %+v inserting a worker", scope), err, denied, "")
		if n, err := f.exec(scope, `UPDATE workers SET status = 'revoked', revoked_at = now(), revoked_by = $1`, alice.UserID); err != nil || n != 0 {
			t.Errorf("scope %+v revoking: %d rows, %v", scope, n, err)
		}
	}

	// Presenting a certificate shows that certificate and its worker only.
	err := pgx.BeginFunc(ctx, f.db.App, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, fingerprint); err != nil {
			return err
		}
		var certs, workers, codes int
		if err := tx.QueryRow(ctx,
			`SELECT (SELECT count(*) FROM worker_certificates), (SELECT count(*) FROM workers), (SELECT count(*) FROM worker_enrollment_codes)`).
			Scan(&certs, &workers, &codes); err != nil {
			return err
		}
		if certs != 1 || workers != 1 || codes != 0 {
			t.Errorf("presenting one certificate shows %d certificates, %d workers, %d codes; want 1, 1, 0", certs, workers, codes)
		}
		tag, err := tx.Exec(ctx, `UPDATE worker_certificates SET revoked_at = now()`)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("presenting a certificate allows revoking: %d rows, %v", tag.RowsAffected(), err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// A member owns what they enroll, in their own name only.
	_, err = f.exec(bobOrg,
		`INSERT INTO workers (tenant_id, id, owner_user_id, name) VALUES ($1, uuidv7(), $2, 'in the owner''s name')`, org.TenantID, alice.UserID)
	wantSQL(t, "a worker in another member's name", err, denied, "")

	// The reference to the enrollment's trace comes from a setting of the
	// transaction (ADR-024). One that is no trace reference stops the
	// insert: nothing else is kept in that column, and the gateway and its
	// log read it.
	for _, reference := range []string{"private-fixture", strings.Repeat("a", 32), strings.Repeat("A", 32) + "/" + strings.Repeat("a", 16)} {
		err = tenant.InScope(ctx, f.db.App, bobOrg, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.enrollment_trace', $1, true)`, reference); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO workers (tenant_id, id, owner_user_id, name) VALUES ($1, uuidv7(), $2, 'traced')`, org.TenantID, bob.UserID)
			return err
		})
		wantSQL(t, "a worker whose trace reference is "+reference, err, checkViolation, "workers_trace_format")
	}

	// Identity and the certificate record cannot be rewritten or deleted.
	for what, stmt := range map[string]string{
		"changing the trace":        `UPDATE workers SET enrollment_trace = ''`,
		"renaming a worker":         `UPDATE workers SET name = 'other'`,
		"moving a worker":           `UPDATE workers SET owner_user_id = '` + tenant.FormatID(bob.UserID) + `'`,
		"deleting a worker":         `DELETE FROM workers`,
		"deleting a certificate":    `DELETE FROM worker_certificates`,
		"extending a certificate":   `UPDATE worker_certificates SET not_after = not_after + interval '1 year'`,
		"moving a certificate":      `UPDATE worker_certificates SET worker_id = uuidv7()`,
		"rewriting a fingerprint":   `UPDATE worker_certificates SET fingerprint = public_key_hash`,
		"changing a code's owner":   `UPDATE worker_enrollment_codes SET user_id = '` + tenant.FormatID(bob.UserID) + `'`,
		"truncating the registry":   `TRUNCATE worker_certificates`,
		"lifting row security":      `ALTER TABLE workers DISABLE ROW LEVEL SECURITY`,
		"backdating a worker":       `UPDATE workers SET created_at = now() - interval '1 year'`,
		"backdating a certificate":  `UPDATE worker_certificates SET issued_at = now() - interval '1 year'`,
		"rewriting a code's expiry": `UPDATE worker_enrollment_codes SET created_at = now()`,
	} {
		_, err := f.exec(org, stmt)
		wantSQL(t, what, err, denied, "")
	}

	// A used code stays used: neither its issuer nor whoever holds the code
	// can make it work again, and nobody but its holder can use one up.
	spent := f.code(org, "spent")
	if _, err := f.svc.Enroll(ctx, spent.Code, signingRequest(t, newKey(t), nil)); err != nil {
		t.Fatal(err)
	}
	if n, err := f.exec(org, `UPDATE worker_enrollment_codes SET used_at = NULL, worker_id = NULL`); err != nil || n != 0 {
		t.Errorf("the issuer resetting codes: %d rows, %v; want none", n, err)
	}
	if n, err := f.exec(org, `UPDATE worker_enrollment_codes SET used_at = now(), worker_id = $1`, laptop.ID); err != nil || n != 0 {
		t.Errorf("using up a code without presenting it: %d rows, %v; want none", n, err)
	}
	spentHash, _ := codeHash(spent.Code)
	err = pgx.BeginFunc(ctx, f.db.App, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, spentHash); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE worker_enrollment_codes SET used_at = NULL, worker_id = NULL`)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("the holder resetting a used code: %d rows, %v; want none", tag.RowsAffected(), err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.svc.Enroll(ctx, spent.Code, signingRequest(t, newKey(t), nil))
	wantIs(t, "the code after the attempts to reset it", err, ErrInvalidCode)

	// Spent codes are cleared by their issuer only. Bob has one of his own;
	// alice's stays (her earlier one went when she issued the next code). A
	// code that is still waiting is nobody's to delete.
	if n, err := f.exec(bobOrg, `DELETE FROM worker_enrollment_codes`); err != nil || n != 1 {
		t.Errorf("a member deleting every code: %d rows, %v; want only their own spent code", n, err)
	}
	if n, err := f.exec(org, `DELETE FROM worker_enrollment_codes`); err != nil || n != 1 {
		t.Errorf("the issuer deleting every code: %d rows, %v; want the spent one", n, err)
	}
	if n := f.count(org, `SELECT count(*) FROM worker_enrollment_codes WHERE used_at IS NULL`); n != 1 {
		t.Errorf("%d waiting codes are left, want 1", n)
	}

	// A certificate is recorded in the scope of its tenant only.
	for _, scope := range []tenant.Scope{stranger, {}} {
		planted := make([]byte, 32)
		if _, err := rand.Read(planted); err != nil {
			t.Fatal(err)
		}
		_, err := f.exec(scope,
			`INSERT INTO worker_certificates (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
			 VALUES ($1, $2, $3, $4, $1, $1, now(), now() + interval '1 hour')`,
			planted, org.TenantID, laptop.ID, planted[:16])
		wantSQL(t, fmt.Sprintf("scope %+v recording a certificate for another tenant's worker", scope), err, denied, "")
	}

	// The lifetime holds for a certificate written directly.
	insert := func(lifetime string) error {
		hash := make([]byte, 32)
		if _, err := rand.Read(hash); err != nil {
			t.Fatal(err)
		}
		_, err := f.exec(org,
			`INSERT INTO worker_certificates (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
			 VALUES ($1, $2, $3, $4, $1, $1, now(), now() + $5::interval)`,
			hash, org.TenantID, laptop.ID, hash[:16], lifetime)
		return err
	}
	wantSQL(t, "a certificate valid for 8 days", insert("192 hours"), checkViolation, "worker_certificates_lifetime")
	wantSQL(t, "a certificate valid for 7 days and a second", insert("168 hours 1 second"), checkViolation, "worker_certificates_lifetime")
	wantSQL(t, "a certificate that ends before it starts", insert("-1 second"), checkViolation, "worker_certificates_lifetime")
	if err := insert("168 hours"); err != nil {
		t.Fatalf("a certificate valid for 7 days: %v", err)
	}
	// The bound is 168 hours whatever the session's time zone. Counted in
	// calendar days it would be an hour short in the week before clocks go
	// forward, and every enrollment would fail. 2027-03-14 is such a day in
	// New York.
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL TIME ZONE 'America/New_York'`); err != nil {
			return err
		}
		at := func(lifetime string) error {
			hash := make([]byte, 32)
			if _, err := rand.Read(hash); err != nil {
				return err
			}
			return pgx.BeginFunc(ctx, tx, func(sp pgx.Tx) error {
				_, err := sp.Exec(ctx,
					`INSERT INTO worker_certificates
					   (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, issued_at, not_before, not_after)
					 VALUES ($1, $2, $3, $4, $1, $1, $5::timestamptz, $5::timestamptz - interval '5 minutes', $5::timestamptz + $6::interval)`,
					hash, org.TenantID, laptop.ID, hash[:16], "2027-03-10 12:00:00+00", lifetime)
				return err
			})
		}
		var zone string
		if err := tx.QueryRow(ctx, `SHOW TIME ZONE`).Scan(&zone); err != nil || zone != "America/New_York" {
			t.Errorf("session time zone = %q (%v)", zone, err)
		}
		if err := at("168 hours"); err != nil {
			t.Errorf("a 7-day certificate across a daylight saving change: %v", err)
		}
		wantSQL(t, "7 days and a second across a daylight saving change", at("168 hours 1 second"), checkViolation, "worker_certificates_lifetime")
		return nil
	})

	// Revocation is one-way, and in the name of who did it.
	_, err = f.exec(org, `UPDATE workers SET status = 'revoked', revoked_at = now(), revoked_by = $2 WHERE id = $1`, laptop.ID, bob.UserID)
	wantSQL(t, "revoking in another member's name", err, denied, "")
	_, err = f.exec(org, `UPDATE workers SET status = 'revoked' WHERE id = $1`, laptop.ID)
	wantSQL(t, "revoking without saying when and who", err, checkViolation, "workers_revocation")
	f.revoke(org, laptop.ID)
	for what, stmt := range map[string]string{
		"reviving a worker":      `UPDATE workers SET status = 'active', revoked_at = NULL, revoked_by = NULL WHERE id = $1`,
		"reviving a certificate": `UPDATE worker_certificates SET revoked_at = NULL WHERE worker_id = $1`,
	} {
		if n, err := f.exec(org, stmt, laptop.ID); err != nil || n != 0 {
			t.Errorf("%s: %d rows, %v; want none", what, n, err)
		}
	}
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("the revoked worker after the attempts: %v", err)
	}
	// Every certificate of the revoked worker is revoked, the directly
	// inserted one included.
	if n := f.count(org, `SELECT count(*) FROM worker_certificates WHERE worker_id = $1 AND revoked_at IS NULL`, laptop.ID); n != 0 {
		t.Fatalf("%d certificates of the revoked worker are not revoked", n)
	}
}

// ADR-011: after a rotation and a restart, Workers enrolled under the old CA
// stay connected until their certificates expire or the old CA is retired,
// and new Workers get certificates of the new CA.
func TestRotationKeepsWorkersConnected(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	before := f.enroll(alice, "before")

	rotated, err := RotateAuthority(f.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := NewService(f.db.App, rotated, roles)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.VerifyPeer(ctx, before.cert); err != nil {
		t.Fatalf("a Worker of the old CA after the rotation: %v", err)
	}
	key := newKey(t)
	got, err := restarted.Enroll(ctx, f.code(alice, "after").Code, signingRequest(t, key, nil))
	if err != nil {
		t.Fatal(err)
	}
	after := mustParse(t, got.Certificate.DER)
	if err := after.CheckSignatureFrom(rotated.cert); err != nil {
		t.Fatalf("the new certificate is not signed by the new CA: %v", err)
	}
	if after.CheckSignatureFrom(f.ca.cert) == nil {
		t.Fatal("the new certificate is signed by the old CA")
	}
	if _, err := restarted.VerifyPeer(ctx, after); err != nil {
		t.Fatalf("a Worker of the new CA: %v", err)
	}
	if string(got.CABundlePEM) != string(rotated.BundlePEM()) || strings.Count(string(got.CABundlePEM), "BEGIN CERTIFICATE") != 2 {
		t.Fatal("the bundle a new Worker gets is not the new CA followed by the old one")
	}
	// The registry says which CA signed what.
	oldCA, newCA := f.ca.Fingerprint(), rotated.Fingerprint()
	for name, tt := range map[string]struct {
		cert   *x509.Certificate
		issuer []byte
	}{"before": {before.cert, oldCA[:]}, "after": {after, newCA[:]}} {
		if n := f.count(alice, `SELECT count(*) FROM worker_certificates WHERE fingerprint = $1 AND issuer_fingerprint = $2`,
			sha256Of(tt.cert.Raw), tt.issuer); n != 1 {
			t.Errorf("the certificate issued %s the rotation is not recorded under its CA", name)
		}
	}
	// A server that was not restarted still signs with the old CA and does
	// not know the new one.
	if _, err := f.svc.VerifyPeer(ctx, after); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("the server that was not restarted and a certificate of the new CA: %v", err)
	}
	// Revocation works across the rotation.
	if _, _, err := restarted.Revoke(ctx, alice, revocation(before.ID), before.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.VerifyPeer(ctx, before.cert); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("a revoked Worker of the old CA: %v", err)
	}

	// The operator retires the old CA: its Workers are refused even though
	// their certificates are recorded and not revoked.
	old := f.enrollWith(f.svc, alice, "old CA, not restarted")
	if _, err := restarted.VerifyPeer(ctx, old.cert); err != nil {
		t.Fatalf("a Worker of the old CA before it is retired: %v", err)
	}
	kept, err := filepath.Glob(filepath.Join(f.dir, trustedDir, "*.crt"))
	if err != nil || len(kept) != 1 {
		t.Fatalf("trusted holds %v (%v)", kept, err)
	}
	if err := os.Remove(kept[0]); err != nil {
		t.Fatal(err)
	}
	retiredCA, err := LoadAuthority(f.dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	retired, err := NewService(f.db.App, retiredCA, roles)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := retired.VerifyPeer(ctx, old.cert); !errors.Is(err, ErrCertificateRejected) || !strings.Contains(err.Error(), "trusted CA") {
		t.Fatalf("a Worker of the retired CA: %v", err)
	}
	if _, err := retired.VerifyPeer(ctx, after); err != nil {
		t.Fatalf("a Worker of the current CA after the old one was retired: %v", err)
	}
}
