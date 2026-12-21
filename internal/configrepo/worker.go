package configrepo

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// A Worker follows the configuration of its owner (ADR-015): it sees the
// scopes its owner sees, reads their revisions, and says where it stands.
// It publishes to one scope: its owner's own (ADR-016).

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
	// MaxDrift is the largest count of differing files a state holds,
	// and the largest of each other count.
	MaxDrift = 100000
	// MaxConflicts is how many conflicts a state lists.
	MaxConflicts = 50
)

// Conflict is one file a Worker's PC and the scope changed in ways that
// do not merge. Each of the three is the SHA-256 of a content in hex, ""
// where there is no file.
type Conflict struct {
	Path   string `json:"path"`
	Base   string `json:"base"`
	Mine   string `json:"mine"`
	Theirs string `json:"theirs"`
}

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
	// PendingCount is how many changes of the directory wait to be
	// published, ConflictCount how many files conflict with the scope and
	// UnsyncedCount how many files of the directory are not sent
	// (ADR-016). Conflicts lists the first conflicts by path.
	PendingCount  int
	ConflictCount int
	UnsyncedCount int
	Conflicts     []Conflict
	ReportedAt    time.Time
}

var sha256Text = regexp.MustCompile(`^[0-9a-f]{64}$`)

func validSum(s string) bool { return s == "" || sha256Text.MatchString(s) }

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
	case st.PendingCount < 0 || st.PendingCount > MaxDrift:
		return &tenant.InputError{Field: "pendingCount", Reason: "is out of range"}
	case st.ConflictCount < 0 || st.ConflictCount > MaxDrift:
		return &tenant.InputError{Field: "conflictCount", Reason: "is out of range"}
	case st.UnsyncedCount < 0 || st.UnsyncedCount > MaxDrift:
		return &tenant.InputError{Field: "unsyncedCount", Reason: "is out of range"}
	case len(st.Conflicts) > MaxConflicts || len(st.Conflicts) > st.ConflictCount:
		return &tenant.InputError{Field: "conflicts", Reason: "lists more than there are or than a state holds"}
	}
	for i, c := range st.Conflicts {
		// A path of a revision, and three hashes that are not all the
		// same thing: a conflict is between contents that differ.
		switch {
		case checkPath(c.Path) != "" || c.Path == ManifestPath:
			return &tenant.InputError{Field: "conflicts", Reason: "names a path no revision can hold"}
		case i > 0 && st.Conflicts[i-1].Path >= c.Path:
			return &tenant.InputError{Field: "conflicts", Reason: "must be sorted by path, each path once"}
		case !validSum(c.Base) || !validSum(c.Mine) || !validSum(c.Theirs):
			return &tenant.InputError{Field: "conflicts", Reason: "a hash is not a SHA-256 in hex"}
		case c.Mine == c.Theirs:
			return &tenant.InputError{Field: "conflicts", Reason: "names a file that is the same on both sides"}
		}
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

// WorkerPublish receives a bundle from a Worker and makes the commit in
// it the next revision of the scope, if the scope's head is still
// expectedParent (ErrParentMismatch otherwise). The scope must be the own
// scope of the Worker's owner: a Worker publishes nowhere else, whatever
// its owner may do when logged in (ADR-016, decision 5). The commit is
// checked by the rules every upload is checked by; one that breaks them
// is a *RejectedError.
func (s *Service) WorkerPublish(ctx context.Context, p WorkerPeer, scopeID, expectedParent tenant.ID, bundle io.Reader) (Revision, error) {
	scope := p.as()
	head := ""
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		head = ""
		if err := s.authorizeWorkerPublish(ctx, tx, scope, scopeID); err != nil {
			return err
		}
		h, err := headOf(ctx, tx, scope.TenantID, scopeID)
		if err != nil {
			return err
		}
		var parent tenant.ID
		if h != nil {
			head, parent = h.GitCommit, h.ID
		}
		// Known before anything is received: a Worker that is behind
		// is told so without its bundle being checked.
		if parent != expectedParent {
			return ErrParentMismatch
		}
		return nil
	})
	if err != nil {
		return Revision{}, err
	}
	staged, err := s.store.Receive(ctx, RepoKey{TenantID: scope.TenantID, ScopeID: scopeID}, head, bundle)
	var rejection *RejectedError
	if errors.As(err, &rejection) {
		s.auditRejection(ctx, scope, scopeID, rejection)
	}
	if err != nil {
		return Revision{}, err
	}
	return s.publishStaged(ctx, p, scopeID, expectedParent, staged)
}

// publishStaged makes a commit that was received from the Worker p the
// next revision of its owner's own scope.
func (s *Service) publishStaged(ctx context.Context, p WorkerPeer, scopeID, expectedParent tenant.ID, staged Staged) (Revision, error) {
	// One request for this commit on this parent. A commit that was
	// published is the head, and WorkerPublish refuses it before it gets
	// here when it is sent again.
	// What is left is two Workers of one owner that made the same commit
	// (the same change, on the same revision, in the same second) and
	// sent it at the same moment: the second is answered with the
	// revision the first one made, which is the commit it sent. So the
	// request does not say which Worker asks.
	m := tenant.Mutation{
		// The method is one the store of requests knows; the path is the
		// gRPC method's, which no request of the REST API has.
		Key: "worker:" + staged.Commit, Method: "POST", Path: "/engineering.worker.v1.WorkerConfig/PublishConfig/" + tenant.FormatID(scopeID),
		BodyHash: sha256.Sum256([]byte(staged.Commit + " " + tenant.FormatID(expectedParent))),
	}
	rev, _, err := s.Publish(ctx, p.as(), m, PublishInput{
		ScopeID: scopeID, ExpectedParent: expectedParent, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit,
		byWorker: p.WorkerID, workerCert: p.Fingerprint,
	})
	return rev, err
}

// WorkerRevisions returns revisions of a scope the Worker's owner reaches,
// newest first, as ListRevisions does.
func (s *Service) WorkerRevisions(ctx context.Context, p WorkerPeer, scopeID, after tenant.ID, limit int) ([]Revision, tenant.ID, error) {
	if scopeID == (tenant.ID{}) {
		return nil, tenant.ID{}, tenant.ErrNotFound
	}
	return s.ListRevisions(ctx, p.as(), scopeID, after, limit)
}

// WorkerRollback makes what the revision numbered targetSeq holds the next
// revision of the scope, as Rollback does, for a Worker: the scope must be
// the own scope of the Worker's owner (ADR-017, decision 4), and the
// revision is recorded as published by the Worker.
func (s *Service) WorkerRollback(ctx context.Context, p WorkerPeer, scopeID, expectedParent tenant.ID, targetSeq int64) (Revision, error) {
	if targetSeq < 1 {
		return Revision{}, &tenant.InputError{Field: "target_seq", Reason: "must be the number of a revision"}
	}
	scope := p.as()
	in := RollbackInput{ScopeID: scopeID, ExpectedParent: expectedParent, TargetSeq: targetSeq}
	staged, target, err := s.prepareRollback(ctx, scope, in, true)
	if err != nil {
		return Revision{}, err
	}
	// One request for this commit: it was made for this call, at this
	// second, and no other call names it.
	m := tenant.Mutation{
		Key: "worker-rollback:" + staged.Commit, Method: "POST", Path: "/engineering.worker.v1.WorkerConfig/RollbackConfig/" + tenant.FormatID(scopeID),
		BodyHash: sha256.Sum256([]byte(staged.Commit + " " + tenant.FormatID(expectedParent))),
	}
	rev, replayed, err := s.publish(ctx, scope, m, PublishInput{
		ScopeID: scopeID, ExpectedParent: expectedParent, ManifestHash: staged.ManifestHash, GitCommit: staged.Commit,
		byWorker: p.WorkerID, workerCert: p.Fingerprint, restores: target.Seq,
	}, nil)
	return rev, s.afterRollback(scope, scopeID, staged, replayed, err)
}

// authorizeWorkerPublish checks, with the owner's membership locked, that
// the scope is the owner's own and that the owner may publish to it.
func (s *Service) authorizeWorkerPublish(ctx context.Context, tx pgx.Tx, scope tenant.Scope, scopeID tenant.ID) error {
	role, err := tenant.LockRole(ctx, tx, scope)
	if err != nil {
		return err
	}
	sc, err := loadScope(ctx, tx, scope, scopeID)
	if err != nil {
		return err
	}
	if sc.Kind != KindUser || !s.canPublish(role, sc, scope.UserID) {
		return authz.ErrForbidden
	}
	return nil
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
			sc, err := loadScope(ctx, tx, scope, st.ScopeID)
			if err != nil {
				return err
			}
			// What a Worker does with a scope is told to whoever sees
			// that Worker's state of the scope: its owner, and for the
			// shared scope the members who manage the tenant's Workers.
			// The events are written last, after everything else this
			// transaction writes (events.Emit).
			var told []events.Event
			tell := func(kind string, data map[string]any) {
				data["workerId"], data["scopeId"] = tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID)
				audience := events.ToUser(p.OwnerUserID)
				if sc.Kind == KindTenant {
					audience = events.ToUserAndManagers(p.OwnerUserID)
				}
				told = append(told, events.Event{
					Type: kind, AggregateID: events.Worker(p.WorkerID), Audience: audience, Data: data,
				})
			}
			emit := func() error {
				for _, e := range told {
					if err := events.Emit(ctx, tx, scope.TenantID, e); err != nil {
						return err
					}
				}
				return nil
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
			// One report per Worker and scope at a time. The lock on the row
			// below is not enough: before the first report there is no row,
			// and two first reports would each take what they say for new.
			if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`,
				lockWorkerStates, tenant.FormatID(p.WorkerID)+"/"+tenant.FormatID(st.ScopeID)); err != nil {
				return fmt.Errorf("configrepo: lock the worker's state: %w", err)
			}
			var before WorkerState
			var applied, failed *tenant.ID
			var reason *string
			err = tx.QueryRow(ctx,
				`SELECT applied_revision_id, status, failed_revision_id, reason_code, conflict_count FROM worker_config_states
				 WHERE tenant_id = $1 AND worker_id = $2 AND scope_id = $3 FOR UPDATE`,
				p.TenantID, p.WorkerID, st.ScopeID).Scan(&applied, &before.Status, &failed, &reason, &before.ConflictCount)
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
			conflicts := st.Conflicts
			if conflicts == nil {
				conflicts = []Conflict{}
			}
			listed, err := json.Marshal(conflicts)
			if err != nil {
				return fmt.Errorf("configrepo: record the worker's state: %w", err)
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO worker_config_states AS w
				   (tenant_id, worker_id, scope_id, applied_revision_id, status, failed_revision_id, reason_code,
				    drift_count, cert_fingerprint, pending_count, conflict_count, unsynced_count, conflicts)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13::jsonb)
				 ON CONFLICT (tenant_id, worker_id, scope_id) DO UPDATE SET
				   applied_revision_id = EXCLUDED.applied_revision_id, status = EXCLUDED.status,
				   failed_revision_id = EXCLUDED.failed_revision_id, reason_code = EXCLUDED.reason_code,
				   drift_count = EXCLUDED.drift_count, cert_fingerprint = EXCLUDED.cert_fingerprint,
				   pending_count = EXCLUDED.pending_count, conflict_count = EXCLUDED.conflict_count,
				   unsynced_count = EXCLUDED.unsynced_count, conflicts = EXCLUDED.conflicts,
				   reported_at = now()`,
				p.TenantID, p.WorkerID, st.ScopeID, nullable(st.AppliedRevisionID), st.Status,
				nullable(st.FailedRevisionID), nullableText(st.ReasonCode), st.DriftCount, p.Fingerprint[:],
				st.PendingCount, st.ConflictCount, st.UnsyncedCount, string(listed)); err != nil {
				return fmt.Errorf("configrepo: record the worker's state: %w", err)
			}
			// That files began to conflict, or no longer do, is audited
			// by the count. The paths are not: an owner of the tenant
			// reads the audit log, and the paths of a member's own scope
			// are that member's.
			if had, has := known && before.ConflictCount > 0, st.ConflictCount > 0; had != has {
				action := "config.conflict_resolved"
				if has {
					action = "config.conflict"
				}
				target := fmt.Sprintf("worker:%s config_scope:%s conflicts:%d",
					tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID), st.ConflictCount)
				if err := tenant.Audit(ctx, tx, scope, action, target); err != nil {
					return err
				}
				tell(action, map[string]any{"conflicts": st.ConflictCount})
			}
			same := known && before.AppliedRevisionID == st.AppliedRevisionID && before.Status == st.Status &&
				before.FailedRevisionID == st.FailedRevisionID && before.ReasonCode == st.ReasonCode
			if same || (!known && st.AppliedRevisionID == (tenant.ID{}) && st.Status == StateApplied) {
				// Nothing changed, or a Worker that has applied nothing
				// said so for the first time.
				return emit()
			}
			target := fmt.Sprintf("worker:%s config_scope:%s revision:%s",
				tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID), tenant.FormatID(st.AppliedRevisionID))
			action := "config.applied"
			data := map[string]any{"revisionId": tenant.FormatID(st.AppliedRevisionID)}
			if st.Status == StateFailed {
				action = "config.apply_failed"
				target = fmt.Sprintf("worker:%s config_scope:%s revision:%s reason:%s",
					tenant.FormatID(p.WorkerID), tenant.FormatID(st.ScopeID), tenant.FormatID(st.FailedRevisionID), st.ReasonCode)
				// Why it failed is a word the Worker chose. It is in the
				// state the event points to, not in the event.
				data = map[string]any{"revisionId": tenant.FormatID(st.FailedRevisionID)}
			}
			if err := tenant.Audit(ctx, tx, scope, action, target); err != nil {
				return err
			}
			tell(action, data)
			return emit()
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
			        w.failed_revision_id, COALESCE(w.reason_code, ''), w.drift_count, w.reported_at,
			        w.pending_count, w.conflict_count, w.unsynced_count, w.conflicts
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
			var listed []byte
			err := row.Scan(&st.WorkerID, &st.ScopeID, &st.Kind, &applied, &st.AppliedSeq, &st.Status,
				&failed, &st.ReasonCode, &st.DriftCount, &st.ReportedAt,
				&st.PendingCount, &st.ConflictCount, &st.UnsyncedCount, &listed)
			if err == nil {
				err = json.Unmarshal(listed, &st.Conflicts)
			}
			if len(st.Conflicts) == 0 {
				st.Conflicts = nil
			}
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
