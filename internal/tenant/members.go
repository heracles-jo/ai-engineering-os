package tenant

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
)

const lastOwnerConstraint = "memberships_last_owner"

// ChangeRole gives the member target the role role in the tenant of s. The
// actor of s needs member.manage, and owner.manage when the target is an
// owner or becomes one. The last owner cannot be given another role
// (ErrLastOwner); the database enforces that whoever asks.
//
// There is no API for this yet: a second member cannot be added through the
// product until invitations exist (ADR-012).
func ChangeRole(ctx context.Context, db Beginner, s Scope, policy authz.Policy, target ID, role string) error {
	if !authz.ValidRole(role) {
		return &InputError{Field: "role", Reason: "must be owner, admin or member"}
	}
	return changeMembership(ctx, db, s, policy, target, role)
}

// RemoveMember removes the member target from the tenant of s, with the same
// rules as ChangeRole. The removed user's sessions in the tenant stop
// working at their next request, because every request re-checks membership.
func RemoveMember(ctx context.Context, db Beginner, s Scope, policy authz.Policy, target ID) error {
	return changeMembership(ctx, db, s, policy, target, "")
}

// changeMembership sets the role of target, or removes target when role is
// empty.
func changeMembership(ctx context.Context, db Beginner, s Scope, policy authz.Policy, target ID, role string) error {
	err := InScope(ctx, db, s, func(tx pgx.Tx) error {
		// Membership changes of one tenant run one at a time, so that the
		// roles read below are still true when the change is made. It is
		// the lock the database trigger takes; the trigger remains the
		// guard for every path that does not come through here.
		if err := advisoryLock(ctx, tx, tenantLockWait,
			`SELECT pg_advisory_xact_lock($1, hashtext($2::uuid::text))`, lockMemberships, s.TenantID); err != nil {
			return err
		}
		// Someone who is not a member sees no rows: to them the tenant
		// does not exist.
		var actorRole, targetRole string
		if err := tx.QueryRow(ctx,
			`SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2`,
			s.TenantID, s.UserID).Scan(&actorRole); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2 FOR UPDATE`,
			s.TenantID, target).Scan(&targetRole); err != nil {
			return err
		}
		action := authz.MemberManage
		if targetRole == authz.Owner || role == authz.Owner {
			action = authz.OwnerManage
		}
		if err := authz.Check(policy, actorRole, action); err != nil {
			return err
		}

		// The audit record is written first: an actor who removes
		// themselves is no longer a member afterwards.
		switch {
		case role == "":
			if err := audit(ctx, tx, s, "membership.removed", "user:"+FormatID(target)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`, s.TenantID, target)
			return err
		case role != targetRole:
			if err := audit(ctx, tx, s, "membership.role_changed", "user:"+FormatID(target)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE memberships SET role = $3 WHERE tenant_id = $1 AND user_id = $2`, s.TenantID, target, role)
			return err
		}
		return nil
	})
	var pgErr *pgconn.PgError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.Is(err, authz.ErrForbidden):
		return authz.ErrForbidden
	case errors.As(err, &pgErr) && pgErr.ConstraintName == lastOwnerConstraint:
		return ErrLastOwner
	default:
		return fmt.Errorf("tenant: change membership: %w", err)
	}
}
