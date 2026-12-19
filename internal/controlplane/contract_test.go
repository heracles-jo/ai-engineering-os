package controlplane

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// These tests tie the server to api/openapi/openapi.yaml: what it sends must
// validate against the contract's schemas, and the set of operations it
// answers must be the set the contract marks as implemented.

const contractPath = "../../api/openapi/openapi.yaml" // JSON syntax

func loadContract(t *testing.T) (map[string]any, *jsonschema.Compiler) {
	t.Helper()
	raw, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("openapi.json", doc); err != nil {
		t.Fatal(err)
	}
	return doc, compiler
}

func validate(t *testing.T, compiler *jsonschema.Compiler, schema string, body []byte) error {
	t.Helper()
	compiled, err := compiler.Compile("openapi.json#/components/schemas/" + schema)
	if err != nil {
		t.Fatalf("compile %s: %v", schema, err)
	}
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("body is not JSON: %s", body)
	}
	return compiled.Validate(value)
}

func TestResponsesMatchTheContract(t *testing.T) {
	_, compiler := loadContract(t)
	fake := newFakeIdentity()
	tenants := newFakeTenants()
	router := NewRouter(Options{Identity: fake, Tenants: tenants, Policy: authz.RolePolicy{}})
	setup := `{"code":"` + testCode + `","loginName":"alice","displayName":"Alice Kim","passphrase":"` + testPassphrase + `"}`
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	// The requests the tests send are themselves valid by the contract.
	for schema, body := range map[string]string{
		"LocalSetup": setup, "LocalLogin": loginBody, "TenantCreate": tenantBody, "ProjectCreate": projectBody,
	} {
		if err := validate(t, compiler, schema, []byte(body)); err != nil {
			t.Fatalf("test request does not match %s: %v", schema, err)
		}
	}
	// The validator does reject what the contract forbids.
	if err := validate(t, compiler, "LocalLogin", []byte(`{"loginName":"alice","passphrase":"x","tenantId":"1"}`)); err == nil {
		t.Fatal("the contract accepts an unknown request field")
	}

	// In order: the session read needs the session the sign-in opened.
	for _, req := range []request{
		{method: http.MethodPost, path: "/v1/auth/setup", body: setup},
		{method: http.MethodPost, path: "/v1/auth/login", body: loginBody},
		{method: http.MethodGet, path: "/v1/session", cookie: cookie},
	} {
		rec := do(router, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d (%s)", req.path, rec.Code, rec.Body)
		}
		if err := validate(t, compiler, "Session", rec.Body.Bytes()); err != nil {
			t.Errorf("%s: response does not match Session: %v\n%s", req.path, err, rec.Body)
		}
	}

	// Tenants and projects, with the session the sign-in opened. The switch
	// comes last: it replaces the session.
	key := map[string]string{"Idempotency-Key": testKey}
	for _, tt := range []struct {
		req    request
		status int
		schema string
	}{
		{request{method: http.MethodGet, path: "/v1/tenants", cookie: cookie}, http.StatusOK, "TenantList"},
		{request{method: http.MethodPost, path: "/v1/tenants", cookie: cookie, body: tenantBody, header: key}, http.StatusCreated, "Tenant"},
		{request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: key}, http.StatusCreated, "Project"},
		{request{method: http.MethodGet, path: "/v1/projects?limit=1", cookie: cookie}, http.StatusOK, "ProjectList"},
		{request{method: http.MethodGet, path: "/v1/projects/" + testProjectID, cookie: cookie}, http.StatusOK, "Project"},
		{request{method: http.MethodPut, path: "/v1/session/tenant/" + testOrgID, cookie: cookie}, http.StatusOK, "Session"},
	} {
		rec := do(router, tt.req)
		if rec.Code != tt.status {
			t.Fatalf("%s %s: status = %d, want %d (%s)", tt.req.method, tt.req.path, rec.Code, tt.status, rec.Body)
		}
		if err := validate(t, compiler, tt.schema, rec.Body.Bytes()); err != nil {
			t.Errorf("%s %s: response does not match %s: %v\n%s", tt.req.method, tt.req.path, tt.schema, err, rec.Body)
		}
	}
	// The page above was cut short, so it carries the optional nextCursor.
	fake.sessions[testToken] = fake.principal()
	for name, failure := range map[string]error{
		"403": authz.ErrForbidden, "404": tenant.ErrNotFound, "409 name": tenant.ErrNameTaken, "409 key": tenant.ErrKeyReused,
		"400": &tenant.InputError{Field: "name", Reason: "must be 1 to 200 characters"},
	} {
		tenants.failWith = failure
		rec := do(router, request{method: http.MethodPost, path: "/v1/projects", cookie: cookie, body: projectBody, header: key})
		if err := validate(t, compiler, "Error", rec.Body.Bytes()); err != nil {
			t.Errorf("%s: response does not match Error: %v\n%s", name, err, rec.Body)
		}
	}

	failures := map[string]error{
		"401": identity.ErrInvalidCredentials,
		"400": &identity.InputError{Field: "passphrase", Reason: "must be 12 to 256 characters"},
		"503": errors.New("database down"),
	}
	for name, failure := range failures {
		fake.failWith = failure
		rec := do(router, request{method: http.MethodPost, path: "/v1/auth/login", body: loginBody})
		if err := validate(t, compiler, "Error", rec.Body.Bytes()); err != nil {
			t.Errorf("%s: response does not match Error: %v\n%s", name, err, rec.Body)
		}
	}
	for name, req := range map[string]request{
		"no session":   {method: http.MethodGet, path: "/v1/session"},
		"not found":    {method: http.MethodGet, path: "/v1/tasks", cookie: cookie},
		"cross origin": {method: http.MethodPost, path: "/v1/auth/login", body: loginBody, header: map[string]string{"Sec-Fetch-Site": "cross-site"}},
		"bad body":     {method: http.MethodPost, path: "/v1/auth/login", body: "{"},
	} {
		rec := do(router, req)
		if err := validate(t, compiler, "Error", rec.Body.Bytes()); err != nil {
			t.Errorf("%s: response does not match Error: %v\n%s", name, err, rec.Body)
		}
	}
}

// The contract lists the tags of the operations a server implements in
// x-implemented-tags. An operation with one of them must answer, and every
// other one must be absent (404 with a session), so the contract cannot
// claim more than the server does, and the server cannot do more than the
// contract says.
func TestRoutesMatchTheContract(t *testing.T) {
	doc, _ := loadContract(t)
	implementedTags := map[string]bool{}
	for _, tag := range doc["x-implemented-tags"].([]any) {
		implementedTags[tag.(string)] = true
	}
	if len(implementedTags) != 3 || !implementedTags["auth"] || !implementedTags["tenants"] || !implementedTags["projects"] {
		t.Fatalf("x-implemented-tags = %v; this server implements auth, tenants and projects", doc["x-implemented-tags"])
	}
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Policy: authz.RolePolicy{}})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	implemented, drafts := 0, 0
	for path, item := range doc["paths"].(map[string]any) {
		for method, spec := range item.(map[string]any) {
			op := spec.(map[string]any)
			implementedOp := false
			for _, tag := range op["tags"].([]any) {
				name, _ := tag.(string)
				implementedOp = implementedOp || implementedTags[name]
			}
			req := request{method: strings.ToUpper(method), path: strings.ReplaceAll(path, "{id}", "0190a1b2-0000-7000-8000-000000000000"), cookie: cookie}
			if req.method != http.MethodGet {
				req.body = `{}`
			}
			fake.sessions[testToken] = fake.principal() // signOut ends it
			rec := do(router, req)
			absent := rec.Code == http.StatusNotFound || rec.Code == http.StatusMethodNotAllowed
			switch {
			case implementedOp && absent:
				t.Errorf("%s %s (%v) is in the contract as implemented but the server answers %d", req.method, path, op["operationId"], rec.Code)
			case !implementedOp && !absent:
				t.Errorf("%s %s (%v) is a draft in the contract but the server answers %d", req.method, path, op["operationId"], rec.Code)
			}
			if implementedOp {
				implemented++
			} else {
				drafts++
			}
		}
	}
	if implemented != 10 || drafts == 0 {
		t.Fatalf("checked %d implemented and %d draft operations; want 10 implemented and some drafts", implemented, drafts)
	}
}
