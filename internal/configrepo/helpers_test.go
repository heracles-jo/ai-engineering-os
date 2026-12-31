package configrepo

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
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

// endLine is the last line of a copy, as every scan draws it.
var endLine = regexp.MustCompile(`^#aeos-end-[a-z]{32}#$`)

func (f *fakeScanner) scan(_ context.Context, dir, _ string) ([]finding, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	var out []finding
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err // as gitleaks does
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if endLine.MatchString(line) {
				rel, _ := filepath.Rel(dir, path)
				out = append(out, finding{Rule: endRule, File: filepath.ToSlash(rel), Line: i + 1})
			}
			// A rule that looks at the file's name.
			if line == "kind: Secret" && strings.HasSuffix(path, ".yaml") {
				rel, _ := filepath.Rel(dir, path)
				out = append(out, finding{Rule: "fake-secret", File: filepath.ToSlash(rel), Line: i + 1})
			}
			if strings.Contains(line, fakeMarker) || strings.Contains(line, "-----BEGIN PRIVATE KEY") {
				rel, _ := filepath.Rel(dir, path)
				out = append(out, finding{Rule: "fake-token", File: filepath.ToSlash(rel), Line: i + 1})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrScanner, err)
	}
	return out, nil
}

// passesOver: it looks at every file but the pictures, as gitleaks does.
func (f *fakeScanner) passesOver(_ context.Context, dir, _ string) ([]string, error) {
	var out []string
	there, err := os.ReadDir(dir)
	names := map[string]bool{}
	for _, d := range there {
		// One file where a file system takes them for one name.
		if folded := strings.ToLower(d.Name()); names[folded] {
			return nil, fmt.Errorf("two files are called %s", folded)
		} else {
			names[folded] = true
		}
		if strings.HasSuffix(d.Name(), ".svg") {
			out = append(out, d.Name())
		}
	}
	return out, err
}

// newStore opens a store with the fake scanner.
func newStore(t *testing.T) *Store {
	t.Helper()
	return newStoreWith(t, &fakeScanner{})
}

func newStoreWith(t *testing.T, s scanner) *Store {
	t.Helper()
	return newStoreOn(t, t.TempDir(), s)
}

var fakeTried atomic.Bool

// foundGits is the git each PATH has, looked for once: the tests open thousands
// of stores.
var foundGits sync.Map

func foundGit(t *testing.T) git {
	t.Helper()
	on := os.Getenv("PATH")
	if g, ok := foundGits.Load(on); ok {
		return g.(git)
	}
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	foundGits.Store(on, g)
	return g
}

// newStoreOn opens the store at root: another process on it, when one has it
// open already.
func newStoreOn(t *testing.T, root string, s scanner) *Store {
	t.Helper()
	if err := prepareRoot(root); err != nil {
		t.Fatal(err)
	}
	// The scanner is tried at every start. This one is the tests' own, always the
	// same, and is tried once.
	fake, plain := s.(*fakeScanner)
	plain = plain && fake.err == nil
	var store *Store
	var err error
	if plain && fakeTried.Load() {
		var scans scanPlace
		if scans, err = newScanPlace(os.TempDir(), filepath.Join(root, "scanner")); err == nil {
			scans.sweep(context.Background())
			store = storeOn(root, foundGit(t), s, scans)
		}
	} else if store, err = open(context.Background(), root, foundGit(t), s); err == nil && plain {
		fakeTried.Store(true)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.sweeping.Wait) // before the directory is removed
	return store
}

// still is s once the sweep has ended that an upload or a check began in the
// background. An open store never changes its fields, and so what runs in the
// background reads them without a lock. A test that changes one of a store that
// was used waits first.
func still(s *Store) *Store {
	s.sweeping.Wait()
	return s
}

// scansIn has the scans of s in another place, until back is called.
func scansIn(s *Store, place scanPlace) (back func()) {
	was := s.scans
	still(s).scans = place
	return func() { still(s).scans = was }
}

// watched is a scanner that notes which directories it was given.
type watched struct {
	scanner
	looks []string
	// before, when set, is called before each.
	before func()
}

func (w *watched) scan(ctx context.Context, dir, rules string) ([]finding, error) {
	w.looks = append(w.looks, filepath.Base(dir))
	if w.before != nil {
		w.before()
	}
	return w.scanner.scan(ctx, dir, rules)
}

// watch puts one in the store s.
func watch(s *Store) *watched {
	w := &watched{scanner: s.scanner}
	s.scanner = w
	return w
}

// newRealStore opens a store that scans with gitleaks, as the server's does.
// That gitleaks passes the self-test is not asked for every store: the
// tests that call Open ask it.
func newRealStore(t *testing.T) *Store {
	t.Helper()
	store := newStore(t)
	leaks, err := findGitleaks(filepath.Join(store.root, "scanner"))
	if err != nil {
		t.Fatal(err)
	}
	store.scanner = leaks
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
