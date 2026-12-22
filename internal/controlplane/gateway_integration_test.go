//go:build integration

package controlplane_test

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
	"github.com/heracles-jo/ai-engineering-os/internal/worker"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// machine is one Worker: its state directory and, while it runs, its Run.
type machine struct {
	t      *testing.T
	dir    string
	id     string
	logs   *syncBuffer
	cancel context.CancelFunc
	done   chan error
}

func (m *machine) run() {
	m.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel, m.done, m.logs = cancel, make(chan error, 1), &syncBuffer{}
	m.t.Cleanup(cancel)
	go func() {
		m.done <- worker.Run(ctx, worker.RunOptions{
			StateDir: m.dir, Version: "1.2.3", Logger: slog.New(slog.NewJSONHandler(m.logs, nil)),
			// A Worker that gets no answer for two intervals connects
			// again. The interval is long enough that a slow database
			// on a busy machine does not look like that.
			HeartbeatInterval: 250 * time.Millisecond, MinBackoff: 10 * time.Millisecond, MaxBackoff: 50 * time.Millisecond,
		})
	}()
}

func (m *machine) wait() error {
	m.t.Helper()
	select {
	case err := <-m.done:
		return err
	case <-time.After(15 * time.Second):
		m.t.Fatalf("the Worker did not stop; its log:\n%s", m.logs)
		return nil
	}
}

// The acceptance criteria of P1-001B with the real parts: a Worker binary's
// code (internal/worker) against the gateway and the REST API over a real
// database.
func TestWorkerConnectsThroughTheGateway(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	caDir := filepath.Join(t.TempDir(), "ca")
	ca, err := enrollment.InitAuthority(caDir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	registry, err := enrollment.NewService(db.App, ca, authz.RolePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	gatewayID, err := gateway.InitIdentity(caDir, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	var logs syncBuffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	router := controlplane.NewRouter(controlplane.Options{
		Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Workers: registry, GatewayPin: gatewayID.Pin(),
		Policy: authz.RolePolicy{}, Logger: logger,
	})
	api := httptest.NewServer(router)
	defer api.Close()
	gw, err := gateway.New(gateway.Options{Registry: registry, Logger: logger, MinHeartbeatInterval: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	gatewayAddr := ln.Addr().String()
	gatewayServer := gw.HTTPServer(gatewayAddr, gatewayID, ca.Pool(), router)
	go func() { _ = gatewayServer.ServeTLS(ln, "", "") }()
	defer gatewayServer.Close()

	setupCode, _, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	alice := newClient(t, api.URL)
	alice.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"`+setupCode+`","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`, http.StatusOK, "")

	var enrollmentCodes []string
	enroll := func(name string) *machine {
		t.Helper()
		issued := alice.want(http.MethodPost, "/v1/workers/enrollment-codes", `{"name":"`+name+`"}`, http.StatusCreated, "")
		// The fingerprint a Worker needs comes with the code.
		if issued["serverFingerprint"] != gatewayID.Pin() {
			t.Fatalf("serverFingerprint = %v, want %s", issued["serverFingerprint"], gatewayID.Pin())
		}
		code := issued["code"].(string)
		enrollmentCodes = append(enrollmentCodes, code)
		dir := filepath.Join(t.TempDir(), "state")
		state, err := worker.Enroll(ctx, worker.EnrollOptions{
			StateDir: dir, Server: gatewayAddr, ServerPin: issued["serverFingerprint"].(string), Code: code, KeyStorage: worker.StorageFile,
		})
		if err != nil {
			t.Fatalf("Enroll(%s): %v", name, err)
		}
		// A code works once, through the gateway as through the API.
		var refusal *worker.ServerError
		_, err = worker.Enroll(ctx, worker.EnrollOptions{
			StateDir: filepath.Join(t.TempDir(), "again"), Server: gatewayAddr, ServerPin: gatewayID.Pin(), Code: code, KeyStorage: worker.StorageFile,
		})
		if !errors.As(err, &refusal) || refusal.Status != http.StatusUnauthorized || refusal.Code != "invalid_enrollment_code" {
			t.Fatalf("the same code again: %v", err)
		}
		return &machine{t: t, dir: dir, id: state.WorkerID}
	}
	seen := func(id string) map[string]any {
		t.Helper()
		for _, item := range alice.workers() {
			if w := item.(map[string]any); w["id"] == id {
				return w
			}
		}
		t.Fatalf("worker %s is not listed", id)
		return nil
	}
	waitConnected := func(id string, want bool) map[string]any {
		t.Helper()
		deadline := time.Now().Add(15 * time.Second)
		for {
			w := seen(id)
			if w["connected"] == want {
				return w
			}
			if time.Now().After(deadline) {
				t.Fatalf("worker %s: connected = %v, want %v\n%s", id, w["connected"], want, logs.String())
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	// --- enrolled, not yet connected ---------------------------------------
	laptop := enroll("laptop")
	if w := seen(laptop.id); w["connected"] != false || w["lastSeenAt"] != nil || w["protocolVersion"] != nil || w["capabilityIds"] != nil {
		t.Fatalf("a Worker that never connected: %v", w)
	}

	// --- connected ---------------------------------------------------------
	laptop.run()
	w := waitConnected(laptop.id, true)
	lastSeen, err := time.Parse(time.RFC3339Nano, w["lastSeenAt"].(string))
	if err != nil || time.Since(lastSeen) > time.Minute || w["protocolVersion"] != workerproto.Version || w["workerVersion"] != "1.2.3" ||
		w["osArch"] != runtime.GOOS+"/"+runtime.GOARCH || len(w["capabilityIds"].([]any)) != 1 ||
		w["capabilityIds"].([]any)[0] != workerproto.CapabilityKeyWeak {
		t.Fatalf("a connected Worker: %v (%v)", w, err)
	}
	// It stays connected: heartbeats move lastSeenAt on.
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		later, _ := time.Parse(time.RFC3339Nano, waitConnected(laptop.id, true)["lastSeenAt"].(string))
		if later.After(lastSeen) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("lastSeenAt stayed at %s", lastSeen)
		}
	}

	// A second Worker on the same machine has its own identity and stream.
	desktop := enroll("desktop")
	desktop.run()
	waitConnected(desktop.id, true)
	// Neither replaced the other's stream: that is what two processes with
	// one key do to each other, and the gateway and the Worker both say so.
	time.Sleep(600 * time.Millisecond)
	waitConnected(laptop.id, true)
	waitConnected(desktop.id, true)
	if desktop.id == laptop.id || strings.Contains(logs.String(), `"reason":"replaced"`) ||
		strings.Contains(laptop.logs.String()+desktop.logs.String(), "another connection took") {
		t.Fatalf("the second Worker took the first one's place\n%s", logs.String())
	}

	// --- the gateway listener is not the REST API --------------------------
	insecure := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	defer insecure.CloseIdleConnections()
	for _, req := range [][2]string{
		{http.MethodGet, "/v1/workers"}, {http.MethodPost, "/v1/auth/login"}, {http.MethodPost, "/v1/workers/enrollment-codes"},
		{http.MethodGet, "/v1/session"}, {http.MethodGet, "/readyz"},
	} {
		r, err := http.NewRequest(req[0], "https://"+gatewayAddr+req[1], strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := insecure.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("%s %s on the gateway = %d, want 404", req[0], req[1], resp.StatusCode)
		}
	}

	// --- no certificate, no stream ------------------------------------------
	conn, err := grpc.NewClient(gatewayAddr, grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{InsecureSkipVerify: true})))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	streamCtx, cancelStream := context.WithTimeout(ctx, 10*time.Second)
	defer cancelStream()
	stream, err := workerv1.NewWorkerGatewayClient(conn).Connect(streamCtx)
	if err == nil {
		_, err = stream.Recv()
	}
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("a stream without a client certificate: %v, want Unauthenticated", err)
	}

	// --- revoked while connected ---------------------------------------------
	revokedAt := time.Now()
	if code, body, _ := alice.send(http.MethodPost, "/v1/workers/"+laptop.id+"/revoke", "key-revoke-00000001", ""); code != http.StatusOK ||
		body["status"] != "revoked" || body["connected"] != false {
		t.Fatalf("revoke = %d %v", code, body)
	}
	if err := laptop.wait(); !errors.Is(err, worker.ErrRefused) {
		t.Fatalf("the revoked Worker stopped with %v, want ErrRefused", err)
	}
	if took := time.Since(revokedAt); took > 5*time.Second {
		t.Errorf("the revoked Worker held its stream for %s", took)
	}
	// Started again, it is refused and stops.
	laptopConnectedLog := laptop.logs.String()
	laptop.run()
	if err := laptop.wait(); !errors.Is(err, worker.ErrRefused) {
		t.Fatalf("the revoked Worker started again: %v, want ErrRefused", err)
	}
	if w := seen(laptop.id); w["connected"] != false || w["status"] != "revoked" || w["lastSeenAt"] == nil {
		t.Fatalf("the revoked Worker: %v", w)
	}
	waitConnected(desktop.id, true)
	select {
	case err := <-desktop.done:
		t.Fatalf("revoking one Worker stopped the other: %v", err)
	default:
	}

	// --- stopped: disconnected at once, not after the lease ------------------
	desktop.cancel()
	if err := desktop.wait(); err != nil {
		t.Fatalf("a stopped Worker returned %v", err)
	}
	waitConnected(desktop.id, false)
	// And back.
	desktop.run()
	waitConnected(desktop.id, true)

	// --- the gateway goes away and comes back --------------------------------
	_ = gatewayServer.Close()
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(desktop.logs.String(), "connecting again") {
		if time.Now().After(deadline) {
			t.Fatalf("the Worker did not notice; its log:\n%s", desktop.logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var again net.Listener
	for attempt := 0; ; attempt++ {
		if again, err = net.Listen("tcp", gatewayAddr); err == nil {
			break
		}
		if attempt == 100 {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	gw2, err := gateway.New(gateway.Options{Registry: registry, Logger: logger, MinHeartbeatInterval: 50 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	restarted := gw2.HTTPServer(gatewayAddr, gatewayID, ca.Pool(), router)
	go func() { _ = restarted.ServeTLS(again, "", "") }()
	defer restarted.Close()
	waitConnected(desktop.id, true)
	deadline = time.Now().Add(10 * time.Second)
	for strings.Count(desktop.logs.String(), `"msg":"connected"`) < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("the Worker did not connect again; its log:\n%s", desktop.logs)
		}
		time.Sleep(10 * time.Millisecond)
	}
	desktop.cancel()
	if err := desktop.wait(); err != nil {
		t.Fatal(err)
	}

	// Enrollment request -> authenticated connection -> ACK on the real Worker.
	enrolled := map[string]bool{}
	connected := map[string]string{}
	for _, line := range strings.Split(logs.String(), "\n") {
		var entry struct {
			Msg, Route, TraceID, WorkerID string
			Status                        int
		}
		if line == "" {
			continue
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Route == "/v1/workers/enroll" && entry.Status/100 == 2 {
			enrolled[entry.TraceID] = true
		}
		if entry.Msg == "worker connected" {
			connected[entry.WorkerID] = entry.TraceID
		}
	}
	for _, m := range []*machine{laptop, desktop} {
		id := connected[m.id]
		workerLog := m.logs.String()
		if m == laptop {
			workerLog = laptopConnectedLog
		}
		if len(id) != 32 || !enrolled[id] || !strings.Contains(workerLog, `"traceId":"`+id+`"`) {
			t.Errorf("missing link from enrollment to Worker %s", m.id)
		}
	}
	if connected[laptop.id] == connected[desktop.id] {
		t.Error("two Workers share one trace")
	}
	// --- nothing secret in any log --------------------------------------------
	all := logs.String() + laptopConnectedLog + laptop.logs.String() + desktop.logs.String()
	for _, secret := range append(enrollmentCodes, "PRIVATE KEY", passphrase) {
		if strings.Contains(all, secret) {
			t.Errorf("a log holds %q", secret)
		}
	}
	// The refusal names the certificate by its pin and says why in the
	// registry's own sentence.
	for _, want := range []string{"worker connected", `"msg":"certificate refused","reason":"it is revoked","fingerprint":"sha256:`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the gateway log has no %q", want)
		}
	}

	// --- the audit chain after real use ----------------------------------------
	// The setup, the codes, two enrollments and a revocation wrote their
	// audit records through the API. Every one of them is in the chain: a
	// record the trigger had missed would have no link, and the chain
	// would not verify (ADR-024).
	tenantID, _, _ := alice.session()
	var key pgtype.UUID
	if err := key.Scan(tenantID); err != nil {
		t.Fatal(err)
	}
	if cp, err := audit.Export(ctx, db.Owner, key.Bytes, nil); err != nil || cp.Count < 4 {
		t.Errorf("the audit chain after the flow: %+v, %v", cp, err)
	}
}
