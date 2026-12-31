package configrepo

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// The kinds of scope.
const (
	KindUser   = "user"
	KindTenant = "tenant"
)

const (
	// The first key of the advisory lock that lets one publication at a
	// time through per scope. 1001 to 1003 are taken (internal/tenant,
	// internal/enrollment).
	lockScopes = 1004
	// The first key of the advisory lock that lets one report at a time
	// through per Worker and scope.
	lockWorkerStates = 1005
	uniqueViolation  = "23505"
)

var (
	// ErrManifestMismatch means the manifest hash in the request is not
	// the hash of the manifest in the commit.
	ErrManifestMismatch = errors.New("configrepo: the manifest hash is not that of the commit's manifest")
	// ErrPolicyChanged means the commit was checked under rules that are
	// no longer the server's. It must be uploaded again.
	ErrPolicyChanged = errors.New("configrepo: the rules changed since the commit was checked")
)

// Scope is one line of revisions.
type Scope struct {
	ID   tenant.ID
	Kind string
	// OwnerUserID is whose scope it is. Zero for the shared scope.
	OwnerUserID tenant.ID
	// Head is the newest revision, nil when there is none.
	Head *Revision
	// CanPublish says whether the caller may publish to it.
	CanPublish bool
}

// Revision is an accepted commit: its place in the line of its scope and
// the control plane's signature on that.
type Revision struct {
	ID       tenant.ID
	TenantID tenant.ID
	ScopeID  tenant.ID
	Seq      int64
	// ParentID is the revision before it. Zero for the first.
	ParentID  tenant.ID
	GitCommit string
	// ManifestHash is the SHA-256 of the commit's manifest, in hex.
	ManifestHash  string
	PolicyVersion string
	KeyID         string
	Signature     []byte
	CreatedBy     tenant.ID
	CreatedAt     time.Time
	// RestoresSeq is the number of the revision whose content this one
	// restores, when it was made by a rollback (ADR-017). Zero otherwise.
	RestoresSeq int64
}

// Record returns what the signature of r is over. kind is the kind of the
// scope r is a revision of: the signature says it, the revision does not.
func (r Revision) Record(kind string) (Record, error) {
	rec := Record{
		TenantID: r.TenantID, ScopeID: r.ScopeID, Kind: kind, RevisionID: r.ID, Seq: r.Seq, ParentID: r.ParentID,
		GitCommit: r.GitCommit, PolicyVersion: r.PolicyVersion,
	}
	raw, err := hex.DecodeString(r.ManifestHash)
	if err != nil || len(raw) != len(rec.ManifestHash) {
		return Record{}, errors.New("configrepo: the manifest hash is not a SHA-256 in hex")
	}
	copy(rec.ManifestHash[:], raw)
	return rec, nil
}

// PublishInput asks to make a staged commit the next revision of a scope.
type PublishInput struct {
	ScopeID tenant.ID
	// ExpectedParent is the head the commit was built on. Zero when the
	// scope is expected to have no revision.
	ExpectedParent tenant.ID
	ManifestHash   string
	GitCommit      string
	// byWorker is the Worker that publishes in its owner's name, zero
	// when the owner does. A Worker publishes to its owner's own scope
	// only. It is set by WorkerPublish, with the certificate the Worker
	// presented: the two are not fields a caller outside this package
	// can fill.
	byWorker   tenant.ID
	workerCert [32]byte
	// restores is the number of the revision the commit restores, when
	// the commit is one Rollback made. Zero otherwise.
	restores int64
	// made is that commit: it does not wait, and is this request's own.
	made Restored
	// checked is what this request's own check found of the commit: of one
	// it brought, or of one that waited and that it had checked. The zero
	// value: it has checked nothing yet.
	checked outcome
}

// RollbackInput asks to make what an earlier revision of a scope holds the
// next revision of that scope.
type RollbackInput struct {
	ScopeID tenant.ID
	// ExpectedParent is the head the caller saw. The rollback is refused
	// when the scope has another head by now.
	ExpectedParent tenant.ID
	// TargetID is the revision to restore. When it is zero the revision is
	// named by its number, TargetSeq.
	TargetID  tenant.ID
	TargetSeq int64
}

// Service is the configuration store behind the API. db must be a pool of
// the application role. Callers pass a Scope from an authenticated session.
type Service struct {
	db     tenant.Beginner
	policy authz.Policy
	store  *Store
	signer *Signer
	log    *slog.Logger
	heads  headNotifier
	// How long the record of a refused revision may take (revision_files.go).
	unverifiedWait time.Duration
}

// NewService returns the service. A nil policy allows nothing.
func NewService(db tenant.Beginner, policy authz.Policy, store *Store, signer *Signer, logger *slog.Logger) (*Service, error) {
	if db == nil || store == nil || signer == nil {
		return nil, errors.New("configrepo: the service needs a database, a store and a signing key")
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	s := &Service{db: db, policy: policy, store: store, signer: signer, log: logger, unverifiedWait: unverifiedAuditWait}
	s.logTrimmed()
	return s, nil
}

// logTrimmed says how many waiting commits the sweeps set aside because more
// waited than may: an older server, or one that was killed, left them. How many
// entries have to go and are still there. And that something could not be put back
// (undo).
func (s *Service) logTrimmed() {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for scope, count := range s.store.trimmed {
		s.log.Warn("commits beyond the limit were set aside", "scope", scope, "count", count)
	}
	clear(s.store.trimmed)
	for scope, count := range s.store.stuck {
		s.log.Warn("entries of the staging directory have to go and are still there", "scope", scope, "count", count)
	}
	clear(s.store.stuck)
	for scope, count := range s.store.kept {
		s.log.Error("a waiting commit was changed while it was mended, and could not be put back", "scope", scope, "count", count)
	}
	clear(s.store.kept)
}

// canPublish is the rule of ADR-014: one's own scope is one's own, and the
// shared scope is the owners' and admins'.
func (s *Service) canPublish(role string, sc Scope, caller tenant.ID) bool {
	if s.policy == nil {
		return false
	}
	switch sc.Kind {
	case KindUser:
		return sc.OwnerUserID == caller && s.policy.Allow(role, authz.ConfigPublishOwn)
	case KindTenant:
		return s.policy.Allow(role, authz.ConfigPublishShared)
	}
	return false
}

// ListScopes returns the scopes the caller can reach: the tenant's shared
// scope and their own. Each is created on first use.
func (s *Service) ListScopes(ctx context.Context, scope tenant.Scope) ([]Scope, error) {
	var out []Scope
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		out = nil
		role, err := tenant.LockRole(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := authz.Check(s.policy, role, authz.ConfigRead); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO config_scopes (tenant_id, kind) VALUES ($1, 'tenant') ON CONFLICT DO NOTHING`,
			scope.TenantID); err != nil {
			return fmt.Errorf("configrepo: create the shared scope: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO config_scopes (tenant_id, kind, owner_user_id) VALUES ($1, 'user', $2) ON CONFLICT DO NOTHING`,
			scope.TenantID, scope.UserID); err != nil {
			return fmt.Errorf("configrepo: create the caller's scope: %w", err)
		}
		rows, err := tx.Query(ctx,
			`SELECT id, kind, owner_user_id FROM config_scopes WHERE tenant_id = $1 ORDER BY kind DESC, id`,
			scope.TenantID)
		if err != nil {
			return fmt.Errorf("configrepo: list scopes: %w", err)
		}
		scopes, err := pgx.CollectRows(rows, scanScope)
		if err != nil {
			return fmt.Errorf("configrepo: list scopes: %w", err)
		}
		for _, sc := range scopes {
			if sc.Head, err = headOf(ctx, tx, scope.TenantID, sc.ID); err != nil {
				return err
			}
			sc.CanPublish = s.canPublish(role, sc, scope.UserID)
			out = append(out, sc)
		}
		return nil
	})
	return out, err
}

func scanScope(row pgx.CollectableRow) (Scope, error) {
	var sc Scope
	var owner pgtype.UUID
	err := row.Scan(&sc.ID, &sc.Kind, &owner)
	if owner.Valid {
		sc.OwnerUserID = owner.Bytes
	}
	return sc, err
}

// loadScope returns the scope id as the caller sees it. A scope that is
// not there and one the caller cannot reach are the same: tenant.ErrNotFound.
func loadScope(ctx context.Context, tx pgx.Tx, scope tenant.Scope, id tenant.ID) (Scope, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, kind, owner_user_id FROM config_scopes WHERE tenant_id = $1 AND id = $2`,
		scope.TenantID, id)
	if err != nil {
		return Scope{}, fmt.Errorf("configrepo: read the scope: %w", err)
	}
	sc, err := pgx.CollectExactlyOneRow(rows, scanScope)
	if errors.Is(err, pgx.ErrNoRows) {
		return Scope{}, tenant.ErrNotFound
	}
	if err != nil {
		return Scope{}, fmt.Errorf("configrepo: read the scope: %w", err)
	}
	return sc, nil
}

const revisionColumns = `r.id, r.tenant_id, r.scope_id, r.seq, p.id, r.git_commit, r.manifest_hash,
	r.policy_version, r.key_id, r.signature, r.created_by, r.created_at, r.restores_seq`

const revisionFrom = ` FROM config_revisions r
	LEFT JOIN config_revisions p
	  ON p.tenant_id = r.tenant_id AND p.scope_id = r.scope_id AND p.seq = r.parent_seq`

func scanRevision(row pgx.CollectableRow) (Revision, error) {
	var r Revision
	var parent pgtype.UUID
	var hash []byte
	var restores pgtype.Int8
	err := row.Scan(&r.ID, &r.TenantID, &r.ScopeID, &r.Seq, &parent, &r.GitCommit, &hash,
		&r.PolicyVersion, &r.KeyID, &r.Signature, &r.CreatedBy, &r.CreatedAt, &restores)
	if parent.Valid {
		r.ParentID = parent.Bytes
	}
	if restores.Valid {
		r.RestoresSeq = restores.Int64
	}
	r.ManifestHash = hex.EncodeToString(hash)
	r.CreatedAt = r.CreatedAt.UTC()
	return r, err
}

// headOf returns the newest revision of a scope, nil when it has none.
func headOf(ctx context.Context, tx pgx.Tx, tenantID, scopeID tenant.ID) (*Revision, error) {
	rows, err := tx.Query(ctx,
		`SELECT `+revisionColumns+revisionFrom+`
		 WHERE r.tenant_id = $1 AND r.scope_id = $2 ORDER BY r.seq DESC LIMIT 1`,
		tenantID, scopeID)
	if err != nil {
		return nil, fmt.Errorf("configrepo: read the head: %w", err)
	}
	head, err := pgx.CollectExactlyOneRow(rows, scanRevision)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("configrepo: read the head: %w", err)
	}
	return &head, nil
}

// Upload receives a bundle for a scope the caller may publish to, checks
// the commit in it and keeps it waiting to be published. A commit that
// breaks the rules is a *RejectedError; that it was refused, and for which
// rules, is audited.
func (s *Service) Upload(ctx context.Context, scope tenant.Scope, scopeID tenant.ID, bundle io.Reader) (Staged, error) {
	head := ""
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		head = ""
		if err := s.authorizePublish(ctx, tx, scope, scopeID); err != nil {
			return err
		}
		h, err := headOf(ctx, tx, scope.TenantID, scopeID)
		if h != nil {
			head = h.GitCommit
		}
		return err
	})
	if err != nil {
		return Staged{}, err
	}
	return s.receive(ctx, scope, scopeID, head, bundle)
}

// receive has the store check a bundle and keep its commit waiting. That it
// was refused is audited.
func (s *Service) receive(ctx context.Context, scope tenant.Scope, scopeID tenant.ID, head string, bundle io.Reader) (Staged, error) {
	staged, err := s.store.Receive(ctx, RepoKey{TenantID: scope.TenantID, ScopeID: scopeID}, head, bundle)
	s.logTrimmed()
	var rejection *RejectedError
	if errors.As(err, &rejection) {
		s.auditRejection(ctx, scope, scopeID, rejection)
	}
	if errors.Is(err, errStagingHeld) {
		s.log.Warn("an upload waited in vain for the lock of its scope's staging directory", "scope", tenant.FormatID(scopeID))
	}
	return staged, err
}

// authorizePublish checks, with the caller's membership locked, that the
// caller may publish to the scope.
func (s *Service) authorizePublish(ctx context.Context, tx pgx.Tx, scope tenant.Scope, scopeID tenant.ID) error {
	role, err := tenant.LockRole(ctx, tx, scope)
	if err != nil {
		return err
	}
	sc, err := loadScope(ctx, tx, scope, scopeID)
	if err != nil {
		return err
	}
	if !s.canPublish(role, sc, scope.UserID) {
		return authz.ErrForbidden
	}
	return nil
}

// auditRejection records that an upload was refused: the scope and the
// rules, never a path or content. A record that cannot be written is
// logged; the upload stays refused either way.
func (s *Service) auditRejection(ctx context.Context, scope tenant.Scope, scopeID tenant.ID, rejection *RejectedError) {
	target := "config_scope:" + tenant.FormatID(scopeID) + " rules:" + strings.Join(rejection.Rules(), ",")
	if len(target) > 500 {
		target = target[:500]
	}
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		return tenant.Audit(ctx, tx, scope, "config.rejected", target)
	})
	if err != nil {
		s.log.Error("a refused configuration upload was not audited", "scope", tenant.FormatID(scopeID), "errorClass", telemetry.Class(err))
	}
}

// Publish makes a staged commit the next revision of its scope, if the
// scope's head is still the revision the commit was built on
// (ErrParentMismatch otherwise). The request is idempotent in m.
func (s *Service) Publish(ctx context.Context, scope tenant.Scope, m tenant.Mutation, in PublishInput) (Revision, bool, error) {
	if !isObjectID(in.GitCommit) {
		return Revision{}, false, &tenant.InputError{Field: "gitCommit", Reason: "must be a commit id: 40 lower-case hex digits"}
	}
	if raw, err := hex.DecodeString(in.ManifestHash); err != nil || len(raw) != 32 || strings.ToLower(in.ManifestHash) != in.ManifestHash {
		return Revision{}, false, &tenant.InputError{Field: "manifestHash", Reason: "must be a SHA-256: 64 lower-case hex digits"}
	}
	return s.publish(ctx, scope, m, in, nil)
}

// errNotChecked is what publishChecked says of a commit that waits and that
// this process has not checked itself.
var errNotChecked = errors.New("configrepo: the waiting commit was not checked by this process")

// publish is publishChecked, and once more when what it lacked was a check
// by this process. The check is between the two and in no transaction: it
// may take minutes, and the scope and the database are not held for it.
// Whatever changed meanwhile the second one sees, and it is asked also when
// the check failed: an identical request may have been answered since, the
// head may have moved, or the caller may no longer publish.
//
// One request checks a commit once. What it found goes with the request,
// and does not depend on how long the store remembers it.
func (s *Service) publish(ctx context.Context, scope tenant.Scope, m tenant.Mutation, in PublishInput, failed error) (Revision, bool, error) {
	rev, replayed, err := s.publishChecked(ctx, scope, m, in, failed, nil)
	if !errors.Is(err, errNotChecked) {
		return rev, replayed, err
	}
	staged, uncheckable := s.store.CheckAgain(ctx, RepoKey{TenantID: scope.TenantID, ScopeID: in.ScopeID}, in.GitCommit)
	var rejection *RejectedError
	if errors.As(uncheckable, &rejection) {
		s.auditRejection(ctx, scope, in.ScopeID, rejection)
	}
	in.checked = outcomeOf(staged)
	return s.publishChecked(ctx, scope, m, in, failed, uncheckable)
}

// publishChecked is Publish for a commit this package staged or was given,
// and errNotChecked, with nothing done, for one this process did not check.
// failed, when not nil, is why there is no commit to publish: it is what a
// request that was not answered before is answered with. One that was is
// answered as it was then, so a rollback sent twice gets its revision twice
// and not a refusal for the head having moved.
//
// uncheckable, when not nil, is why the commit that waited did not pass the
// check of this request. It is the answer where the check was asked for:
// after the same as failed, and after the head, which is a better answer to
// a request that is behind.
func (s *Service) publishChecked(ctx context.Context, scope tenant.Scope, m tenant.Mutation, in PublishInput, failed, uncheckable error) (Revision, bool, error) {
	key := RepoKey{TenantID: scope.TenantID, ScopeID: in.ScopeID}
	authorize := func(tx pgx.Tx) error {
		if in.byWorker != (tenant.ID{}) {
			return s.authorizeWorkerPublish(ctx, tx, scope, in.ScopeID)
		}
		return s.authorizePublish(ctx, tx, scope, in.ScopeID)
	}

	rev, replayed, err := tenant.Idempotent(ctx, s.db, scope, m, authorize, func(tx pgx.Tx) (Revision, error) {
		if failed != nil {
			return Revision{}, failed
		}
		// One publication per scope at a time: what follows reads the
		// head, touches the repository and writes the next revision.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, hashtext($2))`,
			lockScopes, tenant.FormatID(scope.TenantID)+"/"+tenant.FormatID(in.ScopeID)); err != nil {
			return Revision{}, fmt.Errorf("configrepo: lock the scope: %w", err)
		}
		head, err := headOf(ctx, tx, scope.TenantID, in.ScopeID)
		if err != nil {
			return Revision{}, err
		}
		rev := Revision{
			TenantID: scope.TenantID, ScopeID: in.ScopeID, Seq: 1,
			GitCommit: in.GitCommit, ManifestHash: in.ManifestHash, PolicyVersion: PolicyVersion,
			KeyID: s.signer.KeyID(), CreatedBy: scope.UserID, RestoresSeq: in.restores,
		}
		headCommit := ""
		var parentSeq any
		if head != nil {
			rev.Seq, rev.ParentID, headCommit, parentSeq = head.Seq+1, head.ID, head.GitCommit, head.Seq
		}
		if in.ExpectedParent != rev.ParentID {
			return Revision{}, ErrParentMismatch
		}
		if uncheckable != nil {
			return Revision{}, uncheckable
		}
		staged, promote := in.made.Staged, func() error { return s.store.PromoteRestored(ctx, key, in.made) }
		if in.restores == 0 {
			var err error
			if staged, err = s.store.Staged(key, in.GitCommit); err != nil {
				return Revision{}, err
			}
			promote = func() error { return s.store.Promote(ctx, key, staged) }
		}
		switch {
		case staged.PolicyVersion != PolicyVersion:
			return Revision{}, ErrPolicyChanged
		case staged.ManifestHash != in.ManifestHash:
			return Revision{}, ErrManifestMismatch
		case staged.Parent != headCommit:
			return Revision{}, ErrParentMismatch
		case in.restores != 0: // made and checked by this request
		case in.checked != (outcome{}):
			if in.checked != outcomeOf(staged) {
				return Revision{}, fmt.Errorf("configrepo: the record of the waiting commit %s is not what was checked", staged.Commit)
			}
		case !s.store.Checked(key, staged):
			return Revision{}, errNotChecked
		}
		// The objects go in before the row: a revision in the database
		// always has its commit in the repository.
		if err := promote(); err != nil {
			return Revision{}, err
		}
		if err := tx.QueryRow(ctx, `SELECT uuidv7()`).Scan(&rev.ID); err != nil {
			return Revision{}, fmt.Errorf("configrepo: new revision id: %w", err)
		}
		// The kind the signature says is the kind the scope has now,
		// in this transaction, which is the kind the caller was
		// allowed to publish to.
		var kind string
		if err := tx.QueryRow(ctx, `SELECT kind FROM config_scopes WHERE tenant_id = $1 AND id = $2`,
			scope.TenantID, in.ScopeID).Scan(&kind); err != nil {
			return Revision{}, fmt.Errorf("configrepo: read the kind of the scope: %w", err)
		}
		record, err := rev.Record(kind)
		if err != nil {
			return Revision{}, err
		}
		rev.Signature = s.signer.Sign(record)
		// A revision a Worker published names the Worker, and the
		// database takes the name only with the Worker's certificate
		// (migration 00008).
		var byWorker any
		if in.byWorker != (tenant.ID{}) {
			byWorker = in.byWorker
			if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, hex.EncodeToString(in.workerCert[:])); err != nil {
				return Revision{}, fmt.Errorf("configrepo: present the certificate: %w", err)
			}
		}
		// A revision a rollback made names the revision it restores
		// (migration 00009).
		var restores any
		if in.restores != 0 {
			restores = in.restores
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO config_revisions
			   (tenant_id, scope_id, seq, parent_seq, id, git_commit, manifest_hash, policy_version, key_id, signature, created_by,
			    published_by_worker, restores_seq)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			 RETURNING created_at`,
			rev.TenantID, rev.ScopeID, rev.Seq, parentSeq, rev.ID, rev.GitCommit, record.ManifestHash[:],
			rev.PolicyVersion, rev.KeyID, rev.Signature, rev.CreatedBy, byWorker, restores).Scan(&rev.CreatedAt)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			// Someone took the place first, whatever the lock above says.
			return Revision{}, ErrParentMismatch
		}
		if err != nil {
			return Revision{}, fmt.Errorf("configrepo: record the revision: %w", err)
		}
		rev.CreatedAt = rev.CreatedAt.UTC()
		// One record for a revision: that it was published, or that it
		// was made by a rollback and of which revision.
		action := "config.published"
		target := fmt.Sprintf("config_scope:%s seq:%d commit:%s manifest:%s",
			tenant.FormatID(rev.ScopeID), rev.Seq, rev.GitCommit, rev.ManifestHash)
		if in.restores != 0 {
			action = "config.rolled_back"
			target += fmt.Sprintf(" restores_seq:%d", in.restores)
		}
		if in.byWorker != (tenant.ID{}) {
			target += " worker:" + tenant.FormatID(in.byWorker)
		}
		if err := tenant.Audit(ctx, tx, scope, action, target); err != nil {
			return Revision{}, err
		}
		// A rollback is a publication to whoever follows the scope: the
		// event is the same, and says what it restores.
		data := map[string]any{
			"scopeId": tenant.FormatID(rev.ScopeID), "scopeKind": kind,
			"revisionId": tenant.FormatID(rev.ID), "seq": rev.Seq,
		}
		if in.restores != 0 {
			data["restoresSeq"] = in.restores
		}
		if in.byWorker != (tenant.ID{}) {
			data["workerId"] = tenant.FormatID(in.byWorker)
		}
		return rev, events.Emit(ctx, tx, scope.TenantID, events.Event{
			Type: events.ConfigPublished, AggregateID: events.ConfigScope(rev.ScopeID),
			Audience: audienceOf(kind, scope.UserID), Data: data,
		})
	})
	if err != nil {
		return Revision{}, false, err
	}
	if !replayed {
		// All publications and rollbacks reach here after commit. The
		// revision is already readable even if moving the branch fails.
		s.heads.notify(key)
		// The database has the revision, and the database decides the
		// head. The repository's branch is moved to it now, wherever it
		// was; if that fails, the next publication moves it.
		if err := s.store.SetHead(ctx, key, rev.GitCommit); err != nil {
			s.log.Warn("the repository's branch was not moved to the new revision", "scope", tenant.FormatID(in.ScopeID), "errorClass", telemetry.Class(err))
		}
		if in.restores == 0 { // what a rollback made does not wait
			s.store.Discard(key, rev.GitCommit)
		}
	}
	return rev, replayed, nil
}

// Rollback makes what an earlier revision of a scope holds the next
// revision of that scope (ADR-017): a new commit with that revision's
// files, built on the head, checked by the rules of now and published like
// any other. Nothing of the history is changed or removed. It is allowed to
// whoever may publish to the scope, and refused with ErrParentMismatch when
// the head is no longer in.ExpectedParent. A revision that is not one of the
// scope is ErrUnknownRevision, one that holds what the head holds
// ErrNothingToRestore, and a content today's rules refuse a *RejectedError.
// The request is idempotent in m.
func (s *Service) Rollback(ctx context.Context, scope tenant.Scope, m tenant.Mutation, in RollbackInput) (Revision, bool, error) {
	if in.TargetID == (tenant.ID{}) && in.TargetSeq < 1 {
		return Revision{}, false, &tenant.InputError{Field: "targetRevisionId", Reason: "must name a revision"}
	}
	// Before a commit is made and checked: a request that could not be
	// kept under its key costs the server nothing.
	if err := m.Validate(); err != nil {
		return Revision{}, false, err
	}
	ctx, cancel := context.WithTimeout(ctx, rollbackTimeout)
	defer cancel()
	made, target, failed := s.prepareRollback(ctx, scope, in, false)
	defer s.store.Drop(made)
	return s.publish(ctx, scope, m, PublishInput{
		ScopeID: in.ScopeID, ExpectedParent: in.ExpectedParent, ManifestHash: made.ManifestHash, GitCommit: made.Commit,
		restores: target.Seq, made: made,
	}, failed)
}

// rollbackTimeout is how long a rollback may take in all: its turn, its
// check and its publication, which waits for others of its scope. It is
// shorter than unfinished, so that no sweep takes the commit of one that is
// still going on for one that was left.
const rollbackTimeout = 10 * time.Minute

// prepareRollback checks that the caller may roll the scope back and that
// its head is the one the caller saw, finds the revision to restore and
// has the store make and check the commit. byWorker says the caller is a
// Worker, which rolls back its owner's own scope and no other.
func (s *Service) prepareRollback(ctx context.Context, scope tenant.Scope, in RollbackInput, byWorker bool) (Restored, Revision, error) {
	var head, target Revision
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		head, target = Revision{}, Revision{}
		authorize := s.authorizePublish
		if byWorker {
			authorize = s.authorizeWorkerPublish
		}
		if err := authorize(ctx, tx, scope, in.ScopeID); err != nil {
			return err
		}
		h, err := headOf(ctx, tx, scope.TenantID, in.ScopeID)
		if err != nil {
			return err
		}
		if h != nil {
			head = *h
		}
		// Before the revision is looked for: a caller that is behind is
		// told so, whatever it asked to restore.
		if head.ID != in.ExpectedParent {
			return ErrParentMismatch
		}
		where, arg := `r.id = $3`, any(in.TargetID)
		if in.TargetID == (tenant.ID{}) {
			where, arg = `r.seq = $3`, in.TargetSeq
		}
		rows, err := tx.Query(ctx,
			`SELECT `+revisionColumns+revisionFrom+` WHERE r.tenant_id = $1 AND r.scope_id = $2 AND `+where,
			scope.TenantID, in.ScopeID, arg)
		if err != nil {
			return fmt.Errorf("configrepo: read the revision to restore: %w", err)
		}
		target, err = pgx.CollectExactlyOneRow(rows, scanRevision)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknownRevision
		}
		if err != nil {
			return fmt.Errorf("configrepo: read the revision to restore: %w", err)
		}
		return nil
	})
	if err != nil {
		return Restored{}, Revision{}, err
	}
	if target.Seq == head.Seq {
		return Restored{}, Revision{}, ErrNothingToRestore
	}
	made, err := s.store.Restore(ctx, RepoKey{TenantID: scope.TenantID, ScopeID: in.ScopeID}, head.GitCommit, target.GitCommit,
		fmt.Sprintf("configuration restored to revision %d", target.Seq))
	var rejection *RejectedError
	if errors.As(err, &rejection) {
		s.auditRejection(ctx, scope, in.ScopeID, rejection)
	}
	if err != nil {
		return Restored{}, Revision{}, err
	}
	return made, target, nil
}

// ListRevisions returns revisions of a scope, newest first: up to limit of
// those older than the revision after (zero for the newest). next is the
// revision to pass as after for the following page, zero on the last. A
// zero scopeID is the caller's own scope.
func (s *Service) ListRevisions(ctx context.Context, scope tenant.Scope, scopeID, after tenant.ID, limit int) (items []Revision, next tenant.ID, err error) {
	if limit < 1 || limit > tenant.MaxPageSize {
		return nil, tenant.ID{}, &tenant.InputError{Field: "limit", Reason: "is out of range"}
	}
	err = tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		items, next = nil, tenant.ID{}
		role, err := tenant.LockRole(ctx, tx, scope)
		if err != nil {
			return err
		}
		if err := authz.Check(s.policy, role, authz.ConfigRead); err != nil {
			return err
		}
		if scopeID == (tenant.ID{}) {
			// The caller's own scope. It is made when the scopes are
			// first listed; until then it has no revisions.
			err := tx.QueryRow(ctx,
				`SELECT id FROM config_scopes WHERE tenant_id = $1 AND kind = 'user' AND owner_user_id = $2`,
				scope.TenantID, scope.UserID).Scan(&scopeID)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return fmt.Errorf("configrepo: read the caller's scope: %w", err)
			}
		} else if _, err := loadScope(ctx, tx, scope, scopeID); err != nil {
			return err
		}
		var cursor any
		if after != (tenant.ID{}) {
			cursor = after
		}
		rows, err := tx.Query(ctx,
			`SELECT `+revisionColumns+revisionFrom+`
			 WHERE r.tenant_id = $1 AND r.scope_id = $2
			   AND ($3::uuid IS NULL OR r.seq < (
			     SELECT c.seq FROM config_revisions c WHERE c.tenant_id = $1 AND c.scope_id = $2 AND c.id = $3))
			 ORDER BY r.seq DESC LIMIT $4`,
			scope.TenantID, scopeID, cursor, limit+1)
		if err != nil {
			return fmt.Errorf("configrepo: list revisions: %w", err)
		}
		if items, err = pgx.CollectRows(rows, scanRevision); err != nil {
			return fmt.Errorf("configrepo: list revisions: %w", err)
		}
		if len(items) > limit {
			items = items[:limit]
			next = items[limit-1].ID
		}
		return nil
	})
	return items, next, err
}

// Verify reports whether the signature of r, as a revision of a scope of
// that kind, was made by a signing key this control plane has or had.
func (s *Service) Verify(kind string, r Revision) bool {
	record, err := r.Record(kind)
	pub, known := s.signer.PublicKeys()[r.KeyID]
	return err == nil && known && Verify(pub, record, r.Signature)
}

// audienceOf is who is told of what happens to a scope of kind: every
// member for the tenant's shared scope, the owner alone for a member's
// own. In a member's own scope the actor is the owner: nobody else
// reaches it.
func audienceOf(kind string, actor tenant.ID) events.Audience {
	if kind == KindTenant {
		return events.ToMembers()
	}
	return events.ToUser(actor)
}
