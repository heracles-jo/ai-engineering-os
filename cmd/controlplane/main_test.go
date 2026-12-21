package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/pem"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// standInGit puts a git that only says a version first in PATH, and
// nothing else: no real git and no gitleaks is reachable, so a server
// that went past the check of git stops at the next thing it needs
// instead of listening.
func standInGit(t *testing.T, says string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\necho '"+says+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

// ADR-028: with a git that does not see a file mode that is not canonical
// the configuration store would accept one, so a server that is asked for
// the store does not start, and says what it needs and what it found.
func TestServeRefusesAnOldGit(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	t.Setenv(envCADir, "")
	t.Setenv(envGatewayAddr, "")
	t.Setenv(envConfigDir, "")
	dir := filepath.Join(t.TempDir(), "config")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// The commands of the signing key run no git: they work with the old
	// one, and with none.
	standInGit(t, "git version 2.34.1")
	if out, err := run(t, "config", "init", "--config-dir", dir); err != nil {
		t.Fatalf("config init: %v\n%s", err, out)
	}
	if out, err := run(t, "config", "rotate-key", "--config-dir", dir); err != nil {
		t.Fatalf("config rotate-key: %v\n%s", err, out)
	}
	t.Setenv("PATH", t.TempDir())
	if out, err := run(t, "config", "show-key", "--config-dir", dir); err != nil {
		t.Fatalf("config show-key: %v\n%s", err, out)
	}
	before, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct{ says, want string }{
		"older":              {"git version 2.34.1", "is git 2.34.1"},
		"just older":         {"git version 2.37.7", "is git 2.37.7"},
		"a candidate":        {"git version 2.38.0.rc0", "is git 2.38.0 (release candidate)"},
		"no version to read": {"git version unknown", "no version can be read"},
	} {
		standInGit(t, tt.says)
		out, err := run(t, "serve", "--addr", "127.0.0.1:0", "--config-dir", dir)
		if err == nil {
			t.Fatalf("%s: serve started:\n%s", name, out)
		}
		for _, part := range []string{"git 2.38.0 or newer is required", tt.want, "file mode"} {
			if !strings.Contains(out, part) {
				t.Errorf("%s: the refusal lacks %q:\n%s", name, part, out)
			}
		}
		// The directory may come from the environment.
		t.Setenv(envConfigDir, dir)
		if out, err := run(t, "serve", "--addr", "127.0.0.1:0"); err == nil || !strings.Contains(out, "git 2.38.0 or newer is required") {
			t.Errorf("%s, with %s set: %v\n%s", name, envConfigDir, err, out)
		}
		t.Setenv(envConfigDir, "")
	}
	// Nothing was made in the store's directory by a server that refused.
	if after, err := os.ReadDir(dir); err != nil || len(after) != len(before) {
		t.Fatalf("the directory held %v and now holds %v (%v)", before, after, err)
	}
	// A git that is new enough is let by: what stops this server is the
	// next thing the store needs, which the stand-in PATH does not have.
	standInGit(t, "git version 2.38.0")
	out, err := run(t, "serve", "--addr", "127.0.0.1:0", "--config-dir", dir)
	if err == nil || strings.Contains(out, "or newer is required") || !strings.Contains(out, "gitleaks is not installed") {
		t.Fatalf("with git 2.38.0: %v\n%s", err, out)
	}
	if help, err := run(t, "serve", "--help"); err != nil || !strings.Contains(help, "git 2.38.0 or newer") {
		t.Fatalf("the help does not say which git is needed: %v\n%s", err, help)
	}
}

// A server that is not asked for the configuration store runs no git. It
// starts with any git, and says that the store would not.
func TestServeWithoutTheStoreStartsWithAnOldGit(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	t.Setenv(envCADir, "")
	t.Setenv(envGatewayAddr, "")
	t.Setenv(envConfigDir, "")
	// started runs the server until it says it listens, stops it, and
	// returns what it logged.
	started := func(t *testing.T) string {
		t.Helper()
		read, write, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		stderr := os.Stderr
		os.Stderr = write
		defer func() { os.Stderr = stderr }()
		ctx, stop := context.WithTimeout(context.Background(), time.Minute)
		defer stop()
		var logs strings.Builder
		done := make(chan struct{})
		go func() {
			defer close(done)
			lines := bufio.NewScanner(read)
			for lines.Scan() {
				logs.WriteString(lines.Text() + "\n")
				if strings.Contains(lines.Text(), "control plane listening") {
					stop()
				}
			}
		}()
		root := newRootCmd()
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		root.SetArgs([]string{"serve", "--addr", "127.0.0.1:0"})
		err = root.ExecuteContext(ctx)
		write.Close()
		<-done
		read.Close()
		if err != nil {
			t.Fatalf("serve: %v\n%s", err, logs.String())
		}
		if !strings.Contains(logs.String(), "control plane listening") {
			t.Fatalf("the server did not listen:\n%s", logs.String())
		}
		return logs.String()
	}
	const warning = "would not start with the git of this host"
	standInGit(t, "git version 2.34.1")
	logs := started(t)
	for _, part := range []string{warning, "git 2.38.0 or newer is required", "is git 2.34.1", `"level":"WARN"`} {
		if !strings.Contains(logs, part) {
			t.Errorf("the log lacks %q:\n%s", part, logs)
		}
	}
	standInGit(t, "git version 2.47.3")
	if logs := started(t); strings.Contains(logs, `"level":"WARN"`) {
		t.Errorf("a warning about a git that is new enough:\n%s", logs)
	}
	t.Setenv("PATH", t.TempDir())
	if logs := started(t); strings.Contains(logs, `"level":"WARN"`) {
		t.Errorf("a host without git was warned:\n%s", logs)
	}
}
