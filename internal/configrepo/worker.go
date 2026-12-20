package configrepo

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// A Worker follows the configuration of its owner (ADR-015): it sees the
// scopes its owner sees, reads their revisions, and says where it stands.
// It writes no revision.

// WorkerPeer is a Worker whose certificate the gateway verified against
// the registry.
type WorkerPeer struct {
	TenantID    tenant.ID
	WorkerID    tenant.ID
	OwnerUserID tenant.ID
	// Fingerprint is the SHA-256 of the certificate it presented.
	Fingerprint [32]byte
}

// as is the scope a Worker reads in: its owner's.
func (p WorkerPeer) as() tenant.Scope {
	return tenant.Scope{TenantID: p.TenantID, UserID: p.OwnerUserID}
}

// What a Worker says of a scope.
const (
	StateApplied = "applied"
	StateFailed  = "failed"
	// MaxDrift is the largest count of differing files a state holds.
	MaxDrift = 100000
)

// ErrUnknownRevision means a state names a revision that is not one of
// its scope.
var ErrUnknownRevision = errors.New("configrepo: no such revision in the scope")

// WorkerState is where a Worker stands on a scope. It is the Worker's
// claim.
type WorkerState struct {
	WorkerID tenant.ID
	ScopeID  tenant.ID
	// Kind is the scope's. Set when a state is read.
	Kind string
	// AppliedRevisionID is the revision the Worker's directory follows,
	// zero for none. AppliedSeq is its number, set when a state is read.
	AppliedRevisionID tenant.ID
	AppliedSeq        int64
	Status            string
	// FailedRevisionID and ReasonCode say what could not be applied and
	// which rule stopped it. Both are set when Status is StateFailed and
	// neither otherwise.
	FailedRevisionID tenant.ID
	ReasonCode       string
	// DriftCount is how many files of the revision differ in the
	// directory because they were changed there.
	DriftCount int
	ReportedAt time.Time
}

var reasonCode = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)

func (st WorkerState) validate() error {
	failed := st.Status == StateFailed
	switch {
	case st.Status != StateApplied && !failed:
		return &tenant.InputError{Field: "status", Reason: "is not one this server knows"}
	case failed != (st.FailedRevisionID != tenant.ID{}):
		return &tenant.InputError{Field: "failedRevisionId", Reason: "is set exactly when the status is failed"}
	case failed != (st.ReasonCode != ""):
		return &tenant.InputError{Field: "reasonCode", Reason: "is set exactly when the status is failed"}
	case failed && !reasonCode.MatchString(st.ReasonCode):
		return &tenant.InputError{Field: "reasonCode", Reason: "is not a rule id"}
	case st.DriftCount < 0 || st.DriftCount > MaxDrift:
		return &tenant.InputError{Field: "driftCount", Reason: "is out of range"}
	}
	return nil
}

// SigningKeys returns the public key of every key that signed a revision,
// by key id.
func (s *Service) SigningKeys() map[string]ed25519.PublicKey { return s.signer.PublicKeys() }

// WorkerScopes returns the scopes a Worker follows, each with its newest
// revision: those its owner reaches.
func (s *Service) WorkerScopes(ctx context.Context, p WorkerPeer) ([]Scope, error) {
	return s.ListScopes(ctx, p.as())
}

// WorkerPack returns what a revision holds as a Git pack. commit must be
// a revision of the scope, and the scope one the Worker's owner reaches:
// nothing else in the repository is served.
func (s *Service) WorkerPack(ctx context.Context, p WorkerPeer, scopeID tenant.ID, commit string) ([]byte, error) {
	if !isObjectID(commit) {
		return nil, ErrUnknownCommit
	}
	scope := p.as()
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		role, err := tenant.LockRole(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := authz.Check(s.policy, role, authz.ConfigRead); err != nil {
			return err
		}
		if _, err := loadScope(ctx, tx, scope, scopeID); err != nil {
			return err
		}
		var known bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM config_revisions WHERE tenant_id = $1 AND scope_id = $2 AND git_commit = $3)`,
			scope.TenantID, scopeID, commit).Scan(&known); err != nil {
			return fmt.Errorf("configrepo: read the revision: %w", err)
		}
		if !known {
			return ErrUnknownCommit
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.store.Pack(ctx, RepoKey{TenantID: p.TenantID, ScopeID: scopeID}, commit)
}

// ReportWorker records where a Worker stands on a scope. The row is
// written in the Worker's name: the database accepts it only with the
// Worker's certificate (migration 00007). A change of what the Worker
// follows, or of whether it failed, is audited.
func (s *Service) ReportWorker(ctx context.Context, p WorkerPeer, st WorkerState) error {
	if err := st.validate(); err != nil {
		return err
	}
	scope := p.as()
	return pgx.BeginFunc(ctx, s.db, func(outer pgx.Tx) error {
		if _, err := outer.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, hex.EncodeToString(p.Fingerprint[:])); err != nil {
			return fmt.Errorf("configrepo: present the certificate: %w", err)
		}
		return tenant.InScope(ctx, outer, scope, func(tx pgx.Tx) error {
			role, err := tenant.LockRole(ctx, tx, scope)
			if err != nil {
				return err
			}
			if err := authz.Check(s.policy, role, authz.ConfigRead); err != nil {
				return err
			}
			if _, err := loadScope(ctx, tx, scope, st.ScopeID); err != nil {
				return err
			}
			for _, id := range []tenant.ID{st.AppliedRevisionID, st.FailedRevisionID} {
				if id == (tenant.ID{}) {
					continue
				}
				var known bool
				if err := tx.QueryRow(ctx,
					`SELECT EXISTS (SELECT 1 FROM config_revisions WHERE tenant_id = $1 AND scope_id = $2 AND id = $3)`,
					scope.TenantID, st.ScopeID, id).Scan(&known); err != nil {
					return fmt.Errorf("configrepo: read the revision: %w", err)
				}
				if !known {
					return ErrUnknownRevision
				}
			}
			var before WorkerState
			var applied, failed *tenant.ID
			var reason *string
			err = tx.QueryRow(ctx,
				`SELECT applied_revision_id, status, failed_revision_id, reason_code FROM worker_config_states
				 WHERE tenant_id = $1 AND worker_id = $2 AND scope_id = $3 FOR UPDATE`,
				p.TenantID, p.WorkerID, st.ScopeID).Scan(&applied, &before.Status, &failed, &reason)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("configrepo: read the worker's state: %w", err)
			}
			known := err == nil
			if applied != nil {
				before.AppliedRevisionID = *applied
			}
			if failed != nil {
				before.FailedRevisionID = *failed
			}
			if reason != nil {
				before.ReasonCode = *reason
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO worker_config_states AS w
				   (tenant_id, worker_id, scope_id, applied_revision_id, status, failed_revision_id, reason_code,
				    drift_count, cert_fingerprint)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
				 ON CONFLICT (tenant_id, worker_id, scope_id) DO UPDATE SET
				   applied_revision_id = EXCLUDED.applied_revision_id, status = EXCLUDED.status,
				   failed_revision_id = EXCLUDED.failed_revision_id, reason_code = EXCLUDED.reason_code,
				   drift_count = EXCLUDED.drift_count, cert_fingerprint = EXCLUDED.cert_fingerprint,
				   reported_at = now()`,
				p.TenantID, p.WorkerID, st.ScopeID, nullable(st.AppliedRevisionID), st.Status,
				nullable(st.FailedRevisionID), nullableText(st.ReasonCode), st.DriftCount, p.Fingerprint[:]); err != nil {
				return fmt.Errorf("configrepo: record the worker's state: %w", err)
			}
			same := known && before.AppliedRevisionID == st.AppliedRevisionID && before.Status == st.Status &&
				before.FailedRevisionID == st.FailedRevisionID && before.ReasonCode == st.ReasonCode
			if same || (!known && st.AppliedRevisionID == (tenant.ID{}) && st.Status == StateApplied) {
				// Nothing changed, or a Worker that has applied nothing
				// said so for the first time.
				return nil
			}
			target := fmt.Sprintf("worker:%s config_scope:%s revision:%s",
				tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID), tenant.FormatID(st.AppliedRevisionID))
			action := "config.applied"
			if st.Status == StateFailed {
				action = "config.apply_failed"
				target = fmt.Sprintf("worker:%s config_scope:%s revision:%s reason:%s",
					tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID), tenant.FormatID(st.FailedRevisionID), st.ReasonCode)
			}
			return tenant.Audit(ctx, tx, scope, action, target)
		})
	})
}

func nullable(id tenant.ID) any {
	if id == (tenant.ID{}) {
		return nil
	}
	return id
}

func nullableText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// WorkerStates returns what the named Workers of the caller's tenant said
// of the scopes the caller reaches, by Worker. The state of another
// member's own scope is not among them.
func (s *Service) WorkerStates(ctx context.Context, scope tenant.Scope, workers []tenant.ID) (map[tenant.ID][]WorkerState, error) {
	if len(workers) == 0 {
		return map[tenant.ID][]WorkerState{}, nil
	}
	var out map[tenant.ID][]WorkerState
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		out = map[tenant.ID][]WorkerState{}
		role, err := tenant.LockRole(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := authz.Check(s.policy, role, authz.ConfigRead); err != nil {
			return err
		}
		rows, err := tx.Query(ctx,
			`SELECT w.worker_id, w.scope_id, s.kind, w.applied_revision_id, COALESCE(r.seq, 0), w.status,
			        w.failed_revision_id, COALESCE(w.reason_code, ''), w.drift_count, w.reported_at
			 FROM worker_config_states w
			 JOIN config_scopes s ON s.tenant_id = w.tenant_id AND s.id = w.scope_id
			 LEFT JOIN config_revisions r
			   ON r.tenant_id = w.tenant_id AND r.scope_id = w.scope_id AND r.id = w.applied_revision_id
			 WHERE w.tenant_id = $1 AND w.worker_id = ANY($2)
			 ORDER BY w.worker_id, s.kind DESC, w.scope_id`, scope.TenantID, workers)
		if err != nil {
			return fmt.Errorf("configrepo: list worker states: %w", err)
		}
		states, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (WorkerState, error) {
			var st WorkerState
			var applied, failed *tenant.ID
			err := row.Scan(&st.WorkerID, &st.ScopeID, &st.Kind, &applied, &st.AppliedSeq, &st.Status,
				&failed, &st.ReasonCode, &st.DriftCount, &st.ReportedAt)
			if applied != nil {
				st.AppliedRevisionID = *applied
			}
			if failed != nil {
				st.FailedRevisionID = *failed
			}
			return st, err
		})
		if err != nil {
			return fmt.Errorf("configrepo: list worker states: %w", err)
		}
		for _, st := range states {
			out[st.WorkerID] = append(out[st.WorkerID], st)
		}
		return nil
	})
	return out, err
}
