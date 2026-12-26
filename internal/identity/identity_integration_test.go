//go:build integration

package identity_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

const (
	passphrase            = "correct horse battery staple"
	insufficientPrivilege = "42501" // row security violation or missing privilege
)

var (
	ctx        = context.Background()
	fastParams = identity.HashParams{Memory: 64, Time: 1, Parallelism: 1}
)

// --- helpers -----------------------------------------------------------------

func newService(t *testing.T, db *testdb.DB) *identity.Service {
	t.Helper()
	svc, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func issue(t *testing.T, db *testdb.DB, resetLoginName string) string {
	t.Helper()
	code, _, err := identity.IssueSetupCode(ctx, db.Owner, resetLoginName)
	if err != nil {
		t.Fatalf("IssueSetupCode(%q): %v", resetLoginName, err)
	}
	return code
}

// bootstrap creates the first identity, alice.
func bootstrap(t *testing.T, db *testdb.DB, svc *identity.Service) identity.Session {
	t.Helper()
	session, err := svc.RedeemSetupCode(ctx, identity.SetupInput{
		Code: issue(t, db, ""), LoginName: "alice", DisplayName: "Alice Kim", Passphrase: passphrase,
	})
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return session
}

func login(t *testing.T, svc *identity.Service) identity.Session {
	t.Helper()
	session, err := svc.Login(ctx, "alice", passphrase)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return session
}

// asOwner runs a statement as the table owner in the scope of one user. The
// tables are under forced row security, so the owner needs the scope too.
func asOwner(t *testing.T, db *testdb.DB, userID tenant.ID, query string, args ...any) {
	t.Helper()
	err := tenant.InScope(ctx, db.Owner, tenant.Scope{UserID: userID}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, query, args...)
		if err == nil && tag.RowsAffected() == 0 {
			return errors.New("no row affected")
		}
		return err
	})
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func count(t *testing.T, db tenant.Beginner, s tenant.Scope, query string, args ...any) int {
	t.Helper()
	var n int
	err := tenant.InScope(ctx, db, s, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, args...).Scan(&n)
	})
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func wantErr(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: err = %v, want %v", what, err, want)
	}
}

func wantInputError(t *testing.T, what string, err error, field string) {
	t.Helper()
	var input *identity.InputError
	if !errors.As(err, &input) || input.Field != field {
		t.Fatalf("%s: err = %v, want InputError on %q", what, err, field)
	}
}

func wantDenied(t *testing.T, what string, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != insufficientPrivilege {
		t.Fatalf("%s: err = %v, want SQLSTATE %s", what, err, insufficientPrivilege)
	}
}

// --- tests -------------------------------------------------------------------

func TestBootstrapCreatesTheFirstIdentityOnce(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	if err := svc.Ready(ctx); err != nil {
		t.Fatalf("Ready: %v", err)
	}

	code, expiresAt, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	if left := time.Until(expiresAt); left <= 0 || left > identity.SetupCodeTTL+time.Minute {
		t.Fatalf("code is valid for %v, want about %v", left, identity.SetupCodeTTL)
	}
	session, err := svc.RedeemSetupCode(ctx, identity.SetupInput{
		Code: code, LoginName: " Alice ", DisplayName: "Alice Kim", Passphrase: passphrase,
	})
	if err != nil {
		t.Fatal(err)
	}
	if session.Token == "" || session.LoginName != "alice" || session.DisplayName != "Alice Kim" ||
		session.TenantType != "personal" || session.Role != "owner" {
		t.Fatalf("unexpected session: %+v", session.Principal)
	}
	if left := time.Until(session.ExpiresAt); left <= 0 || left > identity.AbsoluteTimeout+time.Minute {
		t.Fatalf("session is valid for %v, want about %v", left, identity.AbsoluteTimeout)
	}
	principal, err := svc.Authenticate(ctx, session.Token)
	if err != nil {
		t.Fatal(err)
	}
	if principal.UserID != session.UserID || principal.TenantID != session.TenantID || principal.SessionID != session.SessionID {
		t.Fatalf("Authenticate returned another principal: %+v", principal)
	}

	// The passphrase is stored as an argon2id verifier, the token as a hash.
	scope := session.Scope()
	if n := count(t, db.App, scope, `SELECT count(*) FROM local_credentials WHERE passphrase_hash LIKE '$argon2id$%' AND position($1 in passphrase_hash) = 0`, passphrase); n != 1 {
		t.Fatalf("credential rows holding a verifier only: %d, want 1", n)
	}
	if n := count(t, db.App, scope, `SELECT count(*) FROM sessions WHERE token_hash = convert_to($1, 'UTF8')`, session.Token); n != 0 {
		t.Fatal("the session row stores the token itself")
	}
	for _, action := range []string{"tenant.created", "identity.created", "session.created"} {
		if n := count(t, db.App, scope, `SELECT count(*) FROM audit_log WHERE action = $1`, action); n != 1 {
			t.Errorf("audit records for %s: %d, want 1", action, n)
		}
	}

	// There is no second first identity.
	_, _, err = identity.IssueSetupCode(ctx, db.Owner, "")
	wantErr(t, "second bootstrap code", err, identity.ErrAlreadyBootstrapped)

	// Even a bootstrap code written straight into the table cannot be redeemed.
	raw := []byte("forged-bootstrap-code")[:20]
	hash := sha256.Sum256(raw)
	if _, err := db.Owner.Exec(ctx,
		`INSERT INTO setup_codes (code_hash, purpose, expires_at) VALUES ($1, 'bootstrap', now() + interval '10 minutes')`, hash[:]); err != nil {
		t.Fatal(err)
	}
	forged := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw)
	_, err = svc.RedeemSetupCode(ctx, identity.SetupInput{
		Code: forged, LoginName: "mallory", DisplayName: "Mallory", Passphrase: passphrase,
	})
	wantErr(t, "forged bootstrap code", err, identity.ErrInvalidSetupCode)
	if _, err := svc.Login(ctx, "mallory", passphrase); !errors.Is(err, identity.ErrInvalidCredentials) {
		t.Fatalf("the forged code created an identity: login err = %v", err)
	}
}

func TestSetupCodeIsValidatedBeforeItIsConsumed(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	code := issue(t, db, "")
	valid := identity.SetupInput{Code: code, LoginName: "alice", DisplayName: "Alice Kim", Passphrase: passphrase}

	for name, bad := range map[string]string{
		"empty": "", "malformed": "not-a-code", "unknown": "aaaa-aaaa-aaaa-aaaa-aaaa-aaaa-aaaa-aaaa",
	} {
		in := valid
		in.Code = bad
		_, err := svc.RedeemSetupCode(ctx, in)
		wantErr(t, name+" code", err, identity.ErrInvalidSetupCode)
	}

	// A rejected request must leave the code usable.
	in := valid
	in.Passphrase = "too short"
	_, err := svc.RedeemSetupCode(ctx, in)
	wantInputError(t, "short passphrase", err, "passphrase")
	in = valid
	in.LoginName = ""
	_, err = svc.RedeemSetupCode(ctx, in)
	wantInputError(t, "missing login name", err, "loginName")
	in = valid
	in.DisplayName = " "
	_, err = svc.RedeemSetupCode(ctx, in)
	wantInputError(t, "missing display name", err, "displayName")

	if _, err := svc.RedeemSetupCode(ctx, valid); err != nil {
		t.Fatalf("the code was consumed by a rejected request: %v", err)
	}
	_, err = svc.RedeemSetupCode(ctx, valid)
	wantErr(t, "second use", err, identity.ErrInvalidSetupCode)
}

func TestSetupCodeExpiresAndIsSuperseded(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)

	first := issue(t, db, "")
	second := issue(t, db, "")
	_, err := svc.RedeemSetupCode(ctx, identity.SetupInput{Code: first, LoginName: "alice", DisplayName: "Alice", Passphrase: passphrase})
	wantErr(t, "superseded code", err, identity.ErrInvalidSetupCode)

	if _, err := db.Owner.Exec(ctx, `UPDATE setup_codes SET expires_at = now() - interval '1 second' WHERE used_at IS NULL`); err != nil {
		t.Fatal(err)
	}
	_, err = svc.RedeemSetupCode(ctx, identity.SetupInput{Code: second, LoginName: "alice", DisplayName: "Alice", Passphrase: passphrase})
	wantErr(t, "expired code", err, identity.ErrInvalidSetupCode)
	if _, err := svc.Login(ctx, "alice", passphrase); !errors.Is(err, identity.ErrInvalidCredentials) {
		t.Fatalf("an identity exists after two rejected codes: login err = %v", err)
	}
}

func TestSetupCodeConcurrentRedemption(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	code := issue(t, db, "")

	const attempts = 8
	errs := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = svc.RedeemSetupCode(ctx, identity.SetupInput{
				Code: code, LoginName: "alice", DisplayName: "Alice", Passphrase: passphrase,
			})
		}()
	}
	wg.Wait()
	succeeded := 0
	for _, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case !errors.Is(err, identity.ErrInvalidSetupCode):
			t.Errorf("unexpected error: %v", err)
		}
	}
	if succeeded != 1 {
		t.Fatalf("%d redemptions succeeded, want exactly 1", succeeded)
	}
}

func TestLoginAndLockout(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first := bootstrap(t, db, svc)

	session, err := svc.Login(ctx, "ALICE", passphrase)
	if err != nil {
		t.Fatalf("login with upper-case name: %v", err)
	}
	if session.UserID != first.UserID || session.Token == first.Token {
		t.Fatal("login did not open a new session for the same user")
	}

	// An unknown name and a wrong passphrase are indistinguishable.
	_, err = svc.Login(ctx, "nobody", passphrase)
	wantErr(t, "unknown login name", err, identity.ErrInvalidCredentials)
	_, err = svc.Login(ctx, "not a valid name", passphrase)
	wantErr(t, "malformed login name", err, identity.ErrInvalidCredentials)

	for i := 1; i <= 5; i++ {
		_, err = svc.Login(ctx, "alice", "wrong passphrase "+strings.Repeat("x", i))
		wantErr(t, "wrong passphrase", err, identity.ErrInvalidCredentials)
	}
	// Locked: the right passphrase is refused too, with the same error as a
	// wrong one, and the attempt is not counted.
	_, err = svc.Login(ctx, "alice", passphrase)
	wantErr(t, "right passphrase while locked", err, identity.ErrInvalidCredentials)
	scope := first.Scope()
	if n := count(t, db.App, scope, `SELECT count(*) FROM local_credentials WHERE locked_until > now() AND locked_until <= now() + interval '1 minute'`); n != 1 {
		t.Fatal("the name is not locked for at most one minute after 5 failures")
	}
	if _, err := svc.Authenticate(ctx, session.Token); err != nil {
		t.Fatalf("the lock ended a session that was already open: %v", err)
	}
	if n := count(t, db.App, scope, `SELECT failed_attempts FROM local_credentials`); n != 5 {
		t.Fatalf("failed_attempts = %d, want 5 (attempts while locked must not count)", n)
	}
	if n := count(t, db.App, scope, `SELECT count(*) FROM audit_log WHERE action = 'identity.locked'`); n != 1 {
		t.Fatalf("identity.locked audit records: %d, want 1", n)
	}
	// Another name is not affected by the lock.
	_, err = svc.Login(ctx, "nobody", passphrase)
	wantErr(t, "unknown login name while alice is locked", err, identity.ErrInvalidCredentials)

	// When the lock has passed, a success clears the counter.
	asOwner(t, db, first.UserID, `UPDATE local_credentials SET locked_until = now() - interval '1 second' WHERE user_id = $1`, first.UserID)
	if _, err := svc.Login(ctx, "alice", passphrase); err != nil {
		t.Fatalf("login after the lock passed: %v", err)
	}
	if n := count(t, db.App, scope, `SELECT failed_attempts FROM local_credentials WHERE locked_until IS NULL`); n != 0 {
		t.Fatalf("failed_attempts after a success = %d, want 0", n)
	}

	// Guesses sent in parallel get no more attempts than guesses sent one by
	// one: five are checked, the rest find the name locked.
	const guesses = 40
	var wg sync.WaitGroup
	results := make([]error, guesses)
	for i := range guesses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, results[i] = svc.Login(ctx, "alice", "parallel guess "+strings.Repeat("x", i))
		}()
	}
	wg.Wait()
	for _, err := range results {
		if !errors.Is(err, identity.ErrInvalidCredentials) && !errors.Is(err, identity.ErrBusy) {
			t.Fatalf("parallel guess: %v", err)
		}
	}
	if n := count(t, db.App, scope, `SELECT failed_attempts FROM local_credentials WHERE locked_until > now()`); n != 5 {
		t.Fatalf("failed_attempts after %d parallel guesses = %d, want 5", guesses, n)
	}
	_, err = svc.Login(ctx, "alice", passphrase)
	wantErr(t, "right passphrase after the parallel guesses", err, identity.ErrInvalidCredentials)

	// After the lock has passed, one more failure locks for longer.
	asOwner(t, db, first.UserID, `UPDATE local_credentials SET locked_until = now() - interval '1 second' WHERE user_id = $1`, first.UserID)
	_, err = svc.Login(ctx, "alice", "wrong once more!")
	wantErr(t, "sixth failure", err, identity.ErrInvalidCredentials)
	if n := count(t, db.App, scope, `SELECT count(*) FROM local_credentials WHERE failed_attempts = 6 AND locked_until > now() + interval '1 minute'`); n != 1 {
		t.Fatal("the sixth consecutive failure did not lock for longer than one minute")
	}
}

// Attempts on one login name are counted one at a time. The test holds the
// credential row, lets both hash slots reach the row, and releases it: each of them
// must have counted itself on top of the one before. If the count were read
// without the row lock, they would all start from the same number.
func TestSignInAttemptsAreCountedOneAtATime(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first, _ := randomIdentity(t, db, svc)

	const attempts = 2
	results := make(chan error, attempts)
	err := tenant.InScope(ctx, db.Owner, tenant.Scope{UserID: first.UserID}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM local_credentials WHERE user_id = $1 FOR UPDATE`, first.UserID); err != nil {
			return err
		}
		for range attempts {
			go func() {
				_, err := svc.Login(ctx, first.LoginName, rand.Text())
				results <- err
			}()
		}
		// Wait for both connections to block. With FOR UPDATE removed they
		// both get as far as UPDATE with the same stale failure count.
		observe, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		for {
			var waiting int
			if err := tx.QueryRow(observe, `SELECT count(DISTINCT pid) FROM pg_locks
				WHERE NOT granted AND pid IN (
					SELECT pid FROM pg_locks WHERE relation = 'local_credentials'::regclass
					AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
				)`).Scan(&waiting); err != nil {
				return fmt.Errorf("observe sign-ins waiting for local_credentials in pg_locks: %w", err)
			}
			if waiting == attempts {
				return nil
			}
			select {
			case <-results:
				return errors.New("sign-in finished before the row was released")
			case <-observe.Done():
				return fmt.Errorf("after 5s, %d of %d sign-ins blocked on local_credentials", waiting, attempts)
			case <-time.After(10 * time.Millisecond):
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for range attempts {
		wantErr(t, "guess", <-results, identity.ErrInvalidCredentials)
	}
	if n := count(t, db.App, first.Scope(), `SELECT failed_attempts FROM local_credentials`); n != attempts {
		t.Fatalf("failed_attempts = %d after %d sign-ins that overlapped, want %d", n, attempts, attempts)
	}
}

func TestSessionLifecycle(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first := bootstrap(t, db, svc)
	user := first.UserID

	t.Run("malformed and unknown tokens", func(t *testing.T) {
		flipped := "A" + first.Token[1:]
		if first.Token[0] == 'A' {
			flipped = "B" + first.Token[1:]
		}
		for name, token := range map[string]string{
			"empty": "", "garbage": "garbage", "one character changed": flipped,
			"sql": "' OR 1=1 --", "truncated": first.Token[:20],
		} {
			_, err := svc.Authenticate(ctx, token)
			wantErr(t, name, err, identity.ErrUnauthenticated)
		}
	})

	t.Run("idle timeout", func(t *testing.T) {
		s := login(t, svc)
		asOwner(t, db, user, `UPDATE sessions SET last_seen_at = now() - make_interval(secs => $2) WHERE id = $1`,
			s.SessionID, (identity.IdleTimeout - time.Minute).Seconds())
		if _, err := svc.Authenticate(ctx, s.Token); err != nil {
			t.Fatalf("one minute before the idle timeout: %v", err)
		}
		// Use renews the idle clock.
		if n := count(t, db.App, s.Scope(), `SELECT count(*) FROM sessions WHERE id = $1 AND last_seen_at > now() - interval '10 seconds'`, s.SessionID); n != 1 {
			t.Fatal("last_seen_at was not renewed by use")
		}
		asOwner(t, db, user, `UPDATE sessions SET last_seen_at = now() - make_interval(secs => $2) WHERE id = $1`,
			s.SessionID, (identity.IdleTimeout + time.Second).Seconds())
		_, err := svc.Authenticate(ctx, s.Token)
		wantErr(t, "past the idle timeout", err, identity.ErrUnauthenticated)
	})

	t.Run("absolute timeout", func(t *testing.T) {
		s := login(t, svc)
		asOwner(t, db, user, `UPDATE sessions SET expires_at = now() - interval '1 second' WHERE id = $1`, s.SessionID)
		_, err := svc.Authenticate(ctx, s.Token)
		wantErr(t, "past the absolute timeout", err, identity.ErrUnauthenticated)
	})

	t.Run("logout", func(t *testing.T) {
		s := login(t, svc)
		other := login(t, svc)
		if err := svc.Logout(ctx, s.Token); err != nil {
			t.Fatal(err)
		}
		_, err := svc.Authenticate(ctx, s.Token)
		wantErr(t, "after logout", err, identity.ErrUnauthenticated)
		if _, err := svc.Authenticate(ctx, other.Token); err != nil {
			t.Fatalf("logout ended another session: %v", err)
		}
		if err := svc.Logout(ctx, s.Token); err != nil {
			t.Fatalf("second logout: %v", err)
		}
		if err := svc.Logout(ctx, "garbage"); err != nil {
			t.Fatalf("logout with a malformed token: %v", err)
		}
		if n := count(t, db.App, s.Scope(), `SELECT count(*) FROM audit_log WHERE action = 'session.revoked'`); n != 1 {
			t.Fatalf("session.revoked audit records: %d, want 1", n)
		}
	})

	t.Run("disabled user", func(t *testing.T) {
		s := login(t, svc)
		asOwner(t, db, user, `UPDATE users SET status = 'disabled' WHERE id = $1`, user)
		_, err := svc.Authenticate(ctx, s.Token)
		wantErr(t, "session of a disabled user", err, identity.ErrUnauthenticated)
		_, err = svc.Login(ctx, "alice", passphrase)
		wantErr(t, "login of a disabled user", err, identity.ErrInvalidCredentials)
	})
}

// P1-005B: a session moves to another tenant only when its user is a member
// there, and moving does not extend the sign-in.
func TestSwitchTenant(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first := bootstrap(t, db, svc)
	alice := first.Scope()
	org, err := tenant.CreateOrganization(ctx, db.App, alice.UserID, "Acme")
	if err != nil {
		t.Fatal(err)
	}
	bob := testdb.AddLocalUser(t, db, "bob", "Bob Lee", alice.UserID)
	bobOrg, err := tenant.CreateOrganization(ctx, db.App, bob.UserID, "Bob's company")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("only into a tenant the user belongs to", func(t *testing.T) {
		s := login(t, svc)
		for name, target := range map[string]tenant.ID{
			"another user's personal tenant": bob.TenantID,
			"another user's organization":    bobOrg.TenantID,
			"a tenant that does not exist":   {0x01, 0x90, 0xa1, 0xb2, 0, 0, 0x70, 0, 0x80},
			"the zero id":                    {},
		} {
			_, err := svc.SwitchTenant(ctx, s.Token, target)
			wantErr(t, name, err, identity.ErrTenantNotFound)
		}
		// A refused switch leaves the session as it was.
		p, err := svc.Authenticate(ctx, s.Token)
		if err != nil || p.TenantID != alice.TenantID {
			t.Fatalf("after refused switches: tenant %x, err %v", p.TenantID, err)
		}
		if n := count(t, db.App, tenant.Scope{UserID: alice.UserID}, `SELECT count(*) FROM sessions WHERE tenant_id = ANY($1)`,
			[]tenant.ID{bob.TenantID, bobOrg.TenantID}); n != 0 {
			t.Fatalf("%d sessions exist in tenants alice is not a member of", n)
		}
	})

	t.Run("replaces the session and keeps its end", func(t *testing.T) {
		s := login(t, svc)
		asOwner(t, db, alice.UserID, `UPDATE sessions SET expires_at = now() + interval '1 hour' WHERE id = $1`, s.SessionID)
		before, err := svc.Authenticate(ctx, s.Token)
		if err != nil {
			t.Fatal(err)
		}

		moved, err := svc.SwitchTenant(ctx, s.Token, org.TenantID)
		if err != nil {
			t.Fatalf("SwitchTenant: %v", err)
		}
		if moved.Token == s.Token || moved.SessionID == s.SessionID {
			t.Fatal("the session was not replaced")
		}
		if moved.TenantID != org.TenantID || moved.TenantType != "organization" || moved.TenantName != "Acme" ||
			moved.Role != "owner" || moved.UserID != alice.UserID || moved.LoginName != "alice" {
			t.Fatalf("unexpected principal after the switch: %+v", moved.Principal)
		}
		if !moved.ExpiresAt.Equal(before.ExpiresAt) || time.Until(moved.ExpiresAt) > time.Hour {
			t.Fatalf("the switch changed the end of the sign-in: %v, was %v", moved.ExpiresAt, before.ExpiresAt)
		}
		_, err = svc.Authenticate(ctx, s.Token)
		wantErr(t, "the old token after the switch", err, identity.ErrUnauthenticated)
		_, err = svc.SwitchTenant(ctx, s.Token, alice.TenantID)
		wantErr(t, "switching with the old token", err, identity.ErrUnauthenticated)
		p, err := svc.Authenticate(ctx, moved.Token)
		if err != nil || p.TenantID != org.TenantID {
			t.Fatalf("the new token: tenant %x, err %v", p.TenantID, err)
		}
		if n := count(t, db.App, alice, `SELECT count(*) FROM audit_log WHERE action = 'session.revoked' AND target = $1`,
			"session:"+tenant.FormatID(s.SessionID)); n != 1 {
			t.Fatalf("%d audit records for the revoked session, want 1", n)
		}
		if n := count(t, db.App, org, `SELECT count(*) FROM audit_log WHERE action = 'session.created' AND target = $1`,
			"session:"+tenant.FormatID(moved.SessionID)); n != 1 {
			t.Fatalf("%d audit records for the new session, want 1", n)
		}

		// And back again.
		back, err := svc.SwitchTenant(ctx, moved.Token, alice.TenantID)
		if err != nil || back.TenantType != "personal" {
			t.Fatalf("switch back: %+v, %v", back.Principal, err)
		}
	})

	t.Run("not with a dead session", func(t *testing.T) {
		s := login(t, svc)
		if err := svc.Logout(ctx, s.Token); err != nil {
			t.Fatal(err)
		}
		_, err := svc.SwitchTenant(ctx, s.Token, org.TenantID)
		wantErr(t, "revoked", err, identity.ErrUnauthenticated)
		_, err = svc.SwitchTenant(ctx, "garbage", org.TenantID)
		wantErr(t, "garbage", err, identity.ErrUnauthenticated)

		idle := login(t, svc)
		asOwner(t, db, alice.UserID, `UPDATE sessions SET last_seen_at = now() - make_interval(secs => $2) WHERE id = $1`,
			idle.SessionID, (identity.IdleTimeout + time.Second).Seconds())
		_, err = svc.SwitchTenant(ctx, idle.Token, org.TenantID)
		wantErr(t, "idle", err, identity.ErrUnauthenticated)
	})

	t.Run("membership is re-checked on every request", func(t *testing.T) {
		if err := tenant.AddMember(ctx, db.App, org, bob.UserID, "member"); err != nil {
			t.Fatal(err)
		}
		s, err := svc.Login(ctx, "bob", passphrase)
		if err != nil {
			t.Fatalf("bob signs in: %v", err)
		}
		inOrg, err := svc.SwitchTenant(ctx, s.Token, org.TenantID)
		if err != nil || inOrg.Role != "member" {
			t.Fatalf("bob switches to the organization: %+v, %v", inOrg.Principal, err)
		}
		if err := tenant.ChangeRole(ctx, db.App, org, authz.RolePolicy{}, bob.UserID, "admin"); err != nil {
			t.Fatal(err)
		}
		if p, err := svc.Authenticate(ctx, inOrg.Token); err != nil || p.Role != "admin" {
			t.Fatalf("after the role change: role %q, err %v", p.Role, err)
		}
		if err := tenant.RemoveMember(ctx, db.App, org, authz.RolePolicy{}, bob.UserID); err != nil {
			t.Fatal(err)
		}
		_, err = svc.Authenticate(ctx, inOrg.Token)
		wantErr(t, "bob's organization session after removal", err, identity.ErrUnauthenticated)
		_, err = svc.SwitchTenant(ctx, inOrg.Token, org.TenantID)
		wantErr(t, "bob switching with the dead session", err, identity.ErrUnauthenticated)
	})

	t.Run("not into a suspended tenant", func(t *testing.T) {
		s := login(t, svc)
		err := tenant.InScope(ctx, db.App, org, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, org.TenantID)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		_, err = svc.SwitchTenant(ctx, s.Token, org.TenantID)
		wantErr(t, "suspended", err, identity.ErrTenantNotFound)
	})
}

// beforeBegin lets another transaction commit between two login phases.
type beforeBegin struct {
	tenant.Beginner
	before func()
}

func (b beforeBegin) Begin(ctx context.Context) (pgx.Tx, error) {
	b.before()
	return b.Beginner.Begin(ctx)
}

func randomIdentity(t *testing.T, db *testdb.DB, svc *identity.Service) (identity.Session, string) {
	t.Helper()
	name, old := strings.ToLower(rand.Text()), rand.Text()
	first, err := svc.RedeemSetupCode(ctx, identity.SetupInput{
		Code: issue(t, db, ""), LoginName: name, DisplayName: name, Passphrase: old,
	})
	if err != nil {
		t.Fatal("initial setup failed")
	}
	return first, old
}

func TestResetWinsOverInFlightLogin(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first, old := randomIdentity(t, db, svc)
	code := issue(t, db, first.LoginName)
	var reset identity.Session
	// The first committed attempt is visible just before Login starts its
	// session transaction. Redeem on another service before letting it start.
	loginDB := beforeBegin{db.App, func() {
		if reset.Token != "" || count(t, db.App, first.Scope(), `SELECT failed_attempts FROM local_credentials`) != 1 {
			return
		}
		var resetErr error
		reset, resetErr = svc.RedeemSetupCode(ctx, identity.SetupInput{Code: code, Passphrase: rand.Text()})
		if resetErr != nil {
			t.Fatal("reset failed")
		}
	}}
	inFlight, err := identity.NewService(loginDB, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	got, err := inFlight.Login(ctx, first.LoginName, old)
	if reset.Token == "" || !errors.Is(err, identity.ErrInvalidCredentials) || got.Token != "" {
		t.Fatal("expected a committed reset and a refused in-flight login")
	}
	if _, err := svc.Authenticate(ctx, reset.Token); err != nil {
		t.Fatal("reset session was not usable")
	}
	if count(t, db.App, first.Scope(), `SELECT count(*) FROM sessions WHERE revoked_at IS NULL`) != 1 {
		t.Fatal("only the reset session should be live")
	}
}

func TestPassphraseResetRevokesSessions(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	first := bootstrap(t, db, svc)
	const newPassphrase = "a completely different passphrase"

	_, _, err := identity.IssueSetupCode(ctx, db.Owner, "nobody")
	wantErr(t, "reset code for an unknown name", err, identity.ErrUnknownLoginName)

	code := issue(t, db, "alice")
	_, err = svc.RedeemSetupCode(ctx, identity.SetupInput{Code: code, LoginName: "mallory", Passphrase: newPassphrase})
	wantInputError(t, "reset code with a login name", err, "loginName")

	session, err := svc.RedeemSetupCode(ctx, identity.SetupInput{Code: code, Passphrase: newPassphrase})
	if err != nil {
		t.Fatal(err)
	}
	if session.UserID != first.UserID || session.LoginName != "alice" {
		t.Fatalf("reset opened a session for another user: %+v", session.Principal)
	}
	_, err = svc.Authenticate(ctx, first.Token)
	wantErr(t, "session from before the reset", err, identity.ErrUnauthenticated)
	if _, err := svc.Authenticate(ctx, session.Token); err != nil {
		t.Fatalf("session opened by the reset: %v", err)
	}
	_, err = svc.Login(ctx, "alice", passphrase)
	wantErr(t, "old passphrase", err, identity.ErrInvalidCredentials)
	if _, err := svc.Login(ctx, "alice", newPassphrase); err != nil {
		t.Fatalf("new passphrase: %v", err)
	}
	_, err = svc.RedeemSetupCode(ctx, identity.SetupInput{Code: code, Passphrase: passphrase})
	wantErr(t, "reset code used twice", err, identity.ErrInvalidSetupCode)
	if n := count(t, db.App, session.Scope(), `SELECT count(*) FROM audit_log WHERE action = 'identity.passphrase_reset'`); n != 1 {
		t.Fatalf("identity.passphrase_reset audit records: %d, want 1", n)
	}
}

// With a scope set honestly, the application role cannot read, forge or
// destroy identity data outside the narrow paths the service uses. This is a
// guard against application mistakes. It does not hold against arbitrary SQL
// run as the application role, which can set the scope itself (ADR-010).
func TestApplicationRoleIsConfined(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	alice := bootstrap(t, db, svc)
	issue(t, db, "alice") // an outstanding code to look for
	bob, err := tenant.EnsurePersonalTenant(ctx, db.App, "test|bob", "Bob")
	if err != nil {
		t.Fatal(err)
	}

	tables := []string{"local_credentials", "sessions", "setup_codes"}
	for _, table := range tables {
		if n := count(t, db.App, tenant.Scope{}, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s: %d rows visible without a scope, want 0", table, n)
		}
		if n := count(t, db.App, bob, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s: %d rows visible to another user, want 0", table, n)
		}
	}
	// The table owner is bound too, except on setup_codes (operator CLI).
	for _, table := range []string{"local_credentials", "sessions"} {
		if n := count(t, db.Owner, tenant.Scope{}, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s: %d rows visible to the owner without a scope, want 0", table, n)
		}
	}
	if n := count(t, db.App, alice.Scope(), `SELECT count(*) FROM setup_codes`); n != 0 {
		t.Errorf("setup_codes: %d rows visible to the user the code is for, want 0", n)
	}

	exec := func(s tenant.Scope, query string, args ...any) (int64, error) {
		var affected int64
		err := tenant.InScope(ctx, db.App, s, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, query, args...)
			affected = tag.RowsAffected()
			return err
		})
		return affected, err
	}
	hash := sha256.Sum256([]byte("anything"))
	const verifier = "$argon2id$v=19$m=64,t=1,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

	denied := map[string]func() (int64, error){
		"mint a setup code": func() (int64, error) {
			return exec(alice.Scope(), `INSERT INTO setup_codes (code_hash, purpose, expires_at) VALUES ($1, 'bootstrap', now() + interval '1 hour')`, hash[:])
		},
		"open a session for another user": func() (int64, error) {
			return exec(bob, `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES ($1, $2, $3, now() + interval '1 hour')`,
				hash[:], alice.UserID, alice.TenantID)
		},
		"open a session in a tenant the user is not a member of": func() (int64, error) {
			return exec(bob, `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES ($1, $2, $3, now() + interval '1 hour')`,
				hash[:], bob.UserID, alice.TenantID)
		},
		"set a credential for another user": func() (int64, error) {
			return exec(bob, `INSERT INTO local_credentials (user_id, passphrase_hash) VALUES ($1, $2)`, alice.UserID, verifier)
		},
		"move a session to another user": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE sessions SET user_id = $1`, bob.UserID)
		},
		"move a session to another tenant": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE sessions SET tenant_id = $1`, bob.TenantID)
		},
		"replace a session token hash": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE sessions SET token_hash = $1`, hash[:])
		},
		"extend a session": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE sessions SET expires_at = now() + interval '10 years'`)
		},
		"open a session with a chosen creation time": func() (int64, error) {
			return exec(alice.Scope(), `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, created_at) VALUES ($1, $2, $3, now() + interval '1 hour', now() + interval '1 year')`,
				hash[:], alice.UserID, alice.TenantID)
		},
		"open a session that is already seen in the future": func() (int64, error) {
			return exec(alice.Scope(), `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at, last_seen_at) VALUES ($1, $2, $3, now() + interval '1 hour', now() + interval '1 hour')`,
				hash[:], alice.UserID, alice.TenantID)
		},
		"delete sessions": func() (int64, error) { return exec(alice.Scope(), `DELETE FROM sessions`) },
		"delete credentials": func() (int64, error) {
			return exec(alice.Scope(), `DELETE FROM local_credentials`)
		},
		"delete setup codes": func() (int64, error) { return exec(alice.Scope(), `DELETE FROM setup_codes`) },
		"reopen a used setup code": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE setup_codes SET expires_at = now() + interval '1 hour'`)
		},
	}
	for name, attempt := range denied {
		_, err := attempt()
		wantDenied(t, name, err)
	}

	// Allowed statements still reach only the caller's own rows.
	for name, attempt := range map[string]func() (int64, error){
		"replace another user's verifier": func() (int64, error) {
			return exec(bob, `UPDATE local_credentials SET passphrase_hash = $1`, verifier)
		},
		"revoke another user's sessions": func() (int64, error) {
			return exec(bob, `UPDATE sessions SET revoked_at = now()`)
		},
		"consume a code without presenting it": func() (int64, error) {
			return exec(alice.Scope(), `UPDATE setup_codes SET used_at = now()`)
		},
	} {
		affected, err := attempt()
		if err != nil || affected != 0 {
			t.Errorf("%s: affected %d rows, err %v; want 0 rows", name, affected, err)
		}
	}
	if _, err := svc.Authenticate(ctx, alice.Token); err != nil {
		t.Fatalf("alice's session did not survive the attempts: %v", err)
	}

	// The absolute timeout is a constraint of the table, not only of the code.
	_, err = exec(alice.Scope(), `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES ($1, $2, $3, now() + make_interval(secs => $4))`,
		hash[:], alice.UserID, alice.TenantID, (identity.AbsoluteTimeout + time.Minute).Seconds())
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "sessions_absolute_timeout" {
		t.Fatalf("a session longer than the absolute timeout: err = %v, want a sessions_absolute_timeout violation", err)
	}
	if _, err := exec(alice.Scope(), `INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at) VALUES ($1, $2, $3, now() + make_interval(secs => $4))`,
		hash[:], alice.UserID, alice.TenantID, identity.AbsoluteTimeout.Seconds()); err != nil {
		t.Fatalf("a session of exactly the absolute timeout: %v", err)
	}

	// A revoked session cannot be brought back, by the application or by
	// the table owner.
	ended := login(t, svc)
	if err := svc.Logout(ctx, ended.Token); err != nil {
		t.Fatal(err)
	}
	for name, pool := range map[string]tenant.Beginner{"application": db.App, "owner": db.Owner} {
		var affected int64
		err := tenant.InScope(ctx, pool, alice.Scope(), func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = NULL, last_seen_at = now() WHERE id = $1`, ended.SessionID)
			affected = tag.RowsAffected()
			return err
		})
		if err != nil || affected != 0 {
			t.Errorf("un-revoke as the %s role: affected %d rows, err %v; want 0 rows", name, affected, err)
		}
	}
	_, err = svc.Authenticate(ctx, ended.Token)
	wantErr(t, "revoked session after the un-revoke attempts", err, identity.ErrUnauthenticated)
}

func TestOppositeTenantSwitches(t *testing.T) {
	db := testdb.New(t)
	svc := newService(t, db)
	alice := bootstrap(t, db, svc)
	org, err := tenant.CreateOrganization(ctx, db.App, alice.UserID, "Team")
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.SwitchTenant(ctx, login(t, svc).Token, org.TenantID)
	if err != nil {
		t.Fatal(err)
	}
	// Enlarge the overlap window after each transaction locks its first head.
	_, err = db.Owner.Exec(ctx, `CREATE FUNCTION test_delay() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN PERFORM pg_sleep(0.08);RETURN NULL;END $$;
 CREATE TRIGGER test_delay AFTER INSERT ON audit_links FOR EACH ROW EXECUTE FUNCTION test_delay()`)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	move := func(token string, target tenant.ID) {
		<-start
		_, err := svc.SwitchTenant(ctx, token, target)
		done <- err
	}
	go move(alice.Token, org.TenantID)
	go move(other.Token, alice.TenantID)
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}
