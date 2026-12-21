package configrepo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/configspec/spectest"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

func TestReceiveStagesWithoutTouchingTheRepository(t *testing.T) {
	s, c := newStore(t), newClient(t)
	first := c.revision(basic)
	staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatal(err)
	}
	if staged.Commit != first || staged.Parent != "" || staged.ManifestHash != c.manifestHash() ||
		staged.PolicyVersion != PolicyVersion || staged.Files != len(basic) {
		t.Fatalf("staged %+v", staged)
	}
	// It waits outside the repository.
	if inRepo(t, s, first) {
		t.Fatal("a commit that was only uploaded is in the repository")
	}
	if got, err := s.Staged(testKey, first); err != nil || got != staged {
		t.Fatalf("Staged = %+v, %v", got, err)
	}
	// Nothing is left of the files that were laid out for the scan.
	left, _ := filepath.Glob(filepath.Join(s.stagingDir(testKey), first, "scan-*"))
	if len(left) != 0 {
		t.Fatalf("the scan's copies were left behind: %v", left)
	}

	if err := s.Promote(context.Background(), testKey, staged); err != nil {
		t.Fatal(err)
	}
	if !inRepo(t, s, first) {
		t.Fatal("the commit is not in the repository after Promote")
	}
	// Promote does not move the head: the database does that.
	if head, _ := s.Head(context.Background(), testKey); head != "" {
		t.Fatalf("head = %q after Promote", head)
	}
	// The same upload again answers the same.
	again, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil || again != staged {
		t.Fatalf("the same bundle again: %+v, %v", again, err)
	}
}

func TestRevisionsBuildOnTheHead(t *testing.T) {
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")

	second := c.revision(map[string]string{"claude/settings.json": "{\"theme\": \"light\"}\n"})
	staged := publish(t, s, c, first.Commit)
	if staged.Commit != second || staged.Parent != first.Commit {
		t.Fatalf("staged %+v", staged)
	}
	if head, err := s.Head(context.Background(), testKey); err != nil || head != second {
		t.Fatalf("head = %q, %v", head, err)
	}

	ctx := context.Background()
	for name, tt := range map[string]struct {
		make func(c *client) []byte
		head string
	}{
		"built on a revision that is no longer the head": {func(c *client) []byte {
			c.git("reset", "--quiet", "--hard", first.Commit)
			c.revision(map[string]string{"other.md": "x\n"})
			return c.bundle(first.Commit)
		}, second},
		"a first revision for a scope that has one": {func(*client) []byte {
			other := newClient(t)
			other.revision(basic)
			return other.bundle("")
		}, second},
		"built on something, for a scope that has nothing": {func(c *client) []byte {
			return c.bundle(first.Commit)
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s2 := s
			if tt.head == "" {
				// A scope of its own, with the parent's objects absent.
				s2 = newStore(t)
			}
			_, err := s2.Receive(ctx, testKey, tt.head, bytes.NewReader(tt.make(c)))
			if tt.head == "" {
				// The pack cannot even be completed without its base.
				if !errors.Is(err, ErrParentMismatch) && !slices.Contains(rulesOrNil(err), "bundle.invalid") {
					t.Fatalf("got %v", err)
				}
				return
			}
			if !errors.Is(err, ErrParentMismatch) {
				t.Fatalf("got %v, want ErrParentMismatch", err)
			}
		})
	}
}

func rulesOrNil(err error) []string {
	var rejection *RejectedError
	if errors.As(err, &rejection) {
		return rejection.Rules()
	}
	return nil
}

// 비밀·기기 경로가 든 revision 거부, and every other rule of policy
// version 1. Each case is one revision that breaks one rule.
// longPath is a path of the greatest length the rules allow.
var longPath = strings.Repeat(strings.Repeat("d", 99)+"/", 3) + strings.Repeat("f", 95) + ".toml"

func TestReceiveRefuses(t *testing.T) {
	secret := "token = \"" + fakeMarker + "0123456789\"\n"
	with := func(extra map[string]string) map[string]string {
		files := map[string]string{}
		for k, v := range basic {
			files[k] = v
		}
		for k, v := range extra {
			files[k] = v
		}
		return files
	}
	manifestOf := func(files map[string]string) string {
		content := map[string][]byte{}
		for k, v := range files {
			content[k] = []byte(v)
		}
		raw, _ := BuildManifest(content)
		return string(raw)
	}
	for name, tt := range map[string]struct {
		files map[string]string
		// setup changes the working copy after the files are written.
		setup func(c *client)
		want  string
		// path is where the violation is reported, when it matters.
		path string
		line int
	}{
		"a secret": {files: with(map[string]string{"codex/config.toml": "a = 1\n" + secret}), want: "secret.fake-token", path: "codex/config.toml", line: 2},
		// A Worker finds the file it is to leave out by the path.
		"a secret, at a path as long as one may be": {files: with(map[string]string{longPath: secret}), want: "secret.fake-token", path: longPath, line: 1},
		"a path of one machine (macOS)":             {files: with(map[string]string{"a.json": "{\"dir\": \"/Users/alice/work\"}\n"}), want: "content.device_path", path: "a.json", line: 1},
		"a path of one machine (Linux)":             {files: with(map[string]string{"a.toml": "x = 1\ndir = '/home/bob/'\n"}), want: "content.device_path", path: "a.toml", line: 2},
		"a path of one machine (Windows)":           {files: with(map[string]string{"a.json": "{\"dir\": \"C:\\\\Users\\\\carol\\\\x\"}\n"}), want: "content.device_path", path: "a.json", line: 1},
		"a file that is not text":                   {files: with(map[string]string{"a.bin": "a\x00b"}), want: "content.not_text", path: "a.bin"},
		"a file that is not UTF-8":                  {files: with(map[string]string{"a.txt": "caf\xe9\n"}), want: "content.not_text"},
		"a hidden file":                             {files: with(map[string]string{".env": "A=1\n"}), want: "path.hidden", path: ".env"},
		"a scanner configuration":                   {files: with(map[string]string{".gitleaks.toml": "[allowlist]\n"}), want: "path.hidden"},
		"a hidden directory":                        {files: with(map[string]string{"x/.claude/settings.json": "{}\n"}), want: "path.hidden"},
		"another file beside the manifest":          {files: with(map[string]string{".aeos/extra.json": "{}\n"}), want: "path.hidden"},
		"a name with a space":                       {files: with(map[string]string{"my settings.json": "{}\n"}), want: "path.charset", path: "my?settings.json"},
		"a name that is not ASCII":                  {files: with(map[string]string{"설정.json": "{}\n"}), want: "path.charset"},
		"a Windows device name":                     {files: with(map[string]string{"x/NUL.txt": "x\n"}), want: "path.reserved"},
		"a name that ends with a dot":               {files: with(map[string]string{"x/name.": "x\n"}), want: "path.reserved"},
		"the Codex token file":                      {files: with(map[string]string{"codex/auth.json": "{}\n"}), want: "path.secret_name", path: "codex/auth.json"},
		"a private key by its name":                 {files: with(map[string]string{"ssh/id_ed25519.pub": "x\n"}), want: "path.secret_name"},
		"a key file by its extension":               {files: with(map[string]string{"tls/server.KEY": "x\n"}), want: "path.secret_name"},
		"a session record":                          {files: with(map[string]string{"codex/sessions/2026/a.json": "{}\n"}), want: "path.session"},
		"a history file":                            {files: with(map[string]string{"claude/history.jsonl": "{}\n"}), want: "path.session"},
		"a path that is too deep":                   {files: with(map[string]string{strings.Repeat("d/", maxDepth) + "f": "x\n"}), want: "path.depth"},
		"a name that is too long":                   {files: with(map[string]string{strings.Repeat("n", maxSegment+1): "x\n"}), want: "path.length"},
		"a file that is too large":                  {files: with(map[string]string{"big.txt": strings.Repeat("a", maxFileBytes+1)}), want: "file.too_large", path: "big.txt"},
		"an executable file": {files: basic, setup: func(c *client) {
			if err := os.Chmod(filepath.Join(c.dir, "shared", "notes.md"), 0o755); err != nil {
				t.Fatal(err)
			}
		}, want: "tree.mode", path: "shared/notes.md"},
		"a symbolic link": {files: basic, setup: func(c *client) {
			if err := os.Symlink("/etc/passwd", filepath.Join(c.dir, "link")); err != nil {
				t.Fatal(err)
			}
		}, want: "tree.mode", path: "link"},
		"no manifest": {files: basic, setup: func(c *client) {
			if err := os.RemoveAll(filepath.Join(c.dir, ".aeos")); err != nil {
				t.Fatal(err)
			}
		}, want: "manifest.missing"},
		"a manifest that is not JSON":            {files: with(map[string]string{ManifestPath: "not json\n"}), want: "manifest.invalid"},
		"a manifest with a field it should not":  {files: with(map[string]string{ManifestPath: `{"schemaVersion":1,"policyVersion":"1","entries":[],"ignore":["x"]}`}), want: "manifest.invalid"},
		"a manifest of another schema":           {files: with(map[string]string{ManifestPath: `{"schemaVersion":2,"policyVersion":"1","entries":[]}`}), want: "manifest.invalid"},
		"a manifest for other rules":             {files: with(map[string]string{ManifestPath: strings.Replace(manifestOf(basic), `"policyVersion": "1"`, `"policyVersion": "0"`, 1)}), want: "manifest.policy_version"},
		"a file the manifest does not list":      {files: with(map[string]string{"extra.md": "x\n", ManifestPath: manifestOf(basic)}), want: "manifest.entry_missing", path: "extra.md"},
		"a manifest entry without a file":        {files: with(map[string]string{ManifestPath: manifestOf(with(map[string]string{"gone.md": "x\n"}))}), want: "manifest.entry_unknown", path: "gone.md"},
		"a manifest hash that is not the file's": {files: with(map[string]string{ManifestPath: manifestOf(with(map[string]string{"shared/notes.md": "other\n"}))}), want: "manifest.hash_mismatch", path: "shared/notes.md"},
		"a manifest entry twice": {files: with(map[string]string{ManifestPath: strings.Replace(manifestOf(map[string]string{"shared/notes.md": basic["shared/notes.md"]}),
			`"entries": [`, `"entries": [{"path":"claude/settings.json","sha256":"`+hexSHA256([]byte(basic["claude/settings.json"]))+`","type":"file","mode":"0644"},{"path":"claude/settings.json","sha256":"`+hexSHA256([]byte(basic["claude/settings.json"]))+`","type":"file","mode":"0644"},`, 1)}), want: "manifest.entry_duplicate"},
		"a manifest entry of another type": {files: with(map[string]string{ManifestPath: strings.Replace(manifestOf(basic), `"type": "file"`, `"type": "tombstone"`, 1)}), want: "manifest.entry_type"},
		"a manifest entry of another mode": {files: with(map[string]string{ManifestPath: strings.Replace(manifestOf(basic), `"mode": "0644"`, `"mode": "0755"`, 1)}), want: "manifest.entry_type"},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.write(tt.files)
			if tt.setup != nil {
				c.git("add", "-A", "--force")
				tt.setup(c)
			}
			commit := c.commit("settings")
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			got := rules(t, err)
			if !slices.Contains(got, tt.want) {
				t.Fatalf("refused for %v, want %s", got, tt.want)
			}
			if tt.path != "" {
				found := false
				for _, v := range err.(*RejectedError).Violations {
					if v.Rule == tt.want && v.Path == tt.path && (tt.line == 0 || v.Line == tt.line) {
						found = true
					}
				}
				if !found {
					t.Fatalf("%s is not reported at %s:%d: %+v", tt.want, tt.path, tt.line, err.(*RejectedError).Violations)
				}
			}
			// Nothing of a refused revision is kept: not in the
			// repository, and not waiting.
			if inRepo(t, s, commit) {
				t.Fatal("the refused commit is in the repository")
			}
			if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
				t.Fatalf("a refused upload left %d entries in staging", len(left))
			}
			if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
				t.Fatalf("Staged of a refused commit: %v", err)
			}
			// A rejection never repeats what it refused.
			if strings.Contains(err.Error(), fakeMarker) || strings.Contains(err.Error(), "alice") {
				t.Fatalf("the rejection repeats content: %v", err)
			}
		})
	}
}

func TestReceiveAccepts(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"a home directory by ~":           {"a.json": "{\"dir\": \"~/work\", \"other\": \"$HOME/x\"}\n"},
		"a URL with /home/ in it":         {"a.md": "See https://example.invalid/home/page and https://example.invalid/Users/guide/\n"},
		"CRLF line ends":                  {"a.txt": "one\r\ntwo\r\n"},
		"an empty file":                   {"empty.conf": ""},
		"nothing but the manifest":        {},
		"names that are near the refused": {"auth.jsonc": "{}\n", "keys.md": "x\n", "session.md": "x\n", "historys/a.md": "x\n", "aux1.txt": "x\n", "console.log.md": "x\n"},
		"text in other scripts":           {"a.md": "설정 메모 — café\n"},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newStore(t), newClient(t)
			c.revision(files)
			staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			if err != nil {
				t.Fatalf("refused: %v (%+v)", err, violationsOf(err))
			}
			if staged.Files != len(files) {
				t.Fatalf("files = %d, want %d", staged.Files, len(files))
			}
		})
	}
}

func violationsOf(err error) []Violation {
	var rejection *RejectedError
	if errors.As(err, &rejection) {
		return rejection.Violations
	}
	return nil
}

func TestCaseConflicts(t *testing.T) {
	for name, tt := range map[string]struct {
		paths []string
		want  []string
	}{
		"two files":                 {[]string{"a/README.md", "a/readme.md"}, []string{"a/readme.md"}},
		"two directories":           {[]string{"Claude/a", "claude/b"}, []string{"claude/b"}},
		"a file and a directory":    {[]string{"Notes", "notes/a"}, []string{"notes/a"}},
		"the same directory twice":  {[]string{"a/b", "a/c"}, nil},
		"different names":           {[]string{"a", "b", "c/d"}, nil},
		"case differs deeper only":  {[]string{"a/b/X", "a/b/x"}, []string{"a/b/x"}},
		"same name in other places": {[]string{"a/x", "b/X"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got := caseConflicts(tt.paths); !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// git itself cannot make a tree with names that differ in case only on a
// file system that ignores case, so the rule is exercised through
// TestCaseConflicts and through a tree written with plumbing.
func TestReceiveRefusesACaseConflict(t *testing.T) {
	s, c := newStore(t), newClient(t)
	blob := c.gitIn("x\n", "hash-object", "-w", "--stdin")
	manifest, _ := BuildManifest(map[string][]byte{"README.md": []byte("x\n"), "readme.md": []byte("x\n")})
	manifestBlob := c.gitIn(string(manifest), "hash-object", "-w", "--stdin")
	aeos := c.gitIn("100644 blob "+manifestBlob+"\tmanifest.json\n", "mktree")
	tree := c.gitIn("040000 tree "+aeos+"\t.aeos\n100644 blob "+blob+"\tREADME.md\n100644 blob "+blob+"\treadme.md\n", "mktree")
	commit := c.gitIn("settings\n", "commit-tree", tree)
	c.git("update-ref", "refs/heads/main", commit)
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if got := rules(t, err); !slices.Contains(got, "path.case_conflict") {
		t.Fatalf("refused for %v", got)
	}
}

func TestReceiveRefusesWhatIsNotOneCommit(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")

	t.Run("two commits at once", func(t *testing.T) {
		c.revision(map[string]string{"a.md": "1\n"})
		c.revision(map[string]string{"a.md": "2\n"})
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit)))
		if got := rules(t, err); !slices.Contains(got, "bundle.history") {
			t.Fatalf("refused for %v", got)
		}
		c.git("reset", "--quiet", "--hard", first.Commit)
	})
	t.Run("the whole history", func(t *testing.T) {
		c.revision(map[string]string{"a.md": "1\n"})
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle("")))
		if got := rules(t, err); !slices.Contains(got, "bundle.history") {
			t.Fatalf("refused for %v", got)
		}
		c.git("reset", "--quiet", "--hard", first.Commit)
	})
	t.Run("a merge", func(t *testing.T) {
		c.git("checkout", "--quiet", "-b", "side")
		c.revision(map[string]string{"side.md": "s\n"})
		c.git("checkout", "--quiet", "main")
		c.revision(map[string]string{"main.md": "m\n"})
		c.git("merge", "--quiet", "--no-ff", "-s", "ours", "-m", "merge", "side")
		path := filepath.Join(t.TempDir(), "merge.bundle")
		c.git("bundle", "create", "--quiet", path, "main", "^"+first.Commit)
		raw, _ := os.ReadFile(path)
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(raw))
		if got := rules(t, err); !slices.Contains(got, "commit.parents") && !slices.Contains(got, "bundle.history") {
			t.Fatalf("refused for %v", got)
		}
		c.git("reset", "--quiet", "--hard", first.Commit)
	})
	t.Run("two branches", func(t *testing.T) {
		c.revision(map[string]string{"a.md": "1\n"})
		c.git("branch", "--force", "other", "HEAD")
		path := filepath.Join(t.TempDir(), "two.bundle")
		c.git("bundle", "create", "--quiet", path, "main", "other", "^"+first.Commit)
		raw, _ := os.ReadFile(path)
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(raw))
		if got := rules(t, err); !slices.Contains(got, "bundle.history") {
			t.Fatalf("refused for %v", got)
		}
		c.git("reset", "--quiet", "--hard", first.Commit)
	})
	t.Run("a commit with a header of its own", func(t *testing.T) {
		tree := c.git("rev-parse", first.Commit+"^{tree}")
		body := "tree " + tree + "\nparent " + first.Commit + "\nauthor A <a@example.invalid> 1 +0000\ncommitter A <a@example.invalid> 1 +0000\ngpgsig -----BEGIN-----\n abc\n -----END-----\n\nsigned\n"
		commit := c.gitIn(body, "hash-object", "-t", "commit", "-w", "--stdin")
		c.git("update-ref", "refs/heads/main", commit)
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit)))
		if got := rules(t, err); !slices.Contains(got, "commit.header") {
			t.Fatalf("refused for %v", got)
		}
		c.git("update-ref", "refs/heads/main", first.Commit)
	})
	t.Run("a secret in the commit message", func(t *testing.T) {
		c.write(map[string]string{"a.md": "1\n"})
		c.commit("use " + fakeMarker + "abcdef to sign in")
		_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(c.bundle(first.Commit)))
		rejection, ok := err.(*RejectedError)
		if !ok || len(rejection.Violations) != 1 || rejection.Violations[0].Rule != "secret.fake-token" || rejection.Violations[0].Path != commitName {
			t.Fatalf("got %v (%+v)", err, violationsOf(err))
		}
		c.git("reset", "--quiet", "--hard", first.Commit)
	})
	for name, raw := range map[string][]byte{
		"nothing":                []byte{},
		"not a bundle":           []byte("PK\x03\x04 this is a zip file\n"),
		"a header and no pack":   []byte("# v2 git bundle\n" + first.Commit + " refs/heads/main\n\n"),
		"a header that goes on":  []byte("# v2 git bundle\n" + strings.Repeat(first.Commit+" refs/heads/main\n", 40)),
		"a bundle of SHA-256":    []byte("# v3 git bundle\n@object-format=sha256\n" + first.Commit + " refs/heads/main\n\n"),
		"a filtered bundle":      []byte("# v3 git bundle\n@filter=blob:none\n" + first.Commit + " refs/heads/main\n\n"),
		"a pack that is garbage": append([]byte("# v2 git bundle\n"+first.Commit+" refs/heads/main\n\n"), bytes.Repeat([]byte("PACK"), 64)...),
		"a line without an end":  []byte("# v2 git bundle\n" + strings.Repeat("a", 10000)),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.Receive(ctx, testKey, first.Commit, bytes.NewReader(raw))
			if got := rules(t, err); !slices.Contains(got, "bundle.invalid") && !slices.Contains(got, "bundle.history") {
				t.Fatalf("refused for %v", got)
			}
		})
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
		t.Fatalf("refused uploads left %d entries in staging", len(left))
	}
}

func TestReceiveRefusesABundleThatIsTooLarge(t *testing.T) {
	s := newStore(t)
	// A valid header followed by more than the limit.
	header := "# v2 git bundle\n0000000000000000000000000000000000000001 refs/heads/main\n\n"
	body := io.MultiReader(strings.NewReader(header), io.LimitReader(zeros{}, maxBundleBytes+1))
	if _, err := s.Receive(context.Background(), testKey, "", body); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v, want ErrTooLarge", err)
	}
}

// An upload that breaks off is not a judgement on its content.
func TestReceiveOfABrokenUpload(t *testing.T) {
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	bundle := c.bundle("")
	for name, cut := range map[string]int{"in the header": 20, "in the pack": len(bundle) - 30} {
		body := io.MultiReader(bytes.NewReader(bundle[:cut]), failingReader{})
		_, err := s.Receive(context.Background(), testKey, "", body)
		var rejection *RejectedError
		if !errors.Is(err, ErrIncomplete) || errors.As(err, &rejection) {
			t.Fatalf("cut %s: %v, want ErrIncomplete", name, err)
		}
	}
	// Cut short without an error, it is a bundle that is not one.
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle[:len(bundle)-30]))
	if got := rules(t, err); !slices.Contains(got, "bundle.invalid") {
		t.Fatalf("refused for %v", got)
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
		t.Fatalf("%d entries left in staging", len(left))
	}
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(bundle)); err != nil {
		t.Fatalf("the whole bundle: %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// A bundle may carry objects its commit does not use. They do not reach
// the repository.
func TestPromoteTakesOnlyWhatTheCommitReaches(t *testing.T) {
	s, c := newStore(t), newClient(t)
	commit := c.revision(basic)
	stray := c.gitIn("smuggled\n", "hash-object", "-w", "--stdin")
	objects := c.git("rev-list", "--objects", commit)
	var ids strings.Builder
	for _, line := range strings.Split(objects, "\n") {
		id, _, _ := strings.Cut(line, " ")
		ids.WriteString(id + "\n")
	}
	ids.WriteString(stray + "\n")
	packPath := filepath.Join(t.TempDir(), "pack")
	c.gitIn(ids.String(), "pack-objects", "-q", packPath)
	packs, _ := filepath.Glob(packPath + "-*.pack")
	pack, err := os.ReadFile(packs[0])
	if err != nil {
		t.Fatal(err)
	}
	bundle := append([]byte("# v2 git bundle\n"+commit+" refs/heads/main\n\n"), pack...)

	if listed := c.git("verify-pack", "-v", strings.TrimSuffix(packs[0], ".pack")+".idx"); !strings.Contains(listed, stray) {
		t.Fatal("the test's stray object is not in the pack: the test proves nothing")
	}

	ctx := context.Background()
	staged, err := s.Receive(ctx, testKey, "", bytes.NewReader(bundle))
	if err != nil {
		t.Fatal(err)
	}
	// What waits is the revision and nothing else that came with it.
	q := view{gitDir: s.repoDir(testKey), quarantine: filepath.Join(s.stagingDir(testKey), commit, "objects")}
	if ok, _ := s.git.ok(ctx, q, "cat-file", "-e", stray); ok {
		t.Fatal("an object the commit does not reach waits with it")
	}
	if ok, _ := s.git.ok(ctx, q, "cat-file", "-e", commit); !ok {
		t.Fatal("the commit does not wait")
	}
	if _, err := os.Stat(filepath.Join(s.stagingDir(testKey), commit, spoolFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the uploaded file is kept beside the commit: %v", err)
	}
	// And should something else get beside it all the same, publishing
	// takes only what the commit reaches.
	planted, err := s.git.run(ctx, q, strings.NewReader("planted\n"), "hash-object", "-w", "--stdin")
	if err != nil {
		t.Fatal(err)
	}
	other := strings.TrimSpace(string(planted))
	if err := s.Promote(ctx, testKey, staged); err != nil {
		t.Fatal(err)
	}
	if !inRepo(t, s, commit) || inRepo(t, s, stray) || inRepo(t, s, other) {
		t.Fatalf("in the repository: commit %v, stray object %v, planted object %v",
			inRepo(t, s, commit), inRepo(t, s, stray), inRepo(t, s, other))
	}
}

func TestStagedCommitsExpire(t *testing.T) {
	s, c := newStore(t), newClient(t)
	start := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	s.now = fixedClock(start)
	commit := c.revision(basic)
	staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatal(err)
	}
	if !staged.ExpiresAt().Equal(start.Add(StagingTTL)) {
		t.Fatalf("expires at %v", staged.ExpiresAt())
	}
	s.now = fixedClock(start.Add(StagingTTL - time.Second))
	if _, err := s.Staged(testKey, commit); err != nil {
		t.Fatalf("just before it expires: %v", err)
	}
	s.now = fixedClock(start.Add(StagingTTL))
	if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("once expired: %v", err)
	}
	// The next upload to the scope clears it away.
	other := newClient(t)
	other.revision(map[string]string{"b.md": "b\n"})
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(other.bundle(""))); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(s.stagingDir(testKey), commit)); !os.IsNotExist(err) {
		t.Fatalf("the expired commit is still in staging: %v", err)
	}
	// Uploaded again it waits again.
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Staged(testKey, commit); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "main", "../" + commit, strings.Repeat("g", 40), strings.ToUpper(commit)} {
		if _, err := s.Staged(testKey, bad); !errors.Is(err, ErrUnknownCommit) {
			t.Fatalf("Staged(%q): %v", bad, err)
		}
	}
}

func TestSetHeadFollowsWhatItIsTold(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	if head, err := s.Head(ctx, testKey); err != nil || head != "" {
		t.Fatalf("head of a scope without a repository = %q, %v", head, err)
	}
	c.revision(basic)
	first := publish(t, s, c, "")
	c.revision(map[string]string{"a.md": "1\n"})
	second := publish(t, s, c, first.Commit)

	// The database says the head is the first revision: the repository
	// follows, whatever it said before.
	for _, want := range []string{first.Commit, second.Commit, "", second.Commit, second.Commit} {
		if err := s.SetHead(ctx, testKey, want); err != nil {
			t.Fatal(err)
		}
		if head, err := s.Head(ctx, testKey); err != nil || head != want {
			t.Fatalf("head = %q, %v; want %q", head, err, want)
		}
	}
}

// The server's own environment does not reach git.
func TestGitIgnoresTheEnvironment(t *testing.T) {
	elsewhere := t.TempDir()
	t.Setenv("GIT_DIR", filepath.Join(elsewhere, "nowhere"))
	t.Setenv("GIT_OBJECT_DIRECTORY", filepath.Join(elsewhere, "objects"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(elsewhere, "config"))
	if err := os.WriteFile(filepath.Join(elsewhere, "config"), []byte("[core]\n\thooksPath = "+elsewhere+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := newStore(t)
	// The client has its own environment (helpers_test.go).
	c := newClient(t)
	c.revision(basic)
	staged := publish(t, s, c, "")
	if !inRepo(t, s, staged.Commit) {
		t.Fatal("the commit is not in the store's repository")
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 1 {
		t.Fatalf("git wrote where the environment pointed: %v", entries)
	}
}

func TestOpenNeedsAScannerThatWorks(t *testing.T) {
	g, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]scanner{
		"a scanner that finds nothing":    scannerFunc(func(string) ([]finding, error) { return nil, nil }),
		"a scanner that finds everything": scannerFunc(func(string) ([]finding, error) { return []finding{{Rule: "x", File: "settings.toml", Line: 1}}, nil }),
		"a scanner that fails":            &fakeScanner{err: ErrScanner},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			if err := prepareRoot(root); err != nil {
				t.Fatal(err)
			}
			if _, err := open(context.Background(), root, g, s); err == nil {
				t.Fatal("the store opened")
			}
			if left, _ := os.ReadDir(filepath.Join(root, "scanner")); len(left) != 0 {
				t.Fatalf("the self-test left %v", left)
			}
		})
	}
	// A directory others can write to is refused.
	root := t.TempDir()
	if err := os.Chmod(root, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), root); err == nil {
		t.Fatal("a store opened in a directory anyone can write to")
	}
}

type scannerFunc func(dir string) ([]finding, error)

func (f scannerFunc) scan(_ context.Context, dir string) ([]finding, error) { return f(dir) }

// A scan that cannot be done refuses the revision: it is an error, not an
// acceptance and not a rejection of the content.
func TestAScanThatFailsAcceptsNothing(t *testing.T) {
	scan := &fakeScanner{}
	s, c := newStoreWith(t, scan), newClient(t)
	commit := c.revision(basic)
	scan.err = ErrScanner
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	var rejection *RejectedError
	if !errors.Is(err, ErrScanner) || errors.As(err, &rejection) {
		t.Fatalf("got %v, want ErrScanner", err)
	}
	if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the commit waits although it was not scanned: %v", err)
	}
	if left, _ := os.ReadDir(s.stagingDir(testKey)); len(left) != 0 {
		t.Fatalf("%d entries left in staging", len(left))
	}
}

// Both passes of the scan run: under neutral names and under the real
// ones.
func TestTheScanRunsTwice(t *testing.T) {
	var dirs []string
	inner := &fakeScanner{}
	scan := scannerFunc(func(dir string) ([]finding, error) {
		dirs = append(dirs, filepath.Base(dir))
		return inner.scan(context.Background(), dir)
	})
	s, c := newStoreWith(t, scan), newClient(t)
	dirs = nil
	c.revision(basic)
	if _, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle(""))); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(dirs, []string{"scan-neutral", "scan-paths"}) {
		t.Fatalf("scanned %v", dirs)
	}
}

// docs/runbooks/RECOVERY.md: a head or a revision whose commit the
// repository does not hold has a cause of its own in the log. The error's
// text names the commit; the log says the code (telemetry.Class).
func TestAMissingCommitHasACauseForTheLog(t *testing.T) {
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	gone := strings.Repeat("a", 40)
	_, err := s.Receive(context.Background(), testKey, gone, bytes.NewReader(c.bundle("")))
	if err == nil || !strings.Contains(err.Error(), "the head "+gone+" is not in the repository") || telemetry.Class(err) != telemetry.CodeHeadMissing {
		t.Fatalf("an upload on a head the repository does not hold: %v (%s)", err, telemetry.Class(err))
	}
	for name, pair := range map[string][2]string{"the head": {gone, first.Commit}, "the target": {first.Commit, gone}} {
		_, err := s.Restore(context.Background(), testKey, pair[0], pair[1], "back")
		if err == nil || !strings.Contains(err.Error(), gone) || telemetry.Class(err) != telemetry.CodeCommitMissing {
			t.Fatalf("a rollback when %s is not in the repository: %v (%s)", name, err, telemetry.Class(err))
		}
	}
}

// ADR-024 (the review's M-4): a repository that cannot be read is not one
// that lost a commit. git answers "missing" for an object whose file it may
// not open and fails for a repository it cannot enter. Neither is "the head
// is not in the repository": the commit is there all the while, and the log
// says that nothing could be found out.
func TestARepositoryThatCannotBeReadIsNotOneThatLostACommit(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads what the mode forbids")
	}
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	c.revision(map[string]string{"shared/notes.md": "# More\n"})
	second := publish(t, s, c, first.Commit)
	c.revision(map[string]string{"shared/notes.md": "# And more\n"})
	next := c.bundle(second.Commit)

	objects := filepath.Join(s.repoDir(testKey), "objects")
	var files, packs, indexes, fanout []string
	err := filepath.WalkDir(objects, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.Type().IsRegular():
			files = append(files, path)
			switch {
			case strings.HasSuffix(path, ".pack"):
				packs = append(packs, path)
			case strings.HasSuffix(path, ".idx"):
				indexes = append(indexes, path)
			}
		case d.IsDir() && len(d.Name()) == 2:
			fanout = append(fanout, path)
		}
		return nil
	})
	if err != nil || len(files) == 0 {
		t.Fatalf("the repository's objects: %v, %v", files, err)
	}
	asks := map[string]func() error{
		"an upload on the head": func() error {
			_, err := s.Receive(ctx, testKey, second.Commit, bytes.NewReader(next))
			return err
		},
		"a rollback": func() error {
			_, err := s.Restore(ctx, testKey, second.Commit, first.Commit, "back")
			return err
		},
		"the pack for a Worker": func() error {
			_, err := s.Pack(ctx, testKey, second.Commit)
			return err
		},
	}
	tried := 0
	for what, paths := range map[string][]string{
		"the directory of objects":         {objects},
		"the directory of packs":           {filepath.Join(objects, "pack")},
		"the directories of loose objects": fanout,
		"every file of an object":          files,
		// git says nothing of these and answers "missing".
		"every pack":              packs,
		"the index of every pack": indexes,
	} {
		if len(paths) == 0 {
			continue // this repository keeps nothing of that kind
		}
		if _, err := os.Stat(paths[0]); err != nil {
			continue
		}
		modes := map[string]fs.FileMode{}
		for _, p := range paths {
			info, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			modes[p] = info.Mode().Perm()
			if err := os.Chmod(p, 0); err != nil {
				t.Fatal(err)
			}
		}
		for ask, do := range asks {
			err := do()
			if err == nil || telemetry.Class(err) != telemetry.CodeStoreUnreadable {
				t.Errorf("%s cannot be read, %s: %v (the log would say %q, want %q)", what, ask, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
			}
		}
		for p, mode := range modes {
			if err := os.Chmod(p, mode); err != nil {
				t.Fatal(err)
			}
		}
		tried++
	}
	// The directory of objects, the files and the packs are in every
	// repository the store has published into.
	if tried < 4 || len(packs) == 0 || len(indexes) == 0 {
		t.Fatalf("only %d ways of not being readable were tried", tried)
	}
	// The commits were there all the while.
	for ask, do := range asks {
		if err := do(); err != nil {
			t.Errorf("with the repository readable again, %s: %v", ask, err)
		}
	}

	// A pack that is damaged: git reads it, finds it wrong, says so on its
	// standard error only, and answers "missing" with a good ending.
	damaged := 0
	for what, damage := range map[string]struct {
		suffix string
		with   func(whole []byte) []byte
	}{
		"the index of every pack is not an index": {".idx", func([]byte) []byte { return []byte("garbage") }},
		"the index of every pack is empty":        {".idx", func([]byte) []byte { return nil }},
		"every pack is cut short":                 {".pack", func(whole []byte) []byte { return whole[:20] }},
	} {
		kept := map[string][]byte{}
		for _, p := range files {
			if !strings.HasSuffix(p, damage.suffix) {
				continue
			}
			whole, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			kept[p] = whole
			if err := os.Chmod(p, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, damage.with(whole), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		if len(kept) == 0 {
			t.Fatalf("the repository has no %s file", damage.suffix)
		}
		for ask, do := range asks {
			err := do()
			if err == nil || telemetry.Class(err) != telemetry.CodeStoreUnreadable {
				t.Errorf("%s, %s: %v (the log would say %q, want %q)", what, ask, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
			}
		}
		for p, whole := range kept {
			if err := os.WriteFile(p, whole, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		damaged++
	}
	if damaged != 3 {
		t.Fatalf("%d kinds of damage were tried", damaged)
	}
	for ask, do := range asks {
		if err := do(); err != nil {
			t.Errorf("with the packs whole again, %s: %v", ask, err)
		}
	}

	// A pack and its index that are no longer a pair (the third review's
	// M-4): git reads neither a pack without an index nor an index without
	// a pack, says nothing, and answers "missing". Every file that is
	// there can be opened, and the commit is in the pack all the while.
	for what, suffix := range map[string]string{
		"the index of every pack is gone and the pack is not": ".idx",
		"every pack is gone and its index is not":             ".pack",
	} {
		var aside []string
		for _, p := range files {
			if !strings.HasSuffix(p, suffix) {
				continue
			}
			if err := os.Rename(p, p+".aside"); err != nil {
				t.Fatal(err)
			}
			aside = append(aside, p)
		}
		if len(aside) == 0 {
			t.Fatalf("the repository has no %s file", suffix)
		}
		for ask, do := range asks {
			err := do()
			if err == nil || telemetry.Class(err) != telemetry.CodeStoreUnreadable {
				t.Errorf("%s, %s: %v (the log would say %q, want %q)", what, ask, err, telemetry.Class(err), telemetry.CodeStoreUnreadable)
			}
		}
		for _, p := range aside {
			if err := os.Rename(p+".aside", p); err != nil {
				t.Fatal(err)
			}
		}
		for ask, do := range asks {
			if err := do(); err != nil {
				t.Errorf("with every pack and its index a pair again, %s: %v", ask, err)
			}
		}
	}

	// The directory the repository is in may not be looked into: whether
	// there is a repository is not known either. It is a failure of the
	// directory or of the store, never a commit that is missing.
	above := filepath.Dir(s.repoDir(testKey))
	if err := os.Chmod(above, 0); err != nil {
		t.Fatal(err)
	}
	for ask, do := range asks {
		err := do()
		if class := telemetry.Class(err); err == nil || (class != telemetry.CodeStoreUnreadable && class != "fs.permission") {
			t.Errorf("the directory above the repository cannot be read, %s: %v (the log would say %q)", ask, err, class)
		}
	}
	if err := os.Chmod(above, 0o700); err != nil {
		t.Fatal(err)
	}

	// No repository at all is another matter: the directory above was read
	// and the scope has none. That the commits are not there is known.
	if err := os.RemoveAll(s.repoDir(testKey)); err != nil {
		t.Fatal(err)
	}
	if err := asks["a rollback"](); telemetry.Class(err) != telemetry.CodeCommitMissing {
		t.Errorf("a rollback in a scope without a repository: %v (the log would say %q)", err, telemetry.Class(err))
	}
	if err := asks["the pack for a Worker"](); !errors.Is(err, ErrUnknownCommit) {
		t.Errorf("the pack of a commit in a scope without a repository: %v", err)
	}
	if err := asks["an upload on the head"](); telemetry.Class(err) != telemetry.CodeHeadMissing {
		t.Errorf("an upload in a scope without a repository: %v (the log would say %q)", err, telemetry.Class(err))
	}
	// The upload made the scope a repository, an empty one (the runbook
	// says so: after it there is none to make).
	if head, err := os.ReadFile(filepath.Join(s.repoDir(testKey), "HEAD")); err != nil || strings.TrimSpace(string(head)) != "ref: "+headRef {
		t.Errorf("the repository an upload makes for a scope without one: HEAD %q, %v", head, err)
	}
}

// docs/runbooks/RECOVERY.md, "DB는 복원했는데 저장소가 더 옛것이다" (the
// review's M-5): the database names revisions whose commits the restored
// repository does not hold. The runbook's commands put the head's commit
// back from a repository that has it, and the scope takes uploads and
// rollbacks again, without the commits between: the store does not walk a
// commit's parents. A revision that was not put back stays lost, and a
// rollback to it says so.
func TestAStoreOlderThanTheDatabaseIsMendedAsTheRunbookSays(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	repo := s.repoDir(testKey)
	old := filepath.Join(t.TempDir(), "old.git")
	if err := os.CopyFS(old, os.DirFS(repo)); err != nil {
		t.Fatal(err)
	}
	c.revision(map[string]string{"shared/notes.md": "# Second\n"})
	second := publish(t, s, c, first.Commit)
	c.revision(map[string]string{"shared/notes.md": "# Third\n"})
	third := publish(t, s, c, second.Commit)
	c.revision(map[string]string{"shared/notes.md": "# Fourth\n"})
	next := c.bundle(third.Commit)

	// The repository goes back to what it was after the first revision.
	// The database (here: the test) still says the head is the third.
	if err := os.RemoveAll(repo); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, repo); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Receive(ctx, testKey, third.Commit, bytes.NewReader(next)); telemetry.Class(err) != telemetry.CodeHeadMissing {
		t.Fatalf("an upload on a head the repository lost: %v (the log would say %q)", err, telemetry.Class(err))
	}
	if _, err := s.Pack(ctx, testKey, third.Commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the pack of a commit the repository lost: %v", err)
	}

	// The PC's repository here is the client's, which has every commit;
	// that a Worker's, which has not, will do is the test of
	// internal/worker/configsync.
	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, third.Commit)

	// The same store, not started again: the head is served and built on.
	if _, err := s.Pack(ctx, testKey, third.Commit); err != nil {
		t.Fatalf("the pack of the head that was put back: %v", err)
	}
	fourth := publish(t, s, c, third.Commit)
	if _, err := s.Pack(ctx, testKey, fourth.Commit); err != nil {
		t.Fatalf("the pack of a revision published after the mending: %v", err)
	}
	// Back to a revision the repository never lost.
	if _, err := s.Restore(ctx, testKey, fourth.Commit, first.Commit, "back to the first"); err != nil {
		t.Fatalf("a rollback to a revision the repository holds: %v", err)
	}
	// The second was not put back: it is lost until it is, and the log
	// says which kind of failure that is.
	if _, err := s.Restore(ctx, testKey, fourth.Commit, second.Commit, "back to the second"); telemetry.Class(err) != telemetry.CodeCommitMissing {
		t.Fatalf("a rollback to a revision that was not put back: %v (the log would say %q)", err, telemetry.Class(err))
	}
	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, second.Commit)
	if _, err := s.Restore(ctx, testKey, fourth.Commit, second.Commit, "back to the second"); err != nil {
		t.Fatalf("a rollback to a revision that was put back: %v", err)
	}
}

// docs/runbooks/RECOVERY.md, the same section (the third review's M-6):
// the repositories are from before the scope's first revision, and the
// scope has none to put a commit into. The runbook's command makes one as
// the server would have, the commit is put into it as into any other, and
// the scope takes uploads and rollbacks again.
func TestAScopeWithoutARepositoryIsMendedAsTheRunbookSays(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	c.revision(map[string]string{"shared/notes.md": "# Second\n"})
	second := publish(t, s, c, first.Commit)
	c.revision(map[string]string{"shared/notes.md": "# Third\n"})

	// Nothing of the tenant was in the backup: not the scope's repository
	// and not the directory it is in.
	repo := s.repoDir(testKey)
	if err := os.RemoveAll(filepath.Dir(repo)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pack(ctx, testKey, second.Commit); !errors.Is(err, ErrUnknownCommit) {
		t.Fatalf("the pack of a commit of a scope without a repository: %v", err)
	}
	if _, err := s.Restore(ctx, testKey, second.Commit, first.Commit, "back"); telemetry.Class(err) != telemetry.CodeCommitMissing {
		t.Fatalf("a rollback in a scope without a repository: %v (the log would say %q)", err, telemetry.Class(err))
	}
	if _, err := os.Stat(repo); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("asking made a repository, and the runbook's command is for when there is none: %v", err)
	}

	spectest.MakeRepository(t, repo)
	// The same command typed in a shell the runbook does not say to type it
	// in, whose GIT_DEFAULT_HASH and git configuration ask for SHA-256 (the
	// fourth review's L-16): the command names its hash itself.
	elsewhere := filepath.Join(t.TempDir(), "users-shell", "scope.git")
	spectest.MakeRepositoryInTheUsersShell(t, elsewhere)

	// It is what the server makes for a scope: the same HEAD and the same
	// configuration (SHA-1 objects among it), in directories only their
	// owner enters.
	served := RepoKey{TenantID: testTenant, ScopeID: tenant.ID{0x01, 0x93, 0x00, 0x00, 0x00, 0x00, 0x70, 0x00, 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x03}}
	if err := s.ensureRepo(ctx, served); err != nil {
		t.Fatal(err)
	}
	for _, made := range []string{repo, elsewhere} {
		for _, name := range []string{"HEAD", "config"} {
			got, err := os.ReadFile(filepath.Join(made, name))
			if err != nil {
				t.Fatal(err)
			}
			servers, err := os.ReadFile(filepath.Join(s.repoDir(served), name))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, servers) {
				t.Errorf("%s of the repository the runbook makes (%s) is not that of one the server makes:\n%s\nthe server's:\n%s", name, made, got, servers)
			}
		}
	}
	for _, dir := range []string{filepath.Dir(repo), repo, filepath.Join(repo, "objects"), filepath.Join(repo, "refs")} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o700 {
			t.Errorf("%s has the mode %o, want 700", dir, info.Mode().Perm())
		}
	}

	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, second.Commit)
	if _, err := s.Pack(ctx, testKey, second.Commit); err != nil {
		t.Fatalf("the pack of the head that was put into the new repository: %v", err)
	}
	third := publish(t, s, c, second.Commit)
	if head, err := s.Head(ctx, testKey); err != nil || head != third.Commit {
		t.Fatalf("the branch of the new repository after a publication: %q, %v; want %s", head, err, third.Commit)
	}
	// The first revision was not put back: a rollback to it says so, and
	// is done once it is.
	if _, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "back to the first"); telemetry.Class(err) != telemetry.CodeCommitMissing {
		t.Fatalf("a rollback to a revision that was not put back: %v (the log would say %q)", err, telemetry.Class(err))
	}
	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, first.Commit)
	if _, err := s.Restore(ctx, testKey, third.Commit, first.Commit, "back to the first"); err != nil {
		t.Fatalf("a rollback to a revision that was put back: %v", err)
	}
}

// packsOf returns the names of the packs in the repository, without "pack-"
// and ".pack", and the names of their indexes the same way.
func packsOf(t *testing.T, repo string) (packs, indexes []string) {
	t.Helper()
	for suffix, into := range map[string]*[]string{".pack": &packs, ".idx": &indexes} {
		found, err := filepath.Glob(filepath.Join(repo, "objects", "pack", "pack-*"+suffix))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range found {
			*into = append(*into, strings.TrimSuffix(strings.TrimPrefix(filepath.Base(p), "pack-"), suffix))
		}
		slices.Sort(*into)
	}
	return packs, indexes
}

// indexedObjects is the ids of the objects the index at idx holds, sorted.
func indexedObjects(t *testing.T, idx string) []string {
	t.Helper()
	in, err := os.Open(idx)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	cmd := exec.Command("git", "show-index", "--object-format=sha1")
	cmd.Stdin = in
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git show-index: %v", err)
	}
	var ids []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 {
			ids = append(ids, fields[1])
		}
	}
	slices.Sort(ids)
	if len(ids) == 0 {
		t.Fatalf("the index %s holds nothing", idx)
	}
	return ids
}

// everyObjectIsThere holds what the runbook listed of an index against
// what the index held: an object a line each, every one of them and no
// other, and each in the repository now.
func everyObjectIsThere(t *testing.T, held, want []string) {
	t.Helper()
	var got []string
	for _, line := range held {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[1] == "missing" {
			t.Errorf("an object the index of the lost pack held is not in the repository now: %q", line)
		}
		if len(fields) > 0 {
			got = append(got, fields[0])
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("the runbook listed %d objects of the index, which held %d: the list is not what the index held", len(got), len(want))
	}
}

// The fifth review's M-9. The pack brought back may be the very pack that
// was lost, by its name: the first revision of a scope has no parent to
// leave out, and the publication and the runbook make a pack of the same
// objects. The index that was left is then the pair of the pack again,
// and the runbook leaves it where it is: moving it, as the runbook said
// before, would leave the pack without its index, and every question
// about a commit the repository does not hold store.unreadable again.
func TestAnIndexWhosePackComesBackByItsNameStays(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	repo := s.repoDir(testKey)
	packs, _ := packsOf(t, repo)
	if len(packs) != 1 {
		t.Fatalf("the first publication left the packs %v, want one", packs)
	}
	pack := packs[0]
	packFile := filepath.Join(repo, "objects", "pack", "pack-"+pack)
	want := indexedObjects(t, packFile+".idx")
	absent := c.revision(map[string]string{"shared/notes.md": "# Never published\n"})

	if err := os.Remove(packFile + ".pack"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pack(ctx, testKey, first.Commit); telemetry.Class(err) != telemetry.CodeStoreUnreadable {
		t.Fatalf("the pack of a commit whose pack is gone and whose index is not: %v (the log would say %q)", err, telemetry.Class(err))
	}
	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, first.Commit)
	if packs, indexes := packsOf(t, repo); !slices.Contains(packs, pack) || !slices.Equal(packs, indexes) {
		t.Fatalf("after the recovery: packs %v, indexes %v; this test is of a pack that comes back by the name %s", packs, indexes, pack)
	}

	aside := filepath.Join(t.TempDir(), "aside")
	held := spectest.SetAside(t, repo, pack, aside)
	everyObjectIsThere(t, held, want)
	if _, err := os.Stat(filepath.Join(aside, "pack-"+pack+".idx")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the index of a pack that is there was moved aside: %v", err)
	}
	if packs, indexes := packsOf(t, repo); !slices.Equal(packs, indexes) {
		t.Fatalf("after the runbook's last command: packs %v, indexes %v", packs, indexes)
	}
	for i := 1; i <= 2; i++ {
		_, packErr := s.Pack(ctx, testKey, absent)
		_, restoreErr := s.Restore(ctx, testKey, first.Commit, absent, "back")
		if !errors.Is(packErr, ErrUnknownCommit) || telemetry.Class(restoreErr) != telemetry.CodeCommitMissing {
			t.Errorf("asked %d times: a commit the repository does not hold: the pack %v, a rollback %v (%q); want it unknown", i, packErr, restoreErr, telemetry.Class(restoreErr))
		}
	}
	if _, err := s.Pack(ctx, testKey, first.Commit); err != nil {
		t.Fatalf("the pack of the commit that was brought back: %v", err)
	}
}

// docs/runbooks/RECOVERY.md, "errorClass가 store.unreadable이다": a pack
// and its index that are no longer a pair, mended with the runbook's
// commands (the fourth review's Q-1 and L-15). Until then every question
// about a commit the repository does not hold is store.unreadable, again
// and again: it does not pass by itself.
//
// A pack without its index is what a publication that was cut off leaves
// (git names the .pack first): its index is made again from it. An index
// without its pack is what a backup without the pack leaves; once the
// commits are brought back, in a pack of another make and name, the index
// still has no pack, and the runbook lists what it held and moves it out.
func TestAPackAndAnIndexThatAreNoPairAreMendedAsTheRunbookSays(t *testing.T) {
	ctx := context.Background()
	s, c := newStore(t), newClient(t)
	c.revision(basic)
	first := publish(t, s, c, "")
	repo := s.repoDir(testKey)
	before, _ := packsOf(t, repo)
	// The second revision keeps a file of the first: its pack holds only
	// what the second adds, and the pack the runbook makes of it holds its
	// whole tree.
	c.revision(map[string]string{"claude/settings.json": basic["claude/settings.json"], "shared/notes.md": "# Second\n"})
	second := publish(t, s, c, first.Commit)
	after, _ := packsOf(t, repo)
	var made []string
	for _, p := range after {
		if !slices.Contains(before, p) {
			made = append(made, p)
		}
	}
	if len(made) != 1 {
		t.Fatalf("the second publication made the packs %v, want one", made)
	}
	pack := made[0]
	packFile := filepath.Join(repo, "objects", "pack", "pack-"+pack)
	// A commit that is in no repository of the server.
	absent := c.revision(map[string]string{"shared/notes.md": "# Never published\n"})

	lost := func(when string, want string) {
		t.Helper()
		for i := 1; i <= 2; i++ {
			_, packErr := s.Pack(ctx, testKey, absent)
			_, restoreErr := s.Restore(ctx, testKey, second.Commit, absent, "back")
			if want == telemetry.CodeStoreUnreadable {
				if telemetry.Class(packErr) != want || telemetry.Class(restoreErr) != want {
					t.Errorf("%s, asked %d times: a commit the repository does not hold: the pack %v, a rollback %v; want %s", when, i, packErr, restoreErr, want)
				}
			} else if !errors.Is(packErr, ErrUnknownCommit) || telemetry.Class(restoreErr) != telemetry.CodeCommitMissing {
				t.Errorf("%s, asked %d times: a commit the repository does not hold: the pack %v, a rollback %v (%q); want it unknown", when, i, packErr, restoreErr, telemetry.Class(restoreErr))
			}
		}
	}
	lost("with every pack a pair", "")

	// A publication cut off between the pack and its index.
	if err := os.Remove(packFile + ".idx"); err != nil {
		t.Fatal(err)
	}
	lost("a pack without its index", telemetry.CodeStoreUnreadable)
	spectest.IndexAgain(t, repo, pack)
	if packs, indexes := packsOf(t, repo); !slices.Equal(packs, indexes) {
		t.Fatalf("after the runbook made the index again: packs %v, indexes %v", packs, indexes)
	}
	lost("the index made again", "")
	if _, err := s.Pack(ctx, testKey, second.Commit); err != nil {
		t.Fatalf("the pack of the commit whose index was made again: %v", err)
	}

	// A backup without the pack: its index is all that is left of it.
	// What the index holds is read before, to be held against what the
	// runbook lists (the fifth review's L-20).
	want := indexedObjects(t, packFile+".idx")
	if err := os.Remove(packFile + ".pack"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pack(ctx, testKey, second.Commit); telemetry.Class(err) != telemetry.CodeStoreUnreadable {
		t.Fatalf("the pack of a commit whose pack is gone and whose index is not: %v (the log would say %q)", err, telemetry.Class(err))
	}
	// The commit is brought back from a PC: the pack the runbook makes of
	// it has the whole of its tree, and another name.
	spectest.Recover(t, filepath.Join(c.dir, ".git"), repo, second.Commit)
	if packs, _ := packsOf(t, repo); slices.Contains(packs, pack) {
		t.Fatalf("the pack brought back has the name of the one that was lost, %s: this test is of one that has not", pack)
	}
	if _, err := s.Pack(ctx, testKey, second.Commit); err != nil {
		t.Fatalf("the pack of the commit that was brought back: %v", err)
	}
	lost("the commit brought back and the index of the lost pack still there", telemetry.CodeStoreUnreadable)

	aside := filepath.Join(t.TempDir(), "aside")
	held := spectest.SetAside(t, repo, pack, aside)
	everyObjectIsThere(t, held, want)
	if _, err := os.Stat(filepath.Join(aside, "pack-"+pack+".idx")); err != nil {
		t.Fatalf("the index was not moved aside: %v", err)
	}
	if packs, indexes := packsOf(t, repo); !slices.Equal(packs, indexes) {
		t.Fatalf("after the index was moved aside: packs %v, indexes %v", packs, indexes)
	}
	lost("the index of the lost pack moved aside", "")
	if _, err := s.Pack(ctx, testKey, second.Commit); err != nil {
		t.Fatalf("the pack of the commit that was brought back, the index moved aside: %v", err)
	}
	if _, err := s.Restore(ctx, testKey, second.Commit, first.Commit, "back to the first"); err != nil {
		t.Fatalf("a rollback once the repository is whole again: %v", err)
	}
}
