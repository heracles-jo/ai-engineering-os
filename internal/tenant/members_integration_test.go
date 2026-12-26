//go:build integration

package tenant_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var roles = authz.RolePolicy{}

func roleOf(t *testing.T, org tenant.Scope, user tenant.ID) string {
	t.Helper()
	var role string
	err := tenant.InScope(ctx, appPool, org, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT role FROM memberships WHERE tenant_id = $1 AND user_id = $2`, org.TenantID, user).Scan(&role)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func owners(t *testing.T, tenantID tenant.ID) int {
	t.Helper()
	var n int
	// The table owner reads memberships without a scope.
	if err := ownerPool.QueryRow(ctx, `SELECT count(*) FROM memberships WHERE tenant_id = $1 AND role = 'owner'`, tenantID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func wantConstraint(t *testing.T, what string, err error, constraint string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != constraint {
		t.Fatalf("%s: err = %v, want a violation of %s", what, err, constraint)
	}
}

// Acceptance: the last owner cannot be removed. The database refuses it on
// every path: the Go functions, plain SQL as the application, and the table
// owner.
func TestLastOwnerIsProtected(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	org := newOrg(t, alice, "acme")
	bobOrg := join(t, org, bob, "admin")

	wantIs(t, "the only owner leaves", tenant.RemoveMember(ctx, appPool, org, roles, alice.UserID), tenant.ErrLastOwner)
	wantIs(t, "the only owner steps down to admin", tenant.ChangeRole(ctx, appPool, org, roles, alice.UserID, "admin"), tenant.ErrLastOwner)
	wantIs(t, "the only owner steps down to member", tenant.ChangeRole(ctx, appPool, org, roles, alice.UserID, "member"), tenant.ErrLastOwner)

	for name, stmt := range map[string]string{
		"delete":          `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`,
		"delete the role": `DELETE FROM memberships WHERE tenant_id = $1 AND role = 'owner' AND user_id = $2`,
		"demote":          `UPDATE memberships SET role = 'member' WHERE tenant_id = $1 AND user_id = $2`,
		"demote to admin": `UPDATE memberships SET role = 'admin' WHERE tenant_id = $1 AND user_id = $2`,
	} {
		// As the owner herself, and as an admin: row security lets both
		// reach the row, the trigger stops both.
		for who, scope := range map[string]tenant.Scope{"the owner": org, "an admin": bobOrg} {
			_, err := exec(scope, stmt, org.TenantID, alice.UserID)
			wantConstraint(t, name+" by "+who+" in SQL", err, "memberships_last_owner")
		}
		_, err := ownerPool.Exec(ctx, stmt, org.TenantID, alice.UserID)
		wantConstraint(t, name+" by the table owner", err, "memberships_last_owner")
	}
	// Emptying the tenant in one statement is refused as well.
	_, err := ownerPool.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1`, org.TenantID)
	wantConstraint(t, "delete every member", err, "memberships_last_owner")
	_, err = ownerPool.Exec(ctx, `UPDATE memberships SET role = 'member' WHERE tenant_id = $1`, org.TenantID)
	wantConstraint(t, "demote every member", err, "memberships_last_owner")
	// The personal tenant is covered by the same rule.
	_, err = exec(alice, `DELETE FROM memberships WHERE tenant_id = $1`, alice.TenantID)
	wantConstraint(t, "leave the personal tenant", err, "memberships_last_owner")

	if got := roleOf(t, org, alice.UserID); got != "owner" || owners(t, org.TenantID) != 1 {
		t.Fatalf("after the refused changes alice is %q and the tenant has %d owners", got, owners(t, org.TenantID))
	}

	// With two owners one statement still cannot take them both: the check
	// for the second row sees that the first is already gone.
	carol := newUser(t, "carol")
	two := newOrg(t, alice, "two-owners")
	join(t, two, carol, "owner")
	for name, stmt := range map[string]string{
		"delete both owners": `DELETE FROM memberships WHERE tenant_id = $1`,
		"demote both owners": `UPDATE memberships SET role = 'member' WHERE tenant_id = $1`,
	} {
		_, err := ownerPool.Exec(ctx, stmt, two.TenantID)
		wantConstraint(t, name+" in one statement, as the table owner", err, "memberships_last_owner")
		_, err = exec(two, stmt, two.TenantID)
		wantConstraint(t, name+" in one statement, as an owner", err, "memberships_last_owner")
	}
	if owners(t, two.TenantID) != 2 {
		t.Fatalf("the refused statements changed the owners: %d left", owners(t, two.TenantID))
	}
	wantCount(t, "audit records of refused changes", count(t, org,
		`SELECT count(*) FROM audit_log WHERE action IN ('membership.removed', 'membership.role_changed')`), 0)

	// With a second owner, the first may step down; then the second is the last.
	if err := tenant.ChangeRole(ctx, appPool, org, roles, bob.UserID, "owner"); err != nil {
		t.Fatalf("promote bob: %v", err)
	}
	if err := tenant.ChangeRole(ctx, appPool, org, roles, alice.UserID, "admin"); err != nil {
		t.Fatalf("alice steps down with a second owner present: %v", err)
	}
	wantIs(t, "the new last owner leaves", tenant.RemoveMember(ctx, appPool, bobOrg, roles, bob.UserID), tenant.ErrLastOwner)
	wantIs(t, "an admin removes the last owner", tenant.RemoveMember(ctx, appPool, org, roles, bob.UserID), authz.ErrForbidden)
	if owners(t, org.TenantID) != 1 || roleOf(t, org, bob.UserID) != "owner" {
		t.Fatal("the tenant lost its owner")
	}
}

// Hold the first change open in an outer transaction. The second must
// wait for that transaction's advisory lock before it can decide.
func competingChanges(t *testing.T, first, second func(tenant.Beginner) error) error {
	t.Helper()
	tx, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := first(tx); err != nil {
		t.Fatal(err)
	}
	done := blockedBy(t, tx, second)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return <-done
}

// blockedBy starts the second request on a known backend and returns only
// once it is waiting on the holder's advisory lock. The caller keeps a
// deferred rollback on the holder so a failed observation also releases it.
func blockedBy(t *testing.T, holder pgx.Tx, second func(tenant.Beginner) error) <-chan error {
	t.Helper()
	observe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, err := appPool.Acquire(observe)
	if err != nil {
		t.Fatalf("acquire second connection: %v", err)
	}
	pid := conn.Conn().PgConn().PID()
	done := make(chan error, 1)
	go func() {
		defer conn.Release()
		done <- second(conn)
	}()
	for {
		var waiting, advisory bool
		err := holder.QueryRow(observe, `SELECT count(*) > 0, count(*) FILTER (WHERE locktype = 'advisory') > 0
            FROM pg_locks WHERE pid = $1 AND NOT granted
              AND pg_backend_pid() = ANY(pg_blocking_pids(pid))`, int32(pid)).Scan(&waiting, &advisory)
		if err != nil {
			t.Fatalf("observe advisory wait of backend %d in pg_locks: %v", pid, err)
		}
		if waiting {
			if !advisory {
				t.Fatal("the second transaction did not wait on the advisory lock")
			}
			return done
		}
		select {
		case err := <-done:
			t.Fatalf("second change finished while the first was uncommitted: %v", err)
		case <-observe.Done():
			t.Fatalf("backend %d did not wait on the first transaction's advisory lock within 5s", pid)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestOwnersCannotRemoveEachOtherAtOnce(t *testing.T) {
	for _, demote := range []bool{false, true} {
		org := newOrg(t, newUser(t, randHex(8)), randHex(8))
		other := join(t, org, newUser(t, randHex(8)), "owner")
		err := competingChanges(t, func(db tenant.Beginner) error {
			return tenant.RemoveMember(ctx, db, org, roles, other.UserID)
		}, func(db tenant.Beginner) error {
			if demote {
				return tenant.ChangeRole(ctx, db, other, roles, org.UserID, "member")
			}
			return tenant.RemoveMember(ctx, db, other, roles, org.UserID)
		})
		wantIs(t, "removed actor", err, tenant.ErrNotFound)
		wantCount(t, "remaining owners", owners(t, org.TenantID), 1)
	}
}

func TestTriggerSerialisesOwnerRemoval(t *testing.T) {
	org := newOrg(t, newUser(t, randHex(8)), randHex(8))
	other := join(t, org, newUser(t, randHex(8)), "owner")
	remove := func(actor, target tenant.Scope) func(tenant.Beginner) error {
		return func(db tenant.Beginner) error {
			return tenant.InScope(ctx, db, actor, func(tx pgx.Tx) error {
				tag, err := tx.Exec(ctx, `DELETE FROM memberships WHERE tenant_id = $1 AND user_id = $2`,
					org.TenantID, target.UserID)
				if err == nil && tag.RowsAffected() != 1 {
					return errors.New("expected one removal")
				}
				return err
			})
		}
	}
	err := competingChanges(t, remove(org, other), remove(other, org))
	wantConstraint(t, "the losing removal", err, "memberships_last_owner")
	wantCount(t, "remaining owners", owners(t, org.TenantID), 1)
}

// A tenant starts with an owner: the first membership cannot be anything else.
func TestFirstMemberMustBeTheOwner(t *testing.T) {
	alice := newUser(t, "alice")
	for _, role := range []string{"admin", "member"} {
		var id tenant.ID
		if err := appPool.QueryRow(ctx, `SELECT uuidv7()`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		scope := tenant.Scope{TenantID: id, UserID: alice.UserID}
		err := tenant.InScope(ctx, appPool, scope, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `INSERT INTO tenants (id, type, name) VALUES ($1, 'organization', 'ownerless')`, id); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, $3)`, id, alice.UserID, role)
			return err
		})
		wantConstraint(t, "first member as "+role, err, "memberships_first_owner")
		var n int
		if err := ownerPool.QueryRow(ctx, `SELECT count(*) FROM memberships WHERE tenant_id = $1`, id).Scan(&n); err != nil || n != 0 {
			t.Fatalf("memberships of the refused tenant: %d, %v", n, err)
		}
	}
}

// Acceptance: a change the role does not allow is refused. The matrix of
// who may change whom.
func TestMemberManagementFollowsTheRolePolicy(t *testing.T) {
	alice, bob, carol, dave, eve := newUser(t, "alice"), newUser(t, "bob"), newUser(t, "carol"), newUser(t, "dave"), newUser(t, "eve")
	org := newOrg(t, alice, "acme") // alice: owner
	admin := join(t, org, bob, "admin")
	member := join(t, org, carol, "member")
	join(t, org, dave, "member")
	outsider := tenant.Scope{TenantID: org.TenantID, UserID: eve.UserID}

	t.Run("a member manages nobody", func(t *testing.T) {
		wantIs(t, "promote self", tenant.ChangeRole(ctx, appPool, member, roles, carol.UserID, "admin"), authz.ErrForbidden)
		wantIs(t, "promote self to owner", tenant.ChangeRole(ctx, appPool, member, roles, carol.UserID, "owner"), authz.ErrForbidden)
		wantIs(t, "promote another member", tenant.ChangeRole(ctx, appPool, member, roles, dave.UserID, "admin"), authz.ErrForbidden)
		wantIs(t, "remove another member", tenant.RemoveMember(ctx, appPool, member, roles, dave.UserID), authz.ErrForbidden)
		wantIs(t, "remove an admin", tenant.RemoveMember(ctx, appPool, member, roles, bob.UserID), authz.ErrForbidden)
		wantIs(t, "remove the owner", tenant.RemoveMember(ctx, appPool, member, roles, alice.UserID), authz.ErrForbidden)
		wantIs(t, "leave", tenant.RemoveMember(ctx, appPool, member, roles, carol.UserID), authz.ErrForbidden)
	})

	t.Run("an admin manages members and admins, never owners", func(t *testing.T) {
		wantIs(t, "make an owner", tenant.ChangeRole(ctx, appPool, admin, roles, carol.UserID, "owner"), authz.ErrForbidden)
		wantIs(t, "make self owner", tenant.ChangeRole(ctx, appPool, admin, roles, bob.UserID, "owner"), authz.ErrForbidden)
		wantIs(t, "demote the owner", tenant.ChangeRole(ctx, appPool, admin, roles, alice.UserID, "member"), authz.ErrForbidden)
		wantIs(t, "remove the owner", tenant.RemoveMember(ctx, appPool, admin, roles, alice.UserID), authz.ErrForbidden)
		if err := tenant.ChangeRole(ctx, appPool, admin, roles, carol.UserID, "admin"); err != nil {
			t.Fatalf("admin promotes a member to admin: %v", err)
		}
		if err := tenant.ChangeRole(ctx, appPool, admin, roles, carol.UserID, "member"); err != nil {
			t.Fatalf("admin demotes an admin: %v", err)
		}
		if got := roleOf(t, org, carol.UserID); got != "member" {
			t.Fatalf("carol is %q", got)
		}
	})

	t.Run("nothing changed by the refusals", func(t *testing.T) {
		for user, want := range map[tenant.ID]string{alice.UserID: "owner", bob.UserID: "admin", carol.UserID: "member", dave.UserID: "member"} {
			if got := roleOf(t, org, user); got != want {
				t.Errorf("role = %q, want %q", got, want)
			}
		}
	})

	t.Run("someone outside the tenant finds nothing", func(t *testing.T) {
		wantIs(t, "change a role", tenant.ChangeRole(ctx, appPool, outsider, roles, carol.UserID, "admin"), tenant.ErrNotFound)
		wantIs(t, "remove", tenant.RemoveMember(ctx, appPool, outsider, roles, carol.UserID), tenant.ErrNotFound)
		wantDenied(t, "add themselves", tenant.AddMember(ctx, appPool, outsider, eve.UserID, "owner"))
		wantDenied(t, "add themselves as a member", tenant.AddMember(ctx, appPool, outsider, eve.UserID, "member"))
	})

	t.Run("bad requests", func(t *testing.T) {
		wantIs(t, "a user who is not a member", tenant.ChangeRole(ctx, appPool, org, roles, eve.UserID, "admin"), tenant.ErrNotFound)
		wantIs(t, "remove a user who is not a member", tenant.RemoveMember(ctx, appPool, org, roles, eve.UserID), tenant.ErrNotFound)
		for _, role := range []string{"", "root", "OWNER", "owner "} {
			wantInput(t, "role "+role, tenant.ChangeRole(ctx, appPool, org, roles, carol.UserID, role), "role")
		}
		wantIs(t, "without a policy", tenant.ChangeRole(ctx, appPool, org, nil, carol.UserID, "admin"), authz.ErrForbidden)
		wantIs(t, "removal without a policy", tenant.RemoveMember(ctx, appPool, org, nil, carol.UserID), authz.ErrForbidden)
	})

	t.Run("an owner manages everyone, with an audit trail", func(t *testing.T) {
		if err := tenant.ChangeRole(ctx, appPool, org, roles, carol.UserID, "owner"); err != nil {
			t.Fatalf("owner makes an owner: %v", err)
		}
		if err := tenant.ChangeRole(ctx, appPool, org, roles, carol.UserID, "owner"); err != nil {
			t.Fatalf("setting the role a member already has: %v", err)
		}
		if err := tenant.ChangeRole(ctx, appPool, org, roles, carol.UserID, "member"); err != nil {
			t.Fatalf("owner demotes an owner: %v", err)
		}
		wantCount(t, "role changes of carol in the audit log", count(t, org,
			`SELECT count(*) FROM audit_log WHERE action = 'membership.role_changed' AND target = $1 AND actor_user_id = $2`,
			"user:"+tenant.FormatID(carol.UserID), alice.UserID), 2)

		svc := tenant.NewService(appPool, authz.RolePolicy{})
		project := mustCreate(t, svc, org, "roadmap")
		if _, err := svc.GetProject(ctx, member, project.ID); err != nil {
			t.Fatalf("a member reads a project: %v", err)
		}
		if err := tenant.RemoveMember(ctx, appPool, org, roles, carol.UserID); err != nil {
			t.Fatalf("owner removes a member: %v", err)
		}
		wantCount(t, "removal in the audit log", count(t, org,
			`SELECT count(*) FROM audit_log WHERE action = 'membership.removed' AND target = $1`, "user:"+tenant.FormatID(carol.UserID)), 1)
		// The removed member is outside at once.
		_, err := svc.GetProject(ctx, member, project.ID)
		wantIs(t, "a project read after removal", err, tenant.ErrNotFound)
		theirs, err := svc.ListTenants(ctx, carol.UserID)
		if err != nil || len(theirs) != 1 {
			t.Fatalf("carol's tenants after removal: %+v, %v", theirs, err)
		}
		wantIs(t, "removing again", tenant.RemoveMember(ctx, appPool, org, roles, carol.UserID), tenant.ErrNotFound)
	})

	t.Run("a membership cannot be moved", func(t *testing.T) {
		_, err := exec(org, `UPDATE memberships SET tenant_id = $1 WHERE user_id = $2`, alice.TenantID, dave.UserID)
		wantDenied(t, "move to another tenant", err)
		_, err = exec(org, `UPDATE memberships SET user_id = $1 WHERE user_id = $2 AND tenant_id = $3`, eve.UserID, dave.UserID, org.TenantID)
		wantDenied(t, "hand to another user", err)
	})
}
