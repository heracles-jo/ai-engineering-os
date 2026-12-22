package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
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

	// prepare, then rotate to what was prepared (ADR-031).
	out, err = run(t, "gateway", "prepare")
	if err != nil {
		t.Fatalf("gateway prepare: %v\n%s", err, out)
	}
	next, err := gateway.LoadNextIdentity(dir, time.Now())
	if err != nil || next == nil {
		t.Fatalf("after prepare: %v", err)
	}
	if !strings.Contains(out, "fingerprint: "+next.Pin()) || !strings.Contains(out, "gateway rotate") {
		t.Fatalf("gateway prepare:\n%s", out)
	}
	noGatewayKey(out)
	if out, err := run(t, "gateway", "prepare"); err == nil {
		t.Fatalf("a second prepare succeeded:\n%s", out)
	}
	if still, err := gateway.LoadIdentity(dir, time.Now()); err != nil || still.Pin() != rotated.Pin() {
		t.Fatalf("prepare changed the certificate in use: %v", err)
	}
	out, err = run(t, "gateway", "rotate")
	if err != nil {
		t.Fatalf("gateway rotate to the prepared one: %v\n%s", err, out)
	}
	if now, err := gateway.LoadIdentity(dir, time.Now()); err != nil || now.Pin() != next.Pin() || !strings.Contains(out, "prepared certificate") {
		t.Fatalf("gateway rotate to the prepared one:\n%s (%v)", out, err)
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
		"WSS without a gateway":           {[]string{"--gateway-wss"}, "needs --gateway-addr"},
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

// standInGit puts a git that only says a version in PATH, and nothing
// else: no real git and no gitleaks is reachable, so a server that went
// past the check of git stops at the next thing it needs instead of
// listening. It returns the file of standInScript.
func standInGit(t *testing.T, says string) (record string) {
	t.Helper()
	return standInScript(t, "echo '"+says+"'")
}

// standInScript puts a git that runs script in PATH, and nothing else. It
// returns a file the git adds a line to every time it is run.
func standInScript(t *testing.T, script string) (record string) {
	t.Helper()
	bin := t.TempDir()
	record = filepath.Join(t.TempDir(), "ran")
	body := "#!/bin/sh\necho \"git $*\" >> '" + record + "'\n" + script + "\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	return record
}

// tree is every file under dir: its mode and what it holds.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		out[rel] = info.Mode().String()
		if info.Mode().IsRegular() {
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(raw)
			out[rel] += " " + hex.EncodeToString(sum[:])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// ADR-028: the configuration store leaves the check of file modes to git,
// and releases of git up to 2.37.2 do not make it. A server that is asked
// for the store does not start with a git older than 2.38.0, and says
// what it needs and what it found.
func TestServeRefusesAnOldGit(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	t.Setenv(envCADir, "")
	t.Setenv(envGatewayAddr, "")
	t.Setenv(envConfigDir, "")
	dir := filepath.Join(t.TempDir(), "config")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	// The commands of the signing key run no git: with an old one in
	// PATH they work, and it is never run.
	record := standInScript(t, "echo 'git version 2.34.1'")
	for _, command := range []string{"init", "rotate-key", "show-key"} {
		if out, err := run(t, "config", command, "--config-dir", dir); err != nil {
			t.Fatalf("config %s: %v\n%s", command, err, out)
		}
	}
	if ran, err := os.ReadFile(record); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a command of the signing key ran git: %q (%v)", ran, err)
	}
	// They work with no git at all.
	t.Setenv("PATH", t.TempDir())
	if out, err := run(t, "config", "show-key", "--config-dir", dir); err != nil {
		t.Fatalf("config show-key: %v\n%s", err, out)
	}
	before := tree(t, dir)
	const marker = "SYNTHETIC-MARKER-0be4"
	noise := `printf '\033[31m` + marker + `\033[0m\nsecond ` + marker + `\n'`
	for name, tt := range map[string]struct{ script, want string }{
		"older":                 {"echo 'git version 2.34.1'", "is git 2.34.1"},
		"just older":            {"echo 'git version 2.37.7'", "is git 2.37.7"},
		"a candidate":           {"echo 'git version 2.38.0.rc0'", "is git 2.38.0 (release candidate)"},
		"no version to read":    {"echo 'git version unknown'", "said no version that can be read"},
		"an empty part":         {"echo 'git version 2.38.0.windows.'", "said no version that can be read"},
		"writes and fails":      {noise + "; " + noise + " >&2; exit 1", "failed when asked for its version"},
		"writes no version":     {noise + "; " + noise + " >&2", "said no version that can be read"},
		"old and writes beside": {"echo 'git version 2.34.1 (" + marker + ")'; " + noise + " >&2", "is git 2.34.1"},
	} {
		record := standInScript(t, tt.script)
		out, err := run(t, "serve", "--addr", "127.0.0.1:0", "--config-dir", dir)
		if err == nil {
			t.Fatalf("%s: serve started:\n%s", name, out)
		}
		for _, part := range []string{"git 2.38.0 or newer is required", tt.want, "file mode"} {
			if !strings.Contains(out, part) {
				t.Errorf("%s: the refusal lacks %q:\n%s", name, part, out)
			}
		}
		// Nothing the executable wrote is shown.
		if strings.Contains(out, marker) || strings.Contains(out, "\x1b") {
			t.Errorf("%s: the refusal repeats what git wrote:\n%q", name, out)
		}
		// serve did run this git, and asked it one thing.
		if ran, err := os.ReadFile(record); err != nil || !strings.HasSuffix(strings.TrimSpace(string(ran)), " version") || strings.Count(string(ran), "\n") != 1 {
			t.Errorf("%s: serve ran git as %q (%v)", name, ran, err)
		}
		// The directory may come from the environment.
		t.Setenv(envConfigDir, dir)
		if out, err := run(t, "serve", "--addr", "127.0.0.1:0"); err == nil || !strings.Contains(out, "git 2.38.0 or newer is required") {
			t.Errorf("%s, with %s set: %v\n%s", name, envConfigDir, err, out)
		}
		t.Setenv(envConfigDir, "")
	}
	// A server that refused made nothing in the store's directory and
	// changed no file of it.
	after := tree(t, dir)
	if len(after) != len(before) {
		t.Fatalf("the directory held %v and now holds %v", before, after)
	}
	for path, was := range before {
		if after[path] != was {
			t.Fatalf("%s was %s and is %s", path, was, after[path])
		}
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

// gitWarning is what a server without the configuration store logs about
// a git the store would not open with (ADR-028, decision 3).
const gitWarning = "the configuration store is off, and would not start with the git of this host"

// gitWarnings returns the records of a server's log that are gitWarning.
// The log holds other records, and other warnings: a server whose
// database cannot be reached says so about its event listener, when it
// gets to it before it is stopped. Those are not looked at. The sentence
// in a line that is not such a record fails the test.
func gitWarnings(t *testing.T, logs string) []map[string]any {
	t.Helper()
	var found []map[string]any
	for _, line := range strings.Split(logs, "\n") {
		var record map[string]any
		if json.Unmarshal([]byte(line), &record) == nil && record["msg"] == gitWarning {
			found = append(found, record)
		}
	}
	if said := strings.Count(logs, "would not start with the git"); said != len(found) {
		t.Errorf("the log speaks of the git of this host %d times, and %d of them are records with that message:\n%s", said, len(found), logs)
	}
	return found
}

// A server that is not asked for the configuration store asks git for its
// version and for nothing else. It starts with any git, and says once
// that the store would not.
func TestServeWithoutTheStoreStartsWithAnOldGit(t *testing.T) {
	t.Setenv(envAppDatabaseURL, "postgres://nobody@127.0.0.1:1/none?sslmode=disable&connect_timeout=1")
	t.Setenv(envCADir, "")
	t.Setenv(envGatewayAddr, "")
	t.Setenv(envConfigDir, "")
	// started runs the server until it says it listens, stops it, and
	// returns what it logged.
	started := func(t *testing.T, flags ...string) string {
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
		root.SetArgs(append([]string{"serve", "--addr", "127.0.0.1:0"}, flags...))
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
	// warned looks for the one warning about the git in PATH, and reads
	// it on its own record: its level, the class and code of the refusal and
	// the version the store needs, and nothing else. The refusal's text
	// (the path of that git, how it ends) is not in it: P1-004B (ADR-024
	// decision 35) changed the line from the error's text to these fields.
	// A warning about anything else does not stand in for it.
	warned := func(t *testing.T, name, logs, ends string) {
		t.Helper()
		found := gitWarnings(t, logs)
		if len(found) != 1 {
			t.Errorf("%s: the log holds %d warnings about the git of this host, want 1:\n%s", name, len(found), logs)
			return
		}
		record := found[0]
		if record["level"] != "WARN" {
			t.Errorf("%s: the level of the warning is %v", name, record["level"])
		}
		want := map[string]any{"errorClass": "internal", "code": "config_store.git_unusable", "required": "2.38.0"}
		for field, value := range want {
			if record[field] != value {
				t.Errorf("%s: the warning's %s is %v, want %v", name, field, record[field], value)
			}
		}
		for field := range record {
			if _, ok := want[field]; !ok && field != "time" && field != "level" && field != "msg" {
				t.Errorf("%s: the warning has a field %q: %v", name, field, record[field])
			}
		}
		raw, _ := json.Marshal(record)
		for _, text := range []string{ends, filepath.Join(os.Getenv("PATH"), "git")} {
			if strings.Contains(string(raw), text) {
				t.Errorf("%s: the warning repeats the refusal's text (%q): %s", name, text, raw)
			}
		}
	}
	// asked is how often the git in PATH was run, and for what.
	asked := func(t *testing.T, name, record string) {
		t.Helper()
		if ran, err := os.ReadFile(record); err != nil || !strings.HasSuffix(strings.TrimSpace(string(ran)), " version") || strings.Count(string(ran), "\n") != 1 {
			t.Errorf("%s: serve ran git as %q (%v)", name, ran, err)
		}
	}
	record := standInGit(t, "git version 2.34.1")
	warned(t, "an old git", started(t), "is git 2.34.1")
	asked(t, "an old git", record)
	// What that git writes is not in the log, whichever way it fails.
	const marker = "SYNTHETIC-MARKER-2d18"
	noise := `printf '\033[31m` + marker + `\033[0m\nsecond ` + marker + `\n'`
	for name, tt := range map[string]struct{ script, want string }{
		"writes and fails":      {noise + "; " + noise + " >&2; exit 1", "failed when asked for its version"},
		"writes no version":     {noise + "; " + noise + " >&2", "said no version that can be read"},
		"old and writes beside": {"echo 'git version 2.34.1 (" + marker + ")'; " + noise + " >&2", "is git 2.34.1"},
	} {
		record := standInScript(t, tt.script)
		logs := started(t)
		warned(t, name, logs, tt.want)
		asked(t, name, record)
		if strings.Contains(logs, marker) || strings.Contains(logs, "\x1b") || strings.Contains(logs, `\u001b`) {
			t.Errorf("%s: the log repeats what git wrote:\n%s", name, logs)
		}
	}
	// The store is off when the flag is given empty, whatever the
	// environment names: a host that sets the directory there starts
	// without the store that way (docs/runbooks/RECOVERY.md).
	record = standInGit(t, "git version 2.34.1")
	t.Setenv(envConfigDir, filepath.Join(t.TempDir(), "config"))
	warned(t, "the flag given empty", started(t, "--config-dir="), "is git 2.34.1")
	asked(t, "the flag given empty", record)
	t.Setenv(envConfigDir, "")
	// A git that is new enough is asked and nothing is said of it. Other
	// warnings may be in the log: only the one about git is counted.
	record = standInGit(t, "git version 2.47.3")
	if found := gitWarnings(t, started(t)); len(found) != 0 {
		t.Errorf("a warning about a git that is new enough: %v", found)
	}
	asked(t, "a git that is new enough", record)
	t.Setenv("PATH", t.TempDir())
	if found := gitWarnings(t, started(t)); len(found) != 0 {
		t.Errorf("a host without git was warned: %v", found)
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

// The pins serve tells Workers (ADR-031): the gateway's, and the one
// prepared in the CA directory to replace it; a prepared file that cannot
// be used stops the server.
func TestServeGatewayPins(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	if _, err := enrollment.InitAuthority(dir, time.Now()); err != nil {
		t.Fatal(err)
	}
	if id, pin, next, err := (serveOptions{caDir: dir}).gatewayIdentity(time.Now()); id != nil || pin != "" || next != "" || err != nil {
		t.Fatalf("no gateway: %v %q %q %v", id, pin, next, err)
	}
	o := serveOptions{caDir: dir, gatewayAddr: "127.0.0.1:0"}
	id, err := gateway.InitIdentity(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got, pin, next, err := o.gatewayIdentity(time.Now()); err != nil || got.Pin() != id.Pin() || pin != id.Pin() || next != "" {
		t.Fatalf("nothing prepared: %q %q %v", pin, next, err)
	}
	prepared, err := gateway.PrepareIdentity(dir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, pin, next, err := o.gatewayIdentity(time.Now()); pin != id.Pin() || next != prepared.Pin() || err != nil {
		t.Fatalf("prepared: %q %q %v", pin, next, err)
	}
	if err := os.Chmod(filepath.Join(dir, gateway.NextIdentityFile), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := o.gatewayIdentity(time.Now()); err == nil {
		t.Fatal("an exposed prepared file was told")
	}
}

func TestBrowserTLSRequiresAPairAndSecureOrigin(t *testing.T) {
	if cfg, err := (serveOptions{}).browserTLS(); cfg != nil || err != nil {
		t.Fatal("legacy loopback mode requires no TLS files")
	}
	for _, opts := range []serveOptions{
		{browserKey: "key", publicOrigin: "https://localhost"},
		{browserCert: "cert", publicOrigin: "https://localhost"},
		{browserKey: "key", browserCert: "cert", publicOrigin: "http://localhost"},
	} {
		if _, err := opts.browserTLS(); err == nil || !strings.Contains(err.Error(), "browser TLS requires") {
			t.Errorf("incomplete or insecure options: %v", err)
		}
	}
}
