//go:build integration

package gatesmoke_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Keep one minute of the package timeout for cleanup. On normal completion
// let Cleanup interrupt and reap the children before cancelling their context.
func executionContext(t *testing.T) context.Context {
	parent := context.WithoutCancel(t.Context())
	if end, ok := t.Deadline(); ok {
		ctx, cancel := context.WithDeadline(parent, end.Add(-time.Minute))
		t.Cleanup(cancel)
		return ctx
	}
	ctx, cancel := context.WithCancel(parent)
	t.Cleanup(cancel)
	return ctx
}

func (l *lab) waitFor(what string, timeout time.Duration, ready func() bool) {
	l.t.Helper()
	ctx, cancel := context.WithTimeout(l.ctx, timeout)
	defer cancel()
	for {
		if ctx.Err() == nil && ready() {
			return
		}
		select {
		case <-ctx.Done():
			l.t.Fatalf("timed out waiting for %s", what)
		case <-time.After(400 * time.Millisecond):
		}
	}
}

type process struct {
	cmd    *exec.Cmd
	done   chan struct{}
	in     io.WriteCloser
	stderr bytes.Buffer // inspected only after Wait, never printed
	mu     sync.Mutex
	out    bytes.Buffer
}

func (p *process) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.out.Write(b)
}

func (p *process) events() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.out.String()
}

func start(t *testing.T, cmd *exec.Cmd) *process {
	t.Helper()
	p := &process{cmd: cmd, done: make(chan struct{})}
	cmd.Stdout, cmd.Stderr = p, &p.stderr
	in, err := cmd.StdinPipe()
	check(t, err)
	p.in = in
	check(t, cmd.Start())
	go func() { _ = cmd.Wait(); close(p.done) }()
	t.Cleanup(func() { p.stop(t) })
	return p
}

func (p *process) stop(t *testing.T) {
	t.Helper()
	select {
	case <-p.done:
		return
	default:
	}
	_ = p.cmd.Process.Signal(os.Interrupt)
	_ = p.in.Close() // also release a blocked publication on failure
	select {
	case <-p.done:
		return
	case <-time.After(12 * time.Second):
		_ = p.cmd.Process.Kill()
	}
	select {
	case <-p.done:
		t.Errorf("%s needed a forced stop", filepath.Base(p.cmd.Path))
	case <-time.After(3 * time.Second):
		t.Fatalf("%s did not exit after kill", filepath.Base(p.cmd.Path))
	}
}

func (p *process) alive(t *testing.T) {
	t.Helper()
	select {
	case <-p.done:
		t.Fatalf("%s exited early (%s)", filepath.Base(p.cmd.Path), p.cmd.ProcessState)
	default:
	}
}

type lab struct {
	ctx               context.Context
	app               tenant.Beginner
	scope             tenant.Scope
	t                 *testing.T
	long              bool
	dir, api, gateway string
	http              *http.Client
	cp                *process
	a, b              machine
}

// No host state, enrollment code, proxy, keychain or deployment settings.
func (l *lab) command(binary string, args ...string) *exec.Cmd {
	ctx := l.ctx
	if args[0] != "serve" && args[0] != "run" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(l.ctx, 30*time.Second)
		l.t.Cleanup(cancel)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(l.dir, binary), args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Dir = l.dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + l.dir, "TMPDIR=" + l.dir}
	return cmd
}

func run(t *testing.T, cmd *exec.Cmd) string {
	t.Helper()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %s failed: %v", filepath.Base(cmd.Path), cmd.Args[1], err)
	}
	return string(out)
}

func build(ctx context.Context, t *testing.T, dir string, long bool) {
	root, err := filepath.Abs("../..")
	check(t, err)
	// The long run adds only the observer to the CLI. The fast launcher
	// compiles the same observer directly alongside its own main.
	buildBinary := func(name string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(ctx, "go", append([]string{"build", "-o", filepath.Join(dir, name)}, args...)...)
		cmd.WaitDelay = 2 * time.Second
		cmd.Dir = root
		if err := cmd.Run(); err != nil {
			t.Fatalf("build %s: %v", name, err)
		}
	}
	buildBinary("controlplane", "./cmd/controlplane")
	if !long {
		buildBinary("worker", "./cmd/worker")
		buildBinary("worker-fast", "./internal/gatesmoke/testdata")
		return
	}
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{
		filepath.Join(root, "cmd/worker/gate_probe.go"): filepath.Join(root, "internal/gatesmoke/testdata/probe.go"),
	}})
	check(t, err)
	path := filepath.Join(dir, "overlay.json")
	check(t, os.WriteFile(path, overlay, 0600))
	buildBinary("worker", "-overlay", path, "./cmd/worker")
}

// serve takes addresses, not inherited listeners. Hold both reservations
// concurrently until just before starting it (as in scripts/test-e2e.sh).
func addresses(t *testing.T) (string, string) {
	a, err := net.Listen("tcp", "127.0.0.1:0")
	check(t, err)
	defer a.Close()
	b, err := net.Listen("tcp", "127.0.0.1:0")
	check(t, err)
	defer b.Close()
	return a.Addr().String(), b.Addr().String()
}

func newLab(t *testing.T) *lab {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	check(t, err)
	long := os.Getenv("AEOS_GATE_SMOKE_LONG") == "1"
	ctx := executionContext(t)
	build(ctx, t, dir, long)
	db := testdb.New(t)
	jar, err := cookiejar.New(nil)
	check(t, err)
	l := &lab{
		ctx: ctx, app: db.App, t: t, long: long, dir: dir,
		http: &http.Client{
			Jar: jar, Transport: &http.Transport{}, Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	t.Cleanup(l.http.CloseIdleConnections)
	ca, store := filepath.Join(dir, "ca"), filepath.Join(dir, "store")
	run(t, l.command("controlplane", "ca", "init", "--ca-dir", ca))
	run(t, l.command("controlplane", "gateway", "init", "--ca-dir", ca))
	run(t, l.command("controlplane", "config", "init", "--config-dir", store))
	setup := l.command("controlplane", "setup-code")
	setup.Env = append(setup.Env, "AEOS_OWNER_DATABASE_URL="+db.Owner.Config().ConnString())
	line, _, _ := strings.Cut(run(t, setup), "\n")
	code, ok := strings.CutPrefix(line, "Setup code: ")
	if !ok || code == "" {
		t.Fatal("no setup code")
	}

	addr, gw := addresses(t)
	l.api, l.gateway = "http://"+addr, gw
	serve := l.command("controlplane", "serve", "--addr", addr, "--gateway-addr", gw, "--ca-dir", ca, "--config-dir", store)
	serve.Env = append(serve.Env, "AEOS_DATABASE_URL="+db.App.Config().ConnString())
	l.cp = start(t, serve)
	l.waitFor("control plane readiness", 45*time.Second, func() bool {
		l.cp.alive(t)
		req, err := http.NewRequestWithContext(ctx, "GET", l.api+"/readyz", nil)
		check(t, err)
		r, err := l.http.Do(req)
		if err != nil {
			return false
		}
		r.Body.Close()
		return r.StatusCode == 200
	})
	var session struct {
		User, Tenant struct{ ID pgtype.UUID }
	}
	l.request("POST", "/v1/auth/setup", map[string]string{"code": code, "loginName": "gate", "displayName": "Gate", "passphrase": rand.Text()}, 200, &session)
	if !session.User.ID.Valid || !session.Tenant.ID.Valid {
		t.Fatal("missing setup session scope")
	}
	l.scope = tenant.Scope{UserID: session.User.ID.Bytes, TenantID: session.Tenant.ID.Bytes}
	return l
}

func (l *lab) request(method, path string, body map[string]string, want int, result any) {
	l.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		check(l.t, json.NewEncoder(&buf).Encode(body))
	}
	req, err := http.NewRequestWithContext(l.ctx, method, l.api+path, &buf)
	check(l.t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method == "POST" && (path == "/v1/config/revisions" || strings.HasSuffix(path, "/revoke")) {
		req.Header.Set("Idempotency-Key", rand.Text())
	}
	r, err := l.http.Do(req)
	check(l.t, err)
	defer r.Body.Close()
	if r.StatusCode != want {
		l.t.Fatalf("%s %s: HTTP %d, want %d", method, path, r.StatusCode, want)
	}
	if result != nil && json.NewDecoder(r.Body).Decode(result) != nil {
		l.t.Fatalf("invalid JSON from %s", path)
	}
}

type machine struct {
	*lab
	state, syncDir string
	p              *process
}

func (l *lab) enroll(name string) machine {
	var issued struct{ Code, ServerFingerprint string }
	l.request("POST", "/v1/workers/enrollment-codes", map[string]string{"name": name}, 201, &issued)
	if issued.Code == "" || issued.ServerFingerprint == "" {
		l.t.Fatal("missing enrollment code or gateway pin")
	}
	m := machine{lab: l, state: filepath.Join(l.dir, name+"-state"), syncDir: filepath.Join(l.dir, name+"-sync")}
	cmd := l.command("worker", "enroll", "--state-dir", m.state, "--server", l.gateway, "--server-fingerprint", issued.ServerFingerprint, "--key-storage", "file")
	cmd.Stdin = strings.NewReader(issued.Code + "\n")
	run(l.t, cmd)
	return m
}

func (m *machine) connect(filter string) {
	var cmd *exec.Cmd
	if m.long {
		cmd = m.command("worker", "run", "--state-dir", m.state, "--sync-dir", m.syncDir)
	} else {
		cmd = m.command("worker-fast", "run", m.state, m.syncDir)
	}
	if filter != "" {
		cmd.Env = append(cmd.Env, "GRPC_BINARY_LOG_FILTER="+filter)
	}
	m.p = start(m.t, cmd)
}

func (m machine) file(name string) string { return filepath.Join(m.syncDir, "personal", name) }

func (m machine) write(name, data string) {
	m.t.Helper()
	check(m.t, os.WriteFile(m.file(name), []byte(data), 0600))
}

func (m machine) expect(name, data string) {
	m.t.Helper()
	got, err := os.ReadFile(m.file(name))
	check(m.t, err)
	if string(got) != data {
		m.t.Fatalf("unexpected content in %s", name)
	}
}
