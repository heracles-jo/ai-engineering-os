package enrollment

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

const (
	// CodeTTL is how long an enrollment code can be redeemed.
	CodeTTL = 10 * time.Minute
	// MaxLiveCodes is how many codes of one member in one tenant may wait
	// to be redeemed at the same time.
	MaxLiveCodes = 5
	maxNameRunes = 100

	StatusActive  = "active"
	StatusRevoked = "revoked"

	// Advisory lock namespace for a member's enrollment codes. 1001 and
	// 1002 belong to internal/tenant.
	lockEnrollmentCodes = 1003

	uniqueViolation     = "23505"
	publicKeyConstraint = "worker_certificates_public_key_hash_key"
)

var (
	// ErrInvalidCode is returned for a code that is unknown, expired or
	// already used, and for one whose issuer has left the tenant. The
	// cases are not told apart.
	ErrInvalidCode = errors.New("enrollment: the code is invalid, expired or already used")
	// ErrKeyReused is returned when the public key of a signing request
	// already has a certificate. A Worker makes a new key every time.
	ErrKeyReused = errors.New("enrollment: the public key already has a certificate")
	// ErrTooManyCodes is returned when MaxLiveCodes codes are waiting.
	ErrTooManyCodes = errors.New("enrollment: too many enrollment codes are waiting to be used")
	// ErrCertificateRejected is returned by VerifyPeer. The wrapped text
	// says why, for the server's log; it is not sent to the peer.
	ErrCertificateRejected = errors.New("enrollment: the certificate is not accepted")
)

func invalid(field, reason string) error { return &tenant.InputError{Field: field, Reason: reason} }

// reason is why a certificate was refused: one of the sentences below and
// nothing else. It is a type of its own so that a refusal is not made of
// what a certificate, the registry or a database error said: a string that
// is put together at run time is not a reason, and reject does not take it.
// A test reads the calls of reject and holds that each names one of these
// (TestARefusalIsOneOfTheFixedSentences).
type reason string

const (
	reasonNone            reason = "no certificate"
	reasonUntrusted       reason = "it does not chain to a trusted CA, is not a client certificate or is not valid now"
	reasonNoWorker        reason = "it names no worker"
	reasonUnknown         reason = "it is not in the registry"
	reasonRevoked         reason = "it is revoked"
	reasonExpired         reason = "it has expired"
	reasonMisnamed        reason = "its name does not match the registry"
	reasonOwnerGone       reason = "its owner is no longer an active member of an active tenant"
	reasonRevokedMeantime reason = "revoked while the session was being opened"
)

// rejection is a refusal of a certificate. Only this package makes one.
type rejection struct{ reason reason }

func (r *rejection) Error() string { return ErrCertificateRejected.Error() + ": " + string(r.reason) }
func (r *rejection) Unwrap() error { return ErrCertificateRejected }

func reject(why reason) error { return &rejection{why} }

// RejectionReason is why this package refused a certificate, for the
// server's log: one of its fixed sentences, or "" when err is not a refusal
// this package made.
func RejectionReason(err error) string {
	var r *rejection
	if errors.As(err, &r) {
		return string(r.reason)
	}
	return ""
}

// Worker is an enrolled Worker.
type Worker struct {
	ID          tenant.ID
	TenantID    tenant.ID
	OwnerUserID tenant.ID
	Name        string
	Status      string
	CreatedAt   time.Time
	RevokedAt   *time.Time
	// The newest certificate: hex SHA-256 fingerprint and expiry.
	CertFingerprint string
	CertNotAfter    *time.Time
	// Connected says whether the Worker holds a stream to the gateway now:
	// its newest session is open and its last heartbeat is younger than
	// the lease. The rest is that session, zero if there never was one;
	// what the Worker said about itself is its own claim.
	Connected       bool
	LastSeenAt      *time.Time
	ProtocolVersion string
	WorkerVersion   string
	OSArch          string
	CapabilityIDs   []string
}

// Code is a one-time enrollment code. Code.Code is shown to the member once
// and stored only as a hash.
type Code struct {
	Code      string
	ExpiresAt time.Time
}

// Enrollment is what a Worker gets back: its record, its certificate and
// the CA certificates the certificate chains to.
type Enrollment struct {
	Worker      Worker
	Certificate Certificate
	CABundlePEM []byte
}

// Peer is a Worker whose certificate VerifyPeer accepted.
type Peer struct {
	EnrollmentTrace string
	Identity
	OwnerUserID tenant.ID
	Fingerprint [sha256.Size]byte
	NotAfter    time.Time
}

// Service enrolls Workers. db must be a connection pool of the application
// role.
type Service struct {
	db     tenant.Beginner
	ca     *Authority
	policy authz.Policy
	// Now is the clock for checking a certificate's validity period. Nil
	// means time.Now. Tests set it.
	Now func() time.Time
}

// NewService returns a Service that signs with ca and authorizes with
// policy. A nil policy allows nothing.
func NewService(db tenant.Beginner, ca *Authority, policy authz.Policy) (*Service, error) {
	if db == nil || ca == nil {
		return nil, errors.New("enrollment: a database and a CA are required")
	}
	return &Service{db: db, ca: ca, policy: policy}, nil
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// access says which Workers the actor of scope may see and revoke: none
// (authz.ErrForbidden), their own, or with all every Worker of the tenant.
// It locks the actor's membership, so the answer holds for the transaction.
func (s *Service) access(ctx context.Context, tx pgx.Tx, scope tenant.Scope) (all bool, err error) {
	role, err := tenant.LockRole(ctx, tx, scope)
	if err != nil {
		return false, err
	}
	if err := authz.Check(s.policy, role, authz.WorkerEnroll); err != nil {
		return false, err
	}
	return authz.Check(s.policy, role, authz.WorkerManage) == nil, nil
}

// IssueCode issues a one-time code with which the actor of scope enrolls
// one Worker of their own, named name. The code is valid for CodeTTL.
func (s *Service) IssueCode(ctx context.Context, scope tenant.Scope, name string) (Code, error) {
	name, err := cleanName(name)
	if err != nil {
		return Code{}, err
	}
	code, hash, err := newCode()
	if err != nil {
		return Code{}, err
	}
	out := Code{Code: code}
	err = tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		if _, err := s.access(ctx, tx, scope); err != nil {
			return err
		}
		// One request at a time per member, so the cap below holds.
		lock := tenant.FormatID(scope.TenantID) + "\n" + tenant.FormatID(scope.UserID)
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, lockEnrollmentCodes, lock); err != nil {
			return fmt.Errorf("enrollment: lock codes: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`DELETE FROM worker_enrollment_codes
			 WHERE tenant_id = $1 AND user_id = $2 AND (used_at IS NOT NULL OR expires_at <= now())`,
			scope.TenantID, scope.UserID); err != nil {
			return fmt.Errorf("enrollment: clear dead codes: %w", err)
		}
		var live int
		if err := tx.QueryRow(ctx,
			`SELECT count(*) FROM worker_enrollment_codes
			 WHERE tenant_id = $1 AND user_id = $2 AND used_at IS NULL AND expires_at > now()`,
			scope.TenantID, scope.UserID).Scan(&live); err != nil {
			return fmt.Errorf("enrollment: count codes: %w", err)
		}
		if live >= MaxLiveCodes {
			return ErrTooManyCodes
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO worker_enrollment_codes (code_hash, tenant_id, user_id, worker_name, expires_at)
			 VALUES ($1, $2, $3, $4, now() + make_interval(secs => $5)) RETURNING expires_at`,
			hash, scope.TenantID, scope.UserID, name, CodeTTL.Seconds()).Scan(&out.ExpiresAt); err != nil {
			return fmt.Errorf("enrollment: store code: %w", err)
		}
		return tenant.Audit(ctx, tx, scope, "worker.enrollment_code_issued", "user:"+tenant.FormatID(scope.UserID))
	})
	if err != nil {
		return Code{}, err
	}
	return out, nil
}

// Enroll redeems a code: it registers a Worker for the member who issued
// the code and signs a certificate over the key of the signing request.
// There is no session; the code is the authority, and it works once.
//
// A request that fails leaves the code unused, so a Worker that sent a bad
// signing request can try again with the same code.
func (s *Service) Enroll(ctx context.Context, code, csrPEM string) (Enrollment, error) {
	req, err := ParseRequest(csrPEM)
	if err != nil {
		return Enrollment{}, err
	}
	hash, ok := codeHash(code)
	if !ok {
		return Enrollment{}, ErrInvalidCode
	}
	var out Enrollment
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, hash); err != nil {
			return err
		}
		// The certificate's validity is counted from the database clock,
		// the same one the registry's lifetime constraint uses.
		var workerID tenant.ID
		var now time.Time
		if err := tx.QueryRow(ctx, `SELECT uuidv7(), now()`).Scan(&workerID, &now); err != nil {
			return fmt.Errorf("enrollment: new worker id: %w", err)
		}
		var scope tenant.Scope
		var name string
		err := tx.QueryRow(ctx,
			`UPDATE worker_enrollment_codes SET used_at = now(), worker_id = $2
			 WHERE code_hash = $1 AND used_at IS NULL AND expires_at > now()
			 RETURNING tenant_id, user_id, worker_name`,
			hash, workerID).Scan(&scope.TenantID, &scope.UserID, &name)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCode
		}
		if err != nil {
			return fmt.Errorf("enrollment: redeem code: %w", err)
		}
		return tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
			// The issuer must still be an active member of an active
			// tenant, with a role that may enroll.
			if err := activeMember(ctx, tx, scope); err != nil {
				return err
			}
			// A Worker is told nothing about the issuer: a role that may
			// no longer enroll is an invalid code like any other.
			if _, err := s.access(ctx, tx, scope); errors.Is(err, authz.ErrForbidden) {
				return ErrInvalidCode
			} else if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `SELECT set_config('app.enrollment_trace',$1,true)`, telemetry.Reference(ctx)); err != nil {
				return fmt.Errorf("enrollment: set trace: %w", err)
			}
			worker := Worker{ID: workerID, TenantID: scope.TenantID, OwnerUserID: scope.UserID, Name: name, Status: StatusActive}
			if err := tx.QueryRow(ctx,
				`INSERT INTO workers (tenant_id, id, owner_user_id, name) VALUES ($1, $2, $3, $4) RETURNING created_at`,
				scope.TenantID, workerID, scope.UserID, name).Scan(&worker.CreatedAt); err != nil {
				return fmt.Errorf("enrollment: create worker: %w", err)
			}
			cert, err := s.ca.issue(req, Identity{TenantID: scope.TenantID, WorkerID: workerID}, now)
			if err != nil {
				return err
			}
			issuer := s.ca.Fingerprint()
			_, err = tx.Exec(ctx,
				`INSERT INTO worker_certificates
				   (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				cert.Fingerprint[:], scope.TenantID, workerID, cert.Serial, req.KeyHash[:], issuer[:], cert.NotBefore, cert.NotAfter)
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == publicKeyConstraint {
				return ErrKeyReused
			}
			if err != nil {
				return fmt.Errorf("enrollment: record certificate: %w", err)
			}
			if err := tenant.Audit(ctx, tx, scope, "worker.enrolled", "worker:"+tenant.FormatID(workerID)); err != nil {
				return err
			}
			if err := emit(ctx, tx, scope.TenantID, events.WorkerEnrolled, workerID, scope.UserID); err != nil {
				return err
			}
			worker.CertFingerprint = hex.EncodeToString(cert.Fingerprint[:])
			worker.CertNotAfter = &cert.NotAfter
			out = Enrollment{Worker: worker, Certificate: cert, CABundlePEM: s.ca.BundlePEM()}
			return nil
		})
	})
	if err != nil {
		return Enrollment{}, err
	}
	return out, nil
}

// activeMember returns nil when the actor of scope is an active user and a
// member of an active tenant, and ErrInvalidCode when not. tx must be in
// scope.
func activeMember(ctx context.Context, tx pgx.Tx, scope tenant.Scope) error {
	var one int
	err := tx.QueryRow(ctx,
		`SELECT 1 FROM memberships m
		 JOIN tenants t ON t.id = m.tenant_id
		 JOIN users u ON u.id = m.user_id
		 WHERE m.tenant_id = $1 AND m.user_id = $2 AND t.status = 'active' AND u.status = 'active'`,
		scope.TenantID, scope.UserID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidCode
	}
	if err != nil {
		return fmt.Errorf("enrollment: check membership: %w", err)
	}
	return nil
}

// A Worker is connected while its session is open and its last heartbeat is
// younger than the lease. A revoked Worker is never connected, whatever its
// session says.
var workerColumns = `w.id, w.tenant_id, w.owner_user_id, w.name, w.status, w.created_at, w.revoked_at,
	COALESCE(encode(c.fingerprint, 'hex'), ''), c.not_after,
	COALESCE(w.status = 'active' AND s.disconnected_at IS NULL AND s.last_heartbeat_at > now() - ` + leaseInterval + `, false),
	s.last_heartbeat_at, COALESCE(s.protocol_version, ''), COALESCE(s.worker_version, ''), COALESCE(s.os_arch, ''),
	COALESCE(s.capability_ids, '{}')`

// The lease as SQL. It is a constant of this build, not input.
var leaseInterval = fmt.Sprintf("interval '%d seconds'", int(workerproto.Lease.Seconds()))

// The newest certificate and the session of each Worker.
const workerJoins = `LEFT JOIN LATERAL (
	SELECT fingerprint, not_after FROM worker_certificates
	WHERE tenant_id = w.tenant_id AND worker_id = w.id
	ORDER BY issued_at DESC, fingerprint LIMIT 1) c ON true
	LEFT JOIN worker_sessions s ON s.tenant_id = w.tenant_id AND s.worker_id = w.id`

func scanWorker(row pgx.Row) (Worker, error) {
	var w Worker
	err := row.Scan(&w.ID, &w.TenantID, &w.OwnerUserID, &w.Name, &w.Status, &w.CreatedAt, &w.RevokedAt,
		&w.CertFingerprint, &w.CertNotAfter,
		&w.Connected, &w.LastSeenAt, &w.ProtocolVersion, &w.WorkerVersion, &w.OSArch, &w.CapabilityIDs)
	return w, err
}

// List returns one page of the Workers the actor of scope may see, ordered
// by id: their own, or with the role for it every Worker of the tenant.
// next is the id to pass as after for the next page, zero on the last page.
func (s *Service) List(ctx context.Context, scope tenant.Scope, after tenant.ID, limit int) (workers []Worker, next tenant.ID, err error) {
	if limit < 1 || limit > tenant.MaxPageSize {
		return nil, tenant.ID{}, invalid("limit", fmt.Sprintf("must be 1 to %d", tenant.MaxPageSize))
	}
	err = tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		workers, next = nil, tenant.ID{}
		all, err := s.access(ctx, tx, scope)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`SELECT `+workerColumns+` FROM workers w `+workerJoins+`
			 WHERE w.tenant_id = $1 AND w.id > $2 AND ($3 OR w.owner_user_id = $4)
			 ORDER BY w.id LIMIT $5`,
			scope.TenantID, after, all, scope.UserID, limit+1)
		if err != nil {
			return fmt.Errorf("enrollment: list workers: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			w, err := scanWorker(rows)
			if err != nil {
				return fmt.Errorf("enrollment: list workers: %w", err)
			}
			workers = append(workers, w)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("enrollment: list workers: %w", err)
		}
		if len(workers) > limit {
			workers = workers[:limit]
			next = workers[limit-1].ID
		}
		return nil
	})
	if err != nil {
		return nil, tenant.ID{}, err
	}
	return workers, next, nil
}

// Revoke revokes a Worker and every certificate it holds. The actor may
// revoke their own Workers, or with the role for it any Worker of the
// tenant; a Worker they may not see is tenant.ErrNotFound. Revoking a
// revoked Worker changes nothing. It cannot be undone: the Worker enrolls
// again as a new one.
func (s *Service) Revoke(ctx context.Context, scope tenant.Scope, m tenant.Mutation, id tenant.ID) (Worker, bool, error) {
	var all bool
	authorize := func(tx pgx.Tx) (err error) {
		all, err = s.access(ctx, tx, scope)
		return err
	}
	return tenant.Idempotent(ctx, s.db, scope, m, authorize, func(tx pgx.Tx) (Worker, error) {
		load := func() (Worker, error) {
			w, err := scanWorker(tx.QueryRow(ctx,
				`SELECT `+workerColumns+` FROM workers w `+workerJoins+`
				 WHERE w.tenant_id = $1 AND w.id = $2`, scope.TenantID, id))
			if errors.Is(err, pgx.ErrNoRows) {
				return Worker{}, tenant.ErrNotFound
			}
			if err != nil {
				return Worker{}, fmt.Errorf("enrollment: read worker: %w", err)
			}
			return w, nil
		}
		worker, err := load()
		if err != nil {
			return Worker{}, err
		}
		if !all && worker.OwnerUserID != scope.UserID {
			return Worker{}, tenant.ErrNotFound
		}
		tag, err := tx.Exec(ctx,
			`UPDATE workers SET status = 'revoked', revoked_at = now(), revoked_by = $3
			 WHERE tenant_id = $1 AND id = $2 AND status = 'active'`,
			scope.TenantID, id, scope.UserID)
		if err != nil {
			return Worker{}, fmt.Errorf("enrollment: revoke worker: %w", err)
		}
		// Also when the Worker was already revoked: no certificate of a
		// revoked Worker stays usable.
		if _, err := tx.Exec(ctx,
			`UPDATE worker_certificates SET revoked_at = now()
			 WHERE tenant_id = $1 AND worker_id = $2 AND revoked_at IS NULL`,
			scope.TenantID, id); err != nil {
			return Worker{}, fmt.Errorf("enrollment: revoke certificates: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return load()
		}
		if err := tenant.Audit(ctx, tx, scope, "worker.revoked", "worker:"+tenant.FormatID(id)); err != nil {
			return Worker{}, err
		}
		if err := emit(ctx, tx, scope.TenantID, events.WorkerRevoked, id, worker.OwnerUserID); err != nil {
			return Worker{}, err
		}
		return load()
	})
}

// VerifyPeer decides whether a Worker may connect with cert. It is the
// check behind the mTLS handshake (P1-001B wires it into the gateway).
//
// A certificate is accepted when it chains to a trusted CA, is a client
// certificate within its validity period, is recorded in the registry as
// issued for the Worker it names, neither it nor the Worker is revoked, and
// the Worker's owner is still an active member of an active tenant. A
// certificate that verifies but was never recorded is refused.
//
// Every refusal is ErrCertificateRejected. Any other error means the check
// could not be made; the caller refuses the connection then too.
func (s *Service) VerifyPeer(ctx context.Context, cert *x509.Certificate) (Peer, error) {
	if cert == nil {
		return Peer{}, reject(reasonNone)
	}
	if _, err := cert.Verify(x509.VerifyOptions{
		Roots:       s.ca.Pool(),
		CurrentTime: s.now(),
		KeyUsages:   []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}); err != nil {
		return Peer{}, reject(reasonUntrusted)
	}
	id, ok := identityOf(cert)
	if !ok {
		return Peer{}, reject(reasonNoWorker)
	}
	peer := Peer{Identity: id, Fingerprint: sha256.Sum256(cert.Raw), NotAfter: cert.NotAfter}
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, peer.Fingerprint[:]); err != nil {
			return err
		}
		var recorded Identity
		var revoked, live bool
		var status string
		err := tx.QueryRow(ctx,
			`SELECT c.tenant_id, c.worker_id, c.revoked_at IS NOT NULL, c.not_after > now(), w.owner_user_id, w.status, w.enrollment_trace
			 FROM worker_certificates c
			 JOIN workers w ON w.tenant_id = c.tenant_id AND w.id = c.worker_id
			 WHERE c.fingerprint = $1`, peer.Fingerprint[:]).
			Scan(&recorded.TenantID, &recorded.WorkerID, &revoked, &live, &peer.OwnerUserID, &status, &peer.EnrollmentTrace)
		if errors.Is(err, pgx.ErrNoRows) {
			return reject(reasonUnknown)
		}
		if err != nil {
			return fmt.Errorf("enrollment: read registry: %w", err)
		}
		switch {
		case revoked || status != StatusActive:
			return reject(reasonRevoked)
		case !live:
			return reject(reasonExpired)
		case recorded != id:
			return reject(reasonMisnamed)
		}
		scope := tenant.Scope{TenantID: recorded.TenantID, UserID: peer.OwnerUserID}
		return tenant.InScope(ctx, tx, scope, func(tx pgx.Tx) error {
			if err := activeMember(ctx, tx, scope); errors.Is(err, ErrInvalidCode) {
				return reject(reasonOwnerGone)
			} else if err != nil {
				return err
			}
			return nil
		})
	})
	if err != nil {
		return Peer{}, err
	}
	return peer, nil
}

// emit tells the owner of a Worker, and the members who manage the
// tenant's Workers, what happened to it: the people who see it in the
// list of Workers.
func emit(ctx context.Context, tx pgx.Tx, tenantID tenant.ID, kind string, workerID, owner tenant.ID) error {
	return events.Emit(ctx, tx, tenantID, events.Event{
		Type: kind, AggregateID: events.Worker(workerID), Audience: events.ToUserAndManagers(owner),
		Data: map[string]any{"workerId": tenant.FormatID(workerID)},
	})
}

func setAuthHash(ctx context.Context, tx pgx.Tx, hash []byte) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, hex.EncodeToString(hash)); err != nil {
		return fmt.Errorf("enrollment: set auth hash: %w", err)
	}
	return nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	bad := !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl)
	if n := utf8.RuneCountInString(name); bad || n < 1 || n > maxNameRunes {
		return "", invalid("name", fmt.Sprintf("must be 1 to %d characters without control characters", maxNameRunes))
	}
	return name, nil
}

// Enrollment codes are 160 random bits in base32, shown in groups of four
// so that they can be read and typed, like setup codes (ADR-010).
var codeEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

const codeBytes = 20

func newCode() (string, []byte, error) {
	raw := make([]byte, codeBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("enrollment: random: %w", err)
	}
	encoded := strings.ToLower(codeEncoding.EncodeToString(raw))
	var groups []string
	for i := 0; i < len(encoded); i += 4 {
		groups = append(groups, encoded[i:i+4])
	}
	hash := sha256.Sum256(raw)
	return strings.Join(groups, "-"), hash[:], nil
}

// codeHash accepts the code in any case, with or without separators.
func codeHash(code string) ([]byte, bool) {
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
	raw, err := codeEncoding.DecodeString(code)
	if err != nil || len(raw) != codeBytes {
		return nil, false
	}
	hash := sha256.Sum256(raw)
	return hash[:], true
}
