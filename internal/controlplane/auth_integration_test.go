//go:build integration

package controlplane_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

const passphrase = "correct horse battery staple"

var fastParams = identity.HashParams{Memory: 64, Time: 1, Parallelism: 1}

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, base string) *client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &client{t: t, base: base, http: &http.Client{Jar: jar}}
}

// call sends a request and returns the status, the decoded JSON body and the
// response headers.
func (c *client) call(method, path, body string) (int, map[string]any, http.Header) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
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

func (c *client) want(method, path, body string, status int, code string) map[string]any {
	c.t.Helper()
	got, decoded, _ := c.call(method, path, body)
	if got != status || (code != "" && decoded["code"] != code) {
		c.t.Fatalf("%s %s = %d %v, want %d %s", method, path, got, decoded, status, code)
	}
	return decoded
}

// The whole path against a real database: first identity, session, logout,
// login, lockout.
func TestSignInOverHTTP(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	svc, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(controlplane.NewRouter(controlplane.Options{Identity: svc}))
	defer server.Close()
	browser := newClient(t, server.URL)

	browser.want(http.MethodGet, "/readyz", "", http.StatusOK, "")
	browser.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")
	browser.want(http.MethodPost, "/v1/auth/login", `{"loginName":"alice","passphrase":"`+passphrase+`"}`, http.StatusUnauthorized, "invalid_credentials")
	browser.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"aaaa-aaaa-aaaa-aaaa-aaaa-aaaa-aaaa-aaaa","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`,
		http.StatusUnauthorized, "invalid_setup_code")

	code, _, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	setup := func(pass string) string {
		return `{"code":"` + code + `","loginName":"alice","displayName":"Alice Kim","passphrase":"` + pass + `"}`
	}
	browser.want(http.MethodPost, "/v1/auth/setup", setup("too short"), http.StatusBadRequest, "invalid_request")
	created := browser.want(http.MethodPost, "/v1/auth/setup", setup(passphrase), http.StatusOK, "")
	if user := created["user"].(map[string]any); user["loginName"] != "alice" || created["role"] != "owner" {
		t.Fatalf("unexpected setup response: %v", created)
	}
	browser.want(http.MethodPost, "/v1/auth/setup", setup(passphrase), http.StatusUnauthorized, "invalid_setup_code")

	// The cookie from setup is a working session.
	session := browser.want(http.MethodGet, "/v1/session", "", http.StatusOK, "")
	if tenant := session["tenant"].(map[string]any); tenant["type"] != "personal" {
		t.Fatalf("unexpected session: %v", session)
	}
	browser.want(http.MethodGet, "/v1/tasks", "", http.StatusNotFound, "not_found")

	// Another browser has no session.
	other := newClient(t, server.URL)
	other.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")

	// After logout the old cookie value is dead even if replayed.
	var replay []*http.Cookie
	for _, c := range browser.http.Jar.Cookies(mustURL(t, server.URL)) {
		replay = append(replay, &http.Cookie{Name: c.Name, Value: c.Value})
	}
	if len(replay) != 1 {
		t.Fatalf("expected one session cookie, got %d", len(replay))
	}
	if status, _, _ := browser.call(http.MethodPost, "/v1/auth/logout", ""); status != http.StatusNoContent {
		t.Fatalf("logout = %d", status)
	}
	browser.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")
	other.http.Jar.SetCookies(mustURL(t, server.URL), replay)
	other.want(http.MethodGet, "/v1/session", "", http.StatusUnauthorized, "unauthenticated")

	// Login, then five wrong passphrases lock the name. A locked name answers
	// like a wrong passphrase, so the answer does not tell which names exist.
	login := func(pass string) string { return `{"loginName":"alice","passphrase":"` + pass + `"}` }
	browser.want(http.MethodPost, "/v1/auth/login", login(passphrase), http.StatusOK, "")
	browser.want(http.MethodGet, "/v1/session", "", http.StatusOK, "")
	attacker := newClient(t, server.URL)
	for range 5 {
		attacker.want(http.MethodPost, "/v1/auth/login", login("wrong passphrase!"), http.StatusUnauthorized, "invalid_credentials")
	}
	locked := attacker.want(http.MethodPost, "/v1/auth/login", login(passphrase), http.StatusUnauthorized, "invalid_credentials")
	unknown := attacker.want(http.MethodPost, "/v1/auth/login", `{"loginName":"nobody","passphrase":"`+passphrase+`"}`, http.StatusUnauthorized, "invalid_credentials")
	if locked["message"] != unknown["message"] || locked["retryable"] != unknown["retryable"] {
		t.Fatalf("a locked name and an unknown name answer differently: %v / %v", locked, unknown)
	}
	// The lock stops new sign-ins, not the session that already exists.
	browser.want(http.MethodGet, "/v1/session", "", http.StatusOK, "")
}

func TestReadinessFollowsTheDatabase(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	svc, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(controlplane.NewRouter(controlplane.Options{Identity: svc}))
	defer server.Close()
	c := newClient(t, server.URL)
	if body := c.want(http.MethodGet, "/readyz", "", http.StatusOK, ""); body["status"] != "ready" {
		t.Fatalf("readyz body = %v", body)
	}

	// A database without the schema is not ready.
	unmigrated, err := pgxpool.New(ctx, os.Getenv("AEOS_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer unmigrated.Close()
	bare, err := identity.NewService(unmigrated, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	bareServer := httptest.NewServer(controlplane.NewRouter(controlplane.Options{Identity: bare}))
	defer bareServer.Close()
	if body := newClient(t, bareServer.URL).want(http.MethodGet, "/readyz", "", http.StatusServiceUnavailable, ""); body["status"] != "unavailable" {
		t.Fatalf("readyz body on an unmigrated database = %v", body)
	}

	// Nor is a database that stopped answering. Liveness is unaffected.
	db.App.Close()
	c.want(http.MethodGet, "/readyz", "", http.StatusServiceUnavailable, "")
	c.want(http.MethodGet, "/healthz", "", http.StatusOK, "")
	c.want(http.MethodPost, "/v1/auth/login", `{"loginName":"alice","passphrase":"`+passphrase+`"}`, http.StatusServiceUnavailable, "unavailable")
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
