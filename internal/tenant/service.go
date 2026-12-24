package tenant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
)

const (
	// IdempotencyRetention is how long the result of a mutation is kept for
	// replay. The table enforces the same bound.
	IdempotencyRetention = 24 * time.Hour
	// MaxPageSize bounds one page of a list.
	MaxPageSize = 100

	maxTenantsListed = 500
	uniqueViolation  = "23505"

	// How many expired idempotency records of the caller one mutation
	// clears on its way.
	expiredSweep = 100

	// Namespaces of the advisory locks (the two-key form), so that a
	// client-chosen Idempotency-Key can never collide with the lock on a
	// tenant's memberships. The migration uses lockMemberships too.
	// internal/enrollment uses 1003 for a member's enrollment codes.
	lockIdempotency = 1001
	lockMemberships = 1002

	tenantLockWait = 3 * time.Second
)

var (
	// ErrNotFound means the resource does not exist in the caller's tenant.
	// A resource of another tenant is reported the same way.
	ErrNotFound = errors.New("tenant: no such resource")
	// ErrNameTaken means another resource of the tenant has the name.
	ErrNameTaken = errors.New("tenant: the name is already in use")
	// ErrKeyReused means the idempotency key was already used for a request
	// with a different body.
	ErrKeyReused = errors.New("tenant: the idempotency key was used for a different request")
	// ErrLastOwner means the change would leave the tenant without an owner.
	ErrLastOwner = errors.New("tenant: a tenant must keep at least one owner")
)

// InputError reports a rejected field. It never carries the rejected value.
type InputError struct{ Field, Reason string }

func (e *InputError) Error() string { return "tenant: " + e.Field + " " + e.Reason }

// Membership is a tenant together with the caller's role in it.
type Membership struct {
	TenantID ID
	Name     string
	Type     string
	Role     string
}

// Project is a project of a tenant.
type Project struct {
	ID             ID
	Name           string
	Classification string
	Version        int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Mutation identifies one state-changing request for idempotent replay. The
// key is scoped to the tenant and actor of the request scope, and to Method
// and Path. BodyHash is the SHA-256 of the request body.
type Mutation struct {
	Key      string
	Method   string
	Path     string
	BodyHash [32]byte
}

// Validate says whether the mutation can be used at all. Idempotent
// refuses the same ones; a caller that does work before it gets there asks
// first, so that the work is not done for a request that cannot be kept.
func (m Mutation) Validate() error { return m.validate() }

func (m Mutation) validate() error {
	if len(m.Key) < 16 || len(m.Key) > 128 {
		return &InputError{Field: "Idempotency-Key", Reason: "must be 16 to 128 characters"}
	}
	for i := 0; i < len(m.Key); i++ {
		if m.Key[i] < 0x21 || m.Key[i] > 0x7e {
			return &InputError{Field: "Idempotency-Key", Reason: "must be visible ASCII without spaces"}
		}
	}
	if m.Method == "" || m.Path == "" || len(m.Path) > 500 {
		return errors.New("tenant: a mutation needs a method and a path")
	}
	return nil
}

// Service is the tenant-scoped application service behind the API. db must
// be a connection pool of the application role. Callers pass a Scope that
// comes from an authenticated session.
//
// Mutations check the role policy themselves, inside their transaction and
// with the caller's membership locked, so the role cannot change between
// the check and the change. A caller may check earlier to answer sooner; it
// cannot skip the check.
type Service struct {
	db     Beginner
	policy authz.Policy
}

// NewService returns a Service on db that authorizes mutations with policy.
// A nil policy allows no mutation.
func NewService(db Beginner, policy authz.Policy) *Service {
	return &Service{db: db, policy: policy}
}

// requireRole checks that the actor of s may perform action in the tenant
// of s. It locks the actor's membership until the transaction ends: a role
// change or removal waits for it. Someone who is not a member is refused
// like a member whose role is not enough.
func requireRole(ctx context.Context, tx pgx.Tx, s Scope, policy authz.Policy, action authz.Action) error {
	role, err := LockRole(ctx, tx, s)
	if err != nil {
		return err
	}
	return authz.Check(policy, role, action)
}

// LockRole returns the role of the actor of s in the tenant of s and locks
// the membership until the transaction ends, so the role cannot change
// under a decision made with it. Someone who is not a member gets
// authz.ErrForbidden. tx must be in scope s.
func LockRole(ctx context.Context, tx pgx.Tx, s Scope) (string, error) {
	var role string
	err := tx.QueryRow(ctx,
		`SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2 FOR SHARE`,
		s.TenantID, s.UserID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", authz.ErrForbidden
	}
	if err != nil {
		return "", fmt.Errorf("tenant: read role: %w", err)
	}
	return role, nil
}

// ListTenants returns the active tenants userID belongs to, the personal
// tenant first.
func (s *Service) ListTenants(ctx context.Context, userID ID) ([]Membership, error) {
	var out []Membership
	err := InScope(ctx, s.db, Scope{UserID: userID}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT t.id, t.name, t.type, m.role
			 FROM memberships m JOIN tenants t ON t.id = m.tenant_id
			 WHERE m.user_id = $1 AND t.status = 'active'
			 ORDER BY (t.type = 'personal') DESC, t.id
			 LIMIT $2`, userID, maxTenantsListed)
		if err != nil {
			return err
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (Membership, error) {
			var m Membership
			err := row.Scan(&m.TenantID, &m.Name, &m.Type, &m.Role)
			return m, err
		})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("tenant: list tenants: %w", err)
	}
	return out, nil
}

// CreateOrganization creates an organization tenant owned by the caller. The
// request is recorded in the tenant the caller is acting in. replayed
// reports that the result is the stored one of an earlier identical request.
func (s *Service) CreateOrganization(ctx context.Context, scope Scope, m Mutation, name string) (result Membership, replayed bool, err error) {
	if name, err = cleanName("name", name); err != nil {
		return Membership{}, false, err
	}
	// No role is needed: the organization is the caller's own.
	return idempotent(ctx, s.db, scope, m, tenantLockWait, nil, func(tx pgx.Tx) (Membership, error) {
		org, err := CreateOrganization(ctx, tx, scope.UserID, name)
		if err != nil {
			return Membership{}, err
		}
		return Membership{TenantID: org.TenantID, Name: name, Type: "organization", Role: "owner"}, nil
	})
}

// ListProjects returns up to limit projects of the tenant after the project
// with id after (the zero ID starts from the beginning), oldest first. next
// is the id to pass as after for the following page, or the zero ID when
// there is none.
func (s *Service) ListProjects(ctx context.Context, scope Scope, after ID, limit int) (items []Project, next ID, err error) {
	if limit < 1 || limit > MaxPageSize {
		return nil, ID{}, &InputError{Field: "limit", Reason: fmt.Sprintf("must be 1 to %d", MaxPageSize)}
	}
	var cursor any
	if after != (ID{}) {
		cursor = after
	}
	err = InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, name, classification, version, created_at, updated_at
			 FROM projects
			 WHERE tenant_id = $1 AND ($2::uuid IS NULL OR id > $2)
			 ORDER BY id LIMIT $3`, scope.TenantID, cursor, limit+1)
		if err != nil {
			return err
		}
		items, err = pgx.CollectRows(rows, scanProject)
		return err
	})
	if err != nil {
		return nil, ID{}, fmt.Errorf("tenant: list projects: %w", err)
	}
	if len(items) > limit {
		items = items[:limit]
		next = items[limit-1].ID
	}
	return items, next, nil
}

// GetProject returns the project with id in the caller's tenant.
func (s *Service) GetProject(ctx context.Context, scope Scope, id ID) (Project, error) {
	var p Project
	err := InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, name, classification, version, created_at, updated_at
			 FROM projects WHERE tenant_id = $1 AND id = $2`, scope.TenantID, id)
		if err != nil {
			return err
		}
		p, err = pgx.CollectExactlyOneRow(rows, scanProject)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	if err != nil {
		return Project{}, fmt.Errorf("tenant: get project: %w", err)
	}
	return p, nil
}

var classifications = map[string]bool{"PUBLIC": true, "INTERNAL": true, "CONFIDENTIAL": true, "RESTRICTED": true}

// CreateProject creates a project in the caller's tenant. The caller's role
// must allow project.create (authz.ErrForbidden otherwise), also when the
// request repeats an earlier one. An empty classification means INTERNAL.
func (s *Service) CreateProject(ctx context.Context, scope Scope, m Mutation, name, classification string) (result Project, replayed bool, err error) {
	if name, err = cleanName("name", name); err != nil {
		return Project{}, false, err
	}
	if classification == "" {
		classification = "INTERNAL"
	}
	if !classifications[classification] {
		return Project{}, false, &InputError{Field: "classification", Reason: "must be PUBLIC, INTERNAL, CONFIDENTIAL or RESTRICTED"}
	}
	authorize := func(tx pgx.Tx) error {
		return requireRole(ctx, tx, scope, s.policy, authz.ProjectCreate)
	}
	result, replayed, err = idempotent(ctx, s.db, scope, m, tenantLockWait, authorize, func(tx pgx.Tx) (Project, error) {
		rows, err := tx.Query(ctx,
			`INSERT INTO projects (tenant_id, name, classification) VALUES ($1, $2, $3)
			 RETURNING id, name, classification, version, created_at, updated_at`,
			scope.TenantID, name, classification)
		if err != nil {
			return Project{}, err
		}
		p, err := pgx.CollectExactlyOneRow(rows, scanProject)
		if err != nil {
			return Project{}, err
		}
		return p, audit(ctx, tx, scope, "project.created", "project:"+FormatID(p.ID))
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.TableName == "projects" {
		return Project{}, false, ErrNameTaken
	}
	return result, replayed, err
}

func scanProject(row pgx.CollectableRow) (Project, error) {
	var p Project
	err := row.Scan(&p.ID, &p.Name, &p.Classification, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

// cleanName trims a display name and checks the bounds the tables enforce.
func cleanName(field, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
		return "", &InputError{Field: field, Reason: "must be valid text"}
	}
	if n := utf8.RuneCountInString(name); n < 1 || n > 200 {
		return "", &InputError{Field: field, Reason: "must be 1 to 200 characters"}
	}
	return name, nil
}

// Limit just the wait for the lock. Once acquired, the transaction owns
// it until commit or rollback and continues under the caller's context.
func advisoryLock(ctx context.Context, tx pgx.Tx, limit time.Duration, query string, args ...any) error {
	if limit == 0 {
		_, err := tx.Exec(ctx, query, args...)
		return err
	}
	wait, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	_, err := tx.Exec(wait, query, args...)
	if err != nil && wait.Err() != nil {
		return wait.Err()
	}
	return err
}

// Idempotent is the idempotency store for other tenant-scoped services
// (configrepo and enrollment). It waits for the key lock under the caller's
// context alone, then replays a matching committed result. See idempotent.
func Idempotent[T any](ctx context.Context, db Beginner, s Scope, m Mutation, authorize func(tx pgx.Tx) error, fn func(tx pgx.Tx) (T, error)) (result T, replayed bool, err error) {
	return idempotent(ctx, db, s, m, 0, authorize, fn)
}

// idempotent runs fn at most once for the mutation m in scope s. The first
// request runs fn and stores its result in the same transaction; an
// identical request sent again within IdempotencyRetention gets the stored
// result and replayed is true. The same key with another body is
// ErrKeyReused. A request that fails stores nothing, so it can be retried.
//
// authorize, when not nil, runs first in the same transaction: a caller it
// refuses gets neither a new result nor a stored one.
//
// Requests with the same key are serialised by a transaction-scoped advisory
// lock. CreateOrganization and CreateProject wait up to 3 seconds for it,
// or less if ctx ends sooner. Idempotent passes zero to wait under ctx alone.
// After acquisition the transaction continues under ctx, including replay.
func idempotent[T any](ctx context.Context, db Beginner, s Scope, m Mutation, lockWait time.Duration, authorize func(tx pgx.Tx) error, fn func(tx pgx.Tx) (T, error)) (result T, replayed bool, err error) {
	if err := m.validate(); err != nil {
		return result, false, err
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := setContext(ctx, tx, s, ""); err != nil {
			return err
		}
		if authorize != nil {
			if err := authorize(tx); err != nil {
				return err
			}
		}
		lock := strings.Join([]string{FormatID(s.TenantID), FormatID(s.UserID), m.Method, m.Path, m.Key}, "\n")
		if err := advisoryLock(ctx, tx, lockWait, `SELECT pg_advisory_xact_lock($1, hashtext($2))`, lockIdempotency, lock); err != nil {
			return fmt.Errorf("tenant: lock idempotency key: %w", err)
		}

		var hash, stored []byte
		err := tx.QueryRow(ctx,
			`SELECT request_hash, result FROM idempotency_keys
			 WHERE tenant_id = $1 AND actor_user_id = $2 AND method = $3 AND path = $4 AND key = $5
			   AND expires_at > now()`,
			s.TenantID, s.UserID, m.Method, m.Path, m.Key).Scan(&hash, &stored)
		switch {
		case err == nil:
			if !bytes.Equal(hash, m.BodyHash[:]) {
				return ErrKeyReused
			}
			replayed = true
			return json.Unmarshal(stored, &result)
		case !errors.Is(err, pgx.ErrNoRows):
			return fmt.Errorf("tenant: read idempotency key: %w", err)
		}
		// An expired record of the same key makes room for the new one.
		if _, err := tx.Exec(ctx,
			`DELETE FROM idempotency_keys
			 WHERE tenant_id = $1 AND actor_user_id = $2 AND method = $3 AND path = $4 AND key = $5
			   AND expires_at <= now()`,
			s.TenantID, s.UserID, m.Method, m.Path, m.Key); err != nil {
			return fmt.Errorf("tenant: clear expired idempotency key: %w", err)
		}
		// And the caller's other expired records go with it, a bounded
		// number at a time, so the table does not grow with every key an
		// actor has ever used.
		if _, err := tx.Exec(ctx,
			`DELETE FROM idempotency_keys
			 WHERE (tenant_id, actor_user_id, method, path, key) IN (
			   SELECT tenant_id, actor_user_id, method, path, key FROM idempotency_keys
			   WHERE tenant_id = $1 AND actor_user_id = $2 AND expires_at <= now()
			   LIMIT $3)`,
			s.TenantID, s.UserID, expiredSweep); err != nil {
			return fmt.Errorf("tenant: clear expired idempotency keys: %w", err)
		}

		if result, err = fn(tx); err != nil {
			return err
		}
		// fn may have moved the transaction to another scope.
		if err := setContext(ctx, tx, s, ""); err != nil {
			return err
		}
		encoded, err := json.Marshal(result)
		if err != nil {
			return fmt.Errorf("tenant: encode result: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO idempotency_keys (tenant_id, actor_user_id, method, path, key, request_hash, result, expires_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, now() + make_interval(secs => $8))`,
			s.TenantID, s.UserID, m.Method, m.Path, m.Key, m.BodyHash[:], string(encoded),
			IdempotencyRetention.Seconds()); err != nil {
			return fmt.Errorf("tenant: store idempotency key: %w", err)
		}
		return nil
	})
	if err != nil {
		var zero T
		return zero, false, err
	}
	return result, replayed, nil
}
