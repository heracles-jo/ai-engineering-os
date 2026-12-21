package configrepo

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	// The first key of the advisory lock that lets one record of a refused
	// revision through at a time per tenant, scope, number and check. 1001
	// to 1005 are taken (internal/tenant, internal/enrollment, service.go).
	lockUnverified = 1006
	// How long the record of a refusal may take, the wait for a connection
	// and for the lock included. It is the record's own limit: neither the
	// request's nor Git's. For that long the record holds a connection of
	// the pool every request shares.
	unverifiedAuditWait = 3 * time.Second

	unverifiedAction = "config.unverified"
)

// ErrRevisionUnverified says that a published revision is not what this
// control plane signed: its row does not verify, or the manifest of its
// commit is not the one the signature covers. Asking again changes nothing.
var ErrRevisionUnverified = errors.New("configrepo: the revision does not verify")

// errUnverifiedIsolation says that the record of a refusal was not made
// because its transaction does not read what was committed before each of
// its statements: "once" could not be kept.
var errUnverifiedIsolation = errors.New("configrepo: the record of a refusal needs a read committed transaction")

// unverified records that a revision was refused: the scope, the number and
// which check, never a path or content. The record is made once: a reader
// who asks again, or many at once, add nothing to the audit log (the server
// log has every refusal). Its actor is the caller whose record was the
// first to be written: not always who was refused first, and not a sign of
// what that caller meant. It is made whether or not the reader waits for
// the answer, within its own limit of time. A record that cannot be written
// is logged by the kind of failure alone; the revision stays refused either
// way.
//
// The caller holds no place among the packs: this waits on the database.
func (s *Service) unverified(ctx context.Context, caller tenant.Scope, rev Revision, check string) error {
	target := fmt.Sprintf("config_scope:%s seq:%d check:%s", tenant.FormatID(rev.ScopeID), rev.Seq, check)
	bounded, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.unverifiedWait)
	defer cancel()
	err := tenant.InScope(bounded, s.db, caller, func(tx pgx.Tx) error {
		// One at a time for this record: whoever comes second sees the
		// row of whoever came before. audit_log has no unique key to lean
		// on, so that holds only if the look below sees what was committed
		// while this waited for the lock: in a transaction that reads from
		// a snapshot taken before (repeatable read, serializable) it would
		// not, and nothing is written.
		if _, err := tx.Exec(bounded, `SELECT pg_advisory_xact_lock($1, hashtext($2))`,
			lockUnverified, tenant.FormatID(caller.TenantID)+"/"+target); err != nil {
			return err
		}
		var isolation string
		var recorded bool
		if err := tx.QueryRow(bounded,
			`SELECT current_setting('transaction_isolation'), EXISTS (SELECT 1 FROM audit_log WHERE tenant_id = $1 AND action = $2 AND target = $3)`,
			caller.TenantID, unverifiedAction, target).Scan(&isolation, &recorded); err != nil {
			return err
		}
		if isolation != "read committed" && isolation != "read uncommitted" {
			return errUnverifiedIsolation
		}
		if recorded {
			return nil
		}
		return tenant.Audit(bounded, tx, caller, unverifiedAction, target)
	})
	if err != nil {
		s.log.Error("a revision that does not verify was not audited",
			"scope", tenant.FormatID(rev.ScopeID), "seq", rev.Seq, "check", check, "reason", auditFailure(err))
	}
	return fmt.Errorf("%w: %s", ErrRevisionUnverified, check)
}

// auditFailure names the kind of failure for the log. The text of the error
// stays out of it: a database or a driver may put anything there.
func auditFailure(err error) string {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, errUnverifiedIsolation):
		return "isolation"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.As(err, &pgErr) && isSQLState(pgErr.Code):
		return "sqlstate_" + pgErr.Code
	}
	return "other"
}

// isSQLState reports whether code has the form of an SQLSTATE: five of the
// digits and the upper case letters.
func isSQLState(code string) bool {
	if len(code) != 5 {
		return false
	}
	for _, c := range []byte(code) {
		if (c < '0' || c > '9') && (c < 'A' || c > 'Z') {
			return false
		}
	}
	return true
}

// RevisionFiles reads only the signed inventory of a published revision.
// Neither an object name nor a path from the client reaches Git.
func (s *Service) RevisionFiles(ctx context.Context, caller tenant.Scope, scopeID, id tenant.ID) ([]ManifestEntry, error) {
	var rev Revision
	var kind string
	err := tenant.InScope(ctx, s.db, caller, func(tx pgx.Tx) error {
		role, err := tenant.LockRole(ctx, tx, caller)
		if err != nil {
			return err
		}
		if err = authz.Check(s.policy, role, authz.ConfigRead); err != nil {
			return err
		}
		sc, err := loadScope(ctx, tx, caller, scopeID)
		if err != nil {
			return err
		}
		kind = sc.Kind
		rows, err := tx.Query(ctx, `SELECT `+revisionColumns+revisionFrom+` WHERE r.tenant_id=$1 AND r.scope_id=$2 AND r.id=$3`, caller.TenantID, scopeID, id)
		if err != nil {
			return err
		}
		rev, err = pgx.CollectExactlyOneRow(rows, scanRevision)
		if errors.Is(err, pgx.ErrNoRows) {
			return tenant.ErrNotFound
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if !isObjectID(rev.GitCommit) || !s.Verify(kind, rev) {
		return nil, s.unverified(ctx, caller, rev, "signature")
	}
	entries, check, err := s.signedManifest(ctx, RepoKey{TenantID: caller.TenantID, ScopeID: scopeID}, rev)
	if err != nil {
		return nil, err
	}
	if check != "" {
		// The place among the packs is given back by now.
		return nil, s.unverified(ctx, caller, rev, check)
	}
	return entries, nil
}

// signedManifest reads the manifest of the revision's commit and returns its
// entries, or the name of the check that it does not pass. It holds one of
// the places among the packs for as long as it runs, and it runs no longer
// than the limit: the wait for the place and Git together. It touches no
// database.
func (s *Service) signedManifest(ctx context.Context, k RepoKey, rev Revision) (entries []ManifestEntry, check string, err error) {
	// The role lock is released before this: reads are bound alongside Worker packs.
	wait, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case s.store.packs <- struct{}{}:
		defer func() { <-s.store.packs }()
	case <-wait.Done():
		return nil, "", wait.Err()
	}
	raw, err := s.store.git.run(wait, view{gitDir: s.store.repoDir(k)}, nil, "cat-file", "blob", rev.GitCommit+":"+ManifestPath)
	if err != nil {
		return nil, "", fmt.Errorf("configrepo: read manifest: %w", err)
	}
	if len(raw) > maxFileBytes || hex.EncodeToString(sha256Sum(raw)) != rev.ManifestHash {
		return nil, "manifest_hash", nil
	}
	m, ok := parseManifest(raw)
	if !ok || m.SchemaVersion != manifestSchema || m.PolicyVersion != rev.PolicyVersion || len(m.Entries) > maxFiles {
		return nil, "manifest_format", nil
	}
	return m.Entries, "", nil
}
