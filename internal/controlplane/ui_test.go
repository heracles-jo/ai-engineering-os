package controlplane

import (
	"net/http"
	"strings"
	"testing"
)

// console stands for internal/webui: it says which path it was asked for.
var console = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Console", "yes")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_, _ = w.Write([]byte("console " + r.URL.Path))
})

func TestPathsOutsideTheAPIAreTheConsoles(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake, UI: console})
	for _, path := range []string{"/", "/overview", "/workers", "/login", "/_next/static/chunks/a.js", "/v1x", "/v", "/healthz/x", "/v2/session"} {
		rec := do(router, request{method: http.MethodGet, path: path})
		if rec.Code != http.StatusOK || rec.Body.String() != "console "+path {
			t.Errorf("GET %s = %d %q, want the console", path, rec.Code, rec.Body.String())
		}
	}
	// The console takes no writes, and neither do the probes.
	for _, path := range []string{"/", "/overview", "/healthz", "/readyz"} {
		rec := do(router, request{method: http.MethodPost, path: path, body: `{}`})
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, rec.Code)
		}
	}
}

func TestTheConsoleTakesNothingOfTheAPI(t *testing.T) {
	fake := newFakeIdentity()
	router := NewRouter(Options{Identity: fake, UI: console})
	fake.sessions[testToken] = fake.principal()
	valid := &http.Cookie{Name: loopbackCookieName, Value: testToken}

	// Without a session nothing under /v1 is the console's, whatever the
	// path or the method: it is refused as before.
	for _, req := range []request{
		{method: http.MethodGet, path: "/v1"},
		{method: http.MethodGet, path: "/v1/"},
		{method: http.MethodGet, path: "/v1/overview"},
		{method: http.MethodGet, path: "/v1/no/such/path"},
		{method: http.MethodGet, path: "/v1/index.html"},
		{method: http.MethodDelete, path: "/v1/session"},
	} {
		rec := do(router, req)
		if rec.Header().Get("X-Console") != "" {
			t.Errorf("%s %s was answered by the console", req.method, req.path)
		}
		wantError(t, rec, http.StatusUnauthorized, "unauthenticated")
	}
	// With one, what the API does not have is the API's 404.
	for _, c := range []struct {
		req    request
		status int
		code   string
	}{
		{request{method: http.MethodGet, path: "/v1/overview", cookie: valid}, http.StatusNotFound, "not_found"},
		{request{method: http.MethodGet, path: "/v1/", cookie: valid}, http.StatusNotFound, "not_found"},
		{request{method: http.MethodGet, path: "/v1/index.html", cookie: valid}, http.StatusNotFound, "not_found"},
		{request{method: http.MethodGet, path: "/v1/auth/login"}, http.StatusUnauthorized, "unauthenticated"},
	} {
		rec := do(router, c.req)
		if rec.Header().Get("X-Console") != "" {
			t.Errorf("%s %s was answered by the console", c.req.method, c.req.path)
		}
		wantError(t, rec, c.status, c.code)
	}
	// A path that is one of the API's or a probe's only once it is decoded
	// matches no route. It is not handed to the console.
	for _, path := range []string{"/v1%2Fsession", "/%76%31/session", "/%76%31", "/v1%2f", "/%68ealthz", "/ready%7A"} {
		rec := do(router, request{method: http.MethodGet, path: path})
		if rec.Header().Get("X-Console") != "" {
			t.Errorf("GET %s was answered by the console", path)
		}
		wantError(t, rec, http.StatusNotFound, "not_found")
	}
	// The probes are not the console's.
	rec := do(router, request{method: http.MethodGet, path: "/healthz"})
	if rec.Code != http.StatusOK || rec.Header().Get("X-Console") != "" || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("GET /healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestWithoutAConsoleThosePathsAreAbsent(t *testing.T) {
	router := NewRouter(Options{Identity: newFakeIdentity()})
	for _, path := range []string{"/", "/overview", "/_next/static/chunks/a.js"} {
		rec := do(router, request{method: http.MethodGet, path: path})
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, rec.Code)
		}
	}
}
