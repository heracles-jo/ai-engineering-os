package configrepo

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var (
	testTenant = tenant.ID{0x01, 0x93, 0x00, 0x00, 0x00, 0x00, 0x70, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01}
	testScope  = tenant.ID{0x01, 0x93, 0x00, 0x00, 0x00, 0x00, 0x70, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02}
	testKey    = RepoKey{TenantID: testTenant, ScopeID: testScope}
)

// fakeScanner finds the marker and nothing else. It passes the self-test,
// whose secret begins with the marker.
type fakeScanner struct {
	err   error
	calls int
}

const fakeMarker = "ghp_"

func (f *fakeScanner) scan(_ context.Context, dir string) ([]finding, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	var out []finding
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, fakeMarker) {
				rel, _ := filepath.Rel(dir, path)
				out = append(out, finding{Rule: "fake-token", File: filepath.ToSlash(rel), Line: i + 1})
			}
		}
		return nil
	})
	return out, err
}

// newStore opens a store with the fake scanner.
func newStore(t *testing.T) *Store {
	t.Helper()
	return newStoreWith(t, &fakeScanner{})
}

func newStoreWith(t *testing.T, s scanner) *Store {
	t.Helper()
	root := t.TempDir()
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	if err := prepareRoot(root); err != nil {
		t.Fatal(err)
	}
	store, err := open(context.Background(), root, g, s)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// newRealStore opens a store as the server does: with gitleaks.
func newRealStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// client is a Git working copy, as a Worker or a person's tool would have.
type client struct {
	t   *testing.T
	dir string
}

func newClient(t *testing.T) *client {
	t.Helper()
	c := &client{t: t, dir: t.TempDir()}
	c.git("init", "--quiet", "-b", "main")
	return c
}

func (c *client) gitIn(stdin string, args ...string) string {
	c.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = c.dir
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + c.dir, "LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_AUTHOR_NAME=A Tester", "GIT_AUTHOR_EMAIL=tester@example.invalid",
		"GIT_COMMITTER_NAME=A Tester", "GIT_COMMITTER_EMAIL=tester@example.invalid",
		"GIT_AUTHOR_DATE=2026-12-20T00:00:00Z", "GIT_COMMITTER_DATE=2026-12-20T00:00:00Z",
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		c.t.Fatalf("git %v: %v: %s", args, err, stderr.String())
	}
	return strings.TrimSpace(string(out))
}

func (c *client) git(args ...string) string {
	c.t.Helper()
	return c.gitIn("", args...)
}

// write replaces the working copy by files. A file given under
// ManifestPath is kept as given; otherwise the manifest is made from the
// other files.
func (c *client) write(files map[string]string) {
	c.t.Helper()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		c.t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != ".git" {
			if err := os.RemoveAll(filepath.Join(c.dir, e.Name())); err != nil {
				c.t.Fatal(err)
			}
		}
	}
	content := map[string][]byte{}
	for path, text := range files {
		if path != ManifestPath {
			content[path] = []byte(text)
		}
	}
	all := map[string][]byte{}
	for path, raw := range content {
		all[path] = raw
	}
	if given, ok := files[ManifestPath]; ok {
		all[ManifestPath] = []byte(given)
	} else {
		all[ManifestPath], _ = BuildManifest(content)
	}
	for path, raw := range all {
		target := filepath.Join(c.dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			c.t.Fatal(err)
		}
		if err := os.WriteFile(target, raw, 0o644); err != nil {
			c.t.Fatal(err)
		}
	}
}

// commit records the working copy and returns the commit id.
func (c *client) commit(message string) string {
	c.t.Helper()
	c.git("add", "-A", "--force")
	c.git("commit", "--quiet", "--allow-empty", "-m", message)
	return c.git("rev-parse", "HEAD")
}

// revision writes files and commits them.
func (c *client) revision(files map[string]string) string {
	c.t.Helper()
	c.write(files)
	return c.commit("settings")
}

// bundle returns a bundle of the tip built on parent ("" for a first
// revision), as `git bundle create` makes it.
func (c *client) bundle(parent string) []byte {
	c.t.Helper()
	path := filepath.Join(c.t.TempDir(), "revision.bundle")
	args := []string{"bundle", "create", "--quiet", path, "main"}
	if parent != "" {
		args = append(args, "^"+parent)
	}
	c.git(args...)
	raw, err := os.ReadFile(path)
	if err != nil {
		c.t.Fatal(err)
	}
	return raw
}

func (c *client) manifestHash() string {
	c.t.Helper()
	raw, err := os.ReadFile(filepath.Join(c.dir, filepath.FromSlash(ManifestPath)))
	if err != nil {
		c.t.Fatal(err)
	}
	return hexSHA256(raw)
}

func hexSHA256(raw []byte) string {
	return strings.ToLower(strings.TrimSpace(stringOf(sha256Sum(raw))))
}

func stringOf(sum []byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 0, len(sum)*2)
	for _, b := range sum {
		out = append(out, digits[b>>4], digits[b&15])
	}
	return string(out)
}

// publish receives, promotes and sets the head, as a publication does.
func publish(t *testing.T, s *Store, c *client, head string) Staged {
	t.Helper()
	ctx := context.Background()
	staged, err := s.Receive(ctx, testKey, head, bytes.NewReader(c.bundle(head)))
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if err := s.Promote(ctx, testKey, staged); err != nil {
		t.Fatalf("Promote: %v", err)
	}
	if err := s.SetHead(ctx, testKey, staged.Commit); err != nil {
		t.Fatalf("SetHead: %v", err)
	}
	s.Discard(testKey, staged.Commit)
	return staged
}

// inRepo reports whether the repository itself holds the object.
func inRepo(t *testing.T, s *Store, object string) bool {
	t.Helper()
	ok, err := s.git.ok(context.Background(), view{gitDir: s.repoDir(testKey)}, "cat-file", "-e", object)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// rules returns the rules of a rejection, or fails.
func rules(t *testing.T, err error) []string {
	t.Helper()
	rejection, ok := err.(*RejectedError)
	if !ok {
		t.Fatalf("got %v, want a rejection", err)
	}
	return rejection.Rules()
}

var basic = map[string]string{
	"claude/settings.json": "{\n  \"theme\": \"dark\"\n}\n",
	"shared/notes.md":      "# Notes\n",
}

func fixedClock(at time.Time) func() time.Time { return func() time.Time { return at } }
