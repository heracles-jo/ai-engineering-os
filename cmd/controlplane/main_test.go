package main

import (
	"bytes"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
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

// ADR-013: the gateway commands print the fingerprint Workers pin, never
// the key.
func TestGatewayCommands(t *testing.T) {
	t.Setenv(envCADir, "")
	if out, err := run(t, "gateway", "init"); err == nil || !strings.Contains(out, envCADir) {
		t.Fatalf("without a directory: %v\n%s", err, out)
	}
	dir := filepath.Join(t.TempDir(), "ca")
	if out, err := run(t, "gateway", "init", "--ca-dir", dir); err == nil {
		t.Fatalf("gateway init made a certificate where there is no CA directory:\n%s", out)
	}
	if _, err := run(t, "ca", "init", "--ca-dir", dir); err != nil {
		t.Fatal(err)
	}
	noGatewayKey := func(output string) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, gateway.IdentityFile))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(output, "BEGIN") {
			t.Fatalf("the output holds PEM:\n%s", output)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if len(line) > 20 && !strings.HasPrefix(line, "-----") && strings.Contains(output, line) {
				t.Fatalf("the output holds a line of %s:\n%s", gateway.IdentityFile, output)
			}
		}
	}

	out, err := run(t, "gateway", "init", "--ca-dir", dir)
	if err != nil {
		t.Fatalf("gateway init: %v\n%s", err, out)
	}
	created, err := gateway.LoadIdentity(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "fingerprint: "+created.Pin()) || !strings.Contains(out, "Valid until") {
		t.Fatalf("gateway init does not print the fingerprint %s:\n%s", created.Pin(), out)
	}
	noGatewayKey(out)

	// A second init refuses and leaves the certificate alone.
	if out, err := run(t, "gateway", "init", "--ca-dir", dir); err == nil {
		t.Fatalf("a second gateway init succeeded:\n%s", out)
	}
	if again, err := gateway.LoadIdentity(dir, time.Now()); err != nil || again.Pin() != created.Pin() {
		t.Fatalf("after a refused init: %v", err)
	}

	// rotate, with the directory from the environment.
	t.Setenv(envCADir, dir)
	out, err = run(t, "gateway", "rotate")
	if err != nil {
		t.Fatalf("gateway rotate: %v\n%s", err, out)
	}
	rotated, err := gateway.LoadIdentity(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if rotated.Pin() == created.Pin() || !strings.Contains(out, rotated.Pin()) || strings.Contains(out, created.Pin()) ||
		!strings.Contains(out, "trust-server") {
		t.Fatalf("gateway rotate:\n%s", out)
	}
	noGatewayKey(out)
	// The CA is untouched by either command.
	if _, err := enrollment.LoadAuthority(dir, time.Now()); err != nil {
		t.Fatalf("the CA after the gateway commands: %v", err)
	}
}

// A gateway that is asked for and cannot start stops the server.
func TestServeRefusesAnUnusableGateway(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	t.Setenv(envCADir, "")
	t.Setenv(envGatewayAddr, "")
	dir := filepath.Join(t.TempDir(), "ca")
	if _, err := run(t, "ca", "init", "--ca-dir", dir); err != nil {
		t.Fatal(err)
	}
	serve := func(args ...string) (string, error) {
		return run(t, append([]string{"serve", "--addr", "127.0.0.1:0"}, args...)...)
	}
	for name, tt := range map[string]struct {
		args []string
		want string
	}{
		"a gateway without a CA":          {[]string{"--gateway-addr", "127.0.0.1:0"}, "needs the Worker CA"},
		"a certificate without a gateway": {[]string{"--ca-dir", dir, "--gateway-tls-cert", "tls.crt", "--gateway-tls-key", "tls.key"}, "need --gateway-addr"},
		"a certificate without its key":   {[]string{"--ca-dir", dir, "--gateway-addr", "127.0.0.1:0", "--gateway-tls-cert", "tls.crt"}, "go together"},
		"a key without its certificate":   {[]string{"--ca-dir", dir, "--gateway-addr", "127.0.0.1:0", "--gateway-tls-key", "tls.key"}, "go together"},
		"a certificate file that is not there": {[]string{"--ca-dir", dir, "--gateway-addr", "127.0.0.1:0",
			"--gateway-tls-cert", filepath.Join(dir, "none.crt"), "--gateway-tls-key", filepath.Join(dir, "none.key")}, "none"},
		"no certificate made yet": {[]string{"--ca-dir", dir, "--gateway-addr", "127.0.0.1:0"}, "gateway init"},
	} {
		out, err := serve(tt.args...)
		if err == nil || !strings.Contains(out, tt.want) {
			t.Errorf("%s: %v, want an error about %q\n%s", name, err, tt.want, out)
		}
	}
	// The address may come from the environment.
	t.Setenv(envGatewayAddr, "127.0.0.1:0")
	if out, err := serve("--ca-dir", dir); err == nil || !strings.Contains(out, "gateway init") {
		t.Errorf("with %s set: %v\n%s", envGatewayAddr, err, out)
	}
	if _, err := run(t, "gateway", "init", "--ca-dir", dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, gateway.IdentityFile), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := serve("--ca-dir", dir)
	if err == nil || !strings.Contains(out, "0600") || strings.Contains(out, "BEGIN") {
		t.Fatalf("serve with an exposed gateway file: %v\n%s", err, out)
	}
}

func TestAuditRejectsInvalidArguments(t *testing.T) {
	t.Setenv(envOwnerDatabaseURL, "")
	for _, args := range [][]string{
		{"audit", "delete", "--tenant", "abcdefab-0000-0000-0000-000000000000"},
		{"audit", "verify"},
		{"audit", "export", "--tenant", "not-an-id"},
		{"audit", "verify", "--tenant", "ABCDEFAB-0000-0000-0000-000000000000"},
	} {
		want := "canonical --tenant UUID"
		if args[1] == "delete" {
			want = "invalid argument"
		}
		if out, err := run(t, args...); err == nil || !strings.Contains(err.Error(), want) || !strings.HasPrefix(out, "Error: ") {
			t.Errorf("%v: want rejection before DB access, got %q, %v", args, out, err)
		}
	}
}

// A chain that does not verify ends the process with a status of its own
// (ADR-024): a script tells it from a check that could not be done.
func TestExitCode(t *testing.T) {
	for name, tt := range map[string]struct {
		err  error
		want int
	}{
		"done":                        {nil, 0},
		"the chain does not verify":   {audit.ErrIntegrity, 3},
		"the same, wrapped":           {fmt.Errorf("tenant x: %w", audit.ErrIntegrity), 3},
		"the check could not be done": {errors.New("audit unavailable"), 1},
		"any other command's failure": {errors.New("give a canonical --tenant UUID"), 1},
	} {
		if got := exitCode(tt.err); got != tt.want {
			t.Errorf("%s: exit status %d, want %d", name, got, tt.want)
		}
	}
	if out, err := run(t, "audit", "--help"); err != nil || !strings.Contains(out, "Exit status: 0") || !strings.Contains(out, "3 it does not") {
		t.Errorf("the help does not say what the exit status means: %v\n%s", err, out)
	}
}
