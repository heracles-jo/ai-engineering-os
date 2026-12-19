package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/heracles-jo/ai-engineering-os/internal/worker"
)

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetArgs([]string{"version"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatalf("version: %v", err)
	}
	if !strings.HasPrefix(out.String(), binary+" ") {
		t.Fatalf("output = %q, want prefix %q", out.String(), binary)
	}
}

func TestMain(m *testing.M) {
	// Never the keychain of whoever runs the tests.
	keyring.MockInit()
	os.Exit(m.Run())
}

// run executes the command line with stdin and returns what it printed.
func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetIn(strings.NewReader(stdin))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

const testCode = "aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh"

// ADR-013: the code never comes from a flag, and nothing is made on this
// machine until there is a server and a code.
func TestEnrollArguments(t *testing.T) {
	t.Setenv(envEnrollmentCode, "")
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv(envStateDir, dir)

	if out, err := run(t, "", "enroll", "--server", "127.0.0.1:1", "--code", testCode); err == nil || !strings.Contains(out, "unknown flag") {
		t.Fatalf("enroll took the code from a flag: %v\n%s", err, out)
	}
	for name, tt := range map[string]struct {
		stdin string
		args  []string
		want  string
	}{
		"no server":               {testCode + "\n", []string{"enroll"}, "--server is required"},
		"no code":                 {"", []string{"enroll", "--server", "127.0.0.1:1"}, envEnrollmentCode},
		"an empty line":           {"  \n", []string{"enroll", "--server", "127.0.0.1:1"}, envEnrollmentCode},
		"a server with no port":   {testCode, []string{"enroll", "--server", "localhost"}, "host:port"},
		"a malformed fingerprint": {testCode, []string{"enroll", "--server", "127.0.0.1:1", "--server-fingerprint", "abc"}, "64 hex digits"},
		"an unknown key storage": {testCode, []string{"enroll", "--server", "127.0.0.1:1", "--key-storage", "cloud",
			"--server-fingerprint", "sha256:" + strings.Repeat("ab", 32)}, "key storage"},
	} {
		out, err := run(t, tt.stdin, tt.args...)
		if err == nil || !strings.Contains(out, tt.want) {
			t.Errorf("%s: %v, want an error about %q\n%s", name, err, tt.want, out)
		}
		if strings.Contains(out, testCode) {
			t.Errorf("%s: the output repeats the code:\n%s", name, out)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: left %d files in the state directory", name, len(entries))
		}
	}

	// The code is read from standard input, or from the environment first.
	// Nothing listens on port 1: the attempt fails after the code was read.
	pin := "sha256:" + strings.Repeat("ab", 32)
	for name, env := range map[string]string{"from standard input": "", "from the environment": testCode} {
		t.Setenv(envEnrollmentCode, env)
		stdin := testCode + "\nmore\n"
		if env != "" {
			stdin = ""
		}
		out, err := run(t, stdin, "enroll", "--server", "127.0.0.1:1", "--server-fingerprint", pin, "--key-storage", "file")
		if err == nil || !strings.Contains(out, "could not be reached") || strings.Contains(out, testCode) {
			t.Errorf("%s: %v\n%s", name, err, out)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%s: a failed enrollment left %d files", name, len(entries))
		}
	}
}

func TestCommandsNeedAnEnrollment(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	t.Setenv(envStateDir, dir)
	for _, args := range [][]string{
		{"run"}, {"status"}, {"trust-server", "--fingerprint", "sha256:" + strings.Repeat("ab", 32)}, {"trust-server", "--system-roots"},
		{"run", "--state-dir", filepath.Join(t.TempDir(), "elsewhere")},
	} {
		if _, err := run(t, "", args...); !errors.Is(err, worker.ErrNotEnrolled) {
			t.Errorf("%v: %v, want ErrNotEnrolled", args, err)
		}
	}
	for _, args := range [][]string{
		{"trust-server"}, {"trust-server", "--system-roots", "--fingerprint", "sha256:" + strings.Repeat("ab", 32)},
	} {
		if out, err := run(t, "", args...); err == nil || !strings.Contains(out, "either --fingerprint or --system-roots") {
			t.Errorf("%v: %v\n%s", args, err, out)
		}
	}
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a command that needs an enrollment made the state directory: %v", err)
	}
}

func TestStateDirDefault(t *testing.T) {
	t.Setenv(envStateDir, "/somewhere/else")
	if got := defaultStateDir(); got != "/somewhere/else" {
		t.Errorf("with %s set: %q", envStateDir, got)
	}
	t.Setenv(envStateDir, "")
	if got := defaultStateDir(); filepath.Base(got) != binary || !filepath.IsAbs(got) {
		t.Errorf("default state directory = %q", got)
	}
}
