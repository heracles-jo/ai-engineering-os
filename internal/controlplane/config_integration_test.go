//go:build integration

package controlplane_test

import (
	"bytes"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/configrepo"
	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// The repository of a scope lost a file that the next revision has too. The
// API answers 503, the head stays where it was, and the same request with the
// same Idempotency-Key publishes when the file is back.
func TestWhatTheRepositoryLostOverHTTP(t *testing.T) {
	db, root := testdb.New(t), t.TempDir()
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := configrepo.InitKeys(root)
	if err != nil {
		t.Fatal(err)
	}
	store, err := configrepo.Open(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	config, err := configrepo.NewService(db.App, authz.RolePolicy{}, store, signer, nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(controlplane.NewRouter(controlplane.Options{
		Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Config: config, Policy: authz.RolePolicy{},
	}))
	defer server.Close()
	code, _, err := identity.IssueSetupCode(t.Context(), db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	alice := newClient(t, server.URL)
	tenantID := alice.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"`+code+`","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`, http.StatusOK, "")["tenant"].(map[string]any)["id"].(string)
	own := func() map[string]any {
		return alice.want(http.MethodGet, "/v1/config/scopes", "", http.StatusOK, "")["items"].([]any)[0].(map[string]any)
	}
	scope := own()["id"].(string)

	author := spectest.NewAuthor(t)
	// sent uploads a revision on parent and returns the request that publishes
	// it.
	sent := func(parent, parentID string, files map[string]string) (commit, body string) {
		t.Helper()
		commit, hash := author.Commit(parent, files)
		author.Git(nil, "update-ref", "refs/heads/main", commit)
		bundle := filepath.Join(t.TempDir(), "revision.bundle")
		args := []string{"bundle", "create", "--quiet", bundle, "refs/heads/main"}
		if parent != "" {
			args = append(args, "^"+parent)
		}
		author.Git(nil, args...)
		raw, err := os.ReadFile(bundle)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := alice.http.Post(server.URL+"/v1/config/scopes/"+scope+"/bundles", "application/octet-stream", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if answer, _ := io.ReadAll(resp.Body); resp.StatusCode != http.StatusCreated {
			t.Fatalf("upload = %d %s", resp.StatusCode, answer)
		}
		return commit, `{"scopeId":"` + scope + `","expectedParent":"` + parentID + `","manifestHash":"` + hex.EncodeToString(hash[:]) + `","gitCommit":"` + commit + `"}`
	}
	publish := func(key, body string) (int, map[string]any, http.Header) {
		return alice.send(http.MethodPost, "/v1/config/revisions", key, body)
	}
	first, body := sent("", "", map[string]string{"sub/a.md": "kept\n", "b.md": "first\n"})
	status, head, _ := publish("the-first-revision-1", body)
	if status != http.StatusAccepted {
		t.Fatalf("publish = %d %v", status, head)
	}
	second, body := sent(first, head["id"].(string), map[string]string{"sub/a.md": "kept\n", "b.md": "second\n"})

	repo, lost := filepath.Join(root, "repos", tenantID, scope+".git"), author.Git(nil, "rev-parse", first+":sub/a.md")
	packs := filepath.Join(repo, "objects", "pack")
	away := filepath.Join(t.TempDir(), "away")
	if err := os.Rename(packs, away); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(away, "*.pack"))
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("git", "--git-dir", repo, "unpack-objects", "-q")
		cmd.Stdin = bytes.NewReader(raw)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	at := filepath.Join(repo, "objects", lost[:2], lost[2:])
	if err := os.Rename(at, filepath.Join(away, lost)); err != nil {
		t.Fatal(err)
	}

	const key = "the-second-revision-1"
	for range 2 {
		status, answer, header := publish(key, body)
		if status != http.StatusServiceUnavailable || answer["code"] != "unavailable" || answer["retryable"] != true || answer["violations"] != nil || header.Get("Idempotency-Replayed") != "" {
			t.Errorf("publish = %d %v", status, answer)
		}
		if now := own()["head"].(map[string]any); now["id"] != head["id"] {
			t.Errorf("the head is %v", now)
		}
		if list := alice.want(http.MethodGet, "/v1/config/revisions?scopeId="+scope, "", http.StatusOK, "")["items"].([]any); len(list) != 1 {
			t.Errorf("revisions: %v", list)
		}
	}
	if err := os.Rename(filepath.Join(away, lost), at); err != nil {
		t.Fatal(err)
	}
	status, done, _ := publish(key, body)
	if status != http.StatusAccepted || done["revision"].(map[string]any)["gitCommit"] != second {
		t.Fatalf("the file is back: %d %v", status, done)
	}
	if status, again, header := publish(key, body); status != http.StatusAccepted || again["id"] != done["id"] || !strings.EqualFold(header.Get("Idempotency-Replayed"), "true") {
		t.Errorf("the same request again: %d %v", status, again)
	}
}
