package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

const (
	testPassphrase = "correct horse battery staple"
	testCode       = "abcd-efgh-ijkl-mnop-qrst-uvwx-yz23-4567"
	testToken      = "dGVzdC10b2tlbi10aGF0LWlzLW5vdC1yZWFsLXZhbHVlLTAwMDA"
	switchedToken  = "dGVzdC10b2tlbi1hZnRlci1hLXRlbmFudC1zd2l0Y2gtMDAwMDE"
)

// fakeIdentity stands in for the database-backed service.
type fakeIdentity struct {
	readyErr  error
	failWith  error // returned by RedeemSetupCode and Login when set
	authErr   error // returned by Authenticate instead of the lookup
	sessions  map[string]identity.Principal
	calls     []string
	gotSetup  identity.SetupInput
	loggedOut []string

	// mu guards sessions for the tests that change them while a stream
	// of events is open. auths and checks count the two ways a session
	// is resolved.
	mu     sync.Mutex
	auths  atomic.Int64
	checks atomic.Int64
	// unbounded counts the checks that had no limit of time; longest is
	// the longest limit one had, in nanoseconds.
	unbounded atomic.Int64
	longest   atomic.Int64
	// checked, when set, is called by each Check with its number once
	// the session was read, before the answer goes back: a look that
	// takes its time, and what happens to the session meanwhile.
	checked func(n int64)
}

// put makes token resolve to p; with ok false it resolves to nothing.
func (f *fakeIdentity) put(token string, p identity.Principal, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if ok {
		f.sessions[token] = p
	} else {
		delete(f.sessions, token)
	}
}

func newFakeIdentity() *fakeIdentity {
	return &fakeIdentity{sessions: map[string]identity.Principal{}}
}

func (f *fakeIdentity) principal() identity.Principal {
	return identity.Principal{
		UserID: [16]byte{1}, TenantID: [16]byte{2}, SessionID: [16]byte{3},
		LoginName: "alice", DisplayName: "Alice Kim", TenantName: "Alice Kim", TenantType: "personal",
		Role: "owner", ExpiresAt: time.Now().Add(12 * time.Hour),
	}
}

func (f *fakeIdentity) open() (identity.Session, error) {
	if f.failWith != nil {
		return identity.Session{}, f.failWith
	}
	f.sessions[testToken] = f.principal()
	return identity.Session{Token: testToken, Principal: f.principal()}, nil
}

func (f *fakeIdentity) Ready(context.Context) error { return f.readyErr }

func (f *fakeIdentity) RedeemSetupCode(_ context.Context, in identity.SetupInput) (identity.Session, error) {
	f.calls = append(f.calls, "setup")
	f.gotSetup = in
	return f.open()
}

func (f *fakeIdentity) Login(context.Context, string, string) (identity.Session, error) {
	f.calls = append(f.calls, "login")
	return f.open()
}

func (f *fakeIdentity) Authenticate(_ context.Context, token string) (identity.Principal, error) {
	f.auths.Add(1)
	return f.resolve(token)
}

func (f *fakeIdentity) resolve(token string) (identity.Principal, error) {
	if f.authErr != nil {
		return identity.Principal{}, f.authErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.sessions[token]
	if !ok {
		return identity.Principal{}, identity.ErrUnauthenticated
	}
	return p, nil
}

// Check answers like Authenticate and counts the calls: a test of the
// event stream reads how often the session was looked at without use.
func (f *fakeIdentity) Check(ctx context.Context, token string) (identity.Principal, error) {
	n := f.checks.Add(1)
	if until, limited := ctx.Deadline(); !limited {
		f.unbounded.Add(1)
	} else if d := int64(time.Until(until)); d > f.longest.Load() {
		f.longest.Store(d)
	}
	p, err := f.resolve(token)
	f.mu.Lock()
	checked := f.checked
	f.mu.Unlock()
	if checked != nil {
		checked(n)
	}
	return p, err
}

func (f *fakeIdentity) Logout(_ context.Context, token string) error {
	f.loggedOut = append(f.loggedOut, token)
	delete(f.sessions, token)
	return nil
}

func (f *fakeIdentity) SwitchTenant(_ context.Context, token string, tenantID tenant.ID) (identity.Session, error) {
	f.calls = append(f.calls, "switch")
	if f.failWith != nil {
		return identity.Session{}, f.failWith
	}
	p, ok := f.sessions[token]
	if !ok {
		return identity.Session{}, identity.ErrUnauthenticated
	}
	delete(f.sessions, token)
	p.TenantID, p.TenantName, p.TenantType = tenantID, "Acme", "organization"
	f.sessions[switchedToken] = p
	return identity.Session{Token: switchedToken, Principal: p}, nil
}

// --- helpers -----------------------------------------------------------------

type request struct {
	method, path, body string
	header             map[string]string
	cookie             *http.Cookie
}

func do(h http.Handler, req request) *httptest.ResponseRecorder {
	r := httptest.NewRequest(req.method, req.path, strings.NewReader(req.body))
	if req.body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	for k, v := range req.header {
		r.Header.Set(k, v)
	}
	if req.cookie != nil {
		r.AddCookie(req.cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func wantError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) errorBody {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, status, rec.Body)
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body is not JSON: %v (%s)", err, rec.Body)
	}
	if body.Code != code || body.Message == "" || len(body.TraceID) != 32 {
		t.Fatalf("error body = %+v, want code %q with a message and a traceId", body, code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	return body
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder, name string) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s cookie in the response", name)
	return nil
}

const loginBody = `{"loginName":"alice","passphrase":"` + testPassphrase + `"}`

// --- tests -------------------------------------------------------------------

func TestAPIRequiresASession(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake})
	fake.sessions[testToken] = fake.principal()
	valid := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	// Implemented or not, nothing under /v1 answers without a session.
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/session"},
		{method: http.MethodPost, path: "/v1/auth/logout"},
		{method: http.MethodGet, path: "/v1/tasks"},
		{method: http.MethodPost, path: "/v1/config/revisions", body: `{}`},
		{method: http.MethodGet, path: "/v1/no/such/path"},
		{method: http.MethodDelete, path: "/v1/session"},
	} {
		rec := do(router, req)
		wantError(t, rec, http.StatusUnauthorized, "unauthenticated")
	}

	// A cookie that does not resolve is refused. The response sets no
	// cookie: after a tenant switch a late 401 for the old cookie must
	// not delete the new one.
	rec := do(router, request{method: http.MethodGet, path: "/v1/session", cookie: &http.Cookie{Name: loopbackCookieName, Value: "forged"}})
	wantError(t, rec, http.StatusUnauthorized, "unauthenticated")
	if cookies := rec.Result().Cookies(); len(cookies) != 0 {
		t.Fatalf("a 401 set a cookie: %v", cookies)
	}
	// The cookie of the other mode is not read.
	rec = do(router, request{method: http.MethodGet, path: "/v1/session", cookie: &http.Cookie{Name: secureCookieName, Value: testToken}})
	wantError(t, rec, http.StatusUnauthorized, "unauthenticated")

	// With a session: the session resource answers, the rest is absent.
	rec = do(router, request{method: http.MethodGet, path: "/v1/session", cookie: valid})
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/session = %d, want 200 (%s)", rec.Code, rec.Body)
	}
	var body sessionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.User.LoginName != "alice" || body.Tenant.Type != "personal" || body.Role != "owner" ||
		body.User.ID != "01000000-0000-0000-0000-000000000000" || body.ExpiresAt.IsZero() {
		t.Fatalf("unexpected session body: %+v", body)
	}
	for _, path := range []string{"/v1/tasks", "/v1/workers", "/v1/no/such/path"} {
		wantError(t, do(router, request{method: http.MethodGet, path: path, cookie: valid}), http.StatusNotFound, "not_found")
	}

	// A database failure is not reported as "not signed in".
	fake.authErr = errors.New("connection refused to 10.0.0.5")
	rec = do(router, request{method: http.MethodGet, path: "/v1/session", cookie: valid})
	body503 := wantError(t, rec, http.StatusServiceUnavailable, "unavailable")
	if !body503.Retryable || strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Fatalf("503 body = %s; want retryable and no internal detail", rec.Body)
	}
}

func TestLoginSetsTheSessionCookie(t *testing.T) {
	for _, tt := range []struct {
		name       string
		secure     bool
		cookieName string
	}{
		{"loopback http", false, "aeos_session"},
		{"https", true, "__Host-aeos_session"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeIdentity()
			router := NewRouter(Options{Identity: fake, CookieSecure: tt.secure})
			rec := do(router, request{method: http.MethodPost, path: "/v1/auth/login", body: loginBody})
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
			}
			c := sessionCookie(t, rec, tt.cookieName)
			if c.Value != testToken || !c.HttpOnly || c.Secure != tt.secure || c.SameSite != http.SameSiteLaxMode ||
				c.Path != "/" || c.Domain != "" || c.MaxAge <= 0 || c.MaxAge > int((12*time.Hour).Seconds()) {
				t.Fatalf("unexpected cookie attributes: %+v", c)
			}
			// The token travels in the cookie only.
			if strings.Contains(rec.Body.String(), testToken) {
				t.Fatal("the response body contains the session token")
			}
			if rec.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("the login response may be cached")
			}

			out := do(router, request{method: http.MethodPost, path: "/v1/auth/logout", cookie: &http.Cookie{Name: tt.cookieName, Value: testToken}})
			if out.Code != http.StatusNoContent {
				t.Fatalf("logout = %d (%s)", out.Code, out.Body)
			}
			if cleared := sessionCookie(t, out, tt.cookieName); cleared.MaxAge >= 0 || cleared.Value != "" || cleared.Secure != tt.secure {
				t.Fatalf("logout did not clear the cookie: %+v", cleared)
			}
			if len(fake.loggedOut) != 1 || fake.loggedOut[0] != testToken {
				t.Fatalf("Logout calls = %v", fake.loggedOut)
			}
			after := do(router, request{method: http.MethodGet, path: "/v1/session", cookie: &http.Cookie{Name: tt.cookieName, Value: testToken}})
			wantError(t, after, http.StatusUnauthorized, "unauthenticated")
		})
	}
}

func TestSetupPassesFieldsAndSetsTheCookie(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake})
	body := `{"code":"` + testCode + `","loginName":"alice","displayName":"Alice Kim","passphrase":"` + testPassphrase + `"}`
	rec := do(router, request{method: http.MethodPost, path: "/v1/auth/setup", body: body})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d (%s)", rec.Code, rec.Body)
	}
	want := identity.SetupInput{Code: testCode, LoginName: "alice", DisplayName: "Alice Kim", Passphrase: testPassphrase}
	if fake.gotSetup != want {
		t.Fatalf("RedeemSetupCode got %+v", fake.gotSetup)
	}
	sessionCookie(t, rec, loopbackCookieName)
}

func TestSignInFailuresMapToTheContract(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		status     int
		code       string
		retryable  bool
		retryAfter string
	}{
		{"wrong credentials", identity.ErrInvalidCredentials, http.StatusUnauthorized, "invalid_credentials", false, ""},
		{"bad setup code", identity.ErrInvalidSetupCode, http.StatusUnauthorized, "invalid_setup_code", false, ""},
		{"rejected field", &identity.InputError{Field: "passphrase", Reason: "must be 12 to 256 characters"}, http.StatusBadRequest, "invalid_request", false, ""},
		{"busy", identity.ErrBusy, http.StatusServiceUnavailable, "unavailable", true, ""},
		{"database error", errors.New(`pq: password authentication failed for user "aeos_app_login"`), http.StatusServiceUnavailable, "unavailable", true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeIdentity()
			fake.failWith = tt.err
			router := NewRouter(Options{Identity: fake})
			for _, req := range []request{
				{method: http.MethodPost, path: "/v1/auth/login", body: loginBody},
				{method: http.MethodPost, path: "/v1/auth/setup", body: `{"code":"` + testCode + `","passphrase":"` + testPassphrase + `"}`},
			} {
				rec := do(router, req)
				body := wantError(t, rec, tt.status, tt.code)
				if body.Retryable != tt.retryable || rec.Header().Get("Retry-After") != tt.retryAfter {
					t.Fatalf("retryable = %v, Retry-After = %q", body.Retryable, rec.Header().Get("Retry-After"))
				}
				if len(rec.Result().Cookies()) != 0 {
					t.Fatal("a failed sign-in set a cookie")
				}
				for _, leak := range []string{testPassphrase, testCode, "aeos_app_login", "pq:"} {
					if strings.Contains(rec.Body.String(), leak) {
						t.Fatalf("the error body repeats %q: %s", leak, rec.Body)
					}
				}
			}
		})
	}
}

func TestRequestBodiesAreValidated(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake})
	for name, req := range map[string]request{
		"no content type":   {method: http.MethodPost, path: "/v1/auth/login", body: loginBody, header: map[string]string{"Content-Type": ""}},
		"form content type": {method: http.MethodPost, path: "/v1/auth/login", body: "loginName=alice", header: map[string]string{"Content-Type": "application/x-www-form-urlencoded"}},
		"text content type": {method: http.MethodPost, path: "/v1/auth/login", body: loginBody, header: map[string]string{"Content-Type": "text/plain"}},
		"not json":          {method: http.MethodPost, path: "/v1/auth/login", body: "{"},
		"unknown field":     {method: http.MethodPost, path: "/v1/auth/login", body: `{"loginName":"alice","passphrase":"x","tenantId":"1"}`},
		"array":             {method: http.MethodPost, path: "/v1/auth/login", body: `[]`},
		"two objects":       {method: http.MethodPost, path: "/v1/auth/login", body: loginBody + loginBody},
		"too large":         {method: http.MethodPost, path: "/v1/auth/login", body: `{"loginName":"` + strings.Repeat("a", maxBodyBytes) + `"}`},
		"setup unknown":     {method: http.MethodPost, path: "/v1/auth/setup", body: `{"code":"x","passphrase":"y","userId":"1"}`},
	} {
		rec := do(router, req)
		wantError(t, rec, http.StatusBadRequest, "invalid_request")
		if strings.Contains(rec.Body.String(), "alice") {
			t.Errorf("%s: the error body repeats the input", name)
		}
	}
	if len(fake.calls) != 0 {
		t.Fatalf("an invalid request reached the identity service: %v", fake.calls)
	}
}

// A browser on another site must not be able to make this server act, not
// even to sign someone in (login CSRF).
func TestCrossOriginRequestsAreRejected(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake})
	fake.sessions[testToken] = fake.principal()
	valid := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	for name, header := range map[string]map[string]string{
		"cross-site":                {"Sec-Fetch-Site": "cross-site"},
		"same-site, another origin": {"Sec-Fetch-Site": "same-site"},
		"origin of another host":    {"Origin": "https://evil.example"},
	} {
		for _, req := range []request{
			{method: http.MethodPost, path: "/v1/auth/login", body: loginBody, header: header},
			{method: http.MethodPost, path: "/v1/auth/setup", body: `{"code":"x","passphrase":"y"}`, header: header},
			{method: http.MethodPost, path: "/v1/auth/logout", header: header, cookie: valid},
		} {
			rec := do(router, req)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("%s %s: status = %d, want 403", name, req.path, rec.Code)
			}
			wantError(t, rec, http.StatusForbidden, "cross_origin_rejected")
		}
	}
	if len(fake.calls) != 0 || len(fake.loggedOut) != 0 {
		t.Fatalf("a cross-origin request reached the identity service: %v %v", fake.calls, fake.loggedOut)
	}

	// Same-origin browser requests and non-browser clients pass.
	for name, header := range map[string]map[string]string{
		"same-origin":        {"Sec-Fetch-Site": "same-origin"},
		"matching origin":    {"Origin": "http://example.com"},
		"non-browser client": {},
	} {
		rec := do(router, request{method: http.MethodPost, path: "/v1/auth/login", body: loginBody, header: header})
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, want 200 (%s)", name, rec.Code, rec.Body)
		}
	}
	// Reads are not state-changing and are not blocked by origin.
	rec := do(router, request{method: http.MethodGet, path: "/v1/session", cookie: valid, header: map[string]string{"Sec-Fetch-Site": "cross-site"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("cross-site GET = %d, want 200", rec.Code)
	}
}

func TestWrongMethodOnSignInPaths(t *testing.T) {
	router := NewRouter(Options{Identity: newFakeIdentity()})
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1/auth/login"},
		{method: http.MethodGet, path: "/v1/auth/setup"},
		{method: http.MethodPut, path: "/v1/auth/login", body: loginBody},
	} {
		rec := do(router, req)
		wantError(t, rec, http.StatusUnauthorized, "unauthenticated")
	}
}

func TestLogsCarryNoCredentials(t *testing.T) {
	var logs bytes.Buffer
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake, Logger: slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})

	setup := `{"code":"` + testCode + `","loginName":"alice","displayName":"Alice Kim","passphrase":"` + testPassphrase + `"}`
	cookie := &http.Cookie{Name: loopbackCookieName, Value: testToken}
	do(router, request{method: http.MethodPost, path: "/v1/auth/setup", body: setup})
	do(router, request{method: http.MethodPost, path: "/v1/auth/login", body: loginBody})
	do(router, request{method: http.MethodGet, path: "/v1/session", cookie: cookie})
	do(router, request{method: http.MethodGet, path: "/v1/session?token=" + testToken, cookie: cookie})
	do(router, request{method: http.MethodPost, path: "/v1/auth/logout", cookie: cookie})
	fake.failWith = errors.New("database failure: " + testPassphrase)
	do(router, request{method: http.MethodPost, path: "/v1/auth/login", body: loginBody})
	// The method is what the caller sent. The router lets in only the
	// methods it knows; of those the log names the ones the API uses.
	do(router, request{method: http.MethodTrace, path: "/v1/session", cookie: cookie})

	out := logs.String()
	if strings.Count(out, `"msg":"request"`) != 7 {
		t.Fatalf("want 7 request log lines, got:\n%s", out)
	}
	if !strings.Contains(out, `"method":"other"`) || !strings.Contains(out, `"errorClass":"internal"`) {
		t.Errorf("the log lacks the method of the odd request or the class of the failure:\n%s", out)
	}
	for _, secret := range []string{testPassphrase, testCode, testToken, "TRACE", "database failure"} {
		if strings.Contains(out, secret) {
			t.Fatalf("the log contains a credential (%q):\n%s", secret, out)
		}
	}
	for _, want := range []string{`"route":"/v1/auth/login"`, `"route":"/v1/session"`, `"status":200`, `"status":503`, `"traceId":"`} {
		if !strings.Contains(out, want) {
			t.Errorf("the log lacks %s:\n%s", want, out)
		}
	}
}
