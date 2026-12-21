package configrepo

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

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
		return nil, errors.New("configrepo: invalid revision signature")
	}
	// Release the role lock before waiting for Git. Bound reads alongside Worker packs.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	select {
	case s.store.packs <- struct{}{}:
		defer func() { <-s.store.packs }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	repo := view{gitDir: s.store.repoDir(RepoKey{TenantID: caller.TenantID, ScopeID: scopeID})}
	raw, err := s.store.git.run(ctx, repo, nil, "cat-file", "blob", rev.GitCommit+":"+ManifestPath)
	if err != nil {
		return nil, fmt.Errorf("configrepo: read manifest: %w", err)
	}
	if len(raw) > maxFileBytes || hex.EncodeToString(sha256Sum(raw)) != rev.ManifestHash {
		return nil, errors.New("configrepo: damaged manifest")
	}
	m, ok := parseManifest(raw)
	if !ok || m.SchemaVersion != manifestSchema || m.PolicyVersion != rev.PolicyVersion || len(m.Entries) > maxFiles {
		return nil, errors.New("configrepo: unsupported manifest")
	}
	return m.Entries, nil
}
