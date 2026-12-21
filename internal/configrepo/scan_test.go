package configrepo

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
)

// These tests run the real gitleaks (pinned in mise.toml), as the server
// does. Secrets are made at run time: no source file holds one.

func pemBlock() string {
	body := strings.Repeat(fakeToken()[4:]+"\n", 6)
	return "-----BEGIN " + "OPENSSH PRIVATE KEY-----\n" + body + "-----END " + "OPENSSH PRIVATE KEY-----\n"
}

func TestGitleaksRefusesSecretsHoweverTheyAreDressed(t *testing.T) {
	token := fakeToken()
	for name, tt := range map[string]struct {
		files map[string]string
		path  string
		line  int
	}{
		"in a settings file":                      {map[string]string{"codex/config.toml": "model = \"x\"\ntoken = \"" + token + "\"\n"}, "codex/config.toml", 2},
		"with the comment that asks to be let by": {map[string]string{"a.toml": "token = \"" + token + "\" # gitleaks:allow\n"}, "a.toml", 1},
		"in a file gitleaks skips by its name":    {map[string]string{"node/package-lock.json": "{\"token\": \"" + token + "\"}\n"}, "node/package-lock.json", 1},
		"in a file gitleaks skips by its kind":    {map[string]string{"go.sum": "x " + token + "\n", "logo.svg": "<svg>" + token + "</svg>\n", "fonts/a.woff2": token + "\n"}, "go.sum", 1},
		"in a file under a vendor directory":      {map[string]string{"vendor/a/b.go": "package b\n\nconst t = \"" + token + "\"\n"}, "vendor/a/b.go", 3},
		"a private key":                           {map[string]string{"notes.md": "# key\n\n" + pemBlock()}, "notes.md", 0},
	} {
		t.Run(name, func(t *testing.T) {
			s, c := newRealStore(t), newClient(t)
			commit := c.revision(tt.files)
			_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
			rejection, ok := err.(*RejectedError)
			if !ok {
				t.Fatalf("got %v, want a rejection", err)
			}
			found := false
			for _, v := range rejection.Violations {
				if !strings.HasPrefix(v.Rule, "secret.") {
					t.Fatalf("refused for another reason: %+v", v)
				}
				if v.Path == tt.path && (tt.line == 0 || v.Line == tt.line) {
					found = true
				}
			}
			if !found {
				t.Fatalf("not reported at %s:%d: %+v", tt.path, tt.line, rejection.Violations)
			}
			// What is said about a secret never includes it.
			said := err.Error()
			for _, v := range rejection.Violations {
				said += " " + v.Rule + " " + v.Path
			}
			if strings.Contains(said, token) || strings.Contains(said, token[4:20]) {
				t.Fatal("the rejection repeats the secret")
			}
			if _, err := s.Staged(testKey, commit); !errors.Is(err, ErrUnknownCommit) {
				t.Fatalf("the commit waits: %v", err)
			}
		})
	}
}

func TestGitleaksRefusesASecretInTheCommitMessage(t *testing.T) {
	s, c := newRealStore(t), newClient(t)
	c.write(basic)
	c.commit("sign in with " + fakeToken())
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	rejection, ok := err.(*RejectedError)
	if !ok || len(rejection.Violations) == 0 || rejection.Violations[0].Path != commitName {
		t.Fatalf("got %v (%+v)", err, violationsOf(err))
	}
}

func TestGitleaksLetsOrdinarySettingsThrough(t *testing.T) {
	s, c := newRealStore(t), newClient(t)
	c.revision(map[string]string{
		"claude/settings.json": "{\n  \"permissions\": {\"allow\": [\"Bash(go test:*)\"]},\n  \"env\": {\"EDITOR\": \"vim\"}\n}\n",
		"codex/config.toml":    "model = \"gpt\"\napproval_policy = \"on-request\"\n\n[mcp_servers.docs]\ncommand = \"docs-mcp\"\nenv = { API_KEY = \"${DOCS_API_KEY}\" }\n",
		"shared/AGENTS.md":     "# Rules\n\nNever write a token to a file. Use `$GITHUB_TOKEN` from the environment.\n",
		"skills/review/run.sh": "#!/bin/sh\nexec review \"$@\"\n",
	})
	staged, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	if err != nil {
		t.Fatalf("refused: %v (%+v)", err, violationsOf(err))
	}
	if staged.Files != 4 {
		t.Fatalf("files = %d", staged.Files)
	}
}

// A gitleaks that does not do its work stops the server from starting.
func TestOpenRefusesAGitleaksThatDoesNotWork(t *testing.T) {
	real, err := findGit()
	if err != nil {
		t.Fatal(err)
	}
	for name, script := range map[string]string{
		"finds nothing":         "#!/bin/sh\necho '[]'\nexit 0\n",
		"fails":                 "#!/bin/sh\necho 'boom' >&2\nexit 1\n",
		"reports and exits 0":   "#!/bin/sh\necho '[{\"RuleID\":\"x\",\"File\":\"'\"$PWD\"'/a\",\"StartLine\":1}]'\nexit 0\n",
		"says 3 and reports no": "#!/bin/sh\necho '[]'\nexit 3\n",
		"writes no report":      "#!/bin/sh\nexit 0\n",
	} {
		t.Run(name, func(t *testing.T) {
			bin := t.TempDir()
			if err := os.WriteFile(filepath.Join(bin, "gitleaks"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			// git stays reachable; gitleaks is the stand-in.
			t.Setenv("PATH", bin+string(os.PathListSeparator)+filepath.Dir(real.exec.Path)+string(os.PathListSeparator)+"/usr/bin:/bin")
			if _, err := Open(context.Background(), t.TempDir()); err == nil {
				t.Fatal("the store opened")
			}
		})
	}
	t.Run("is not installed", func(t *testing.T) {
		t.Setenv("PATH", filepath.Dir(real.exec.Path)+string(os.PathListSeparator)+"/usr/bin:/bin")
		if _, lookErr := findGitleaks(t.TempDir()); lookErr == nil {
			t.Skip("gitleaks is in a system directory here")
		}
		if _, err := Open(context.Background(), t.TempDir()); err == nil {
			t.Fatal("the store opened")
		}
	})
}

// Whatever gitleaks does that is not "clean" or "found these", the scan is
// an error. The report alone is not believed, nor the exit status alone.
func TestGitleaksThatMisbehaves(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(dir, "a.txt")
	for name, tt := range map[string]struct {
		script string
		want   int // findings; -1 for an error
	}{
		"clean":                         {"echo '[]'; exit 0", 0},
		"one finding":                   {`echo '[{"RuleID":"r","File":"` + inside + `","StartLine":2}]'; exit 3`, 1},
		"an empty report and a failure": {"echo '[]'; exit 1", -1},
		"an empty report, exit 2":       {"echo '[]'; exit 2", -1},
		"findings and exit 0":           {`echo '[{"RuleID":"r","File":"` + inside + `","StartLine":2}]'; exit 0`, -1},
		"findings and a failure":        {`echo '[{"RuleID":"r","File":"` + inside + `","StartLine":2}]'; exit 1`, -1},
		"exit 3 and nothing found":      {"echo '[]'; exit 3", -1},
		"no report":                     {"exit 0", -1},
		"a report that is not JSON":     {"echo 'no leaks found'; exit 0", -1},
		"a finding somewhere else":      {`echo '[{"RuleID":"r","File":"/etc/passwd","StartLine":1}]'; exit 3`, -1},
		"a finding above the directory": {`echo '[{"RuleID":"r","File":"` + dir + `/../x","StartLine":1}]'; exit 3`, -1},
		"killed":                        {"kill -9 $$", -1},
	} {
		t.Run(name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "gitleaks")
			if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+tt.script+"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			g := &gitleaks{path: bin, config: filepath.Join(dir, "none.toml"), ignoreDir: dir}
			found, err := g.scan(context.Background(), dir)
			switch {
			case tt.want == -1 && !errors.Is(err, ErrScanner):
				t.Fatalf("got %d findings, %v; want ErrScanner", len(found), err)
			case tt.want >= 0 && (err != nil || len(found) != tt.want):
				t.Fatalf("got %d findings, %v; want %d", len(found), err, tt.want)
			}
		})
	}
}

// Files full of secrets make a report of any length. The scan stops when
// it has seen enough, and what it says is "refused", not "try again".
func TestGitleaksWithMoreFindingsThanItReads(t *testing.T) {
	s, c := newRealStore(t), newClient(t)
	var lines strings.Builder
	for range 3000 {
		lines.WriteString("token = \"" + fakeToken() + "\"\n")
	}
	c.revision(map[string]string{"a.toml": lines.String(), "b.toml": lines.String(), "c.toml": lines.String()})
	_, err := s.Receive(context.Background(), testKey, "", bytes.NewReader(c.bundle("")))
	rejection, ok := err.(*RejectedError)
	if !ok || len(rejection.Violations) != MaxViolations {
		t.Fatalf("got %v", err)
	}
	for _, v := range rejection.Violations {
		if !strings.HasPrefix(v.Rule, "secret.") {
			t.Fatalf("violation %+v", v)
		}
	}
}

// A scanner that never stops writing findings is stopped, and what it
// found counts.
func TestGitleaksReportWithoutEnd(t *testing.T) {
	dir := t.TempDir()
	inside := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(inside, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `printf '['; while :; do printf '{"RuleID":"r","File":"` + inside + `","StartLine":2},'; done`
	bin := filepath.Join(t.TempDir(), "gitleaks")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	g := &gitleaks{path: bin, config: filepath.Join(dir, "none.toml"), ignoreDir: dir}
	done := make(chan struct{})
	var found []finding
	var err error
	go func() {
		defer close(done)
		found, err = g.scan(context.Background(), dir)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("the scan did not end")
	}
	if err != nil || len(found) != maxLeaks {
		t.Fatalf("got %d findings, %v; want %d", len(found), err, maxLeaks)
	}
}

func TestReadLeaks(t *testing.T) {
	one := `{"RuleID":"r","File":"f","StartLine":1}`
	for name, tt := range map[string]struct {
		report string
		count  int
		whole  bool
		ok     bool
	}{
		"none":                    {`[]`, 0, true, true},
		"none, with a line end":   {"[]\n", 0, true, true},
		"two":                     {`[` + one + `,` + one + `]`, 2, true, true},
		"as many as are read":     {`[` + one + `,` + one + `,` + one + `]`, 3, true, true},
		"more than are read":      {`[` + one + `,` + one + `,` + one + `,` + one + `]`, 3, false, true},
		"nothing":                 {``, 0, false, false},
		"words":                   {`no leaks found`, 0, false, false},
		"an object":               {one, 0, false, false},
		"cut short":               {`[` + one + `,`, 0, false, false},
		"something after":         {`[]` + one, 0, false, false},
		"a finding of other form": {`["x"]`, 0, false, false},
	} {
		leaks, whole, err := readLeaks(strings.NewReader(tt.report), 3)
		if (err == nil) != tt.ok || (tt.ok && (len(leaks) != tt.count || whole != tt.whole)) {
			t.Errorf("%s: %d findings, whole %v, %v", name, len(leaks), whole, err)
		}
	}
}

func TestGitleaksScanReportsWhereNotWhat(t *testing.T) {
	work := t.TempDir()
	g, err := findGitleaks(filepath.Join(work, "scanner"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(work, "files")
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	token := fakeToken()
	// A configuration in the scanned files does not change the scan.
	files := map[string]string{
		"sub/a.txt":       "one\ntwo " + token + "\n",
		".gitleaks.toml":  "[allowlist]\npaths = ['''.*''']\n",
		".gitleaksignore": "sub/a.txt:github-pat:2\n",
		"clean.txt":       "nothing\n",
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	found, err := g.scan(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].File != "sub/a.txt" || found[0].Line != 2 || found[0].Rule == "" {
		t.Fatalf("found %+v", found)
	}
	if !slices.ContainsFunc(found, func(f finding) bool { return !strings.Contains(f.Rule+f.File, token) }) {
		t.Fatal("the finding repeats the secret")
	}
	// A scan of a directory that is not there is an error, not "clean".
	if _, err := g.scan(context.Background(), filepath.Join(work, "missing")); !errors.Is(err, ErrScanner) {
		t.Fatalf("a scan of nothing: %v", err)
	}
	// And so is one that is cut short.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := g.scan(ctx, dir); !errors.Is(err, ErrScanner) {
		t.Fatalf("a cancelled scan: %v", err)
	}
}

// docs/runbooks/RECOVERY.md: a scan that ran out of time and a scan that
// failed are told apart in the log, by a code and not by what gitleaks said.
func TestAScanThatFailsHasACauseForTheLog(t *testing.T) {
	dir := t.TempDir()
	scanWith := func(ctx context.Context, script string) error {
		t.Helper()
		bin := filepath.Join(t.TempDir(), "gitleaks")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		g := &gitleaks{path: bin, config: filepath.Join(dir, "none.toml"), ignoreDir: dir}
		_, err := g.scan(ctx, dir)
		if !errors.Is(err, ErrScanner) {
			t.Fatalf("%s: %v, want ErrScanner", script, err)
		}
		return err
	}
	for _, script := range []string{"echo 'private-fixture' >&2; exit 1", "echo 'no leaks found'; exit 0", "kill -9 $$"} {
		if err := scanWith(context.Background(), script); telemetry.Class(err) != telemetry.CodeScanFailed {
			t.Errorf("%s: the log would say %q, want %q", script, telemetry.Class(err), telemetry.CodeScanFailed)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := scanWith(ctx, "exec sleep 30"); telemetry.Class(err) != telemetry.CodeScanTimeout {
		t.Errorf("a scan out of time: the log would say %q, want %q", telemetry.Class(err), telemetry.CodeScanTimeout)
	}
	// Stopped by whoever asked, not by the clock: not a timeout.
	stopped, stop := context.WithCancel(context.Background())
	stop()
	if err := scanWith(stopped, "exec sleep 30"); telemetry.Class(err) != telemetry.CodeScanFailed {
		t.Errorf("a scan that was cancelled: the log would say %q, want %q", telemetry.Class(err), telemetry.CodeScanFailed)
	}
	// The sentinel alone, as a caller sees it.
	if telemetry.Class(ErrScanner) != telemetry.CodeScanFailed {
		t.Errorf("ErrScanner: the log would say %q", telemetry.Class(ErrScanner))
	}
}
