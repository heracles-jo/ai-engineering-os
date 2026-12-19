package controlplane

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	testKey       = "key-0123456789abcdef"
	tenantBody    = `{"name":"Acme"}`
	projectBody   = `{"name":"website","classification":"CONFIDENTIAL"}`
	testProjectID = "0190a1b2-0000-7000-8000-00000000000a"
	testOrgID     = "0190a1b2-0000-7000-8000-00000000000b"
)

// fakeTenants stands in for the database-backed tenant service and records
// what the handlers passed to it.
type fakeTenants struct {
	failWith  error
	replayed  bool
	next      tenant.ID
	calls     []string
	scopes    []tenant.Scope
	userID    tenant.ID
	mutation  tenant.Mutation
	name      string
	class     string
	after     tenant.ID
	limit     int
	projectID tenant.ID
}

func newFakeTenants() *fakeTenants { return &fakeTenants{next: tenant.ID{9}} }

func (f *fakeTenants) project() tenant.Project {
	at := time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	return tenant.Project{ID: mustID(testProjectID), Name: "website", Classification: "CONFIDENTIAL", Version: 1, CreatedAt: at, UpdatedAt: at}
}

func (f *fakeTenants) ListTenants(_ context.Context, userID tenant.ID) ([]tenant.Membership, error) {
	f.calls, f.userID = append(f.calls, "listTenants"), userID
	return []tenant.Membership{
		{TenantID: tenant.ID{2}, Name: "Alice Kim", Type: "personal", Role: "owner"},
		{TenantID: mustID(testOrgID), Name: "Acme", Type: "organization", Role: "admin"},
	}, f.failWith
}

func (f *fakeTenants) CreateOrganization(_ context.Context, s tenant.Scope, m tenant.Mutation, name string) (tenant.Membership, bool, error) {
	f.calls, f.scopes, f.mutation, f.name = append(f.calls, "createOrganization"), append(f.scopes, s), m, name
	return tenant.Membership{TenantID: mustID(testOrgID), Name: name, Type: "organization", Role: "owner"}, f.replayed, f.failWith
}

func (f *fakeTenants) ListProjects(_ context.Context, s tenant.Scope, after tenant.ID, limit int) ([]tenant.Project, tenant.ID, error) {
	f.calls, f.scopes, f.after, f.limit = append(f.calls, "listProjects"), append(f.scopes, s), after, limit
	return []tenant.Project{f.project()}, f.next, f.failWith
}

func (f *fakeTenants) GetProject(_ context.Context, s tenant.Scope, id tenant.ID) (tenant.Project, error) {
	f.calls, f.scopes, f.projectID = append(f.calls, "getProject"), append(f.scopes, s), id
	return f.project(), f.failWith
}

func (f *fakeTenants) CreateProject(_ context.Context, s tenant.Scope, m tenant.Mutation, name, classification string) (tenant.Project, bool, error) {
	f.calls, f.scopes, f.mutation = append(f.calls, "createProject"), append(f.scopes, s), m
	f.name, f.class = name, classification
	return f.project(), f.replayed, f.failWith
}

func mustID(s string) tenant.ID {
	id, ok := parseID(s)
	if !ok {
		panic("bad test id " + s)
	}
	return id
}

// setup returns a router with a session whose role is role.
func tenantRouter(role string, policy authz.Policy) (http.Handler, *fakeIdentity, *fakeTenants, *http.Cookie) {
	ids, tenants := newFakeIdentity(), newFakeTenants()
	p := ids.principal()
	p.Role = role
	ids.sessions[testToken] = p
	router := NewRouter(Options{Identity: ids, Tenants: tenants, Policy: policy})
	return router, ids, tenants, &http.Cookie{Name: loopbackCookieName, Value: testToken}
}

var withKey = map[string]string{"Idempotency-Key": testKey}

// The role table is applied before the service is reached: a member reads
// and cannot change, and the refusal is 403, not 404.
func TestRolesGateProjectMutations(t *testing.T) {
	for _, tt := range []struct {
		role      string
		mayCreate bool
	}{{"owner", true}, {"admin", true}, {"member", false}, {"", false}, {"OWNER", false}} {
		router, _, tenants, cookie := tenantRouter(tt.role, authz.RolePolicy{})
		rec := do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: withKey})
		if tt.mayCreate {
			if rec.Code != http.StatusCreated || len(tenants.calls) != 1 {
				t.Errorf("role %q: create = %d, calls %v; want 201", tt.role, rec.Code, tenants.calls)
			}
			continue
		}
		wantError(t, rec, http.StatusForbidden, "forbidden")
		if len(tenants.calls) != 0 {
			t.Errorf("role %q: the service was called for a forbidden create: %v", tt.role, tenants.calls)
		}
	}

	// Reading is open to every role, and to no unknown one.
	for role, want := range map[string]int{"owner": 200, "admin": 200, "member": 200, "": 403, "guest": 403} {
		router, _, _, cookie := tenantRouter(role, authz.RolePolicy{})
		for _, path := range []string{"/v1/projects", "/v1/projects/" + testProjectID} {
			if rec := do(router, request{method: http.MethodGet, path: path, cookie: cookie}); rec.Code != want {
				t.Errorf("role %q: GET %s = %d, want %d", role, path, rec.Code, want)
			}
		}
	}

	// Without a policy nothing role-checked is allowed, even for an owner.
	router, _, tenants, cookie := tenantRouter("owner", nil)
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/projects", cookie: cookie},
		{method: http.MethodGet, path: "/v1/projects/" + testProjectID, cookie: cookie},
		{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: withKey},
	} {
		wantError(t, do(router, req), http.StatusForbidden, "forbidden")
	}
	if len(tenants.calls) != 0 {
		t.Fatalf("the service was called without a policy: %v", tenants.calls)
	}
}

// The tenant and the actor come from the session. Nothing the client sends
// can name another one.
func TestScopeComesFromTheSession(t *testing.T) {
	router, ids, tenants, cookie := tenantRouter("owner", authz.RolePolicy{})
	want := ids.principal().Scope()
	forged := map[string]string{
		"Idempotency-Key": testKey, "X-Tenant-Id": testOrgID, "X-User-Id": testOrgID, "Tenant": testOrgID,
	}
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/projects?tenantId=" + testOrgID + "&tenant_id=" + testOrgID, header: forged},
		{method: http.MethodGet, path: "/v1/projects/" + testProjectID + "?tenantId=" + testOrgID, header: forged},
		{method: http.MethodPost, path: "/v1/projects?tenantId=" + testOrgID, body: projectBody, header: forged},
		{method: http.MethodPost, path: "/v1/tenants?userId=" + testOrgID, body: tenantBody, header: forged},
	} {
		req.cookie = cookie
		if rec := do(router, req); rec.Code >= 300 {
			t.Fatalf("%s %s = %d (%s)", req.method, req.path, rec.Code, rec.Body)
		}
	}
	if len(tenants.scopes) != 4 {
		t.Fatalf("recorded %d scopes, want 4", len(tenants.scopes))
	}
	for i, got := range tenants.scopes {
		if got != want {
			t.Errorf("call %d (%s): scope %x/%x, want the session's", i, tenants.calls[i], got.TenantID, got.UserID)
		}
	}
	do(router, request{method: http.MethodGet, path: "/v1/tenants?userId=" + testOrgID, cookie: cookie, header: forged})
	if tenants.userID != want.UserID {
		t.Errorf("ListTenants was asked for user %x, want the session's", tenants.userID)
	}

	// A body cannot carry a tenant or an owner either: unknown fields are refused.
	before := len(tenants.calls)
	for _, body := range []string{
		`{"name":"x","tenantId":"` + testOrgID + `"}`, `{"name":"x","ownerId":"` + testOrgID + `"}`, `{"name":"x","role":"owner"}`,
	} {
		for _, path := range []string{"/v1/projects", "/v1/tenants"} {
			rec := do(router, request{method: http.MethodPost, path: path, cookie: cookie, body: body, header: withKey})
			wantError(t, rec, http.StatusBadRequest, "invalid_request")
		}
	}
	if len(tenants.calls) != before {
		t.Fatal("a request with an unknown field reached the service")
	}
}

func TestCreateProjectPassesTheMutation(t *testing.T) {
	router, _, tenants, cookie := tenantRouter("admin", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: withKey})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	want := tenant.Mutation{Key: testKey, Method: "POST", Path: "/v1/projects", BodyHash: sha256.Sum256([]byte(projectBody))}
	if tenants.mutation != want || tenants.name != "website" || tenants.class != "CONFIDENTIAL" {
		t.Fatalf("CreateProject got %+v, %q, %q", tenants.mutation, tenants.name, tenants.class)
	}
	var body projectView
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ID != testProjectID || body.Name != "website" || body.Version != 1 || body.CreatedAt.IsZero() {
		t.Fatalf("unexpected body: %+v", body)
	}
	if rec.Header().Get(replayedHeader) != "" {
		t.Fatal("a first response is marked as replayed")
	}

	// A different body gives a different digest under the same key.
	do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: `{"name":"other"}`, header: withKey})
	if tenants.mutation.BodyHash == want.BodyHash || tenants.mutation.Key != testKey || tenants.class != "" {
		t.Fatalf("second call got %+v, class %q", tenants.mutation, tenants.class)
	}

	// The key is passed as sent; a missing one is for the service to refuse.
	do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody})
	if tenants.mutation.Key != "" {
		t.Fatalf("a request without a key reached the service with key %q", tenants.mutation.Key)
	}

	tenants.replayed = true
	rec = do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: withKey})
	if rec.Code != http.StatusCreated || rec.Header().Get(replayedHeader) != "true" {
		t.Fatalf("replay: status %d, header %q", rec.Code, rec.Header().Get(replayedHeader))
	}
}

func TestCreateOrganization(t *testing.T) {
	// Every role may create an organization of their own.
	for _, role := range []string{"owner", "admin", "member"} {
		router, ids, tenants, cookie := tenantRouter(role, authz.RolePolicy{})
		rec := do(router, request{method: http.MethodPost, path: "/v1/tenants", cookie: cookie, body: tenantBody, header: withKey})
		if rec.Code != http.StatusCreated {
			t.Fatalf("role %s: status = %d (%s)", role, rec.Code, rec.Body)
		}
		want := tenant.Mutation{Key: testKey, Method: "POST", Path: "/v1/tenants", BodyHash: sha256.Sum256([]byte(tenantBody))}
		if tenants.mutation != want || tenants.name != "Acme" {
			t.Fatalf("CreateOrganization got %+v, %q", tenants.mutation, tenants.name)
		}
		var body tenantView
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.ID != testOrgID || body.Type != "organization" || body.Role != "owner" {
			t.Fatalf("unexpected body: %+v", body)
		}
		// Creating does not move the session.
		if len(rec.Result().Cookies()) != 0 || len(ids.calls) != 0 {
			t.Fatalf("creating an organization touched the session: cookies %v, calls %v", rec.Result().Cookies(), ids.calls)
		}
	}
}

func TestListTenants(t *testing.T) {
	router, _, _, cookie := tenantRouter("member", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodGet, path: "/v1/tenants", cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var body tenantList
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 2 || body.Items[0].Type != "personal" || body.Items[1].ID != testOrgID || body.Items[1].Role != "admin" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestProjectPaging(t *testing.T) {
	router, _, tenants, cookie := tenantRouter("member", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodGet, path: "/v1/projects", cookie: cookie})
	if rec.Code != http.StatusOK || tenants.limit != defaultPageSize || tenants.after != (tenant.ID{}) {
		t.Fatalf("first page: status %d, limit %d, after %x", rec.Code, tenants.limit, tenants.after)
	}
	var page projectList
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.NextCursor == "" {
		t.Fatalf("unexpected page: %+v", page)
	}

	// The cursor of one page is the start of the next.
	rec = do(router, request{method: http.MethodGet, path: "/v1/projects?limit=7&cursor=" + page.NextCursor, cookie: cookie})
	if rec.Code != http.StatusOK || tenants.limit != 7 || tenants.after != tenants.next {
		t.Fatalf("second page: status %d, limit %d, after %x", rec.Code, tenants.limit, tenants.after)
	}

	// The last page has no cursor field at all.
	tenants.next = tenant.ID{}
	rec = do(router, request{method: http.MethodGet, path: "/v1/projects", cookie: cookie})
	if strings.Contains(rec.Body.String(), "nextCursor") {
		t.Fatalf("the last page carries a cursor: %s", rec.Body)
	}

	calls := len(tenants.calls)
	for _, query := range []string{
		"limit=0", "limit=101", "limit=-1", "limit=abc", "limit=1e2", "limit=1.5",
		"cursor=***", "cursor=AAAA", "cursor=" + strings.Repeat("A", 400), "cursor=" + testProjectID,
	} {
		rec := do(router, request{method: http.MethodGet, path: "/v1/projects?" + query, cookie: cookie})
		wantError(t, rec, http.StatusBadRequest, "invalid_request")
	}
	if len(tenants.calls) != calls {
		t.Fatal("an invalid page request reached the service")
	}
}

func TestGetProject(t *testing.T) {
	router, _, tenants, cookie := tenantRouter("member", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodGet, path: "/v1/projects/" + testProjectID, cookie: cookie})
	if rec.Code != http.StatusOK || tenants.projectID != mustID(testProjectID) {
		t.Fatalf("status %d, id %x", rec.Code, tenants.projectID)
	}

	// An id that cannot exist is answered like one that does not, without
	// a lookup and without saying why.
	calls := len(tenants.calls)
	for _, id := range []string{"1", "not-a-uuid", "0190a1b2000070008000000000000000000a", "0190a1b2-0000-7000-8000-00000000000g",
		"00000000-0000-0000-0000-000000000000", "0190a1b2-0000-7000-8000-00000000000a%27--", "..%2Ftenants"} {
		rec := do(router, request{method: http.MethodGet, path: "/v1/projects/" + id, cookie: cookie})
		wantError(t, rec, http.StatusNotFound, "not_found")
	}
	if len(tenants.calls) != calls {
		t.Fatal("a malformed id reached the service")
	}
}

func TestTenantErrorsMapToTheContract(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"another tenant's or missing resource", tenant.ErrNotFound, http.StatusNotFound, "not_found"},
		{"name in use", tenant.ErrNameTaken, http.StatusConflict, "conflict"},
		{"key reused with another body", tenant.ErrKeyReused, http.StatusConflict, "idempotency_key_reused"},
		{"bad input", &tenant.InputError{Field: "Idempotency-Key", Reason: "must be 16 to 128 characters"}, http.StatusBadRequest, "invalid_request"},
		{"forbidden by the service", authz.ErrForbidden, http.StatusForbidden, "forbidden"},
		{"database failure", errors.New("pq: connection to 10.0.0.5 refused, table projects"), http.StatusServiceUnavailable, "unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, _, tenants, cookie := tenantRouter("owner", authz.RolePolicy{})
			tenants.failWith = tt.err
			for _, req := range []request{
				{method: http.MethodPost, path: "/v1/projects", body: projectBody, header: withKey},
				{method: http.MethodPost, path: "/v1/tenants", body: tenantBody, header: withKey},
				{method: http.MethodGet, path: "/v1/projects"},
				{method: http.MethodGet, path: "/v1/projects/" + testProjectID},
				{method: http.MethodGet, path: "/v1/tenants"},
			} {
				req.cookie = cookie
				rec := do(router, req)
				body := wantError(t, rec, tt.status, tt.code)
				if strings.Contains(rec.Body.String(), "10.0.0.5") || strings.Contains(rec.Body.String(), "pq:") {
					t.Fatalf("the error leaks an internal detail: %s", rec.Body)
				}
				if body.Retryable != (tt.status == http.StatusServiceUnavailable) {
					t.Fatalf("retryable = %v for %d", body.Retryable, tt.status)
				}
			}
		})
	}
}

func TestSwitchTenant(t *testing.T) {
	router, ids, _, cookie := tenantRouter("owner", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodPut, path: "/v1/session/tenant/" + testOrgID, cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var body sessionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Tenant.ID != testOrgID || body.Tenant.Type != "organization" {
		t.Fatalf("unexpected session: %+v", body)
	}
	c := sessionCookie(t, rec, loopbackCookieName)
	if c.Value != switchedToken || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 {
		t.Fatalf("unexpected cookie after the switch: %+v", c)
	}
	if strings.Contains(rec.Body.String(), switchedToken) {
		t.Fatal("the response body contains the session token")
	}
	// The old cookie is dead, the new one works.
	wantError(t, do(router, request{method: http.MethodGet, path: "/v1/session", cookie: cookie}), http.StatusUnauthorized, "unauthenticated")
	if rec := do(router, request{method: http.MethodGet, path: "/v1/session", cookie: c}); rec.Code != http.StatusOK {
		t.Fatalf("the new cookie: %d", rec.Code)
	}

	// A tenant the caller is not a member of looks like one that does not
	// exist, and the session cookie is left alone.
	router, ids, _, cookie = tenantRouter("owner", authz.RolePolicy{})
	ids.failWith = identity.ErrTenantNotFound
	rec = do(router, request{method: http.MethodPut, path: "/v1/session/tenant/" + testOrgID, cookie: cookie})
	wantError(t, rec, http.StatusNotFound, "not_found")
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("a refused switch set a cookie: %v", rec.Result().Cookies())
	}
	ids.failWith = nil
	for _, id := range []string{"mine", "00000000-0000-0000-0000-000000000000", "0190a1b2-0000-7000-8000"} {
		before := len(ids.calls)
		rec := do(router, request{method: http.MethodPut, path: "/v1/session/tenant/" + id, cookie: cookie})
		wantError(t, rec, http.StatusNotFound, "not_found")
		if len(ids.calls) != before {
			t.Fatalf("a malformed tenant id reached the service: %v", ids.calls)
		}
	}

	// Like every mutation, it is refused from another site and without a session.
	rec = do(router, request{method: http.MethodPut, path: "/v1/session/tenant/" + testOrgID, cookie: cookie, header: map[string]string{"Sec-Fetch-Site": "cross-site"}})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site switch = %d, want 403", rec.Code)
	}
	wantError(t, do(router, request{method: http.MethodPut, path: "/v1/session/tenant/" + testOrgID}), http.StatusUnauthorized, "unauthenticated")
}

// Without a tenant service the paths do not exist, and no method other than
// the contract's is routed.
func TestTenantRoutesAreExact(t *testing.T) {
	ids := newFakeIdentity()
	ids.sessions[testToken] = ids.principal()
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}
	bare := NewRouter(Options{Identity: ids})
	for _, path := range []string{"/v1/tenants", "/v1/projects", "/v1/projects/" + testProjectID} {
		wantError(t, do(bare, request{method: http.MethodGet, path: path, cookie: cookie}), http.StatusNotFound, "not_found")
	}

	router, _, tenants, cookie := tenantRouter("owner", authz.RolePolicy{})
	for _, req := range []request{
		{method: http.MethodDelete, path: "/v1/projects/" + testProjectID},
		{method: http.MethodPut, path: "/v1/projects/" + testProjectID, body: projectBody},
		{method: http.MethodPatch, path: "/v1/projects/" + testProjectID, body: projectBody},
		{method: http.MethodDelete, path: "/v1/tenants"},
		{method: http.MethodGet, path: "/v1/tenants/" + testOrgID},
		{method: http.MethodGet, path: "/v1/tenants/" + testOrgID + "/members"},
		{method: http.MethodPost, path: "/v1/tenants/" + testOrgID + "/members", body: `{}`},
		{method: http.MethodGet, path: "/v1/session/tenant/" + testOrgID},
		{method: http.MethodPut, path: "/v1/session/tenant"},
	} {
		req.cookie = cookie
		rec := do(router, req)
		if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want it absent", req.method, req.path, rec.Code)
		}
	}
	if len(tenants.calls) != 0 {
		t.Fatalf("an unrouted request reached the service: %v", tenants.calls)
	}
}

func TestParseID(t *testing.T) {
	id, ok := parseID(testProjectID)
	if !ok || tenant.FormatID(id) != testProjectID {
		t.Fatalf("parseID(%q) = %x, %v", testProjectID, id, ok)
	}
	if upper, ok := parseID(strings.ToUpper(testProjectID)); !ok || upper != id {
		t.Fatal("an upper-case UUID is not accepted as the same id")
	}
	for _, bad := range []string{"", "0190a1b2", testProjectID + "0", testProjectID[:35], "0190a1b2_0000-7000-8000-00000000000a",
		"0190a1b2-0000-7000-8000-0000000000-a", "{" + testProjectID[1:35] + "}", "00000000-0000-0000-0000-000000000000"} {
		if _, ok := parseID(bad); ok {
			t.Errorf("parseID(%q) accepted", bad)
		}
	}
}
