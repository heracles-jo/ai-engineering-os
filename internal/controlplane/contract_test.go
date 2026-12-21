package controlplane

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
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
	workers := &fakeWorkers{next: tenant.ID{9}, session: true}
	config := &fakeConfig{next: tenant.ID{8}}
	router := NewRouter(Options{Identity: fake, Tenants: tenants, Workers: workers, Config: config, GatewayPin: testGatewayPin, Policy: authz.RolePolicy{}})
	setup := `{"code":"` + testCode + `","loginName":"alice","displayName":"Alice Kim","passphrase":"` + testPassphrase + `"}`
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	// The requests the tests send are themselves valid by the contract.
	for schema, body := range map[string]string{
		"LocalSetup": setup, "LocalLogin": loginBody, "TenantCreate": tenantBody, "ProjectCreate": projectBody,
		"WorkerEnrollmentCodeCreate": workerNameBody, "WorkerEnrollment": enrollBody,
		"ConfigPublish": publishBody, "ConfigPublish (first revision)": firstBody,
	} {
		schema, _, _ = strings.Cut(schema, " ")
		if err := validate(t, compiler, schema, []byte(body)); err != nil {
			t.Fatalf("test request does not match %s: %v", schema, err)
		}
	}
	// The validator does reject what the contract forbids.
	if err := validate(t, compiler, "LocalLogin", []byte(`{"loginName":"alice","passphrase":"x","tenantId":"1"}`)); err == nil {
		t.Fatal("the contract accepts an unknown request field")
	}
	// A Worker cannot say which tenant or member it belongs to.
	for _, extra := range []string{`"tenantId":"` + testOrgID + `"`, `"ownerUserId":"` + testOrgID + `"`, `"name":"mine"`} {
		if err := validate(t, compiler, "WorkerEnrollment", []byte(`{"code":"x","csr":"y",`+extra+`}`)); err == nil {
			t.Fatalf("the contract accepts %s in a Worker's enrollment request", extra)
		}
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
		{request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody}, http.StatusCreated, "WorkerEnrollmentCode"},
		{request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody}, http.StatusCreated, "WorkerCredential"},
		{request{method: http.MethodGet, path: "/v1/workers?limit=1", cookie: cookie}, http.StatusOK, "WorkerList"},
		{request{method: http.MethodPost, path: revokePath, cookie: cookie, header: key}, http.StatusOK, "Worker"},
		{request{method: http.MethodGet, path: "/v1/workers", cookie: cookie}, http.StatusOK, "WorkerList"},
		{request{method: http.MethodGet, path: "/v1/config/scopes", cookie: cookie}, http.StatusOK, "ConfigScopeList"},
		{request{method: http.MethodGet, path: "/v1/config/revisions/" + testRevisionID + "/files?scopeId=" + testScopeID, cookie: cookie}, http.StatusOK, "ConfigFileList"},
		{request{method: http.MethodPost, path: "/v1/config/revisions", cookie: cookie, body: publishBody, header: key}, http.StatusAccepted, "ConfigPublishResult"},
		{request{method: http.MethodPost, path: "/v1/config/revisions", cookie: cookie, body: firstBody, header: key}, http.StatusAccepted, "ConfigPublishResult"},
		// The draft's acknowledgement of a command still describes the answer.
		{request{method: http.MethodPost, path: "/v1/config/revisions", cookie: cookie, body: publishBody, header: key}, http.StatusAccepted, "CommandResult"},
		{request{method: http.MethodGet, path: "/v1/config/revisions?limit=1&scopeId=" + testScopeID, cookie: cookie}, http.StatusOK, "ConfigRevisionList"},
		{request{method: http.MethodGet, path: "/v1/config/revisions", cookie: cookie}, http.StatusOK, "ConfigRevisionList"},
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
	// The list of Workers carries what each says of the configuration,
	// applied and refused, and that too is as the contract has it.
	states := do(router, request{method: http.MethodGet, path: "/v1/workers", cookie: cookie})
	if !strings.Contains(states.Body.String(), `"reasonCode":"signature.invalid"`) || !strings.Contains(states.Body.String(), `"appliedSeq":2`) ||
		!strings.Contains(states.Body.String(), `"conflictCount":60`) || !strings.Contains(states.Body.String(), `"path":"claude/settings.json"`) {
		t.Fatalf("the list of Workers carries no configuration state: %s", states.Body)
	}
	if err := validate(t, compiler, "WorkerList", states.Body.Bytes()); err != nil {
		t.Errorf("a Worker with configuration states does not match WorkerList: %v\n%s", err, states.Body)
	}
	const counts = `,"pendingCount":0,"conflictCount":0,"unsyncedCount":0`
	sum := strings.Repeat("ab", 32)
	state := func(fields string) string {
		return `{"scopeId":"` + testScopeID + `","kind":"user",` + fields + `,"reportedAt":"2026-12-20T09:00:00Z"}`
	}
	conflict := func(path, mine string) string {
		return `{"path":"` + path + `","baseSha256":"","mineSha256":"` + mine + `","theirsSha256":""}`
	}
	for name, bad := range map[string]string{
		"a status the contract does not have": state(`"status":"pending","driftCount":0` + counts),
		"a reason that is not a code":         state(`"status":"failed","reasonCode":"open /home/alice/x: denied","driftCount":0` + counts),
		"no count of changed files":           state(`"status":"applied"` + counts),
		"no count of waiting changes":         state(`"status":"applied","driftCount":0,"conflictCount":0,"unsyncedCount":0`),
		"no count of conflicts":               state(`"status":"applied","driftCount":0,"pendingCount":0,"unsyncedCount":0`),
		"no count of files not sent":          state(`"status":"applied","driftCount":0,"pendingCount":0,"conflictCount":0`),
		"a conflict at a path of a PC":        state(`"status":"applied","driftCount":0` + counts + `,"conflicts":[` + conflict("/home/alice/x.md", sum) + `]`),
		"a conflict whose hash is content":    state(`"status":"applied","driftCount":0` + counts + `,"conflicts":[` + conflict("a.md", "the content itself") + `]`),
		"more conflicts than a state lists":   state(`"status":"applied","driftCount":0` + counts + `,"conflicts":[` + strings.Repeat(conflict("a.md", sum)+",", 50) + conflict("a.md", sum) + `]`),
	} {
		if err := validate(t, compiler, "WorkerConfigState", []byte(bad)); err == nil {
			t.Errorf("the contract accepts %s", name)
		}
	}
	// The same state with nothing wrong is one the contract has, so each
	// refusal above is of what the case names.
	good := state(`"status":"applied","driftCount":0` + counts + `,"conflicts":[` + conflict("a/b.md", sum) + `]`)
	if err := validate(t, compiler, "WorkerConfigState", []byte(good)); err != nil {
		t.Errorf("a state with a conflict does not match the contract: %v", err)
	}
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

	// An upload is not JSON, so it is sent apart from the table above.
	rec := upload(router, cookie, bundlePath, strings.NewReader("a bundle"), "application/octet-stream")
	if err := validate(t, compiler, "ConfigBundleReceipt", rec.Body.Bytes()); err != nil || rec.Code != http.StatusCreated {
		t.Errorf("upload: status %d; response against ConfigBundleReceipt: %v\n%s", rec.Code, err, rec.Body)
	}
	for name, failure := range map[string]error{
		"409": configrepo.ErrParentMismatch, "413": configrepo.ErrTooLarge, "422 commit": configrepo.ErrUnknownCommit,
		"422 rules": &configrepo.RejectedError{Violations: []configrepo.Violation{
			{Rule: "secret.github-pat", Path: "a.toml", Line: 2}, {Rule: "path.hidden", Path: ".env"}, {Rule: "manifest.missing"},
		}},
		"503": configrepo.ErrScanner,
	} {
		config.failWith = failure
		for _, rec := range []*httptest.ResponseRecorder{
			upload(router, cookie, bundlePath, strings.NewReader("a bundle"), "application/octet-stream"),
			do(router, request{method: http.MethodPost, path: "/v1/config/revisions", cookie: cookie, body: publishBody, header: key}),
		} {
			if err := validate(t, compiler, "Error", rec.Body.Bytes()); err != nil {
				t.Errorf("config %s: response does not match Error: %v\n%s", name, err, rec.Body)
			}
		}
	}
	// A violation with anything but a rule, a path and a line is not one.
	if err := validate(t, compiler, "ConfigViolation", []byte(`{"rule":"secret.x","path":"a","line":0}`)); err == nil {
		t.Fatal("the contract accepts line 0")
	}

	for status, failure := range map[int]error{
		http.StatusUnauthorized: enrollment.ErrInvalidCode, http.StatusConflict: enrollment.ErrKeyReused,
		http.StatusTooManyRequests: enrollment.ErrTooManyCodes,
		http.StatusBadRequest:      &tenant.InputError{Field: "csr", Reason: "must be one PEM certificate signing request"},
	} {
		workers.failWith = failure
		for _, req := range []request{
			{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody},
			{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody},
		} {
			rec := do(router, req)
			if err := validate(t, compiler, "Error", rec.Body.Bytes()); err != nil || rec.Code != status {
				t.Errorf("%s: status %d, want %d; response against Error: %v\n%s", req.path, rec.Code, status, err, rec.Body)
			}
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
	if len(implementedTags) != 6 || !implementedTags["auth"] || !implementedTags["tenants"] || !implementedTags["projects"] ||
		!implementedTags["workers"] || !implementedTags["config"] || !implementedTags["events"] {
		t.Fatalf("x-implemented-tags = %v; this server implements auth, tenants, projects, workers, config and events", doc["x-implemented-tags"])
	}
	fake := newFakeIdentity()
	stream := newFakeEvents(fake.principal().TenantID)
	// A stream does not end by itself: the one this test opens is closed
	// at once, after its first message.
	stream.Close()
	router := NewRouter(Options{
		Identity: fake, Tenants: newFakeTenants(), Workers: &fakeWorkers{}, Config: &fakeConfig{}, Events: stream, Policy: authz.RolePolicy{},
	})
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
	if implemented != 21 || drafts == 0 {
		t.Fatalf("checked %d implemented and %d draft operations; want 21 implemented and some drafts", implemented, drafts)
	}

	// The stream is of the contract's media type, and its events are
	// envelopes of the contract (internal/events tests the envelope).
	fake.sessions[testToken] = fake.principal()
	rec := do(router, request{method: http.MethodGet, path: "/v1/events", cookie: cookie})
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "text/event-stream; charset=utf-8" {
		t.Fatalf("GET /v1/events = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	declared := doc["paths"].(map[string]any)["/v1/events"].(map[string]any)["get"].(map[string]any)["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)
	if _, ok := declared["text/event-stream"]; !ok || len(declared) != 1 {
		t.Fatalf("the contract declares %v for the stream", declared)
	}
	// A server without an event service has no such route.
	bare := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Policy: authz.RolePolicy{}})
	if rec := do(bare, request{method: http.MethodGet, path: "/v1/events", cookie: cookie}); rec.Code != http.StatusNotFound {
		t.Fatalf("GET /v1/events without an event service = %d, want 404", rec.Code)
	}
}
