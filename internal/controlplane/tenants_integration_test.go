//go:build integration

package controlplane_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// send is call with an Idempotency-Key header.
func (c *client) send(method, path, key, body string) (int, map[string]any, http.Header) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	var decoded map[string]any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &decoded); err != nil {
			c.t.Fatalf("%s %s: body is not JSON: %s", method, path, raw)
		}
	}
	return resp.StatusCode, decoded, resp.Header
}

// create sends a mutation and requires 201.
func (c *client) create(path, key, body string) (map[string]any, http.Header) {
	c.t.Helper()
	status, decoded, header := c.send(http.MethodPost, path, key, body)
	if status != http.StatusCreated {
		c.t.Fatalf("POST %s = %d %v, want 201", path, status, decoded)
	}
	return decoded, header
}

func (c *client) refused(method, path, key, body string, status int, code string) {
	c.t.Helper()
	got, decoded, _ := c.send(method, path, key, body)
	if got != status || decoded["code"] != code {
		c.t.Fatalf("%s %s = %d %v, want %d %s", method, path, got, decoded, status, code)
	}
}

func (c *client) projects() []any {
	c.t.Helper()
	return c.want(http.MethodGet, "/v1/projects", "", http.StatusOK, "")["items"].([]any)
}

func (c *client) tenants() []any {
	c.t.Helper()
	return c.want(http.MethodGet, "/v1/tenants", "", http.StatusOK, "")["items"].([]any)
}

func (c *client) session() (tenantID, tenantType, role string) {
	c.t.Helper()
	s := c.want(http.MethodGet, "/v1/session", "", http.StatusOK, "")
	tn := s["tenant"].(map[string]any)
	return tn["id"].(string), tn["type"].(string), s["role"].(string)
}

// The acceptance criteria of P1-005B over HTTP against a real database:
// another tenant's resource is 404, a change the role does not allow is 403,
// the same Idempotency-Key with another body is 409, and a session moves to
// a tenant only with a membership there. It is also AT-001 at the API:
// enabling an organization exposes nothing of the personal tenant.
func TestTenantsAndProjectsOverHTTP(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(controlplane.NewRouter(controlplane.Options{
		Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Policy: authz.RolePolicy{},
	}))
	defer server.Close()

	// Nothing answers without a session.
	anonymous := newClient(t, server.URL)
	for _, req := range [][2]string{
		{http.MethodGet, "/v1/tenants"}, {http.MethodPost, "/v1/tenants"}, {http.MethodGet, "/v1/projects"},
		{http.MethodPost, "/v1/projects"}, {http.MethodGet, "/v1/projects/0190a1b2-0000-7000-8000-000000000001"},
		{http.MethodPut, "/v1/session/tenant/0190a1b2-0000-7000-8000-000000000001"},
	} {
		anonymous.want(req[0], req[1], "", http.StatusUnauthorized, "unauthenticated")
	}

	// Alice is the first identity. She starts in her personal tenant.
	code, _, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	alice := newClient(t, server.URL)
	setup := alice.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"`+code+`","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	personalID := setup["tenant"].(map[string]any)["id"].(string)
	aliceUser, ok := parseUUID(setup["user"].(map[string]any)["id"].(string))
	if !ok {
		t.Fatal("the session carries no user id")
	}
	if list := alice.tenants(); len(list) != 1 || list[0].(map[string]any)["type"] != "personal" || list[0].(map[string]any)["role"] != "owner" {
		t.Fatalf("alice's tenants: %v", list)
	}
	if list := alice.projects(); len(list) != 0 {
		t.Fatalf("a new tenant has projects: %v", list)
	}

	// --- Idempotency-Key ---------------------------------------------------
	const diaryBody = `{"name":"diary","classification":"RESTRICTED"}`
	alice.refused(http.MethodPost, "/v1/projects", "", diaryBody, http.StatusBadRequest, "invalid_request")
	alice.refused(http.MethodPost, "/v1/projects", "short", diaryBody, http.StatusBadRequest, "invalid_request")
	diary, header := alice.create("/v1/projects", "key-diary-000000001", diaryBody)
	if diary["name"] != "diary" || diary["classification"] != "RESTRICTED" || diary["version"] != float64(1) || header.Get("Idempotency-Replayed") != "" {
		t.Fatalf("unexpected project: %v (replayed %q)", diary, header.Get("Idempotency-Replayed"))
	}
	diaryID := diary["id"].(string)
	again, header := alice.create("/v1/projects", "key-diary-000000001", diaryBody)
	if again["id"] != diaryID || again["createdAt"] != diary["createdAt"] || header.Get("Idempotency-Replayed") != "true" {
		t.Fatalf("the repeated request was not replayed: %v (replayed %q)", again, header.Get("Idempotency-Replayed"))
	}
	alice.refused(http.MethodPost, "/v1/projects", "key-diary-000000001", `{"name":"something else"}`, http.StatusConflict, "idempotency_key_reused")
	// The same content in other bytes is another body.
	alice.refused(http.MethodPost, "/v1/projects", "key-diary-000000001", `{"classification":"RESTRICTED","name":"diary"}`, http.StatusConflict, "idempotency_key_reused")
	alice.refused(http.MethodPost, "/v1/projects", "key-diary-000000002", diaryBody, http.StatusConflict, "conflict")
	alice.refused(http.MethodPost, "/v1/projects", "key-diary-000000003", `{"name":"x","tenantId":"`+personalID+`"}`, http.StatusBadRequest, "invalid_request")
	if list := alice.projects(); len(list) != 1 {
		t.Fatalf("alice has %d projects after the replays and conflicts, want 1", len(list))
	}
	if got := alice.want(http.MethodGet, "/v1/projects/"+diaryID, "", http.StatusOK, ""); got["name"] != "diary" {
		t.Fatalf("GET project: %v", got)
	}

	// --- An organization: AT-001 -------------------------------------------
	org, _ := alice.create("/v1/tenants", "key-org-00000000001", `{"name":"Acme"}`)
	orgID := org["id"].(string)
	if org["type"] != "organization" || org["role"] != "owner" || orgID == personalID {
		t.Fatalf("unexpected organization: %v", org)
	}
	if replay, header := alice.create("/v1/tenants", "key-org-00000000001", `{"name":"Acme"}`); replay["id"] != orgID || header.Get("Idempotency-Replayed") != "true" {
		t.Fatalf("the organization was created twice: %v", replay)
	}
	if list := alice.tenants(); len(list) != 2 || list[0].(map[string]any)["id"] != personalID || list[1].(map[string]any)["id"] != orgID {
		t.Fatalf("alice's tenants: %v", list)
	}
	// Creating it did not move the session.
	if id, kind, _ := alice.session(); id != personalID || kind != "personal" {
		t.Fatalf("the session moved to %s (%s) without a switch", id, kind)
	}

	var oldCookies []*http.Cookie
	for _, c := range alice.http.Jar.Cookies(mustURL(t, server.URL)) {
		oldCookies = append(oldCookies, &http.Cookie{Name: c.Name, Value: c.Value})
	}
	switched := alice.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusOK, "")
	if switched["tenant"].(map[string]any)["id"] != orgID || switched["role"] != "owner" {
		t.Fatalf("unexpected session after the switch: %v", switched)
	}
	if id, kind, _ := alice.session(); id != orgID || kind != "organization" {
		t.Fatalf("the session is in %s (%s) after the switch", id, kind)
	}
	// The cookie from before the switch is dead.
	stale := newClient(t, server.URL)
	stale.http.Jar.SetCookies(mustURL(t, server.URL), oldCookies)
	stale.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")

	// Nothing personal is visible from the organization.
	if list := alice.projects(); len(list) != 0 {
		t.Fatalf("personal projects are listed in the organization: %v", list)
	}
	alice.want(http.MethodGet, "/v1/projects/"+diaryID, "", http.StatusNotFound, "not_found")
	// The key used in the personal tenant is free here, and the name too.
	roadmap, header := alice.create("/v1/projects", "key-diary-000000001", `{"name":"diary"}`)
	roadmapID := roadmap["id"].(string)
	if roadmapID == diaryID || roadmap["classification"] != "INTERNAL" || header.Get("Idempotency-Replayed") != "" {
		t.Fatalf("unexpected organization project: %v", roadmap)
	}

	// A switch needs a membership; a refused one changes nothing.
	for _, target := range []string{"0190a1b2-0000-7000-8000-000000000001", "not-a-uuid", "00000000-0000-0000-0000-000000000000"} {
		alice.want(http.MethodPut, "/v1/session/tenant/"+target, "", http.StatusNotFound, "not_found")
	}
	if id, _, _ := alice.session(); id != orgID {
		t.Fatalf("a refused switch moved the session to %s", id)
	}

	// --- Bob: another person, at first in no tenant of alice's ----------------
	bobScope := testdb.AddLocalUser(t, db, "bob", "Bob Lee", aliceUser)
	bob := newClient(t, server.URL)
	bob.want(http.MethodPost, "/v1/auth/login", `{"loginName":"bob","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	if list := bob.tenants(); len(list) != 1 || list[0].(map[string]any)["id"] == personalID || list[0].(map[string]any)["id"] == orgID {
		t.Fatalf("bob's tenants: %v", list)
	}
	if list := bob.projects(); len(list) != 0 {
		t.Fatalf("bob sees projects: %v", list)
	}
	for _, id := range []string{diaryID, roadmapID} {
		bob.want(http.MethodGet, "/v1/projects/"+id, "", http.StatusNotFound, "not_found")
	}
	for _, id := range []string{personalID, orgID} {
		bob.want(http.MethodPut, "/v1/session/tenant/"+id, "", http.StatusNotFound, "not_found")
	}
	// Bob may write in his own tenant, where he is the owner. Alice's key is his to use.
	bobs, _ := bob.create("/v1/projects", "key-diary-000000001", `{"name":"diary"}`)
	alice.want(http.MethodGet, "/v1/projects/"+bobs["id"].(string), "", http.StatusNotFound, "not_found")

	// --- Bob joins the organization as a member -----------------------------
	orgTenant, _ := parseUUID(orgID)
	aliceOrg := tenant.Scope{TenantID: orgTenant, UserID: aliceUser}
	if err := tenant.AddMember(ctx, db.App, aliceOrg, bobScope.UserID, authz.Member); err != nil {
		t.Fatal(err)
	}
	if list := bob.tenants(); len(list) != 2 || list[1].(map[string]any)["id"] != orgID || list[1].(map[string]any)["role"] != "member" {
		t.Fatalf("bob's tenants after joining: %v", list)
	}
	bob.want(http.MethodPut, "/v1/session/tenant/"+personalID, "", http.StatusNotFound, "not_found")
	bob.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusOK, "")
	if id, _, role := bob.session(); id != orgID || role != "member" {
		t.Fatalf("bob's session: tenant %s, role %s", id, role)
	}
	// A member reads the organization's projects ...
	if list := bob.projects(); len(list) != 1 || list[0].(map[string]any)["id"] != roadmapID {
		t.Fatalf("the organization's projects seen by a member: %v", list)
	}
	bob.want(http.MethodGet, "/v1/projects/"+roadmapID, "", http.StatusOK, "")
	// ... still nothing of alice's personal tenant ...
	bob.want(http.MethodGet, "/v1/projects/"+diaryID, "", http.StatusNotFound, "not_found")
	// ... and may not create one.
	bob.refused(http.MethodPost, "/v1/projects", "key-bob-00000000001", `{"name":"by a member"}`, http.StatusForbidden, "forbidden")
	if list := alice.projects(); len(list) != 1 {
		t.Fatalf("the refused creation left a project: %v", list)
	}

	// The role is read on every request: as an admin the same session may create.
	if err := tenant.ChangeRole(ctx, db.App, aliceOrg, authz.RolePolicy{}, bobScope.UserID, authz.Admin); err != nil {
		t.Fatal(err)
	}
	if created, header := bob.create("/v1/projects", "key-bob-00000000001", `{"name":"by a member"}`); created["name"] != "by a member" || header.Get("Idempotency-Replayed") != "" {
		t.Fatalf("an admin's creation: %v", created)
	}
	if list := alice.projects(); len(list) != 2 {
		t.Fatalf("alice sees %d organization projects, want 2", len(list))
	}

	// Removed from the organization, the session there ends at once.
	if err := tenant.RemoveMember(ctx, db.App, aliceOrg, authz.RolePolicy{}, bobScope.UserID); err != nil {
		t.Fatal(err)
	}
	bob.want(http.MethodGet, "/v1/projects", "", http.StatusUnauthorized, "unauthenticated")
	bob.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")
	bob.want(http.MethodPost, "/v1/auth/login", `{"loginName":"bob","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	bob.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusNotFound, "not_found")
	bob.want(http.MethodGet, "/v1/projects/"+roadmapID, "", http.StatusNotFound, "not_found")

	// Back in the personal tenant alice finds her data, and only hers.
	alice.want(http.MethodPut, "/v1/session/tenant/"+personalID, "", http.StatusOK, "")
	if list := alice.projects(); len(list) != 1 || list[0].(map[string]any)["id"] != diaryID {
		t.Fatalf("alice's personal projects after coming back: %v", list)
	}
	alice.want(http.MethodGet, "/v1/projects/"+roadmapID, "", http.StatusNotFound, "not_found")
}

// parseUUID parses the canonical form the API returns.
func parseUUID(s string) (tenant.ID, bool) {
	var id tenant.ID
	hex := strings.ReplaceAll(s, "-", "")
	if len(s) != 36 || len(hex) != 32 {
		return id, false
	}
	for i := 0; i < 16; i++ {
		var b byte
		for _, c := range hex[2*i : 2*i+2] {
			switch {
			case c >= '0' && c <= '9':
				b = b<<4 | byte(c-'0')
			case c >= 'a' && c <= 'f':
				b = b<<4 | byte(c-'a'+10)
			default:
				return tenant.ID{}, false
			}
		}
		id[i] = b
	}
	return id, true
}
