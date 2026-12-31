package controlplane

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/gitexec"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	testScopeID    = "0190a1b2-0000-7000-8000-0000000000c1"
	testRevisionID = "0190a1b2-0000-7000-8000-0000000000c2"
	testParentID   = "0190a1b2-0000-7000-8000-0000000000c3"
)

var (
	testCommit   = strings.Repeat("ab", 20)
	testManifest = strings.Repeat("cd", 32)
	publishBody  = `{"scopeId":"` + testScopeID + `","expectedParent":"` + testParentID + `","manifestHash":"` + testManifest + `","gitCommit":"` + testCommit + `"}`
	firstBody    = `{"scopeId":"` + testScopeID + `","expectedParent":"","manifestHash":"` + testManifest + `","gitCommit":"` + testCommit + `"}`
	configAt     = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
)

type fakeConfig struct {
	failWith error
	replayed bool
	calls    []string
	scopes   []tenant.Scope
	scopeID  tenant.ID
	after    tenant.ID
	limit    int
	mutation tenant.Mutation
	input    configrepo.PublishInput
	rollback configrepo.RollbackInput
	bundle   []byte
	// readErr is what reading the bundle ended with.
	readErr error
	next    tenant.ID
	// statesErr is what reading the Workers' states ends with, and
	// workers the Workers they were read for.
	statesErr error
	workers   []tenant.ID
}

// The states the fake has for the Worker the fake enrollment service
// lists: one scope applied with a file changed there, one refused.
func (f *fakeConfig) WorkerStates(_ context.Context, s tenant.Scope, workers []tenant.ID) (map[tenant.ID][]configrepo.WorkerState, error) {
	f.calls, f.scopes, f.workers = append(f.calls, "WorkerStates"), append(f.scopes, s), workers
	if f.statesErr != nil {
		return nil, f.statesErr
	}
	at := configAt.In(time.FixedZone("KST", 9*3600))
	return map[tenant.ID][]configrepo.WorkerState{
		mustID(testWorkerID): {
			{WorkerID: mustID(testWorkerID), ScopeID: mustID(testScopeID), Kind: configrepo.KindUser, Status: configrepo.StateApplied,
				AppliedRevisionID: mustID(testRevisionID), AppliedSeq: 2, DriftCount: 3, ReportedAt: at,
				PendingCount: 2, ConflictCount: 60, UnsyncedCount: 1, Conflicts: []configrepo.Conflict{
					{Path: "claude/settings.json", Base: strings.Repeat("1", 64), Mine: strings.Repeat("2", 64), Theirs: strings.Repeat("3", 64)},
					{Path: "gone.md", Base: strings.Repeat("1", 64), Mine: strings.Repeat("2", 64)},
				}},
			{WorkerID: mustID(testWorkerID), ScopeID: tenant.ID{0xc4}, Kind: configrepo.KindTenant, Status: configrepo.StateFailed,
				FailedRevisionID: mustID(testParentID), ReasonCode: "signature.invalid", ReportedAt: at},
		},
		{0x77}: {{WorkerID: tenant.ID{0x77}, ScopeID: mustID(testScopeID), Kind: configrepo.KindUser, Status: configrepo.StateApplied, ReportedAt: at}},
	}, nil
}

func (f *fakeConfig) revision() configrepo.Revision {
	return configrepo.Revision{
		ID: mustID(testRevisionID), TenantID: tenant.ID{2}, ScopeID: mustID(testScopeID), Seq: 2, ParentID: mustID(testParentID),
		GitCommit: testCommit, ManifestHash: testManifest, PolicyVersion: "1",
		KeyID: "sha256:" + strings.Repeat("ef", 32), Signature: bytes.Repeat([]byte{7}, 64),
		CreatedBy: tenant.ID{1}, CreatedAt: configAt.In(time.FixedZone("KST", 9*3600)),
	}
}

func (f *fakeConfig) ListScopes(_ context.Context, s tenant.Scope) ([]configrepo.Scope, error) {
	f.calls, f.scopes = append(f.calls, "ListScopes"), append(f.scopes, s)
	if f.failWith != nil {
		return nil, f.failWith
	}
	head := f.revision()
	return []configrepo.Scope{
		{ID: mustID(testScopeID), Kind: configrepo.KindUser, OwnerUserID: s.UserID, Head: &head, CanPublish: true},
		{ID: tenant.ID{0xc4}, Kind: configrepo.KindTenant},
	}, nil
}

func (f *fakeConfig) Upload(_ context.Context, s tenant.Scope, scopeID tenant.ID, bundle io.Reader) (configrepo.Staged, error) {
	f.calls, f.scopes, f.scopeID = append(f.calls, "Upload"), append(f.scopes, s), scopeID
	f.bundle, f.readErr = nil, nil
	f.bundle, f.readErr = io.ReadAll(bundle)
	if f.failWith != nil {
		return configrepo.Staged{}, f.failWith
	}
	if f.readErr != nil {
		return configrepo.Staged{}, f.readErr
	}
	return configrepo.Staged{Commit: testCommit, ManifestHash: testManifest, PolicyVersion: "1", Files: 3, StagedAt: configAt}, nil
}

func (f *fakeConfig) Publish(_ context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.PublishInput) (configrepo.Revision, bool, error) {
	f.calls, f.scopes, f.mutation, f.input = append(f.calls, "Publish"), append(f.scopes, s), m, in
	if f.failWith != nil {
		return configrepo.Revision{}, false, f.failWith
	}
	rev := f.revision()
	if in.ExpectedParent == (tenant.ID{}) {
		rev.Seq, rev.ParentID = 1, tenant.ID{}
	}
	return rev, f.replayed, nil
}

// A rollback of the fake makes revision 3 on the head it is given, with
// what revision 1 holds.
func (f *fakeConfig) Rollback(_ context.Context, s tenant.Scope, m tenant.Mutation, in configrepo.RollbackInput) (configrepo.Revision, bool, error) {
	f.calls, f.scopes, f.mutation, f.rollback = append(f.calls, "Rollback"), append(f.scopes, s), m, in
	if f.failWith != nil {
		return configrepo.Revision{}, false, f.failWith
	}
	rev := f.revision()
	rev.Seq, rev.ParentID, rev.RestoresSeq = 3, in.ExpectedParent, 1
	return rev, f.replayed, nil
}

func (f *fakeConfig) ListRevisions(_ context.Context, s tenant.Scope, scopeID, after tenant.ID, limit int) ([]configrepo.Revision, tenant.ID, error) {
	f.calls, f.scopes, f.scopeID, f.after, f.limit = append(f.calls, "ListRevisions"), append(f.scopes, s), scopeID, after, limit
	if f.failWith != nil {
		return nil, tenant.ID{}, f.failWith
	}
	return []configrepo.Revision{f.revision()}, f.next, nil
}

func newConfigRouter(t *testing.T) (http.Handler, *fakeConfig, *fakeIdentity, *http.Cookie) {
	t.Helper()
	fake, config := newFakeIdentity(), &fakeConfig{}
	fake.sessions[testToken] = fake.principal()
	router := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Config: config, Policy: authz.RolePolicy{}})
	return router, config, fake, &http.Cookie{Name: loopbackCookieName, Value: testToken}
}

// upload sends a body as a bundle.
func upload(h http.Handler, cookie *http.Cookie, path string, body io.Reader, contentType string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, body)
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

const (
	bundlePath   = "/v1/config/scopes/" + testScopeID + "/bundles"
	rollbackPath = "/v1/config/scopes/" + testScopeID + "/rollback"
	rollbackBody = `{"expectedParent":"` + testParentID + `","targetRevisionId":"` + testRevisionID + `"}`
)

func TestConfigNeedsASessionAndAStore(t *testing.T) {
	router, config, _, cookie := newConfigRouter(t)
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/config/scopes"},
		{method: http.MethodGet, path: "/v1/config/revisions/" + testRevisionID + "/files?scopeId=" + testScopeID},
		{method: http.MethodGet, path: "/v1/config/revisions?scopeId=" + testScopeID},
		{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, header: withKey},
		{method: http.MethodPost, path: bundlePath, body: "x"},
		{method: http.MethodPost, path: rollbackPath, body: rollbackBody, header: withKey},
	} {
		wantError(t, do(router, req), http.StatusUnauthorized, "unauthenticated")
	}
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached without a session: %v", config.calls)
	}
	// From another origin a browser's request is refused.
	rec := do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, cookie: cookie,
		header: map[string]string{"Idempotency-Key": testKey, "Sec-Fetch-Site": "cross-site"}})
	wantError(t, rec, http.StatusForbidden, "cross_origin_rejected")
	rec = do(router, request{method: http.MethodPost, path: rollbackPath, body: rollbackBody, cookie: cookie,
		header: map[string]string{"Idempotency-Key": testKey, "Sec-Fetch-Site": "cross-site"}})
	wantError(t, rec, http.StatusForbidden, "cross_origin_rejected")
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached from another origin: %v", config.calls)
	}

	// A server without a configuration store has none of the paths.
	fake := newFakeIdentity()
	fake.sessions[testToken] = fake.principal()
	bare := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Policy: authz.RolePolicy{}})
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/config/scopes", cookie: cookie},
		{method: http.MethodGet, path: "/v1/config/revisions", cookie: cookie},
		{method: http.MethodGet, path: "/v1/config/revisions/" + testRevisionID + "/files?scopeId=" + testScopeID, cookie: cookie},
		{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, header: withKey, cookie: cookie},
		{method: http.MethodPost, path: bundlePath, body: "x", cookie: cookie},
		{method: http.MethodPost, path: rollbackPath, body: rollbackBody, header: withKey, cookie: cookie},
	} {
		wantError(t, do(bare, req), http.StatusNotFound, "not_found")
	}
}

func TestListConfigScopes(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	rec := do(router, request{method: http.MethodGet, path: "/v1/config/scopes", cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var got configScopeList
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || got.Items[0].ID != testScopeID || got.Items[0].Kind != "user" || !got.Items[0].CanPublish ||
		got.Items[0].Head == nil || got.Items[0].Head.ID != testRevisionID ||
		got.Items[1].Kind != "tenant" || got.Items[1].CanPublish || got.Items[1].Head != nil {
		t.Fatalf("scopes: %s", rec.Body)
	}
	// Whose scope it is is not said: it is the caller's or nobody's.
	if strings.Contains(rec.Body.String(), "owner") {
		t.Fatalf("the answer names an owner: %s", rec.Body)
	}
	// The tenant and the actor are the session's.
	if want := fake.principal().Scope(); len(config.scopes) != 1 || config.scopes[0] != want {
		t.Fatalf("scope = %+v, want %+v", config.scopes, want)
	}
	// And the answer says whose it is, each id in its own field: a
	// console tells by them that the list is of the session it knows.
	p := fake.principal()
	if p.UserID == p.TenantID || got.UserID != tenant.FormatID(p.UserID) || got.TenantID != tenant.FormatID(p.TenantID) {
		t.Fatalf("userId %q, tenantId %q, want those of the session", got.UserID, got.TenantID)
	}
}

func TestUploadConfigBundle(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	bundle := append([]byte("# v2 git bundle\n"), bytes.Repeat([]byte{0, 1, 2, 0xff}, 40<<10)...) // 160 KiB: more than a JSON body may be
	rec := upload(router, cookie, bundlePath, bytes.NewReader(bundle), "application/octet-stream")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var got configUploadView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.GitCommit != testCommit || got.ManifestHash != testManifest || got.PolicyVersion != "1" || got.Files != 3 ||
		!got.ExpiresAt.Equal(configAt.Add(configrepo.StagingTTL)) {
		t.Fatalf("receipt: %s", rec.Body)
	}
	if !bytes.Equal(config.bundle, bundle) || config.scopeID != mustID(testScopeID) || config.scopes[0] != fake.principal().Scope() {
		t.Fatalf("the store got %d bytes for scope %x", len(config.bundle), config.scopeID)
	}

	// Anything else that is large is still cut at the limit for JSON: a
	// request that would be accepted whole is refused when it is padded
	// past the limit.
	big := publishBody + strings.Repeat(" ", maxBodyBytes)
	rec = do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: big, cookie: cookie, header: withKey})
	wantError(t, rec, http.StatusBadRequest, "invalid_request")
	if len(config.calls) != 1 {
		t.Fatalf("a JSON body past the limit reached the store: %v", config.calls)
	}
	// So is a path that only looks like the upload's.
	for _, path := range []string{"/v1/projects?x=/v1/config/scopes/a/bundles", "/v1/config/scopes/" + testScopeID + "/bundles/x"} {
		rec = upload(router, cookie, path, strings.NewReader(big), "application/json")
		if rec.Code == http.StatusCreated || len(config.calls) != 1 {
			t.Fatalf("%s: status %d, store calls %v", path, rec.Code, config.calls)
		}
	}

	// A bundle past the store's limit is the store's to refuse: the HTTP
	// layer lets through a little more than that limit, and no more.
	config.calls = nil
	rec = upload(router, cookie, bundlePath, io.LimitReader(zeroReader{}, configrepo.MaxBundleBytes+1), "application/octet-stream")
	if rec.Code != http.StatusCreated || len(config.bundle) != configrepo.MaxBundleBytes+1 {
		t.Fatalf("one byte over the store's limit: status %d, %d bytes reached the store", rec.Code, len(config.bundle))
	}
	rec = upload(router, cookie, bundlePath, io.LimitReader(zeroReader{}, configrepo.MaxBundleBytes+maxBodyBytes+1), "application/octet-stream")
	var tooLarge *http.MaxBytesError
	if !errors.As(config.readErr, &tooLarge) || len(config.bundle) != configrepo.MaxBundleBytes+maxBodyBytes {
		t.Fatalf("past the HTTP limit: read %d bytes, err %v", len(config.bundle), config.readErr)
	}
	wantError(t, rec, http.StatusRequestEntityTooLarge, "bundle_too_large")

	for name, tt := range map[string]struct {
		path, contentType string
		status            int
		code              string
	}{
		"JSON instead of a bundle":   {bundlePath, "application/json", http.StatusBadRequest, "invalid_request"},
		"no content type":            {bundlePath, "", http.StatusBadRequest, "invalid_request"},
		"a content type that is not": {bundlePath, "application/", http.StatusBadRequest, "invalid_request"},
		"a scope id that is not one": {"/v1/config/scopes/main/bundles", "application/octet-stream", http.StatusNotFound, "not_found"},
	} {
		config.calls = nil
		wantError(t, upload(router, cookie, tt.path, strings.NewReader("x"), tt.contentType), tt.status, tt.code)
		if len(config.calls) != 0 {
			t.Fatalf("%s: the store was reached", name)
		}
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

func TestPublishConfig(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	rec := do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || rec.Header().Get(replayedHeader) != "" {
		t.Fatalf("status = %d, replayed %q (%s)", rec.Code, rec.Header().Get(replayedHeader), rec.Body)
	}
	var got configPublishView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	rev := got.Revision
	sig, err := base64.StdEncoding.DecodeString(rev.Signature)
	if got.ID != testRevisionID || got.Status != "published" || len(got.TraceID) != 32 ||
		rev.ID != testRevisionID || rev.ScopeID != testScopeID || rev.Seq != 2 || rev.Parent != testParentID ||
		rev.GitCommit != testCommit || rev.ManifestHash != testManifest || rev.PolicyVersion != "1" ||
		!strings.HasPrefix(rev.KeyID, "sha256:") || err != nil || len(sig) != 64 || !rev.CreatedAt.Equal(configAt) {
		t.Fatalf("answer: %s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"createdAt":"2026-12-20T09:00:00Z"`) {
		t.Fatalf("createdAt is not in UTC: %s", rec.Body)
	}
	want := configrepo.PublishInput{ScopeID: mustID(testScopeID), ExpectedParent: mustID(testParentID), ManifestHash: testManifest, GitCommit: testCommit}
	if config.input != want || config.scopes[0] != fake.principal().Scope() {
		t.Fatalf("input = %+v", config.input)
	}
	if config.mutation.Key != testKey || config.mutation.Method != http.MethodPost || config.mutation.Path != "/v1/config/revisions" ||
		config.mutation.BodyHash == ([32]byte{}) {
		t.Fatalf("mutation = %+v", config.mutation)
	}

	// The first revision of a scope: no parent expected, none in the answer.
	rec = do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: firstBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || config.input.ExpectedParent != (tenant.ID{}) || strings.Contains(rec.Body.String(), `"parent"`) {
		t.Fatalf("first revision: status %d, %s", rec.Code, rec.Body)
	}
	// A replay says that it is one.
	config.replayed = true
	rec = do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || rec.Header().Get(replayedHeader) != "true" {
		t.Fatalf("replay: status %d, header %q", rec.Code, rec.Header().Get(replayedHeader))
	}

	config.calls = nil
	for name, tt := range map[string]struct {
		body   string
		header map[string]string
	}{
		"no body":                        {"", withKey},
		"not JSON":                       {"{", withKey},
		"a field that is not there":      {strings.Replace(publishBody, `{`, `{"tenantId":"`+testOrgID+`",`, 1), withKey},
		"a scope id that is not one":     {strings.Replace(publishBody, testScopeID, "mine", 1), withKey},
		"a parent that is not an id":     {strings.Replace(publishBody, testParentID, "HEAD", 1), withKey},
		"two documents":                  {publishBody + publishBody, withKey},
		"a parent that is null":          {strings.Replace(publishBody, `"`+testParentID+`"`, "null", 1), withKey},
		"no parent at all":               {strings.Replace(publishBody, `"expectedParent":"`+testParentID+`",`, "", 1), withKey},
		"no commit":                      {strings.Replace(publishBody, `,"gitCommit":"`+testCommit+`"`, "", 1), withKey},
		"no manifest hash":               {strings.Replace(publishBody, `"manifestHash":"`+testManifest+`",`, "", 1), withKey},
		"nothing":                        {`{}`, withKey},
		"the wrong type for gitCommit":   {strings.Replace(publishBody, `"`+testCommit+`"`, "1", 1), withKey},
		"the wrong type for the hash":    {strings.Replace(publishBody, `"`+testManifest+`"`, "[]", 1), withKey},
		"a scope id that is not a value": {strings.Replace(publishBody, `"`+testScopeID+`"`, "{}", 1), withKey},
	} {
		rec := do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: tt.body, cookie: cookie, header: tt.header})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d (%s)", name, rec.Code, rec.Body)
		}
	}
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached by invalid requests: %v", config.calls)
	}
}

// ADR-017: a rollback is asked for by the head the caller saw and the
// revision to restore, and answered like a publication.
func TestRollbackConfig(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	rec := do(router, request{method: http.MethodPost, path: rollbackPath, body: rollbackBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || rec.Header().Get(replayedHeader) != "" {
		t.Fatalf("status = %d, replayed %q (%s)", rec.Code, rec.Header().Get(replayedHeader), rec.Body)
	}
	var got configPublishView
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	rev := got.Revision
	if got.ID != testRevisionID || got.Status != "published" || len(got.TraceID) != 32 ||
		rev.ID != testRevisionID || rev.ScopeID != testScopeID || rev.Seq != 3 || rev.Parent != testParentID || rev.RestoresSeq != 1 ||
		rev.GitCommit != testCommit || rev.ManifestHash != testManifest || !rev.CreatedAt.Equal(configAt) {
		t.Fatalf("answer: %s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"restoresSeq":1`) {
		t.Fatalf("the answer does not say what was restored: %s", rec.Body)
	}
	want := configrepo.RollbackInput{ScopeID: mustID(testScopeID), ExpectedParent: mustID(testParentID), TargetID: mustID(testRevisionID)}
	if config.rollback != want || config.scopes[0] != fake.principal().Scope() || len(config.calls) != 1 || config.calls[0] != "Rollback" {
		t.Fatalf("input = %+v, calls %v", config.rollback, config.calls)
	}
	// The key covers the path, and so the scope, and the body.
	if config.mutation.Key != testKey || config.mutation.Method != http.MethodPost || config.mutation.Path != rollbackPath ||
		config.mutation.BodyHash == ([32]byte{}) {
		t.Fatalf("mutation = %+v", config.mutation)
	}
	hash := config.mutation.BodyHash
	other := strings.Replace(rollbackBody, testRevisionID, testParentID, 1)
	do(router, request{method: http.MethodPost, path: rollbackPath, body: other, cookie: cookie, header: withKey})
	if config.mutation.BodyHash == hash || config.rollback.TargetID != mustID(testParentID) {
		t.Fatalf("another revision to restore is the same request: %+v", config.mutation)
	}
	// A replay says that it is one.
	config.replayed = true
	rec = do(router, request{method: http.MethodPost, path: rollbackPath, body: rollbackBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || rec.Header().Get(replayedHeader) != "true" {
		t.Fatalf("replay: status %d, header %q", rec.Code, rec.Header().Get(replayedHeader))
	}
	// A revision that restores nothing does not say that it does.
	rec = do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, cookie: cookie, header: withKey})
	if rec.Code != http.StatusAccepted || strings.Contains(rec.Body.String(), "restoresSeq") {
		t.Fatalf("a publication: status %d, %s", rec.Code, rec.Body)
	}

	config.calls = nil
	for name, tt := range map[string]struct {
		path   string
		body   string
		header map[string]string
		status int
	}{
		"no body":                     {rollbackPath, "", withKey, http.StatusBadRequest},
		"not JSON":                    {rollbackPath, "{", withKey, http.StatusBadRequest},
		"nothing":                     {rollbackPath, `{}`, withKey, http.StatusBadRequest},
		"two documents":               {rollbackPath, rollbackBody + rollbackBody, withKey, http.StatusBadRequest},
		"a field that is not there":   {rollbackPath, strings.Replace(rollbackBody, `{`, `{"scopeId":"`+testScopeID+`",`, 1), withKey, http.StatusBadRequest},
		"a number instead of an id":   {rollbackPath, `{"expectedParent":"` + testParentID + `","targetSeq":1}`, withKey, http.StatusBadRequest},
		"no head":                     {rollbackPath, `{"targetRevisionId":"` + testRevisionID + `"}`, withKey, http.StatusBadRequest},
		"a head that is null":         {rollbackPath, strings.Replace(rollbackBody, `"`+testParentID+`"`, "null", 1), withKey, http.StatusBadRequest},
		"an empty head":               {rollbackPath, strings.Replace(rollbackBody, testParentID, "", 1), withKey, http.StatusBadRequest},
		"a head that is not an id":    {rollbackPath, strings.Replace(rollbackBody, testParentID, "HEAD", 1), withKey, http.StatusBadRequest},
		"no revision":                 {rollbackPath, `{"expectedParent":"` + testParentID + `"}`, withKey, http.StatusBadRequest},
		"a revision that is null":     {rollbackPath, strings.Replace(rollbackBody, `"`+testRevisionID+`"`, "null", 1), withKey, http.StatusBadRequest},
		"a revision that is a number": {rollbackPath, strings.Replace(rollbackBody, `"`+testRevisionID+`"`, "1", 1), withKey, http.StatusBadRequest},
		"a revision that is not one":  {rollbackPath, strings.Replace(rollbackBody, testRevisionID, "HEAD~1", 1), withKey, http.StatusBadRequest},
		"a scope that is not an id":   {"/v1/config/scopes/mine/rollback", rollbackBody, withKey, http.StatusNotFound},
	} {
		rec := do(router, request{method: http.MethodPost, path: tt.path, body: tt.body, cookie: cookie, header: tt.header})
		if rec.Code != tt.status {
			t.Errorf("%s: status = %d (%s)", name, rec.Code, rec.Body)
		}
	}
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached by invalid requests: %v", config.calls)
	}
	// Only POST.
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		rec := do(router, request{method: method, path: rollbackPath, body: rollbackBody, cookie: cookie, header: withKey})
		if (rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed) || len(config.calls) != 0 {
			t.Errorf("%s: status = %d, calls %v", method, rec.Code, config.calls)
		}
	}
}

func TestListRevisions(t *testing.T) {
	router, config, _, cookie := newConfigRouter(t)
	config.next = mustID(testParentID)
	rec := do(router, request{method: http.MethodGet, path: "/v1/config/revisions?scopeId=" + testScopeID + "&limit=1", cookie: cookie})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	var got configRevisionList
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].ID != testRevisionID || got.NextCursor == "" || config.scopeID != mustID(testScopeID) || config.limit != 1 {
		t.Fatalf("list: %s; scope %x limit %d", rec.Body, config.scopeID, config.limit)
	}
	// The cursor of a page is what the next request sends back.
	config.next = tenant.ID{}
	rec = do(router, request{method: http.MethodGet, path: "/v1/config/revisions?scopeId=" + testScopeID + "&cursor=" + got.NextCursor, cookie: cookie})
	if rec.Code != http.StatusOK || config.after != mustID(testParentID) || strings.Contains(rec.Body.String(), "nextCursor") {
		t.Fatalf("second page: status %d, after %x, %s", rec.Code, config.after, rec.Body)
	}
	// Without a scope the caller's own is meant.
	rec = do(router, request{method: http.MethodGet, path: "/v1/config/revisions", cookie: cookie})
	if rec.Code != http.StatusOK || config.scopeID != (tenant.ID{}) {
		t.Fatalf("no scope: status %d, scope %x", rec.Code, config.scopeID)
	}
	config.calls = nil
	for _, query := range []string{"scopeId=mine", "scopeId=" + testScopeID + "&limit=0", "scopeId=" + testScopeID + "&limit=101", "scopeId=" + testScopeID + "&cursor=!!"} {
		rec := do(router, request{method: http.MethodGet, path: "/v1/config/revisions?" + query, cookie: cookie})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", query, rec.Code)
		}
	}
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached by invalid requests: %v", config.calls)
	}
}

// What the store refuses, and how the API says so.
func TestConfigErrors(t *testing.T) {
	router, config, _, cookie := newConfigRouter(t)
	secret := "ghp_" + strings.Repeat("x", 36)
	rejection := &configrepo.RejectedError{Violations: []configrepo.Violation{
		{Rule: "secret.github-pat", Path: "codex/config.toml", Line: 3},
		{Rule: "path.secret_name", Path: "codex/auth.json"},
		{Rule: "manifest.missing"},
	}}
	for name, tt := range map[string]struct {
		err       error
		status    int
		code      string
		retryable bool
	}{
		"built on a stale head":      {configrepo.ErrParentMismatch, http.StatusConflict, "parent_mismatch", false},
		"a commit that is not there": {configrepo.ErrUnknownCommit, http.StatusUnprocessableEntity, "unknown_commit", false},
		"a revision that is not one": {configrepo.ErrUnknownRevision, http.StatusUnprocessableEntity, "unknown_revision", false},
		"what the head holds":        {configrepo.ErrNothingToRestore, http.StatusUnprocessableEntity, "nothing_to_restore", false},
		"another manifest":           {configrepo.ErrManifestMismatch, http.StatusUnprocessableEntity, "manifest_mismatch", false},
		"the rules changed":          {configrepo.ErrPolicyChanged, http.StatusUnprocessableEntity, "policy_changed", false},
		"too large":                  {configrepo.ErrTooLarge, http.StatusRequestEntityTooLarge, "bundle_too_large", false},
		"cut short":                  {errors.Join(configrepo.ErrIncomplete, errors.New("read tcp: "+secret)), http.StatusBadRequest, "invalid_request", true},
		"the rules are broken":       {rejection, http.StatusUnprocessableEntity, "config_rejected", false},
		"too many at once":           {configrepo.ErrBusy, http.StatusServiceUnavailable, "unavailable", true},
		"the scan could not be done": {configrepo.ErrScanner, http.StatusServiceUnavailable, "unavailable", true},
		"the scan failed, wrapped":   {errors.Join(configrepo.ErrScanner, errors.New("gitleaks: "+secret)), http.StatusServiceUnavailable, "unavailable", true},
		"not allowed":                {authz.ErrForbidden, http.StatusForbidden, "forbidden", false},
		"not there":                  {tenant.ErrNotFound, http.StatusNotFound, "not_found", false},
		"the key was used":           {tenant.ErrKeyReused, http.StatusConflict, "idempotency_key_reused", false},
		"a bad field":                {&tenant.InputError{Field: "gitCommit", Reason: "must be a commit id"}, http.StatusBadRequest, "invalid_request", false},
		"git failed":                 {errors.New("git index-pack: fatal: " + secret), http.StatusServiceUnavailable, "unavailable", true},
		"a revision with a gap":      {telemetry.WithCode(errors.New("git index-pack: fatal: "+secret), telemetry.CodeStoreUnreadable), http.StatusServiceUnavailable, "unavailable", true},
	} {
		config.failWith = tt.err
		for _, rec := range []*httptest.ResponseRecorder{
			upload(router, cookie, bundlePath, strings.NewReader("x"), "application/octet-stream"),
			do(router, request{method: http.MethodPost, path: "/v1/config/revisions", body: publishBody, cookie: cookie, header: withKey}),
			do(router, request{method: http.MethodPost, path: rollbackPath, body: rollbackBody, cookie: cookie, header: withKey}),
		} {
			body := wantError(t, rec, tt.status, tt.code)
			if body.Retryable != tt.retryable {
				t.Errorf("%s: retryable = %v", name, body.Retryable)
			}
			// What went wrong inside is for the log, not the answer.
			if strings.Contains(rec.Body.String(), secret) || strings.Contains(rec.Body.String(), "index-pack") {
				t.Errorf("%s: the answer repeats the error: %s", name, rec.Body)
			}
			if tt.err == rejection {
				if len(body.Violations) != 3 || body.Violations[0] != rejection.Violations[0] || body.Violations[2].Path != "" {
					t.Errorf("violations: %s", rec.Body)
				}
			} else if strings.Contains(rec.Body.String(), "violations") {
				t.Errorf("%s: violations in the answer: %s", name, rec.Body)
			}
		}
	}
}

func (f *fakeConfig) RevisionFiles(_ context.Context, s tenant.Scope, scopeID, id tenant.ID) ([]configrepo.ManifestEntry, error) {
	f.calls = append(f.calls, "RevisionFiles")
	f.scopes = append(f.scopes, s)
	if f.failWith != nil {
		return nil, f.failWith
	}
	if scopeID != mustID(testScopeID) || id != mustID(testRevisionID) {
		return nil, tenant.ErrNotFound
	}
	return []configrepo.ManifestEntry{{Path: "shared/notes.md", SHA256: strings.Repeat("a", 64)}}, nil
}

func TestRollbackRejectsChangedUser(t *testing.T) {
	router, config, _, cookie := newConfigRouter(t)
	rec := do(router, request{method: http.MethodPost, path: rollbackPath, body: rollbackBody, cookie: cookie, header: map[string]string{"Idempotency-Key": testKey, "X-Expected-User-Id": testRevisionID}})
	wantError(t, rec, http.StatusConflict, "session_moved")
	if len(config.calls) != 0 {
		t.Fatal("unexpected rollback after a change of user")
	}
}

// expecting sends a rollback with these X-Expected-User-Id headers, one
// header for each value.
func expecting(h http.Handler, cookie *http.Cookie, ids ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, rollbackPath, strings.NewReader(rollbackBody))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", testKey)
	for _, id := range ids {
		r.Header.Add("X-Expected-User-Id", id)
	}
	r.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// The header is a precondition on who the session's person is: it lets a
// rollback through for that person and nobody else, and gives nothing.
func TestRollbackExpectsTheSessionsUser(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	p := fake.principal()
	user, tenantID := tenant.FormatID(p.UserID), tenant.FormatID(p.TenantID)

	// The person the session is of: the rollback is made, in the
	// session's name.
	rec := expecting(router, cookie, user)
	if rec.Code != http.StatusAccepted || len(config.calls) != 1 || config.calls[0] != "Rollback" || config.scopes[0] != p.Scope() {
		t.Fatalf("the session's user: status %d, calls %v (%s)", rec.Code, config.calls, rec.Body)
	}
	// Anything else is not that person: another id (the session's
	// tenant is one), nothing, and the header twice, even with the
	// right id both times.
	config.calls = nil
	for name, ids := range map[string][]string{
		"the tenant of the session": {tenantID},
		"empty":                     {""},
		"twice":                     {user, user},
		"the user and another":      {user, tenantID},
		"one header, two ids":       {user + ", " + user},
	} {
		rec := expecting(router, cookie, ids...)
		body := wantError(t, rec, http.StatusConflict, "session_moved")
		if body.Retryable || strings.Contains(rec.Body.String(), user) {
			t.Errorf("%s: retryable %v, body %s", name, body.Retryable, rec.Body)
		}
	}
	if len(config.calls) != 0 {
		t.Fatalf("a rollback was made for somebody the request did not expect: %v", config.calls)
	}
	// The header is not who the request is from: without a session it
	// is a request without a session.
	r := httptest.NewRequest(http.MethodPost, rollbackPath, strings.NewReader(rollbackBody))
	r.Header.Set("Idempotency-Key", testKey)
	r.Header.Set("X-Expected-User-Id", user)
	bare := httptest.NewRecorder()
	router.ServeHTTP(bare, r)
	wantError(t, bare, http.StatusUnauthorized, "unauthenticated")
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached without a session: %v", config.calls)
	}
}

func TestRevisionFiles(t *testing.T) {
	router, config, fake, cookie := newConfigRouter(t)
	files := func(id, query string) *httptest.ResponseRecorder {
		return do(router, request{method: http.MethodGet, path: "/v1/config/revisions/" + id + "/files" + query, cookie: cookie})
	}
	rec := files(testRevisionID, "?scopeId="+testScopeID)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	// A path and a hash for each file, and nothing else of it.
	if want := `{"items":[{"path":"shared/notes.md","sha256":"` + strings.Repeat("a", 64) + `"}]}`; strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("answer: %s, want %s", rec.Body, want)
	}
	if len(config.calls) != 1 || config.scopes[0] != fake.principal().Scope() {
		t.Fatalf("calls %v as %+v", config.calls, config.scopes)
	}
	// What is not a revision of a scope does not reach the store.
	config.calls = nil
	for name, rec := range map[string]*httptest.ResponseRecorder{
		"no scope":                  files(testRevisionID, ""),
		"an empty scope":            files(testRevisionID, "?scopeId="),
		"a scope that is not an id": files(testRevisionID, "?scopeId=mine"),
		"a revision that is no id":  files("head", "?scopeId="+testScopeID),
	} {
		if body := wantError(t, rec, http.StatusBadRequest, "invalid_request"); body.Retryable {
			t.Errorf("%s: retryable", name)
		}
	}
	if len(config.calls) != 0 {
		t.Fatalf("the store was reached by invalid requests: %v", config.calls)
	}
	// A revision of another scope, or a scope that cannot be read, is
	// not there. Which of the two is not said.
	wantError(t, files(testRevisionID, "?scopeId="+testParentID), http.StatusNotFound, "not_found")
	wantError(t, files(testParentID, "?scopeId="+testScopeID), http.StatusNotFound, "not_found")

	// What the store refuses. A revision that does not verify is not a
	// thing to ask for again; the answer does not say which check it was.
	for name, tt := range map[string]struct {
		err       error
		status    int
		code      string
		retryable bool
	}{
		"not allowed":                 {authz.ErrForbidden, http.StatusForbidden, "forbidden", false},
		"a row that is not signed":    {fmt.Errorf("%w: signature", configrepo.ErrRevisionUnverified), http.StatusServiceUnavailable, "revision_unverified", false},
		"a manifest that is not ours": {fmt.Errorf("%w: manifest_hash", configrepo.ErrRevisionUnverified), http.StatusServiceUnavailable, "revision_unverified", false},
		"git failed":                  {errors.New("configrepo: read manifest: git cat-file: fatal"), http.StatusServiceUnavailable, "unavailable", true},
		"no answer in time":           {context.DeadlineExceeded, http.StatusServiceUnavailable, "unavailable", true},
	} {
		config.failWith = tt.err
		rec := files(testRevisionID, "?scopeId="+testScopeID)
		wantError(t, rec, tt.status, tt.code)
		// The field itself, not what a missing one would be read as: the
		// console tries again unless the answer says false.
		var body struct {
			Retryable *bool `json:"retryable"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Retryable == nil || *body.Retryable != tt.retryable {
			t.Errorf("%s: the answer does not say retryable %v: %s", name, tt.retryable, rec.Body)
		}
		for _, inside := range []string{"signature", "manifest", "cat-file", "items"} {
			if strings.Contains(rec.Body.String(), inside) {
				t.Errorf("%s: the answer says %q: %s", name, inside, rec.Body)
			}
		}
	}
}

type sqlFailure struct{ text string }

func (e sqlFailure) Error() string    { return e.text }
func (e sqlFailure) SQLState() string { return "53300" }

// docs/runbooks/RECOVERY.md sends the operator from a 503 to the
// `request failed` line of the same traceId. That line names the cause by
// a class of a fixed list, and nothing of the error's own text (ADR-024).
func TestAFailureIsLoggedByItsClass(t *testing.T) {
	var logs bytes.Buffer
	fake, config := newFakeIdentity(), &fakeConfig{}
	fake.sessions[testToken] = fake.principal()
	router := NewRouter(Options{Identity: fake, Tenants: newFakeTenants(), Config: config, Policy: authz.RolePolicy{},
		Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}
	secret := "ghp_" + strings.Repeat("x", 36)
	inside := "/srv/aeos/config/repos " + secret
	for name, tt := range map[string]struct {
		err   error
		class string
	}{
		"the head is not in the repository": {telemetry.WithCode(errors.New("configrepo: the head "+inside+" is not in the repository"), telemetry.CodeHeadMissing), "store.head_missing"},
		"a commit of a rollback is missing": {telemetry.WithCode(errors.New(inside), telemetry.CodeCommitMissing), "store.commit_missing"},
		"the repository cannot be read":     {telemetry.WithCode(&gitexec.Error{Command: "cat-file", Stderr: "fatal: " + inside, Err: errors.New("exit status 128")}, telemetry.CodeStoreUnreadable), "store.unreadable"},
		"the scan failed":                   {fmt.Errorf("%w: gitleaks said %s", configrepo.ErrScanner, inside), "scan.failed"},
		"the scan ran out of time":          {telemetry.WithCode(fmt.Errorf("%w: %s", configrepo.ErrScanner, inside), telemetry.CodeScanTimeout), "scan.timeout"},
		"not every file was scanned":        {fmt.Errorf("%s: %w", inside, &configrepo.NotScannedError{Missed: 2, Files: 9, First: 4}), `scan.failed","notScanned":2,"files":9,"firstNotScanned":4}` + "\n"},
		"the commit was not scanned":        {fmt.Errorf("%s: %w", inside, &configrepo.NotScannedError{Files: 9, Commit: true}), `scan.failed","commitNotScanned":true}` + "\n"},
		"git failed":                        {&gitexec.Error{Command: "index-pack", Stderr: "fatal: " + inside, Err: errors.New("exit status 128")}, "git.failed"},
		"the database refused":              {fmt.Errorf("publish: %w", sqlFailure{inside}), "db.53300"},
		"the disk is full":                  {&fs.PathError{Op: "write", Path: inside, Err: syscall.ENOSPC}, "fs.no_space"},
		"anything else":                     {errors.New(inside), "internal"},
	} {
		logs.Reset()
		config.failWith = tt.err
		rec := upload(router, cookie, bundlePath, strings.NewReader("x"), "application/octet-stream")
		body := wantError(t, rec, http.StatusServiceUnavailable, "unavailable")
		want := `"msg":"request failed","traceId":"` + body.TraceID + `","errorClass":"` + tt.class
		if !strings.HasSuffix(tt.class, "\n") {
			want += `"}`
		}
		if out := logs.String(); !strings.Contains(out, want) {
			t.Errorf("%s: the log lacks %s:\n%s", name, want, out)
		}
		for _, raw := range []string{secret, "/srv/", "gitleaks said", "index-pack", "is not in the repository"} {
			if strings.Contains(logs.String(), raw) || strings.Contains(rec.Body.String(), raw) {
				t.Errorf("%s: the log or the answer repeats the error (%q):\n%s\n%s", name, raw, logs.String(), rec.Body)
			}
		}
	}

	// A 503 that only says "busy" is not a failure and has no such line:
	// the runbook tells the two apart by the answer's message
	// (docs/runbooks/RECOVERY.md, "올리기가 503이다").
	logs.Reset()
	config.failWith = configrepo.ErrBusy
	rec := upload(router, cookie, bundlePath, strings.NewReader("x"), "application/octet-stream")
	if body := wantError(t, rec, http.StatusServiceUnavailable, "unavailable"); body.Message != "The server is busy. Try again." || strings.Contains(logs.String(), "request failed") {
		t.Errorf("busy: the answer says %q and the log:\n%s", body.Message, logs.String())
	}
}
