//go:build integration

package tenant_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const insufficientPrivilege = "42501" // row security violation or missing table privilege

var (
	ctx       = context.Background()
	appPool   *pgxpool.Pool // application login role: not owner, not superuser, no BYPASSRLS
	ownerPool *pgxpool.Pool // migration owner role: owns the tables
)

func TestMain(m *testing.M) { os.Exit(run(m)) }

func run(m *testing.M) int {
	adminURL := os.Getenv("AEOS_TEST_DATABASE_URL")
	if adminURL == "" {
		fmt.Fprintln(os.Stderr, "AEOS_TEST_DATABASE_URL is required; run `make test-integration`")
		return 1
	}
	if err := setup(adminURL); err != nil {
		fmt.Fprintln(os.Stderr, "integration setup:", err)
		return 1
	}
	defer appPool.Close()
	defer ownerPool.Close()
	return m.Run()
}

// setup builds the role layout a deployment must use: a superuser only
// provisions roles and the database, a non-superuser owner runs migrations,
// and the application connects as a separate login role in aeos_app.
func setup(adminURL string) error {
	suffix := randHex(6)
	database := "aeos_it_" + suffix
	owner, ownerPassword := "aeos_migrator_"+suffix, randHex(16)
	app, appPassword := "aeos_app_login_"+suffix, randHex(16)

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return fmt.Errorf("connect admin: %w", err)
	}
	defer admin.Close(ctx)
	for _, stmt := range []string{
		fmt.Sprintf(`CREATE ROLE %s LOGIN CREATEROLE PASSWORD '%s'`, owner, ownerPassword),
		fmt.Sprintf(`CREATE DATABASE %s OWNER %s`, database, owner),
	} {
		if _, err := admin.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("provision owner: %w", err)
		}
	}

	ownerURL, err := withCredentials(adminURL, owner, ownerPassword, database)
	if err != nil {
		return err
	}
	migrationDB, err := sql.Open("pgx", ownerURL)
	if err != nil {
		return fmt.Errorf("open owner: %w", err)
	}
	defer migrationDB.Close()
	if err := migrations.Up(ctx, migrationDB); err != nil {
		return err
	}

	if _, err := admin.Exec(ctx, fmt.Sprintf(
		`CREATE ROLE %s LOGIN PASSWORD '%s' IN ROLE aeos_app`, app, appPassword)); err != nil {
		return fmt.Errorf("provision app login: %w", err)
	}
	appURL, err := withCredentials(adminURL, app, appPassword, database)
	if err != nil {
		return err
	}
	if appPool, err = pgxpool.New(ctx, appURL); err != nil {
		return fmt.Errorf("app pool: %w", err)
	}
	if ownerPool, err = pgxpool.New(ctx, ownerURL); err != nil {
		return fmt.Errorf("owner pool: %w", err)
	}
	return appPool.Ping(ctx)
}

func withCredentials(rawURL, user, password, database string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse database url: %w", err)
	}
	u.User = url.UserPassword(user, password)
	u.Path = "/" + database
	return u.String(), nil
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// --- helpers ---------------------------------------------------------------

func newUser(t *testing.T, name string) tenant.Scope {
	t.Helper()
	return personal(t, randHex(16), name)
}

func personal(t *testing.T, subject, name string) tenant.Scope {
	t.Helper()
	s, err := tenant.EnsurePersonalTenant(ctx, appPool, subject, name)
	if err != nil {
		t.Fatalf("EnsurePersonalTenant(%s): %v", name, err)
	}
	return s
}

func createProject(t *testing.T, s tenant.Scope, name string) tenant.ID {
	t.Helper()
	var id tenant.ID
	err := tenant.InScope(ctx, appPool, s, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`INSERT INTO projects (tenant_id, name) VALUES ($1, $2) RETURNING id`, s.TenantID, name).Scan(&id)
	})
	if err != nil {
		t.Fatalf("create project %q: %v", name, err)
	}
	return id
}

// count returns how many rows the scope can see. query is a test literal.
func count(t *testing.T, s tenant.Scope, query string, args ...any) int {
	t.Helper()
	var n int
	err := tenant.InScope(ctx, appPool, s, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, query, args...).Scan(&n)
	})
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return n
}

func exec(s tenant.Scope, query string, args ...any) (int64, error) {
	var affected int64
	err := tenant.InScope(ctx, appPool, s, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, query, args...)
		affected = tag.RowsAffected()
		return err
	})
	return affected, err
}

func wantDenied(t *testing.T, what string, err error) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != insufficientPrivilege {
		t.Fatalf("%s: err = %v, want SQLSTATE %s", what, err, insufficientPrivilege)
	}
}

func wantCount(t *testing.T, what string, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %d rows, want %d", what, got, want)
	}
}

var scopedTables = []string{"users", "tenants", "memberships", "projects", "audit_log"}

// Identity tables (ADR-010). They hold no tenant data; their own access tests
// are in internal/identity.
var identityTables = []string{"local_credentials", "setup_codes", "sessions"}

// Tables of the tenant API (ADR-012). Their access tests are in
// service_integration_test.go; those of worker_control_updates (ADR-031)
// are in internal/enrollment.
var apiTables = []string{"idempotency_keys", "workers", "worker_enrollment_codes", "worker_certificates", "worker_sessions",
	"worker_control_updates", "config_scopes", "config_revisions", "worker_config_states", "event_epoch", "event_streams", "events"}

// Tables where row security is enabled but not forced on the table owner,
// each for a stated reason in its migration.
var notForced = map[string]bool{
	"memberships": true, // read by the owner-run membership functions
	"setup_codes": true, // managed by the operator CLI as the owner
}

// --- tests -----------------------------------------------------------------

func TestRolesAndTablesAreHardened(t *testing.T) {
	var role string
	var super, bypass bool
	if err := appPool.QueryRow(ctx,
		`SELECT rolname, rolsuper, rolbypassrls FROM pg_roles WHERE rolname = current_user`).
		Scan(&role, &super, &bypass); err != nil {
		t.Fatal(err)
	}
	if super || bypass {
		t.Fatalf("application role %s: superuser=%v bypassrls=%v, want both false", role, super, bypass)
	}

	rows, err := appPool.Query(ctx, `
		SELECT c.relname, c.relrowsecurity, c.relforcerowsecurity, pg_get_userbyid(c.relowner) = current_user
		FROM pg_class c
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'r' AND c.relname <> 'goose_db_version'
		ORDER BY c.relname`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var name string
		var enabled, forced, ownedByApp bool
		if err := rows.Scan(&name, &enabled, &forced, &ownedByApp); err != nil {
			t.Fatal(err)
		}
		seen++
		if !enabled {
			t.Errorf("%s: row security is not enabled", name)
		}
		if ownedByApp {
			t.Errorf("%s: owned by the application role", name)
		}
		if wantForced := !notForced[name]; forced != wantForced {
			t.Errorf("%s: force row security = %v, want %v", name, forced, wantForced)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	auditTables := []string{"audit_links", "audit_heads"}
	wantCount(t, "tables in public", seen, len(scopedTables)+len(identityTables)+len(apiTables)+len(auditTables))
	for _, table := range auditTables {
		var allowed bool
		if err := appPool.QueryRow(ctx, `SELECT has_any_column_privilege(current_user, $1, 'SELECT,INSERT,UPDATE,REFERENCES')
			OR has_table_privilege(current_user, $1, 'DELETE,TRUNCATE,TRIGGER')`, table).Scan(&allowed); err != nil {
			t.Fatal(err)
		}
		if allowed {
			t.Errorf("application role has direct access to %s", table)
		}
	}

	var canCreate bool
	if err := appPool.QueryRow(ctx,
		`SELECT has_schema_privilege(current_user, 'public', 'CREATE')`).Scan(&canCreate); err != nil {
		t.Fatal(err)
	}
	if canCreate {
		t.Error("application role can create objects in schema public")
	}
}

func TestIdentityColumnsAreNotWritable(t *testing.T) {
	alice := newUser(t, "alice")

	_, err := exec(alice, `UPDATE users SET subject = 'someone-else' WHERE id = $1`, alice.UserID)
	wantDenied(t, "rewrite own subject", err)
	_, err = exec(alice, `UPDATE tenants SET type = 'organization', personal_owner_id = NULL WHERE id = $1`, alice.TenantID)
	wantDenied(t, "rewrite tenant type", err)

	n, err := exec(alice, `UPDATE tenants SET name = 'renamed' WHERE id = $1`, alice.TenantID)
	if err != nil || n != 1 {
		t.Fatalf("rename own tenant: affected=%d err=%v, want 1 row", n, err)
	}
}

func TestEnsurePersonalTenantIsIdempotent(t *testing.T) {
	subject := randHex(16)
	first := personal(t, subject, subject)
	second := personal(t, subject, subject)
	if first != second {
		t.Fatalf("second call returned %v, want %v", second, first)
	}
	if first.TenantID == (tenant.ID{}) || first.UserID == (tenant.ID{}) {
		t.Fatalf("scope has zero IDs: %v", first)
	}
	wantCount(t, "personal tenants", count(t, first,
		`SELECT count(*) FROM tenants WHERE type = 'personal' AND personal_owner_id = $1`, first.UserID), 1)
	wantCount(t, "owner memberships", count(t, first,
		`SELECT count(*) FROM memberships WHERE role = 'owner'`), 1)
}

func TestCrossTenantAccessIsDenied(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	aliceProject := createProject(t, alice, "alice-project")
	bobProject := createProject(t, bob, "bob-project")

	t.Run("read", func(t *testing.T) {
		for _, table := range scopedTables {
			wantCount(t, table, count(t, alice, `SELECT count(*) FROM `+table), 1)
		}
		wantCount(t, "bob's project by id", count(t, alice,
			`SELECT count(*) FROM projects WHERE id = $1`, bobProject), 0)
		wantCount(t, "bob's tenant by id", count(t, alice,
			`SELECT count(*) FROM tenants WHERE id = $1`, bob.TenantID), 0)
		wantCount(t, "bob's user by id", count(t, alice,
			`SELECT count(*) FROM users WHERE id = $1`, bob.UserID), 0)
	})
	t.Run("update", func(t *testing.T) {
		n, err := exec(alice, `UPDATE projects SET name = 'hijacked' WHERE id = $1`, bobProject)
		if err != nil || n != 0 {
			t.Fatalf("update bob's project: affected=%d err=%v, want 0 rows", n, err)
		}
		_, err = exec(alice, `UPDATE projects SET tenant_id = $1 WHERE id = $2`, bob.TenantID, aliceProject)
		wantDenied(t, "move own project into bob's tenant", err)
	})
	t.Run("delete", func(t *testing.T) {
		n, err := exec(alice, `DELETE FROM projects WHERE id = $1`, bobProject)
		if err != nil || n != 0 {
			t.Fatalf("delete bob's project: affected=%d err=%v, want 0 rows", n, err)
		}
	})
	t.Run("insert", func(t *testing.T) {
		_, err := exec(alice, `INSERT INTO projects (tenant_id, name) VALUES ($1, 'planted')`, bob.TenantID)
		wantDenied(t, "insert project into bob's tenant", err)
		_, err = exec(alice, `INSERT INTO audit_log (tenant_id, action, target) VALUES ($1, 'x', 'y')`, bob.TenantID)
		wantDenied(t, "insert audit record into bob's tenant", err)
		_, err = exec(alice, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`,
			bob.TenantID, alice.UserID)
		wantDenied(t, "add self to bob's tenant", err)
	})
	t.Run("victim data is intact", func(t *testing.T) {
		wantCount(t, "bob's project", count(t, bob,
			`SELECT count(*) FROM projects WHERE id = $1 AND name = 'bob-project'`, bobProject), 1)
		wantCount(t, "bob's projects", count(t, bob, `SELECT count(*) FROM projects`), 1)
		wantCount(t, "bob's members", count(t, bob, `SELECT count(*) FROM memberships`), 1)
	})
}

func TestNoScopeSeesNothing(t *testing.T) {
	alice := newUser(t, "alice")
	createProject(t, alice, "p")

	for _, table := range scopedTables {
		wantCount(t, table+" with empty scope", count(t, tenant.Scope{}, `SELECT count(*) FROM `+table), 0)

		var n int
		if err := appPool.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		wantCount(t, table+" outside InScope", n, 0)
	}
	_, err := exec(tenant.Scope{}, `INSERT INTO projects (tenant_id, name) VALUES ($1, 'x')`, alice.TenantID)
	wantDenied(t, "insert with empty scope", err)
}

// A scope naming a tenant the user does not belong to must not work, even if
// application code builds it by mistake.
func TestForgedTenantScopeIsDenied(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	createProject(t, bob, "bob-project")
	forged := tenant.Scope{TenantID: bob.TenantID, UserID: alice.UserID}

	wantCount(t, "projects", count(t, forged, `SELECT count(*) FROM projects`), 0)
	wantCount(t, "audit_log", count(t, forged, `SELECT count(*) FROM audit_log`), 0)
	wantCount(t, "bob's tenant", count(t, forged, `SELECT count(*) FROM tenants WHERE id = $1`, bob.TenantID), 0)

	_, err := exec(forged, `INSERT INTO projects (tenant_id, name) VALUES ($1, 'planted')`, bob.TenantID)
	wantDenied(t, "insert project", err)
	_, err = exec(forged, `INSERT INTO memberships (tenant_id, user_id, role) VALUES ($1, $2, 'owner')`,
		bob.TenantID, alice.UserID)
	wantDenied(t, "claim ownership of a tenant that has members", err)
	n, err := exec(forged, `UPDATE tenants SET name = 'hijacked' WHERE id = $1`, bob.TenantID)
	if err != nil || n != 0 {
		t.Fatalf("update bob's tenant: affected=%d err=%v, want 0 rows", n, err)
	}
}

// AT-001 at the database boundary: enabling an organization must not expose
// personal tenant data, in either direction.
func TestOrganizationDoesNotExposePersonalData(t *testing.T) {
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	diary := createProject(t, alice, "personal-diary")

	aliceOrg, err := tenant.CreateOrganization(ctx, appPool, alice.UserID, "acme")
	if err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}
	if err := tenant.AddMember(ctx, appPool, aliceOrg, bob.UserID, "member"); err != nil {
		t.Fatalf("AddMember: %v", err)
	}
	bobOrg := tenant.Scope{TenantID: aliceOrg.TenantID, UserID: bob.UserID}
	orgProject := createProject(t, bobOrg, "org-project")

	wantCount(t, "org projects seen by bob", count(t, bobOrg, `SELECT count(*) FROM projects`), 1)
	wantCount(t, "alice's diary seen by bob in org", count(t, bobOrg,
		`SELECT count(*) FROM projects WHERE id = $1`, diary), 0)
	wantCount(t, "alice's diary seen by alice in org", count(t, aliceOrg,
		`SELECT count(*) FROM projects WHERE id = $1`, diary), 0)
	wantCount(t, "org project seen from alice's personal tenant", count(t, alice,
		`SELECT count(*) FROM projects WHERE id = $1`, orgProject), 0)
	wantCount(t, "alice's personal projects", count(t, alice, `SELECT count(*) FROM projects`), 1)

	wantCount(t, "tenants visible to bob", count(t, bobOrg, `SELECT count(*) FROM tenants`), 2)
	wantCount(t, "alice's personal tenant seen by bob", count(t, bobOrg,
		`SELECT count(*) FROM tenants WHERE id = $1`, alice.TenantID), 0)
	wantCount(t, "co-members visible in org", count(t, bobOrg, `SELECT count(*) FROM users`), 2)
	wantCount(t, "alice's personal audit seen by bob", count(t, bobOrg,
		`SELECT count(*) FROM audit_log WHERE tenant_id = $1`, alice.TenantID), 0)

	// Bob is a member of the organization only; alice's personal tenant stays closed to him.
	wantCount(t, "alice's projects via forged scope", count(t,
		tenant.Scope{TenantID: alice.TenantID, UserID: bob.UserID}, `SELECT count(*) FROM projects`), 0)
}

func TestAuditLogIsAppendOnly(t *testing.T) {
	alice := newUser(t, "alice")
	wantCount(t, "audit records", count(t, alice, `SELECT count(*) FROM audit_log`), 1)

	_, err := exec(alice, `UPDATE audit_log SET action = 'rewritten'`)
	wantDenied(t, "update audit_log", err)
	_, err = exec(alice, `DELETE FROM audit_log`)
	wantDenied(t, "delete audit_log", err)
}

// FORCE ROW LEVEL SECURITY: even the table owner sees nothing without a scope.
func TestOwnerWithoutScopeSeesNothing(t *testing.T) {
	alice := newUser(t, "alice")
	createProject(t, alice, "p")

	for _, table := range []string{"users", "tenants", "projects", "audit_log"} {
		var n int
		if err := ownerPool.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		wantCount(t, table+" as owner without scope", n, 0)
	}
}
