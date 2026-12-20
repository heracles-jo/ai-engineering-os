package controlplane

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	testWorkerID       = "0190a1b2-0000-7000-8000-00000000000c"
	testEnrollmentCode = "aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh"
	// Stand-ins: the handlers pass these through without reading them.
	testCSR         = "-----BEGIN CERTIFICATE REQUEST-----\nc2lnbmluZyByZXF1ZXN0\n-----END CERTIFICATE REQUEST-----\n"
	testCABundlePEM = "-----BEGIN CERTIFICATE-----\nY2E=\n-----END CERTIFICATE-----\n"
	workerNameBody  = `{"name":"laptop"}`
	enrollBody      = `{"code":"` + testEnrollmentCode + `","csr":"-----BEGIN CERTIFICATE REQUEST-----\nc2lnbmluZyByZXF1ZXN0\n-----END CERTIFICATE REQUEST-----\n"}`
	revokePath      = "/v1/workers/" + testWorkerID + "/revoke"
	fingerprintHex  = "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"
)

var (
	workerCreated = time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC)
	workerExpires = workerCreated.Add(enrollment.CertificateLifetime)
)

// fakeWorkers stands in for the database-backed enrollment service and
// records what the handlers passed to it.
type fakeWorkers struct {
	failWith error
	replayed bool
	revoked  bool
	// session makes the Worker one that holds a stream.
	session  bool
	next     tenant.ID
	calls    []string
	scopes   []tenant.Scope
	name     string
	code     string
	csr      string
	after    tenant.ID
	limit    int
	mutation tenant.Mutation
	workerID tenant.ID
}

func (f *fakeWorkers) worker() enrollment.Worker {
	expires := workerExpires
	w := enrollment.Worker{
		ID: mustID(testWorkerID), TenantID: tenant.ID{2}, OwnerUserID: tenant.ID{1}, Name: "laptop",
		Status: enrollment.StatusActive, CreatedAt: workerCreated, CertFingerprint: fingerprintHex, CertNotAfter: &expires,
	}
	if f.session {
		seen := workerCreated.Add(time.Minute).In(time.FixedZone("KST", 9*3600))
		w.Connected, w.LastSeenAt = true, &seen
		w.ProtocolVersion, w.WorkerVersion, w.OSArch = "1", "1.2.3", "linux/amd64"
		w.CapabilityIDs = []string{"key_protection.weak"}
	}
	if f.revoked {
		at := workerCreated.Add(time.Hour)
		w.Status, w.RevokedAt, w.Connected = enrollment.StatusRevoked, &at, false
	}
	return w
}

func (f *fakeWorkers) IssueCode(_ context.Context, s tenant.Scope, name string) (enrollment.Code, error) {
	f.calls, f.scopes, f.name = append(f.calls, "issueCode"), append(f.scopes, s), name
	return enrollment.Code{Code: testEnrollmentCode, ExpiresAt: workerCreated.Add(enrollment.CodeTTL)}, f.failWith
}

func (f *fakeWorkers) Enroll(_ context.Context, code, csr string) (enrollment.Enrollment, error) {
	f.calls, f.code, f.csr = append(f.calls, "enroll"), code, csr
	return enrollment.Enrollment{
		Worker:      f.worker(),
		Certificate: enrollment.Certificate{DER: []byte("cert"), NotAfter: workerExpires},
		CABundlePEM: []byte(testCABundlePEM),
	}, f.failWith
}

func (f *fakeWorkers) List(_ context.Context, s tenant.Scope, after tenant.ID, limit int) ([]enrollment.Worker, tenant.ID, error) {
	f.calls, f.scopes, f.after, f.limit = append(f.calls, "list"), append(f.scopes, s), after, limit
	return []enrollment.Worker{f.worker()}, f.next, f.failWith
}

func (f *fakeWorkers) Revoke(_ context.Context, s tenant.Scope, m tenant.Mutation, id tenant.ID) (enrollment.Worker, bool, error) {
	f.calls, f.scopes, f.mutation, f.workerID = append(f.calls, "revoke"), append(f.scopes, s), m, id
	f.revoked = true
	return f.worker(), f.replayed, f.failWith
}

// workerRouter returns a router with a session whose role is role.
func workerRouter(role string, policy authz.Policy) (http.Handler, *fakeWorkers, *http.Cookie) {
	ids, workers := newFakeIdentity(), &fakeWorkers{}
	p := ids.principal()
	p.Role = role
	ids.sessions[testToken] = p
	router := NewRouter(Options{Identity: ids, Tenants: newFakeTenants(), Workers: workers, Policy: policy})
	return router, workers, &http.Cookie{Name: loopbackCookieName, Value: testToken}
}

// With a configuration store, each Worker of the list says where it
// stands on the scopes the caller reaches.
func TestListWorkersShowsConfiguration(t *testing.T) {
	ids, workers, config := newFakeIdentity(), &fakeWorkers{}, &fakeConfig{}
	ids.sessions[testToken] = ids.principal()
	router := NewRouter(Options{Identity: ids, Tenants: newFakeTenants(), Workers: workers, Config: config, Policy: authz.RolePolicy{}})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	rec := do(router, request{method: http.MethodGet, path: "/v1/workers", cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var list workerList
	decodeBody(t, rec.Body.Bytes(), &list)
	want := []workerConfigView{
		{ScopeID: testScopeID, Kind: "user", Status: "applied", AppliedRevisionID: testRevisionID, AppliedSeq: 2, DriftCount: 3, ReportedAt: configAt,
			PendingCount: 2, ConflictCount: 60, UnsyncedCount: 1, Conflicts: []workerConflictView{
				{Path: "claude/settings.json", Base: strings.Repeat("1", 64), Mine: strings.Repeat("2", 64), Theirs: strings.Repeat("3", 64)},
				{Path: "gone.md", Base: strings.Repeat("1", 64), Mine: strings.Repeat("2", 64)},
			}},
		{ScopeID: tenant.FormatID(tenant.ID{0xc4}), Kind: "tenant", Status: "failed", FailedRevisionID: testParentID, ReasonCode: "signature.invalid", ReportedAt: configAt},
	}
	if len(list.Items) != 1 || !reflect.DeepEqual(list.Items[0].Config, want) {
		t.Fatalf("config = %+v\nwant     %+v", list.Items, want)
	}
	// The states are read as the caller, never as anyone the request names.
	if got := config.scopes[len(config.scopes)-1]; got != sessionScope {
		t.Fatalf("the states were read as %+v", got)
	}
	// Only for the Workers of this page.
	if len(config.workers) != 1 || config.workers[0] != mustID(testWorkerID) {
		t.Fatalf("the states were read for %v", config.workers)
	}
	// Times are UTC, and a state the Worker has none of is left out, not null.
	body := rec.Body.String()
	if !strings.Contains(body, `"reportedAt":"2026-12-20T09:00:00Z"`) || strings.Contains(body, "null") ||
		strings.Count(body, `"appliedRevisionId"`) != 1 || strings.Count(body, `"driftCount":0`) != 1 {
		t.Fatalf("body = %s", body)
	}
	// The counts are always there; the list of conflicts only where
	// there is one, and a side that has no file is "", not left out.
	if strings.Count(body, `"pendingCount"`) != 2 || strings.Count(body, `"conflictCount":0`) != 1 || strings.Count(body, `"unsyncedCount"`) != 2 ||
		strings.Count(body, `"conflicts"`) != 1 || !strings.Contains(body, `"path":"gone.md","baseSha256":"`+strings.Repeat("1", 64)+`","mineSha256":"`+strings.Repeat("2", 64)+`","theirsSha256":""`) {
		t.Fatalf("body = %s", body)
	}

	// A caller who may list Workers but not read configuration gets the
	// list without it.
	config.statesErr = authz.ErrForbidden
	rec = do(router, request{method: http.MethodGet, path: "/v1/workers", cookie: cookie})
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"config"`) {
		t.Fatalf("without the right to read configuration: %d %s", rec.Code, rec.Body)
	}
	// Anything else is a failure of the request, not an empty answer.
	config.statesErr = errors.New("the database is away")
	wantError(t, do(router, request{method: http.MethodGet, path: "/v1/workers", cookie: cookie}), http.StatusServiceUnavailable, "unavailable")

	// No Worker, nothing to read.
	config.statesErr = nil
	workers.failWith = nil
	before := len(config.calls)
	wantError(t, do(router, request{method: http.MethodGet, path: "/v1/workers?limit=0", cookie: cookie}), http.StatusBadRequest, "invalid_request")
	if len(config.calls) != before {
		t.Fatal("the states were read for a request that was refused")
	}
}

func decodeBody(t *testing.T, body []byte, dst any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		t.Fatalf("response body: %v (%s)", err, body)
	}
}

var sessionScope = tenant.Scope{TenantID: tenant.ID{2}, UserID: tenant.ID{1}}

func TestIssueEnrollmentCode(t *testing.T) {
	router, workers, cookie := workerRouter("member", authz.RolePolicy{})
	// No Idempotency-Key: the response holds the code and is not stored.
	rec := do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var view enrollmentCodeView
	decodeBody(t, rec.Body.Bytes(), &view)
	if view.Code != testEnrollmentCode || !view.ExpiresAt.Equal(workerCreated.Add(enrollment.CodeTTL)) {
		t.Fatalf("body = %+v", view)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q; a response with a code must not be cached", got)
	}
	if rec.Header().Get(replayedHeader) != "" {
		t.Fatal("a response with a code claims to be a replay")
	}
	if len(workers.calls) != 1 || workers.scopes[0] != sessionScope || workers.name != "laptop" {
		t.Fatalf("the service got %v, scope %+v, name %q", workers.calls, workers.scopes, workers.name)
	}

	// The tenant and the owner cannot be named in the body.
	for name, body := range map[string]string{
		"tenant":      `{"name":"laptop","tenantId":"` + testOrgID + `"}`,
		"owner":       `{"name":"laptop","ownerUserId":"` + testOrgID + `"}`,
		"not JSON":    `{`,
		"two objects": workerNameBody + workerNameBody,
		"an array":    `["laptop"]`,
	} {
		wantError(t, do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: body}),
			http.StatusBadRequest, "invalid_request")
		if len(workers.calls) != 1 {
			t.Fatalf("%s: the service was called", name)
		}
	}
	// Not a browser form: the body must be JSON.
	rec = do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody,
		header: map[string]string{"Content-Type": "text/plain"}})
	wantError(t, rec, http.StatusBadRequest, "invalid_request")
	wantError(t, do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", body: workerNameBody}),
		http.StatusUnauthorized, "unauthenticated")
	rec = do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody,
		header: map[string]string{"Sec-Fetch-Site": "cross-site"}})
	if rec.Code != http.StatusForbidden || len(workers.calls) != 1 {
		t.Fatalf("a cross-site request: %d, calls %v", rec.Code, workers.calls)
	}
}

// A Worker has no session. What it gets is public material.
func TestEnrollWorkerNeedsNoSession(t *testing.T) {
	router, workers, _ := workerRouter("owner", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var view enrollView
	decodeBody(t, rec.Body.Bytes(), &view)
	if !strings.HasPrefix(view.Certificate, "-----BEGIN CERTIFICATE-----\n") || view.CACertificates != testCABundlePEM ||
		!view.ExpiresAt.Equal(workerExpires) || view.Worker.ID != testWorkerID || view.Worker.Status != "active" || view.Worker.Connected {
		t.Fatalf("body = %+v", view)
	}
	if strings.Contains(rec.Body.String(), "PRIVATE KEY") || strings.Contains(rec.Body.String(), testEnrollmentCode) {
		t.Fatalf("the response holds a key or repeats the code: %s", rec.Body)
	}
	if len(rec.Result().Cookies()) != 0 {
		t.Fatal("enrolling a Worker set a cookie: a Worker gets no session")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if len(workers.calls) != 1 || workers.calls[0] != "enroll" || workers.code != testEnrollmentCode || workers.csr != testCSR {
		t.Fatalf("the service got %v, code %q, csr %q", workers.calls, workers.code, workers.csr)
	}
	if len(workers.scopes) != 0 {
		t.Fatalf("enroll was given a scope: %+v", workers.scopes)
	}

	// A session changes nothing, and the policy is not what lets a Worker in.
	closed, closedWorkers, cookie := workerRouter("", nil)
	if rec := do(closed, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody, cookie: cookie}); rec.Code != http.StatusCreated || len(closedWorkers.scopes) != 0 {
		t.Fatalf("with a session of no role: %d, scopes %+v", rec.Code, closedWorkers.scopes)
	}

	// Nothing but the code and the signing request is accepted.
	for name, body := range map[string]string{
		"tenant":   `{"code":"x","csr":"y","tenantId":"` + testOrgID + `"}`,
		"owner":    `{"code":"x","csr":"y","ownerUserId":"` + testOrgID + `"}`,
		"a name":   `{"code":"x","csr":"y","name":"mine"}`,
		"not JSON": `code=x&csr=y`,
		"empty":    ``,
	} {
		before := len(workers.calls)
		wantError(t, do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: body}), http.StatusBadRequest, "invalid_request")
		if len(workers.calls) != before {
			t.Fatalf("%s: the service was called", name)
		}
	}
	// A browser on another site cannot spend a code.
	rec = do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody, header: map[string]string{"Sec-Fetch-Site": "cross-site"}})
	if rec.Code != http.StatusForbidden || len(workers.calls) != 1 {
		t.Fatalf("a cross-site request: %d, calls %v", rec.Code, workers.calls)
	}
	// Only POST is anonymous on this path.
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		wantError(t, do(router, request{method: method, path: "/v1/workers/enroll", body: enrollBody}), http.StatusUnauthorized, "unauthenticated")
	}
	// A body past the size limit is refused before the service sees it.
	huge := `{"code":"x","csr":"` + strings.Repeat("A", 2<<20) + `"}`
	if rec := do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: huge}); rec.Code < 400 || len(workers.calls) != 1 {
		t.Fatalf("an oversized body: %d, calls %v", rec.Code, workers.calls)
	}
}

const testGatewayPin = "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"

// ADR-013: what a Worker needs to recognize the gateway comes with the
// code, and only when the gateway made its own certificate.
func TestEnrollmentCodeCarriesTheGatewayFingerprint(t *testing.T) {
	router, _, cookie := workerRouter("member", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody})
	if rec.Code != http.StatusCreated || strings.Contains(rec.Body.String(), "serverFingerprint") {
		t.Fatalf("without a gateway certificate of its own: %d %s", rec.Code, rec.Body)
	}

	ids := newFakeIdentity()
	ids.sessions[testToken] = ids.principal()
	pinned := NewRouter(Options{Identity: ids, Tenants: newFakeTenants(), Workers: &fakeWorkers{}, GatewayPin: testGatewayPin, Policy: authz.RolePolicy{}})
	rec = do(pinned, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody})
	var view enrollmentCodeView
	decodeBody(t, rec.Body.Bytes(), &view)
	if rec.Code != http.StatusCreated || view.ServerFingerprint != testGatewayPin || view.Code != testEnrollmentCode {
		t.Fatalf("with a gateway certificate of its own: %d %+v", rec.Code, view)
	}
}

// A Worker that holds a stream is shown with what it said about itself.
func TestListShowsTheSession(t *testing.T) {
	router, workers, cookie := workerRouter("member", authz.RolePolicy{})
	workers.session = true
	rec := do(router, request{method: http.MethodGet, path: "/v1/workers", cookie: cookie})
	var list workerList
	decodeBody(t, rec.Body.Bytes(), &list)
	if rec.Code != http.StatusOK || len(list.Items) != 1 {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	item := list.Items[0]
	if !item.Connected || item.LastSeenAt == nil || !item.LastSeenAt.Equal(workerCreated.Add(time.Minute)) || item.ProtocolVersion != "1" ||
		item.WorkerVersion != "1.2.3" || item.OSArch != "linux/amd64" || !reflect.DeepEqual(item.CapabilityIDs, []string{"key_protection.weak"}) {
		t.Fatalf("item = %+v", item)
	}
	// Times leave in UTC whatever zone the database connection is in.
	if !strings.Contains(rec.Body.String(), `"lastSeenAt":"2026-12-19T09:01:00Z"`) {
		t.Fatalf("lastSeenAt is not in UTC: %s", rec.Body)
	}
	// Revoked: what it last said stays, and it is not connected.
	rec = do(router, request{method: http.MethodPost, path: "/v1/workers/" + testWorkerID + "/revoke", cookie: cookie,
		header: map[string]string{"Idempotency-Key": testKey}})
	var revoked workerView
	decodeBody(t, rec.Body.Bytes(), &revoked)
	if rec.Code != http.StatusOK || revoked.Connected || revoked.LastSeenAt == nil || revoked.WorkerVersion != "1.2.3" {
		t.Fatalf("revoked = %d %+v", rec.Code, revoked)
	}
}

func TestListWorkers(t *testing.T) {
	router, workers, cookie := workerRouter("member", authz.RolePolicy{})
	workers.next = tenant.ID{9}
	rec := do(router, request{method: http.MethodGet, path: "/v1/workers?limit=7", cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var list workerList
	decodeBody(t, rec.Body.Bytes(), &list)
	if len(list.Items) != 1 || list.NextCursor == "" {
		t.Fatalf("body = %+v", list)
	}
	item := list.Items[0]
	want := workerView{
		ID: testWorkerID, TenantID: tenant.FormatID(tenant.ID{2}), Name: "laptop", Status: "active",
		OwnerUserID: tenant.FormatID(tenant.ID{1}), Connected: false, CreatedAt: workerCreated,
		CertFingerprint: fingerprintHex, CertExpiresAt: item.CertExpiresAt,
	}
	if !reflect.DeepEqual(item, want) || item.CertExpiresAt == nil || !item.CertExpiresAt.Equal(workerExpires) || item.RevokedAt != nil {
		t.Fatalf("item = %+v", item)
	}
	if workers.scopes[0] != sessionScope || workers.limit != 7 || workers.after != (tenant.ID{}) {
		t.Fatalf("the service got scope %+v, limit %d, after %v", workers.scopes[0], workers.limit, workers.after)
	}

	// The cursor leads to the next page.
	workers.next = tenant.ID{}
	rec = do(router, request{method: http.MethodGet, path: "/v1/workers?cursor=" + list.NextCursor, cookie: cookie})
	var last workerList
	decodeBody(t, rec.Body.Bytes(), &last)
	if rec.Code != http.StatusOK || workers.after != (tenant.ID{9}) || workers.limit != defaultPageSize || last.NextCursor != "" {
		t.Fatalf("second page: %d, after %v, limit %d, next %q", rec.Code, workers.after, workers.limit, last.NextCursor)
	}
	if !strings.Contains(rec.Body.String(), `"connected":false`) || strings.Contains(rec.Body.String(), "nextCursor") {
		t.Fatalf("body = %s", rec.Body)
	}
	for _, query := range []string{"limit=0", "limit=x", "limit=101", "cursor=***", "cursor=AAAA"} {
		before := len(workers.calls)
		wantError(t, do(router, request{method: http.MethodGet, path: "/v1/workers?" + query, cookie: cookie}), http.StatusBadRequest, "invalid_request")
		if len(workers.calls) != before {
			t.Fatalf("%s: the service was called", query)
		}
	}
	wantError(t, do(router, request{method: http.MethodGet, path: "/v1/workers"}), http.StatusUnauthorized, "unauthenticated")
}

func TestRevokeWorker(t *testing.T) {
	router, workers, cookie := workerRouter("member", authz.RolePolicy{})
	rec := do(router, request{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey})
	if rec.Code != http.StatusOK || rec.Header().Get(replayedHeader) != "" {
		t.Fatalf("status = %d, replayed %q (%s)", rec.Code, rec.Header().Get(replayedHeader), rec.Body)
	}
	var view workerView
	decodeBody(t, rec.Body.Bytes(), &view)
	if view.ID != testWorkerID || view.Status != "revoked" || view.RevokedAt == nil || view.Connected {
		t.Fatalf("body = %+v", view)
	}
	want := tenant.Mutation{Key: testKey, Method: http.MethodPost, Path: revokePath, BodyHash: sha256.Sum256(nil)}
	if workers.mutation != want || workers.workerID != mustID(testWorkerID) || workers.scopes[0] != sessionScope {
		t.Fatalf("the service got %+v for %v in %+v", workers.mutation, workers.workerID, workers.scopes[0])
	}

	workers.replayed = true
	rec = do(router, request{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey})
	if rec.Code != http.StatusOK || rec.Header().Get(replayedHeader) != "true" {
		t.Fatalf("a replay: %d, header %q", rec.Code, rec.Header().Get(replayedHeader))
	}
	workers.replayed = false

	// A body would be something the stored request does not account for.
	before := len(workers.calls)
	for _, body := range []string{`{}`, `{"reason":"lost"}`, ` `} {
		wantError(t, do(router, request{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey, body: body}),
			http.StatusBadRequest, "invalid_request")
	}
	for _, path := range []string{"/v1/workers/not-an-id/revoke", "/v1/workers/00000000-0000-0000-0000-000000000000/revoke", "/v1/workers/" + strings.ToUpper(testWorkerID) + "x/revoke"} {
		wantError(t, do(router, request{method: http.MethodPost, path: path, cookie: cookie, header: withKey}), http.StatusNotFound, "not_found")
	}
	if len(workers.calls) != before {
		t.Fatalf("the service was called for a malformed request: %v", workers.calls)
	}
	wantError(t, do(router, request{method: http.MethodPost, path: revokePath, header: withKey}), http.StatusUnauthorized, "unauthenticated")
	// There is no way to delete a Worker or to bring one back.
	for _, req := range []request{
		{method: http.MethodDelete, path: "/v1/workers/" + testWorkerID, cookie: cookie},
		{method: http.MethodGet, path: "/v1/workers/" + testWorkerID, cookie: cookie},
		{method: http.MethodPost, path: "/v1/workers/" + testWorkerID + "/activate", cookie: cookie},
		{method: http.MethodPost, path: "/v1/workers", cookie: cookie, body: workerNameBody},
	} {
		if rec := do(router, req); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d, want it absent", req.method, req.path, rec.Code)
		}
	}
	if len(workers.calls) != before {
		t.Fatalf("the service was called for an absent operation: %v", workers.calls)
	}
}

// Decision (2026-12-19): every member may enroll, list and revoke. Which
// Workers a member reaches is decided in the service, per Worker.
func TestRolesGateWorkerOperations(t *testing.T) {
	requests := func(cookie *http.Cookie) []request {
		return []request{
			{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody},
			{method: http.MethodGet, path: "/v1/workers", cookie: cookie},
			{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey},
		}
	}
	for role, allowed := range map[string]bool{"owner": true, "admin": true, "member": true, "": false, "guest": false, "MEMBER": false} {
		router, workers, cookie := workerRouter(role, authz.RolePolicy{})
		for _, req := range requests(cookie) {
			rec := do(router, req)
			if allowed && rec.Code >= 300 {
				t.Errorf("role %q: %s %s = %d", role, req.method, req.path, rec.Code)
			}
			if !allowed {
				wantError(t, rec, http.StatusForbidden, "forbidden")
			}
		}
		if want := map[bool]int{true: 3, false: 0}[allowed]; len(workers.calls) != want {
			t.Errorf("role %q: the service was called %d times, want %d", role, len(workers.calls), want)
		}
	}
	// Without a policy nothing role-checked is allowed, even for an owner.
	router, workers, cookie := workerRouter("owner", nil)
	for _, req := range requests(cookie) {
		wantError(t, do(router, req), http.StatusForbidden, "forbidden")
	}
	if len(workers.calls) != 0 {
		t.Fatalf("the service was called without a policy: %v", workers.calls)
	}
}

func TestWorkerFailuresMapToTheContract(t *testing.T) {
	for name, tt := range map[string]struct {
		err       error
		status    int
		code      string
		retryable bool
	}{
		"invalid code":   {enrollment.ErrInvalidCode, http.StatusUnauthorized, "invalid_enrollment_code", false},
		"key reused":     {enrollment.ErrKeyReused, http.StatusConflict, "public_key_reused", false},
		"too many codes": {enrollment.ErrTooManyCodes, http.StatusTooManyRequests, "too_many_enrollment_codes", true},
		"bad input":      {&tenant.InputError{Field: "csr", Reason: "must be one PEM certificate signing request"}, http.StatusBadRequest, "invalid_request", false},
		"forbidden":      {authz.ErrForbidden, http.StatusForbidden, "forbidden", false},
		"not found":      {tenant.ErrNotFound, http.StatusNotFound, "not_found", false},
		"key mismatch":   {tenant.ErrKeyReused, http.StatusConflict, "idempotency_key_reused", false},
		"database down":  {errors.New("dial tcp 10.0.0.5:5432: connection refused"), http.StatusServiceUnavailable, "unavailable", true},
	} {
		router, workers, cookie := workerRouter("owner", authz.RolePolicy{})
		workers.failWith = tt.err
		for _, req := range []request{
			{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody},
			{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody},
			{method: http.MethodGet, path: "/v1/workers", cookie: cookie},
			{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey},
		} {
			rec := do(router, req)
			body := wantError(t, rec, tt.status, tt.code)
			if body.Retryable != tt.retryable {
				t.Errorf("%s: %s %s retryable = %v", name, req.method, req.path, body.Retryable)
			}
			// A failure says nothing about the server or the code.
			for _, leak := range []string{"10.0.0.5", "dial tcp", testEnrollmentCode, "CERTIFICATE"} {
				if strings.Contains(rec.Body.String(), leak) {
					t.Errorf("%s: the error body contains %q: %s", name, leak, rec.Body)
				}
			}
			if len(rec.Result().Cookies()) != 0 {
				t.Errorf("%s: a failure set a cookie", name)
			}
		}
	}
}

// Without a CA the server has no enrollment: the paths are absent, and the
// anonymous one does not exist either.
func TestWorkerPathsAreAbsentWithoutAService(t *testing.T) {
	ids := newFakeIdentity()
	ids.sessions[testToken] = ids.principal()
	router := NewRouter(Options{Identity: ids, Tenants: newFakeTenants(), Policy: authz.RolePolicy{}})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}
	for _, req := range []request{
		{method: http.MethodPost, path: "/v1/workers/enrollment-codes", body: workerNameBody},
		{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody},
		{method: http.MethodGet, path: "/v1/workers"},
		{method: http.MethodPost, path: revokePath, header: withKey},
	} {
		wantError(t, do(router, req), http.StatusUnauthorized, "unauthenticated")
		req.cookie = cookie
		wantError(t, do(router, req), http.StatusNotFound, "not_found")
	}
}

// The request log names the route and the status. It never holds the code,
// the signing request or what was issued.
func TestWorkerLogsCarryNoCredentials(t *testing.T) {
	var logs bytes.Buffer
	ids, workers := newFakeIdentity(), &fakeWorkers{}
	ids.sessions[testToken] = ids.principal()
	router := NewRouter(Options{
		Identity: ids, Workers: workers, Policy: authz.RolePolicy{},
		Logger: slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})),
	})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	do(router, request{method: http.MethodPost, path: "/v1/workers/enrollment-codes", cookie: cookie, body: workerNameBody})
	do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody})
	do(router, request{method: http.MethodPost, path: "/v1/workers/enroll?code=" + testEnrollmentCode, body: enrollBody})
	workers.failWith = enrollment.ErrInvalidCode
	do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody})
	workers.failWith = errors.New("boom")
	do(router, request{method: http.MethodPost, path: "/v1/workers/enroll", body: enrollBody})
	do(router, request{method: http.MethodPost, path: revokePath, cookie: cookie, header: withKey})

	out := logs.String()
	if strings.Count(out, `"msg":"request"`) != 6 {
		t.Fatalf("want 6 request log lines, got:\n%s", out)
	}
	for _, secret := range []string{testEnrollmentCode, "aaaa-bbbb", "CERTIFICATE", "c2lnbmluZyByZXF1ZXN0", testToken, testKey, fingerprintHex} {
		if strings.Contains(out, secret) {
			t.Fatalf("the log contains %q:\n%s", secret, out)
		}
	}
	for _, want := range []string{`"route":"/v1/workers/enroll"`, `"route":"/v1/workers/{id}/revoke"`, `"status":201`, `"status":401`, `"status":503`} {
		if !strings.Contains(out, want) {
			t.Errorf("the log lacks %s:\n%s", want, out)
		}
	}
}
