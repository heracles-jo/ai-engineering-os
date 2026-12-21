// Package identity implements local sign-in and sessions (ADR-010).
//
// The first identity is created by redeeming a one-time setup code that the
// operator issues on the host. After that the user signs in with a login name
// and a passphrase and receives an opaque session token. The database stores
// an argon2id verifier and SHA-256 hashes; a passphrase, a setup code or a
// token is never stored or logged.
//
// Sessions do not depend on how the user was authenticated. An external
// identity provider would add another way to open a session, not another
// kind of session.
package identity

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	// SetupCodeTTL is how long a setup code can be redeemed.
	SetupCodeTTL = 10 * time.Minute
	// IdleTimeout ends a session that has not been used for this long.
	IdleTimeout = 30 * time.Minute
	// AbsoluteTimeout ends a session this long after sign-in, used or not.
	AbsoluteTimeout = 12 * time.Hour

	// After maxFailedAttempts consecutive failures the login name is locked
	// for one minute, doubling with each further failure up to maxLock.
	maxFailedAttempts = 5
	maxLock           = 15 * time.Minute

	touchInterval      = time.Minute
	localSubjectPrefix = "local:"
	// Concurrent argon2id computations. Each one holds HashParams.Memory.
	hashSlots = 2
	// Longest a sign-in waits for one of them before it is refused as busy.
	slotWait = 3 * time.Second

	uniqueViolation = "23505"
)

var (
	// ErrUnauthenticated means there is no valid session.
	ErrUnauthenticated = errors.New("identity: no valid session")
	// ErrInvalidCredentials is returned for an unknown login name, a wrong
	// passphrase and a locked login name alike, so that the answer does not
	// tell which names exist.
	ErrInvalidCredentials = errors.New("identity: invalid login name or passphrase")
	// ErrInvalidSetupCode means the code is wrong, expired or already used.
	ErrInvalidSetupCode = errors.New("identity: setup code is invalid, expired or already used")
	// ErrAlreadyBootstrapped means the first identity already exists.
	ErrAlreadyBootstrapped = errors.New("identity: the first identity already exists")
	// ErrUnknownLoginName is returned to the operator CLI only.
	ErrUnknownLoginName = errors.New("identity: no user with this login name")
	// ErrTenantNotFound means the tenant does not exist, is not active or the
	// caller is not a member of it. The three are not told apart.
	ErrTenantNotFound = errors.New("identity: no such tenant")
	// ErrBusy means the request gave up waiting for a hashing slot.
	ErrBusy = errors.New("identity: too many sign-in attempts in progress")
)

// InputError reports a request field that was rejected. Reason is safe to
// show to the caller.
type InputError struct{ Field, Reason string }

func (e *InputError) Error() string { return "identity: " + e.Field + " " + e.Reason }

func invalid(field, reason string) error { return &InputError{Field: field, Reason: reason} }

// Principal is the authenticated caller of a request.
type Principal struct {
	SessionID   tenant.ID
	UserID      tenant.ID
	TenantID    tenant.ID
	LoginName   string // empty for an identity that is not local
	DisplayName string
	TenantName  string
	TenantType  string
	Role        string
	ExpiresAt   time.Time
}

// Scope is the row security scope of the principal.
func (p Principal) Scope() tenant.Scope { return tenant.Scope{TenantID: p.TenantID, UserID: p.UserID} }

// Session is a newly opened session. Token is shown to the client once.
type Session struct {
	Token string
	Principal
}

// SetupInput redeems a setup code. LoginName and DisplayName are required
// for a bootstrap code and must be empty for a reset code.
type SetupInput struct {
	Code        string
	LoginName   string
	DisplayName string
	Passphrase  string
}

// Service signs users in and resolves sessions. db must be a connection pool
// of the application role.
type Service struct {
	db     tenant.Beginner
	params HashParams
	slots  chan struct{}
	wait   time.Duration // longest wait for a slot
	dummy  string        // verified against when there is nothing to verify
}

// NewService returns a Service that hashes new passphrases with params.
func NewService(db tenant.Beginner, params HashParams) (*Service, error) {
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return nil, fmt.Errorf("identity: random: %w", err)
	}
	dummy, err := hashPassphrase(hex.EncodeToString(random), params)
	if err != nil {
		return nil, err
	}
	return &Service{db: db, params: params, slots: make(chan struct{}, hashSlots), wait: slotWait, dummy: dummy}, nil
}

// Ready reports whether the database answers and holds the identity schema.
func (s *Service) Ready(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var migrated bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass('public.sessions') IS NOT NULL`).Scan(&migrated); err != nil {
			return err
		}
		if !migrated {
			return errors.New("identity: schema is not migrated")
		}
		return nil
	})
}

// IssueSetupCode creates a one-time setup code and returns it. owner must be
// a connection of the migration owner role: the application role has no
// privilege to create codes, so a compromised server cannot mint one.
// An empty resetLoginName issues the bootstrap code.
func IssueSetupCode(ctx context.Context, owner tenant.Beginner, resetLoginName string) (string, time.Time, error) {
	code, hash, err := newSetupCode()
	if err != nil {
		return "", time.Time{}, err
	}
	var expiresAt time.Time
	err = pgx.BeginFunc(ctx, owner, func(tx pgx.Tx) error {
		if resetLoginName == "" {
			var done bool
			if err := tx.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM setup_codes WHERE purpose = 'bootstrap' AND used_at IS NOT NULL)`).Scan(&done); err != nil {
				return fmt.Errorf("identity: read bootstrap state: %w", err)
			}
			if done {
				return ErrAlreadyBootstrapped
			}
			// Only the newest code stays valid.
			if _, err := tx.Exec(ctx,
				`UPDATE setup_codes SET expires_at = now() WHERE purpose = 'bootstrap' AND used_at IS NULL AND expires_at > now()`); err != nil {
				return fmt.Errorf("identity: expire older codes: %w", err)
			}
			return tx.QueryRow(ctx,
				`INSERT INTO setup_codes (code_hash, purpose, expires_at)
				 VALUES ($1, 'bootstrap', now() + make_interval(secs => $2)) RETURNING expires_at`,
				hash, SetupCodeTTL.Seconds()).Scan(&expiresAt)
		}

		name, err := normalizeLoginName(resetLoginName)
		if err != nil {
			return err
		}
		subject := localSubjectPrefix + name
		var userID tenant.ID
		// users is under forced row security for the owner too. The subject
		// scope makes exactly this user visible.
		err = tenant.WithSubject(ctx, tx, subject, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT id FROM users WHERE subject = $1`, subject).Scan(&userID)
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknownLoginName
		}
		if err != nil {
			return fmt.Errorf("identity: find user: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE setup_codes SET expires_at = now() WHERE purpose = 'reset' AND user_id = $1 AND used_at IS NULL AND expires_at > now()`,
			userID); err != nil {
			return fmt.Errorf("identity: expire older codes: %w", err)
		}
		return tx.QueryRow(ctx,
			`INSERT INTO setup_codes (code_hash, purpose, user_id, expires_at)
			 VALUES ($1, 'reset', $2, now() + make_interval(secs => $3)) RETURNING expires_at`,
			hash, userID, SetupCodeTTL.Seconds()).Scan(&expiresAt)
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return code, expiresAt, nil
}

// RedeemSetupCode consumes a setup code, sets the passphrase and opens a
// session. A bootstrap code creates the user and the personal tenant; a reset
// code replaces the passphrase and revokes the user's other sessions.
func (s *Service) RedeemSetupCode(ctx context.Context, in SetupInput) (Session, error) {
	codeHash, ok := setupCodeHash(in.Code)
	if !ok {
		return Session{}, ErrInvalidSetupCode
	}

	// Look at the code before paying for the hash: a caller without a valid
	// code must not be able to make the server run argon2id.
	var purpose string
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, codeHash); err != nil {
			return err
		}
		return tx.QueryRow(ctx,
			`SELECT purpose FROM setup_codes WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()`,
			codeHash).Scan(&purpose)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrInvalidSetupCode
	}
	if err != nil {
		return Session{}, fmt.Errorf("identity: read setup code: %w", err)
	}

	var loginName, displayName string
	if purpose == "bootstrap" {
		if loginName, err = normalizeLoginName(in.LoginName); err != nil {
			return Session{}, err
		}
		if displayName, err = normalizeDisplayName(in.DisplayName); err != nil {
			return Session{}, err
		}
	} else if in.LoginName != "" || in.DisplayName != "" {
		return Session{}, invalid("loginName", "and displayName must be empty when the code resets a passphrase")
	}
	if err := checkPassphrase(in.Passphrase); err != nil {
		return Session{}, err
	}

	release, err := s.acquire(ctx)
	if err != nil {
		return Session{}, err
	}
	verifier, err := hashPassphrase(in.Passphrase, s.params)
	release()
	if err != nil {
		return Session{}, err
	}
	token, tokenHash, err := newToken()
	if err != nil {
		return Session{}, err
	}

	var principal Principal
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, codeHash); err != nil {
			return err
		}
		var consumed string
		var codeUser pgtype.UUID
		err := tx.QueryRow(ctx,
			`UPDATE setup_codes SET used_at = now()
			 WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
			 RETURNING purpose, user_id`, codeHash).Scan(&consumed, &codeUser)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidSetupCode // used or expired since the first look
		}
		if err != nil {
			return err
		}
		if consumed != purpose {
			return ErrInvalidSetupCode
		}

		var scope tenant.Scope
		var event string
		if purpose == "bootstrap" {
			event = "identity.created"
			if scope, err = tenant.EnsurePersonalTenant(ctx, tx, localSubjectPrefix+loginName, displayName); err != nil {
				return err
			}
			err = tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
				_, err := tx.Exec(ctx,
					`INSERT INTO local_credentials (user_id, passphrase_hash) VALUES ($1, $2)`, scope.UserID, verifier)
				return err
			})
		} else {
			event = "identity.passphrase_reset"
			userID := tenant.ID(codeUser.Bytes)
			err = tenant.InScope(ctx, tx, tenant.Scope{UserID: userID}, func(tx pgx.Tx) error {
				tag, err := tx.Exec(ctx,
					`UPDATE local_credentials
					 SET passphrase_hash = $2, failed_attempts = 0, locked_until = NULL, updated_at = now()
					 WHERE user_id = $1`, userID, verifier)
				if err != nil {
					return err
				}
				if tag.RowsAffected() != 1 {
					return errors.New("identity: user has no local credential")
				}
				if _, err := tx.Exec(ctx,
					`UPDATE sessions SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
					return err
				}
				scope, err = personalScope(ctx, tx, userID)
				return err
			})
		}
		if err != nil {
			return fmt.Errorf("identity: set passphrase: %w", err)
		}
		principal, err = openSession(ctx, tx, scope, tokenHash, event)
		return err
	})
	var pgErr *pgconn.PgError
	if errors.Is(err, ErrInvalidSetupCode) || (errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.TableName == "setup_codes") {
		// The unique violation is a second bootstrap code.
		return Session{}, ErrInvalidSetupCode
	}
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, Principal: principal}, nil
}

// Login verifies a login name and passphrase and opens a session in the
// user's personal tenant.
func (s *Service) Login(ctx context.Context, loginName, passphrase string) (Session, error) {
	userID, known, err := s.findLocalUser(ctx, loginName)
	if err != nil {
		return Session{}, err
	}

	// Every request costs one hash and gets the same answer when it fails:
	// an unknown name, a name without a credential and a locked name are
	// checked against a dummy verifier.
	release, err := s.acquire(ctx)
	if err != nil {
		return Session{}, err
	}
	verifier, counted, lockedNow := s.dummy, false, false
	if known {
		var stored string
		if stored, counted, lockedNow, err = s.countAttempt(ctx, userID); err != nil {
			release()
			return Session{}, err
		}
		if counted {
			verifier = stored
		}
	}
	match, err := verifyPassphrase(passphrase, verifier)
	release()
	if err != nil {
		return Session{}, err
	}
	if !counted || !match {
		if counted && lockedNow {
			if err := s.auditLock(ctx, userID); err != nil {
				return Session{}, err
			}
		}
		return Session{}, ErrInvalidCredentials
	}

	token, tokenHash, err := newToken()
	if err != nil {
		return Session{}, err
	}
	var principal Principal
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var scope tenant.Scope
		err := tenant.InScope(ctx, tx, tenant.Scope{UserID: userID}, func(tx pgx.Tx) error {
			// Clear the counter only if the credential is still the one
			// that was verified. A passphrase reset in the meantime wins,
			// and this sign-in must not outlive it.
			tag, err := tx.Exec(ctx,
				`UPDATE local_credentials SET failed_attempts = 0, locked_until = NULL, updated_at = now()
				 WHERE user_id = $1 AND passphrase_hash = $2`, userID, verifier)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrInvalidCredentials
			}
			scope, err = personalScope(ctx, tx, userID)
			return err
		})
		if err != nil {
			return err
		}
		principal, err = openSession(ctx, tx, scope, tokenHash)
		return err
	})
	if errors.Is(err, ErrInvalidCredentials) || errors.Is(err, pgx.ErrNoRows) {
		// The credential changed, or the user or the personal tenant stopped
		// being active, while the passphrase was being checked.
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("identity: open session: %w", err)
	}
	return Session{Token: token, Principal: principal}, nil
}

// findLocalUser resolves a login name to an active user. A malformed or
// unknown name is not an error.
func (s *Service) findLocalUser(ctx context.Context, loginName string) (tenant.ID, bool, error) {
	name, err := normalizeLoginName(loginName)
	if err != nil {
		return tenant.ID{}, false, nil
	}
	subject := localSubjectPrefix + name
	var userID tenant.ID
	err = tenant.WithSubject(ctx, s.db, subject, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT id FROM users WHERE subject = $1 AND status = 'active'`, subject).Scan(&userID)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return tenant.ID{}, false, nil
	}
	if err != nil {
		return tenant.ID{}, false, fmt.Errorf("identity: find user: %w", err)
	}
	return userID, true, nil
}

// countAttempt records one sign-in attempt of userID and returns the
// verifier to check it against. The attempt is counted before the passphrase
// is looked at, under the row lock, so requests sent in parallel cannot test
// more guesses than the limit allows. The count and the lock are committed
// here on their own; nothing later in the sign-in can roll them back.
//
// counted is false when the name is locked or has no credential: nothing was
// recorded and the passphrase must not be checked. lockedNow reports that
// this attempt reached the limit: the name stays locked unless the attempt
// succeeds.
func (s *Service) countAttempt(ctx context.Context, userID tenant.ID) (verifier string, counted, lockedNow bool, err error) {
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return tenant.InScope(ctx, tx, tenant.Scope{UserID: userID}, func(tx pgx.Tx) error {
			var stored string
			var failed int
			var locked bool
			err := tx.QueryRow(ctx,
				`SELECT passphrase_hash, failed_attempts, COALESCE(locked_until > now(), false)
				 FROM local_credentials WHERE user_id = $1 FOR UPDATE`, userID).Scan(&stored, &failed, &locked)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && locked) {
				return nil
			}
			if err != nil {
				return err
			}
			failed++
			lock := lockDuration(failed)
			if _, err := tx.Exec(ctx,
				`UPDATE local_credentials
				 SET failed_attempts = $2, updated_at = now(),
				     locked_until = CASE WHEN $3::float8 > 0 THEN now() + make_interval(secs => $3::float8) END
				 WHERE user_id = $1`, userID, failed, lock.Seconds()); err != nil {
				return err
			}
			verifier, counted, lockedNow = stored, true, lock > 0
			return nil
		})
	})
	if err != nil {
		return "", false, false, fmt.Errorf("identity: count sign-in attempt: %w", err)
	}
	return verifier, counted, lockedNow, nil
}

// auditLock records that the login name of userID was locked. The lock is
// already committed when this runs.
func (s *Service) auditLock(ctx context.Context, userID tenant.ID) error {
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return tenant.InScope(ctx, tx, tenant.Scope{UserID: userID}, func(tx pgx.Tx) error {
			scope, err := personalScope(ctx, tx, userID)
			if err != nil {
				return err
			}
			return tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
				return tenant.Audit(ctx, tx, scope, "identity.locked", "user:"+tenant.FormatID(userID))
			})
		})
	})
	if err != nil {
		return fmt.Errorf("identity: audit lock: %w", err)
	}
	return nil
}

// Authenticate resolves a session token to its principal. Any failure that
// is not a database error is ErrUnauthenticated.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	return s.authenticate(ctx, token, true)
}

// Check resolves a session token like Authenticate, but does not count as
// use of the session: the idle timeout keeps running. A connection that
// stays open and asks again by itself (the event stream) uses it, so that
// a browser nobody touches is signed out when it would be without the
// stream.
func (s *Service) Check(ctx context.Context, token string) (Principal, error) {
	return s.authenticate(ctx, token, false)
}

func (s *Service) authenticate(ctx context.Context, token string, use bool) (Principal, error) {
	hash, ok := tokenHash(token)
	if !ok {
		return Principal{}, ErrUnauthenticated
	}
	var principal Principal
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, hash); err != nil {
			return err
		}
		var sessionID tenant.ID
		var scope tenant.Scope
		err := tx.QueryRow(ctx,
			`SELECT id, user_id, tenant_id FROM sessions
			 WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
			   AND last_seen_at > now() - make_interval(secs => $2)`,
			hash, IdleTimeout.Seconds()).Scan(&sessionID, &scope.UserID, &scope.TenantID)
		if err != nil {
			return err
		}
		return tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
			var err error
			if principal, err = loadPrincipal(ctx, tx, sessionID, scope); err != nil {
				return err
			}
			if !use {
				return nil
			}
			_, err = tx.Exec(ctx,
				`UPDATE sessions SET last_seen_at = now()
				 WHERE id = $1 AND last_seen_at < now() - make_interval(secs => $2)`,
				sessionID, touchInterval.Seconds())
			return err
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, fmt.Errorf("identity: authenticate: %w", err)
	}
	return principal, nil
}

// SwitchTenant moves the caller to another tenant they belong to. The
// session of token is revoked and a new one is opened in tenantID. The new
// session keeps the absolute expiry of the old one, so switching tenants
// does not extend a sign-in. The membership is checked here and again by
// the row security policy on sessions.
func (s *Service) SwitchTenant(ctx context.Context, token string, tenantID tenant.ID) (Session, error) {
	hash, ok := tokenHash(token)
	if !ok {
		return Session{}, ErrUnauthenticated
	}
	token, newHash, err := newToken()
	if err != nil {
		return Session{}, err
	}
	var principal Principal
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, hash); err != nil {
			return err
		}
		var oldID tenant.ID
		var old tenant.Scope
		var expiresAt time.Time
		err := tx.QueryRow(ctx,
			`UPDATE sessions SET revoked_at = now()
			 WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()
			   AND last_seen_at > now() - make_interval(secs => $2)
			 RETURNING id, user_id, tenant_id, expires_at`,
			hash, IdleTimeout.Seconds()).Scan(&oldID, &old.UserID, &old.TenantID, &expiresAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnauthenticated
		}
		if err != nil {
			return err
		}

		// The session must be one Authenticate accepts: its user active
		// and still a member of the tenant it is leaving.
		err = tenant.InScope(ctx, tx, old, func(tx pgx.Tx) error {
			_, err := loadPrincipal(ctx, tx, oldID, old)
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnauthenticated
		}
		if err != nil {
			return err
		}

		next := tenant.Scope{TenantID: tenantID, UserID: old.UserID}
		err = tenant.InScope(ctx, tx, next, func(tx pgx.Tx) error {
			var member int
			return tx.QueryRow(ctx,
				`SELECT 1 FROM memberships m JOIN tenants t ON t.id = m.tenant_id
				 WHERE m.tenant_id = $1 AND m.user_id = $2 AND t.status = 'active'`,
				next.TenantID, next.UserID).Scan(&member)
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTenantNotFound
		}
		if err != nil {
			return err
		}

		// Both audit heads stay locked until commit. Opposite switches must
		// acquire them in the same order. The old session is already revoked
		// in this transaction and no new token is returned until it commits.
		recordRevocation := func() error {
			return tenant.InScope(ctx, tx, old, func(tx pgx.Tx) error {
				return tenant.Audit(ctx, tx, old, "session.revoked", "session:"+tenant.FormatID(oldID))
			})
		}
		open := func() error {
			var err error
			principal, err = openSessionUntil(ctx, tx, next, newHash, &expiresAt)
			return err
		}
		first, second := recordRevocation, open
		if bytes.Compare(old.TenantID[:], next.TenantID[:]) > 0 {
			first, second = second, first
		}
		if err := first(); err != nil {
			return err
		}
		return second()
	})
	switch {
	case errors.Is(err, ErrUnauthenticated), errors.Is(err, ErrTenantNotFound):
		return Session{}, err
	case err != nil:
		return Session{}, fmt.Errorf("identity: switch tenant: %w", err)
	}
	return Session{Token: token, Principal: principal}, nil
}

// Logout revokes the session of token. An unknown or already revoked token
// is not an error.
func (s *Service) Logout(ctx context.Context, token string) error {
	hash, ok := tokenHash(token)
	if !ok {
		return nil
	}
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, hash); err != nil {
			return err
		}
		var sessionID tenant.ID
		var scope tenant.Scope
		err := tx.QueryRow(ctx,
			`UPDATE sessions SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL
			 RETURNING id, user_id, tenant_id`, hash).Scan(&sessionID, &scope.UserID, &scope.TenantID)
		if err != nil {
			return err
		}
		return tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
			return tenant.Audit(ctx, tx, scope, "session.revoked", "session:"+tenant.FormatID(sessionID))
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("identity: logout: %w", err)
	}
	return nil
}

func (s *Service) acquire(ctx context.Context) (func(), error) {
	wait := time.NewTimer(s.wait)
	defer wait.Stop()
	select {
	case s.slots <- struct{}{}:
		return func() { <-s.slots }, nil
	case <-wait.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ErrBusy
	}
}

func lockDuration(failed int) time.Duration {
	if failed < maxFailedAttempts {
		return 0
	}
	lock := time.Minute << min(failed-maxFailedAttempts, 4)
	return min(lock, maxLock)
}

// personalScope returns the scope of the user's personal tenant. tx must be
// in the scope of userID.
func personalScope(ctx context.Context, tx pgx.Tx, userID tenant.ID) (tenant.Scope, error) {
	scope := tenant.Scope{UserID: userID}
	err := tx.QueryRow(ctx,
		`SELECT id FROM tenants WHERE personal_owner_id = $1 AND status = 'active'`, userID).Scan(&scope.TenantID)
	if err != nil {
		return tenant.Scope{}, fmt.Errorf("identity: find personal tenant: %w", err)
	}
	return scope, nil
}

// openSession inserts a session for scope and records events in the audit
// log, followed by session.created.
func openSession(ctx context.Context, tx pgx.Tx, scope tenant.Scope, tokenHash []byte, events ...string) (Principal, error) {
	return openSessionUntil(ctx, tx, scope, tokenHash, nil, events...)
}

// openSessionUntil is openSession with an upper bound on the expiry. A nil
// bound means the full AbsoluteTimeout.
func openSessionUntil(ctx context.Context, tx pgx.Tx, scope tenant.Scope, tokenHash []byte, until *time.Time, events ...string) (Principal, error) {
	var principal Principal
	err := tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
		var sessionID tenant.ID
		if err := tx.QueryRow(ctx,
			`INSERT INTO sessions (token_hash, user_id, tenant_id, expires_at)
			 VALUES ($1, $2, $3, LEAST(now() + make_interval(secs => $4), $5::timestamptz)) RETURNING id`,
			tokenHash, scope.UserID, scope.TenantID, AbsoluteTimeout.Seconds(), until).Scan(&sessionID); err != nil {
			return err
		}
		for _, event := range events {
			if err := tenant.Audit(ctx, tx, scope, event, "user:"+tenant.FormatID(scope.UserID)); err != nil {
				return err
			}
		}
		if err := tenant.Audit(ctx, tx, scope, "session.created", "session:"+tenant.FormatID(sessionID)); err != nil {
			return err
		}
		var err error
		principal, err = loadPrincipal(ctx, tx, sessionID, scope)
		return err
	})
	return principal, err
}

// loadPrincipal reads the session with its user, tenant and membership. It
// returns pgx.ErrNoRows when the user or tenant is not active or the user is
// no longer a member. tx must be in scope.
func loadPrincipal(ctx context.Context, tx pgx.Tx, sessionID tenant.ID, scope tenant.Scope) (Principal, error) {
	p := Principal{SessionID: sessionID, UserID: scope.UserID, TenantID: scope.TenantID}
	var subject string
	err := tx.QueryRow(ctx,
		`SELECT u.subject, u.display_name, t.name, t.type, m.role, s.expires_at
		 FROM sessions s
		 JOIN users u ON u.id = s.user_id
		 JOIN tenants t ON t.id = s.tenant_id
		 JOIN memberships m ON m.tenant_id = s.tenant_id AND m.user_id = s.user_id
		 WHERE s.id = $1 AND u.status = 'active' AND t.status = 'active'`, sessionID).
		Scan(&subject, &p.DisplayName, &p.TenantName, &p.TenantType, &p.Role, &p.ExpiresAt)
	if err != nil {
		return Principal{}, err
	}
	if name, ok := strings.CutPrefix(subject, localSubjectPrefix); ok {
		p.LoginName = name
	}
	return p, nil
}

func setAuthHash(ctx context.Context, tx pgx.Tx, hash []byte) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, hex.EncodeToString(hash)); err != nil {
		return fmt.Errorf("identity: set auth hash: %w", err)
	}
	return nil
}

var loginNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)

func normalizeLoginName(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if !loginNamePattern.MatchString(name) {
		return "", invalid("loginName", "must be 1 to 63 characters of a-z, 0-9, dot, underscore or hyphen, starting with a letter or digit")
	}
	return name, nil
}

func normalizeDisplayName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); !utf8.ValidString(name) || n < 1 || n > 200 {
		return "", invalid("displayName", "must be 1 to 200 characters")
	}
	return name, nil
}

// Setup codes are 160 random bits in base32, shown in groups of four so that
// they can be read and typed. Tokens are 256 random bits.
var codeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

const (
	setupCodeBytes = 20
	tokenBytes     = 32
)

func newSetupCode() (string, []byte, error) {
	raw := make([]byte, setupCodeBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("identity: random: %w", err)
	}
	encoded := strings.ToLower(codeEncoding.EncodeToString(raw))
	var groups []string
	for i := 0; i < len(encoded); i += 4 {
		groups = append(groups, encoded[i:i+4])
	}
	hash := sha256.Sum256(raw)
	return strings.Join(groups, "-"), hash[:], nil
}

// setupCodeHash accepts the code in any case, with or without separators.
func setupCodeHash(code string) ([]byte, bool) {
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	raw, err := codeEncoding.DecodeString(code)
	if err != nil || len(raw) != setupCodeBytes {
		return nil, false
	}
	hash := sha256.Sum256(raw)
	return hash[:], true
}

func newToken() (string, []byte, error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("identity: random: %w", err)
	}
	hash := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(raw), hash[:], nil
}

func tokenHash(token string) ([]byte, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenBytes {
		return nil, false
	}
	hash := sha256.Sum256(raw)
	return hash[:], true
}
