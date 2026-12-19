package main

import (
	"bytes"
	"encoding/hex"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
)

// run executes the command line and returns what it printed.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

// keyLines returns the base64 lines of the private key in the CA file.
func keyLines(t *testing.T, dir string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	for {
		var block *pem.Block
		if block, raw = pem.Decode(raw); block == nil {
			t.Fatal("the CA file holds no private key")
		}
		if block.Type == "PRIVATE KEY" {
			var lines []string
			for _, line := range strings.Split(string(pem.EncodeToMemory(block)), "\n") {
				if line != "" && !strings.HasPrefix(line, "-----") {
					lines = append(lines, line)
				}
			}
			return lines
		}
	}
}

func wantNoKey(t *testing.T, output string, dirs ...string) {
	t.Helper()
	if strings.Contains(output, "PRIVATE KEY") || strings.Contains(output, "BEGIN") {
		t.Fatalf("the output holds PEM:\n%s", output)
	}
	for _, dir := range dirs {
		for _, line := range keyLines(t, dir) {
			if strings.Contains(output, line) {
				t.Fatalf("the output holds a line of the CA key:\n%s", output)
			}
		}
	}
}

// ADR-011: the CA commands print the certificate's fingerprint and expiry,
// never the key.
func TestCACommands(t *testing.T) {
	t.Setenv(envCADir, "")
	if out, err := run(t, "ca", "init"); err == nil || !strings.Contains(out, envCADir) {
		t.Fatalf("init without a directory: %v\n%s", err, out)
	}
	if out, err := run(t, "ca", "rotate"); err == nil || !strings.Contains(out, envCADir) {
		t.Fatalf("rotate without a directory: %v\n%s", err, out)
	}

	dir := filepath.Join(t.TempDir(), "ca")
	out, err := run(t, "ca", "init", "--ca-dir", dir)
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	first, err := enrollment.LoadAuthority(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := func(ca *enrollment.Authority) string {
		sum := ca.Fingerprint()
		return hex.EncodeToString(sum[:])
	}
	if !strings.Contains(out, fingerprint(first)) || !strings.Contains(out, "Back up ca.pem") {
		t.Fatalf("init output:\n%s", out)
	}
	wantNoKey(t, out, dir)
	if info, err := os.Stat(filepath.Join(dir, "ca.pem")); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the CA file: %v, mode %v", err, info.Mode().Perm())
	}

	// A second init refuses and leaves the CA alone.
	if out, err := run(t, "ca", "init", "--ca-dir", dir); err == nil || !strings.Contains(out, "already holds a CA") {
		t.Fatalf("a second init: %v\n%s", err, out)
	}
	if again, err := enrollment.LoadAuthority(dir, time.Now()); err != nil || again.Fingerprint() != first.Fingerprint() {
		t.Fatalf("the CA after a refused init: %v", err)
	}

	// The directory can come from the environment.
	oldKey := keyLines(t, dir)
	t.Setenv(envCADir, dir)
	out, err = run(t, "ca", "rotate")
	if err != nil {
		t.Fatalf("rotate: %v\n%s", err, out)
	}
	second, err := enrollment.LoadAuthority(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if second.Fingerprint() == first.Fingerprint() || !strings.Contains(out, fingerprint(second)) || strings.Contains(out, fingerprint(first)) {
		t.Fatalf("rotate output does not name the new CA:\n%s", out)
	}
	// The operator is told that a running server keeps the old CA.
	for _, want := range []string{"Start the server again", "old CA until it restarts", "trusted/", "7 days"} {
		if !strings.Contains(out, want) {
			t.Errorf("rotate output lacks %q:\n%s", want, out)
		}
	}
	wantNoKey(t, out, dir)
	for _, line := range oldKey {
		if strings.Contains(out, line) {
			t.Fatalf("the output holds a line of the old CA key:\n%s", out)
		}
	}
	if kept, err := filepath.Glob(filepath.Join(dir, "trusted", "*.crt")); err != nil || len(kept) != 1 {
		t.Fatalf("trusted holds %v (%v)", kept, err)
	}

	// A CA file others can read is refused, by rotate as by serve.
	if err := os.Chmod(filepath.Join(dir, "ca.pem"), 0o640); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, "ca", "rotate")
	if err == nil || !strings.Contains(out, "0600") {
		t.Fatalf("rotating an exposed CA: %v\n%s", err, out)
	}
	wantNoKey(t, out, dir)
}

// serve stops before it listens when the CA it was given cannot be used: it
// must not run with enrollment silently off.
func TestServeRefusesAnUnusableCA(t *testing.T) {
	// The pool connects lazily, so this URL is never dialled: the CA is what
	// stops the server.
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	dir := filepath.Join(t.TempDir(), "ca")
	if _, err := run(t, "ca", "init", "--ca-dir", dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "ca.pem"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, "serve", "--addr", "127.0.0.1:0", "--ca-dir", dir)
	if err == nil {
		t.Fatalf("serve started with an exposed CA file:\n%s", out)
	}
	wantNoKey(t, out, dir)
}
