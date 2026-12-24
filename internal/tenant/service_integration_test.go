//go:build integration

package tenant_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// --- helpers -----------------------------------------------------------------

// post describes a POST /v1/projects request for the idempotency store.
func post(key, body string) tenant.Mutation {
	return tenant.Mutation{Key: key, Method: "POST", Path: "/v1/projects", BodyHash: sha256.Sum256([]byte(body))}
}

// newKey returns an idempotency key no other test uses.
func newKey() string { return "key-" + randHex(12) }

func wantIs(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("%s: err = %v, want %v", what, err, want)
	}
}

func wantInput(t *testing.T, what string, err error, field string) {
	t.Helper()
	var input *tenant.InputError
	if !errors.As(err, &input) || input.Field != field {
		t.Fatalf("%s: err = %v, want InputError on %q", what, err, field)
	}
}

// sameProject compares two projects. Times are compared as instants: one
// read from the database and one decoded from a stored result are equal
// without being identical values.
func sameProject(a, b tenant.Project) bool {
	return a.ID == b.ID && a.Name == b.Name && a.Classification == b.Classification && a.Version == b.Version &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt)
}

// mustCreate creates a project through the service with a fresh key.
func mustCreate(t *testing.T, svc *tenant.Service, s tenant.Scope, name string) tenant.Project {
	t.Helper()
	p, replayed, err := svc.CreateProject(ctx, s, post(newKey(), name), name, "")
	if err != nil || replayed {
		t.Fatalf("CreateProject(%q): replayed=%v err=%v", name, replayed, err)
	}
	return p
}

// newOrg creates an organization owned by owner and returns the owner's scope in it.
func newOrg(t *testing.T, owner tenant.Scope, name string) tenant.Scope {
	t.Helper()
	org, err := tenant.CreateOrganization(ctx, appPool, owner.UserID, name)
	if err != nil {
		t.Fatalf("CreateOrganization(%q): %v", name, err)
	}
	return org
}

// join adds user to the tenant of org with role and returns the user's scope there.
func join(t *testing.T, org tenant.Scope, user tenant.Scope, role string) tenant.Scope {
	t.Helper()
	if err := tenant.AddMember(ctx, appPool, org, user.UserID, role); err != nil {
		t.Fatalf("AddMember(%s): %v", role, err)
	}
	return tenant.Scope{TenantID: org.TenantID, UserID: user.UserID}
}

// --- projects ----------------------------------------------------------------

// Acceptance: a resource of another tenant is "not found", through the
// service as well as at the row level.
func TestProjectsAreScopedToTheTenant(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	diary := mustCreate(t, svc, alice, "diary")
	if diary.Name != "diary" || diary.Classification != "INTERNAL" || diary.Version != 1 || diary.CreatedAt.IsZero() {
		t.Fatalf("unexpected project: %+v", diary)
	}

	got, err := svc.GetProject(ctx, alice, diary.ID)
	if err != nil || !sameProject(got, diary) {
		t.Fatalf("GetProject by its owner: %+v, %v", got, err)
	}
	forged := tenant.Scope{TenantID: alice.TenantID, UserID: bob.UserID}
	for name, scope := range map[string]tenant.Scope{
		"from another tenant":                     bob,
		"with a forged tenant id":                 forged,
		"with no tenant":                          {UserID: bob.UserID},
		"with no scope":                           {},
		"with the tenant and nobody":              {TenantID: alice.TenantID},
		"with the owner's id in the wrong tenant": {TenantID: bob.TenantID, UserID: alice.UserID},
	} {
		_, err := svc.GetProject(ctx, scope, diary.ID)
		wantIs(t, "GetProject "+name, err, tenant.ErrNotFound)
		items, next, err := svc.ListProjects(ctx, scope, tenant.ID{}, 100)
		if err != nil || len(items) != 0 || next != (tenant.ID{}) {
			t.Fatalf("ListProjects %s: %d items, err %v", name, len(items), err)
		}
	}
	_, err = svc.GetProject(ctx, alice, tenant.ID{1, 2, 3})
	wantIs(t, "a project that does not exist", err, tenant.ErrNotFound)

	// A forged scope cannot write either, and leaves nothing behind. The
	// service refuses it as someone without a role; without the service,
	// row security refuses the insert.
	_, _, err = svc.CreateProject(ctx, forged, post(newKey(), "x"), "planted", "")
	wantIs(t, "CreateProject with a forged tenant id", err, authz.ErrForbidden)
	_, err = exec(forged, `INSERT INTO projects (tenant_id, name) VALUES ($1, 'planted')`, alice.TenantID)
	wantDenied(t, "insert with a forged tenant id", err)
	wantCount(t, "alice's projects", count(t, alice, `SELECT count(*) FROM projects`), 1)
	wantCount(t, "idempotency records in alice's tenant", count(t, alice, `SELECT count(*) FROM idempotency_keys`), 1)

	// The name is unique per tenant, not across tenants.
	_, _, err = svc.CreateProject(ctx, alice, post(newKey(), "dup"), "diary", "")
	wantIs(t, "a second project with the name", err, tenant.ErrNameTaken)
	if p := mustCreate(t, svc, bob, "diary"); p.ID == diary.ID {
		t.Fatal("bob's project has the id of alice's")
	}

	// Each creation is audited in its own tenant.
	wantCount(t, "audit of the creation", count(t, alice,
		`SELECT count(*) FROM audit_log WHERE action = 'project.created' AND target = $1 AND actor_user_id = $2`,
		"project:"+tenant.FormatID(diary.ID), alice.UserID), 1)
	wantCount(t, "alice's audit seen by bob", count(t, bob,
		`SELECT count(*) FROM audit_log WHERE target = $1`, "project:"+tenant.FormatID(diary.ID)), 0)
}

func TestProjectInputIsValidated(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice := newUser(t, "alice")
	for name, tt := range map[string]struct{ name, class, field string }{
		"empty name":           {"", "", "name"},
		"blank name":           {" \t ", "", "name"},
		"name too long":        {strings.Repeat("가", 201), "", "name"},
		"name with a NUL":      {"a\x00b", "", "name"},
		"name not UTF-8":       {"a\xffb", "", "name"},
		"unknown class":        {"ok", "SECRET", "classification"},
		"lower-case class":     {"ok", "internal", "classification"},
		"class with injection": {"ok", "PUBLIC'); DROP TABLE projects;--", "classification"},
	} {
		_, _, err := svc.CreateProject(ctx, alice, post(newKey(), name), tt.name, tt.class)
		wantInput(t, name, err, tt.field)
	}
	for name, key := range map[string]string{
		"no key": "", "short key": "short", "key with a space": "0123456789 abcdef", "key with a newline": "0123456789abcdef\n",
		"key not ASCII": "0123456789abcdé", "key too long": strings.Repeat("k", 129),
	} {
		_, _, err := svc.CreateProject(ctx, alice, post(key, name), "p-"+name, "")
		wantInput(t, name, err, "Idempotency-Key")
	}
	wantCount(t, "projects after rejected input", count(t, alice, `SELECT count(*) FROM projects`), 0)

	// The bounds themselves are accepted, and text is stored as given.
	long := strings.Repeat("가", 200)
	if p := mustCreate(t, svc, alice, long); p.Name != long {
		t.Fatal("a 200-character name was changed")
	}
	p, _, err := svc.CreateProject(ctx, alice, post(newKey(), "q"), "  Robert'); DROP TABLE projects;--  ", "RESTRICTED")
	if err != nil || p.Name != "Robert'); DROP TABLE projects;--" || p.Classification != "RESTRICTED" {
		t.Fatalf("unexpected project: %+v, %v", p, err)
	}
	for name, limit := range map[string]int{"zero": 0, "negative": -1, "over the maximum": tenant.MaxPageSize + 1} {
		_, _, err := svc.ListProjects(ctx, alice, tenant.ID{}, limit)
		wantInput(t, "limit "+name, err, "limit")
	}
}

func TestProjectListIsPaged(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	var want []tenant.ID
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		want = append(want, mustCreate(t, svc, alice, name).ID)
		mustCreate(t, svc, bob, name) // interleaved rows of another tenant
	}

	var got []tenant.ID
	var after tenant.ID
	sizes := []int{}
	for page := 0; page < 10; page++ {
		items, next, err := svc.ListProjects(ctx, alice, after, 2)
		if err != nil {
			t.Fatal(err)
		}
		sizes = append(sizes, len(items))
		for _, p := range items {
			got = append(got, p.ID)
		}
		if next == (tenant.ID{}) {
			break
		}
		if next != items[len(items)-1].ID {
			t.Fatal("the cursor is not the last item of the page")
		}
		after = next
	}
	if len(sizes) != 3 || sizes[0] != 2 || sizes[1] != 2 || sizes[2] != 1 {
		t.Fatalf("page sizes = %v, want [2 2 1]", sizes)
	}
	if len(got) != len(want) {
		t.Fatalf("listed %d projects, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d is out of creation order", i)
		}
	}

	// A page that ends exactly at the last item has no cursor.
	items, next, err := svc.ListProjects(ctx, alice, tenant.ID{}, 5)
	if err != nil || len(items) != 5 || next != (tenant.ID{}) {
		t.Fatalf("exact page: %d items, next %x, err %v", len(items), next, err)
	}
	// A cursor from another tenant gives no way in.
	bobFirst, _, err := svc.ListProjects(ctx, bob, tenant.ID{}, 1)
	if err != nil {
		t.Fatal(err)
	}
	items, _, err = svc.ListProjects(ctx, alice, bobFirst[0].ID, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range items {
		if _, err := svc.GetProject(ctx, alice, p.ID); err != nil {
			t.Fatalf("a listed project is not alice's: %v", err)
		}
	}
}

// --- idempotency -------------------------------------------------------------

// Acceptance: the same Idempotency-Key with a different body is a conflict.
func TestMutationsAreIdempotent(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	org := newOrg(t, alice, "acme")
	bobOrg := join(t, org, bob, "admin")
	key := newKey()

	first, replayed, err := svc.CreateProject(ctx, org, post(key, "body-1"), "website", "PUBLIC")
	if err != nil || replayed {
		t.Fatalf("first request: replayed=%v err=%v", replayed, err)
	}

	t.Run("the same request again returns the first result", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			again, replayed, err := svc.CreateProject(ctx, org, post(key, "body-1"), "website", "PUBLIC")
			if err != nil || !replayed || !sameProject(again, first) {
				t.Fatalf("replay %d: replayed=%v err=%v\n got %+v\nwant %+v", i, replayed, err, again, first)
			}
		}
		wantCount(t, "projects", count(t, org, `SELECT count(*) FROM projects`), 1)
		wantCount(t, "audit records", count(t, org, `SELECT count(*) FROM audit_log WHERE action = 'project.created'`), 1)
	})

	t.Run("the same key with another body is a conflict", func(t *testing.T) {
		_, _, err := svc.CreateProject(ctx, org, post(key, "body-2"), "other", "PUBLIC")
		wantIs(t, "another body", err, tenant.ErrKeyReused)
		// The conflict is about the body, whatever the handler decoded from it.
		_, _, err = svc.CreateProject(ctx, org, post(key, "body-2"), "website", "PUBLIC")
		wantIs(t, "another body, same fields", err, tenant.ErrKeyReused)
		wantCount(t, "projects", count(t, org, `SELECT count(*) FROM projects`), 1)
		// The record still answers the original request.
		again, replayed, err := svc.CreateProject(ctx, org, post(key, "body-1"), "website", "PUBLIC")
		if err != nil || !replayed || again.ID != first.ID {
			t.Fatalf("replay after the conflict: replayed=%v err=%v", replayed, err)
		}
	})

	t.Run("the key is scoped to actor, tenant, method and path", func(t *testing.T) {
		// Another actor in the same tenant.
		p, replayed, err := svc.CreateProject(ctx, bobOrg, post(key, "body-bob"), "bob's", "")
		if err != nil || replayed || p.ID == first.ID {
			t.Fatalf("another actor: replayed=%v err=%v", replayed, err)
		}
		// The same actor in another tenant.
		p, replayed, err = svc.CreateProject(ctx, alice, post(key, "body-personal"), "personal", "")
		if err != nil || replayed || p.ID == first.ID {
			t.Fatalf("another tenant: replayed=%v err=%v", replayed, err)
		}
		// Another path.
		other := post(key, "body-org")
		other.Path = "/v1/tenants"
		m, replayed, err := svc.CreateOrganization(ctx, org, other, "subsidiary")
		if err != nil || replayed || m.Type != "organization" {
			t.Fatalf("another path: %+v replayed=%v err=%v", m, replayed, err)
		}
		// Another method on the same path.
		put := post(key, "body-put")
		put.Method = "PUT"
		p, replayed, err = svc.CreateProject(ctx, org, put, "via-put", "")
		if err != nil || replayed {
			t.Fatalf("another method: replayed=%v err=%v", replayed, err)
		}
		// One actor never sees another's record, even in the same tenant.
		wantCount(t, "alice's records in the organization", count(t, org, `SELECT count(*) FROM idempotency_keys`), 3)
		wantCount(t, "bob's records in the organization", count(t, bobOrg, `SELECT count(*) FROM idempotency_keys`), 1)
		wantCount(t, "organization records seen from a personal tenant", count(t, alice,
			`SELECT count(*) FROM idempotency_keys WHERE tenant_id = $1`, org.TenantID), 0)
	})

	t.Run("a failed request stores nothing", func(t *testing.T) {
		k := newKey()
		_, _, err := svc.CreateProject(ctx, org, post(k, "taken"), "website", "")
		wantIs(t, "name in use", err, tenant.ErrNameTaken)
		wantCount(t, "record of the failed request", count(t, org, `SELECT count(*) FROM idempotency_keys WHERE key = $1`, k), 0)
		// So the key is free: a corrected request with it goes through.
		if _, replayed, err := svc.CreateProject(ctx, org, post(k, "fixed"), "website-2", ""); err != nil || replayed {
			t.Fatalf("retry with the same key: replayed=%v err=%v", replayed, err)
		}
		_, _, err = svc.CreateProject(ctx, org, post(newKey(), "bad"), "", "")
		wantInput(t, "bad input", err, "name")
	})

	t.Run("the application cannot rewrite or drop a live record", func(t *testing.T) {
		_, err := exec(org, `UPDATE idempotency_keys SET result = '{}'::jsonb WHERE key = $1`, key)
		wantDenied(t, "update", err)
		_, err = exec(org, `UPDATE idempotency_keys SET request_hash = $2 WHERE key = $1`, key, make([]byte, 32))
		wantDenied(t, "update of the body digest", err)
		n, err := exec(org, `DELETE FROM idempotency_keys WHERE key = $1`, key)
		if err != nil || n != 0 {
			t.Fatalf("delete of a live record: %d rows, err %v", n, err)
		}
		n, err = exec(bobOrg, `DELETE FROM idempotency_keys`)
		if err != nil || n != 0 {
			t.Fatalf("delete by another actor: %d rows, err %v", n, err)
		}
		// A record cannot be planted for someone else or kept past the retention time.
		_, err = exec(bobOrg,
			`INSERT INTO idempotency_keys (tenant_id, actor_user_id, method, path, key, request_hash, result, expires_at)
			 VALUES ($1, $2, 'POST', '/v1/projects', $3, $4, '{}'::jsonb, now() + interval '1 hour')`,
			org.TenantID, alice.UserID, newKey(), make([]byte, 32))
		wantDenied(t, "insert for another actor", err)
		_, err = exec(org,
			`INSERT INTO idempotency_keys (tenant_id, actor_user_id, method, path, key, request_hash, result, expires_at)
			 VALUES ($1, $2, 'POST', '/v1/projects', $3, $4, '{}'::jsonb, now() + interval '25 hours')`,
			org.TenantID, alice.UserID, newKey(), make([]byte, 32))
		if err == nil {
			t.Fatal("a record with a 25 hour retention was accepted")
		}
	})

	t.Run("an expired record is forgotten", func(t *testing.T) {
		expire(t, org, key)
		p, replayed, err := svc.CreateProject(ctx, org, post(key, "body-new"), "after-expiry", "")
		if err != nil || replayed || p.ID == first.ID {
			t.Fatalf("after expiry: replayed=%v err=%v", replayed, err)
		}
		wantCount(t, "records for the key", count(t, org, `SELECT count(*) FROM idempotency_keys WHERE key = $1 AND method = 'POST' AND path = '/v1/projects'`, key), 1)
	})

	t.Run("expired records are cleared by the actor's next mutation", func(t *testing.T) {
		stale := []string{newKey(), newKey(), newKey()}
		for i, k := range stale {
			if _, _, err := svc.CreateProject(ctx, org, post(k, "stale"), "stale-"+randHex(3)+string(rune('a'+i)), ""); err != nil {
				t.Fatal(err)
			}
			expire(t, org, k)
		}
		bobKey := newKey()
		if _, _, err := svc.CreateProject(ctx, bobOrg, post(bobKey, "bob-stale"), "bob-stale", ""); err != nil {
			t.Fatal(err)
		}
		expire(t, bobOrg, bobKey)
		live := count(t, org, `SELECT count(*) FROM idempotency_keys WHERE expires_at > now()`)

		mustCreate(t, svc, org, "sweeper")
		wantCount(t, "alice's expired records after her next mutation", count(t, org,
			`SELECT count(*) FROM idempotency_keys WHERE expires_at <= now()`), 0)
		wantCount(t, "alice's live records", count(t, org,
			`SELECT count(*) FROM idempotency_keys WHERE expires_at > now()`), live+1)
		// Another actor's expired record is theirs to clear.
		wantCount(t, "bob's expired record", count(t, bobOrg,
			`SELECT count(*) FROM idempotency_keys WHERE key = $1`, bobKey), 1)
	})
}

// Acceptance: a mutation the role does not allow is refused. The service
// checks the role itself, inside the transaction, whatever its caller did.
func TestServiceChecksTheRole(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice, bob, carol := newUser(t, "alice"), newUser(t, "bob"), newUser(t, "carol")
	org := newOrg(t, alice, "acme")
	admin := join(t, org, bob, "admin")
	member := join(t, org, carol, "member")

	_, _, err := svc.CreateProject(ctx, member, post(newKey(), "m"), "by-a-member", "")
	wantIs(t, "a member creates a project", err, authz.ErrForbidden)
	wantCount(t, "projects after the refusal", count(t, org, `SELECT count(*) FROM projects`), 0)
	wantCount(t, "idempotency records after the refusal", count(t, member, `SELECT count(*) FROM idempotency_keys`), 0)
	// Reading is every member's.
	if items, _, err := svc.ListProjects(ctx, member, tenant.ID{}, 10); err != nil || len(items) != 0 {
		t.Fatalf("a member lists projects: %d, %v", len(items), err)
	}

	key := newKey()
	first, _, err := svc.CreateProject(ctx, admin, post(key, "a"), "by-an-admin", "")
	if err != nil {
		t.Fatalf("an admin creates a project: %v", err)
	}
	// Demoted, the same request is refused: no replay of the earlier result.
	if err := tenant.ChangeRole(ctx, appPool, org, roles, bob.UserID, "member"); err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.CreateProject(ctx, admin, post(key, "a"), "by-an-admin", "")
	wantIs(t, "replay after a demotion", err, authz.ErrForbidden)
	// Promoted again, the stored result is back.
	if err := tenant.ChangeRole(ctx, appPool, org, roles, bob.UserID, "admin"); err != nil {
		t.Fatal(err)
	}
	again, replayed, err := svc.CreateProject(ctx, admin, post(key, "a"), "by-an-admin", "")
	if err != nil || !replayed || !sameProject(again, first) {
		t.Fatalf("replay after the role came back: replayed=%v err=%v", replayed, err)
	}
	// Removed, nothing.
	if err := tenant.RemoveMember(ctx, appPool, org, roles, bob.UserID); err != nil {
		t.Fatal(err)
	}
	_, _, err = svc.CreateProject(ctx, admin, post(key, "a"), "by-an-admin", "")
	wantIs(t, "replay after removal", err, authz.ErrForbidden)

	// A service without a policy changes nothing, even for an owner.
	closed := tenant.NewService(appPool, nil)
	_, _, err = closed.CreateProject(ctx, org, post(newKey(), "o"), "no-policy", "")
	wantIs(t, "an owner without a policy", err, authz.ErrForbidden)
	// An organization of one's own needs no role in the current tenant.
	request := tenant.Mutation{Key: newKey(), Method: "POST", Path: "/v1/tenants", BodyHash: sha256.Sum256([]byte("x"))}
	if m, _, err := svc.CreateOrganization(ctx, member, request, "carol's own"); err != nil || m.Role != "owner" {
		t.Fatalf("a member creates an organization: %+v, %v", m, err)
	}
}

// expire ages the record of key in scope s past its retention time. The
// application role cannot do this, and row security is forced on the table
// owner too, so the owner lifts it for the one statement.
func expire(t *testing.T, s tenant.Scope, key string) {
	t.Helper()
	err := pgx.BeginFunc(ctx, ownerPool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `ALTER TABLE idempotency_keys NO FORCE ROW LEVEL SECURITY`); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx,
			`UPDATE idempotency_keys SET created_at = now() - interval '25 hours', expires_at = now() - interval '1 hour'
			 WHERE tenant_id = $1 AND actor_user_id = $2 AND key = $3 AND method = 'POST' AND path = '/v1/projects'`,
			s.TenantID, s.UserID, key)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errors.New("no record to expire")
		}
		_, err = tx.Exec(ctx, `ALTER TABLE idempotency_keys FORCE ROW LEVEL SECURITY`)
		return err
	})
	if err != nil {
		t.Fatalf("expire the record: %v", err)
	}
}

func TestCreateProjectKeyTimeout(t *testing.T) {
	scope := newUser(t, randHex(8))
	m := post(newKey(), "project")
	tx, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	first, replayed, err := tenant.NewService(tx, roles).CreateProject(ctx, scope, m, "project", "")
	if err != nil || replayed {
		t.Fatalf("first create: replayed=%v err=%v", replayed, err)
	}

	// Keep the caller's deadline well beyond the upper bound under test.
	caller, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	start := time.Now()
	done := blockedBy(t, tx, func(db tenant.Beginner) error {
		_, _, err := tenant.NewService(db, roles).CreateProject(caller, scope, m, "project", "")
		return err
	})
	err = <-done
	if elapsed := time.Since(start); !errors.Is(err, context.DeadlineExceeded) || elapsed > 8*time.Second || caller.Err() != nil {
		t.Fatalf("blocked create after %v: %v, want lock deadline within 8s", elapsed, err)
	}
	// A separate transaction cannot see the first request's uncommitted rows.
	checkRows := func(want int) {
		t.Helper()
		wantCount(t, "projects", count(t, scope, `SELECT count(*) FROM projects`), want)
		wantCount(t, "records for the key", count(t, scope, `SELECT count(*) FROM idempotency_keys WHERE key = $1`, m.Key), want)
	}
	checkRows(0)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	got, replayed, err := tenant.NewService(appPool, roles).CreateProject(ctx, scope, m, "project", "")
	if err != nil || !replayed || !sameProject(got, first) {
		t.Fatalf("retry: %+v replayed=%v err=%v", got, replayed, err)
	}
	checkRows(1)
}

func TestIdempotentWaitsPastTenantLimit(t *testing.T) {
	scope := newUser(t, randHex(8))
	m := post(newKey(), "request")
	tx, err := appPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	first, replayed, err := tenant.Idempotent(ctx, tx, scope, m, nil, func(pgx.Tx) (string, error) {
		return "stored", nil
	})
	if err != nil || replayed {
		t.Fatalf("first request: replayed=%v err=%v", replayed, err)
	}
	caller, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	done := blockedBy(t, tx, func(db tenant.Beginner) error {
		got, replayed, err := tenant.Idempotent(caller, db, scope, m, nil, func(pgx.Tx) (string, error) {
			return "", errors.New("duplicate executed the mutation")
		})
		if err == nil && (!replayed || got != first) {
			return errors.New("duplicate did not replay the stored result")
		}
		return err
	})
	// Measure from the observed wait, not from starting the goroutine.
	select {
	case err := <-done:
		t.Fatalf("duplicate returned before commit: %v", err)
	case <-time.After(3100 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// Requests with the same key that arrive together run the mutation once.
func TestConcurrentRequestsWithOneKeyRunOnce(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice := newUser(t, "alice")
	for round := 0; round < 3; round++ {
		key, name := newKey(), "racing-"+randHex(4)
		const n = 8
		ids := make([]tenant.ID, n)
		replays := make([]bool, n)
		errs := make([]error, n)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				p, replayed, err := svc.CreateProject(ctx, alice, post(key, "same"), name, "")
				ids[i], replays[i], errs[i] = p.ID, replayed, err
			}()
		}
		close(start)
		wg.Wait()

		ran := 0
		for i := 0; i < n; i++ {
			if errs[i] != nil {
				t.Fatalf("round %d, request %d: %v", round, i, errs[i])
			}
			if ids[i] != ids[0] {
				t.Fatalf("round %d: requests with one key got different projects", round)
			}
			if !replays[i] {
				ran++
			}
		}
		if ran != 1 {
			t.Fatalf("round %d: the mutation ran %d times, want 1", round, ran)
		}
		wantCount(t, "projects with the name", count(t, alice, `SELECT count(*) FROM projects WHERE name = $1`, name), 1)
	}
}

// --- tenants -----------------------------------------------------------------

// AT-001 through the service: enabling an organization exposes nothing of
// the personal tenant, and the list of tenants is the caller's own.
func TestOrganizationThroughTheService(t *testing.T) {
	svc := tenant.NewService(appPool, authz.RolePolicy{})
	alice, bob := newUser(t, "alice"), newUser(t, "bob")
	diary := mustCreate(t, svc, alice, "diary")

	request := tenant.Mutation{Key: newKey(), Method: "POST", Path: "/v1/tenants", BodyHash: sha256.Sum256([]byte("acme"))}
	created, replayed, err := svc.CreateOrganization(ctx, alice, request, "  Acme  ")
	if err != nil || replayed {
		t.Fatalf("CreateOrganization: replayed=%v err=%v", replayed, err)
	}
	if created.Name != "Acme" || created.Type != "organization" || created.Role != "owner" || created.TenantID == alice.TenantID {
		t.Fatalf("unexpected organization: %+v", created)
	}
	again, replayed, err := svc.CreateOrganization(ctx, alice, request, "  Acme  ")
	if err != nil || !replayed || again != created {
		t.Fatalf("replay: %+v replayed=%v err=%v", again, replayed, err)
	}
	_, _, err = svc.CreateOrganization(ctx, alice, tenant.Mutation{Key: newKey(), Method: "POST", Path: "/v1/tenants"}, " ")
	wantInput(t, "blank name", err, "name")

	mine, err := svc.ListTenants(ctx, alice.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if len(mine) != 2 || mine[0].TenantID != alice.TenantID || mine[0].Type != "personal" || mine[0].Role != "owner" ||
		mine[1] != created {
		t.Fatalf("alice's tenants: %+v", mine)
	}
	theirs, err := svc.ListTenants(ctx, bob.UserID)
	if err != nil || len(theirs) != 1 || theirs[0].TenantID != bob.TenantID {
		t.Fatalf("bob's tenants: %+v, %v", theirs, err)
	}
	if none, err := svc.ListTenants(ctx, tenant.ID{}); err != nil || len(none) != 0 {
		t.Fatalf("tenants of nobody: %+v, %v", none, err)
	}

	// The creation is audited in the new tenant, by its owner.
	org := tenant.Scope{TenantID: created.TenantID, UserID: alice.UserID}
	wantCount(t, "audit of the organization", count(t, org, `SELECT count(*) FROM audit_log WHERE action = 'tenant.created'`), 1)

	// Personal data does not follow its owner into the organization.
	items, _, err := svc.ListProjects(ctx, org, tenant.ID{}, 100)
	if err != nil || len(items) != 0 {
		t.Fatalf("projects in the new organization: %d, %v", len(items), err)
	}
	_, err = svc.GetProject(ctx, org, diary.ID)
	wantIs(t, "the personal project from the organization", err, tenant.ErrNotFound)
	orgProject := mustCreate(t, svc, org, "roadmap")
	_, err = svc.GetProject(ctx, alice, orgProject.ID)
	wantIs(t, "the organization's project from the personal tenant", err, tenant.ErrNotFound)

	// A member added later sees the organization and nothing personal.
	bobOrg := join(t, org, bob, "member")
	theirs, err = svc.ListTenants(ctx, bob.UserID)
	if err != nil || len(theirs) != 2 || theirs[1].TenantID != org.TenantID || theirs[1].Role != "member" {
		t.Fatalf("bob's tenants after joining: %+v, %v", theirs, err)
	}
	if p, err := svc.GetProject(ctx, bobOrg, orgProject.ID); err != nil || p.Name != "roadmap" {
		t.Fatalf("the organization's project read by a member: %+v, %v", p, err)
	}
	_, err = svc.GetProject(ctx, bobOrg, diary.ID)
	wantIs(t, "alice's personal project read by a co-member", err, tenant.ErrNotFound)

	// A suspended tenant drops out of the list.
	if _, err := exec(org, `UPDATE tenants SET status = 'suspended' WHERE id = $1`, org.TenantID); err != nil {
		t.Fatal(err)
	}
	mine, err = svc.ListTenants(ctx, alice.UserID)
	if err != nil || len(mine) != 1 || mine[0].Type != "personal" {
		t.Fatalf("alice's tenants after the suspension: %+v, %v", mine, err)
	}
}

// A nested transaction releases its savepoint on success, but its locks
// live until the outer transaction ends. Probe from a different connection.
func TestProjectMutationLocks(t *testing.T) {
	s := newUser(t, randHex(8))
	m := post(newKey(), "create")
	probe := func(lock string) error {
		return tenant.InScope(ctx, appPool, s, func(tx pgx.Tx) error {
			var role string
			return tx.QueryRow(ctx, `SELECT role FROM memberships
				WHERE tenant_id = $1 AND user_id = $2 FOR `+lock+` NOWAIT`, s.TenantID, s.UserID).Scan(&role)
		})
	}
	err := pgx.BeginFunc(ctx, appPool, func(tx pgx.Tx) error {
		if _, _, err := tenant.NewService(tx, roles).CreateProject(ctx, s, m, "created", ""); err != nil {
			return err
		}
		if err := probe("SHARE"); err != nil {
			return err
		}
		var pgErr *pgconn.PgError
		if !errors.As(probe("NO KEY UPDATE"), &pgErr) || pgErr.Code != "55P03" {
			return errors.New("membership must block role changes")
		}
		key := strings.Join([]string{tenant.FormatID(s.TenantID), tenant.FormatID(s.UserID), m.Method, m.Path, m.Key}, "\n")
		var acquired bool
		if err := appPool.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock(1001, hashtext($1))`, key).Scan(&acquired); err != nil {
			return err
		}
		if acquired {
			return errors.New("another transaction acquired the same idempotency key")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := probe("NO KEY UPDATE"); err != nil {
		t.Fatal(err)
	}
}

func TestTenantListBound(t *testing.T) {
	s := newUser(t, randHex(8))
	for range 500 {
		newOrg(t, s, randHex(8))
	}
	list, err := tenant.NewService(appPool, roles).ListTenants(ctx, s.UserID)
	if err != nil || len(list) != 500 || list[0].TenantID != s.TenantID {
		t.Fatalf("expected personal tenant first and 500 results, got %d, err=%v", len(list), err)
	}
}

func TestExpiredSweepBound(t *testing.T) {
	s := newUser(t, randHex(8))
	n, err := exec(s, `INSERT INTO idempotency_keys
		(tenant_id,actor_user_id,method,path,key,request_hash,result,expires_at)
		SELECT $1,$2,'POST','/v1/projects',lpad(i::text,16,'0'),$3,'{}',now() - interval '1 hour'
		FROM generate_series(1,101) i`, s.TenantID, s.UserID, make([]byte, 32))
	if err != nil || n != 101 {
		t.Fatal("could not prepare expired records")
	}
	svc := tenant.NewService(appPool, roles)
	for _, remaining := range []int{1, 0} {
		mustCreate(t, svc, s, randHex(8))
		wantCount(t, "remaining expired records", count(t, s,
			`SELECT count(*) FROM idempotency_keys WHERE expires_at <= now()`), remaining)
	}
}

// Freeze the stored JSON independently of the Go type used to decode it.
func TestReplayStoredProject(t *testing.T) {
	s := newUser(t, randHex(8))
	m := post(newKey(), "original")
	const stored = `{"ID":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16],"Name":"original",
		"Classification":"PUBLIC","Version":2,"CreatedAt":"2026-01-01T00:00:00Z","UpdatedAt":"2026-01-02T00:00:00Z"}`
	_, err := exec(s, `INSERT INTO idempotency_keys
		(tenant_id,actor_user_id,method,path,key,request_hash,result,expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb,now() + interval '1 hour')`,
		s.TenantID, s.UserID, m.Method, m.Path, m.Key, m.BodyHash[:], stored)
	if err != nil {
		t.Fatal(err)
	}
	got, replayed, err := tenant.NewService(appPool, roles).CreateProject(ctx, s, m, "original", "PUBLIC")
	if err != nil || !replayed || tenant.FormatID(got.ID) != "01020304-0506-0708-090a-0b0c0d0e0f10" ||
		got.Name != "original" || got.Classification != "PUBLIC" || got.Version != 2 ||
		got.CreatedAt.Format(time.RFC3339) != "2026-01-01T00:00:00Z" || got.UpdatedAt.Format(time.RFC3339) != "2026-01-02T00:00:00Z" {
		t.Fatal("stored project was not replayed intact")
	}
	wantCount(t, "new projects", count(t, s, `SELECT count(*) FROM projects`), 0)
}
