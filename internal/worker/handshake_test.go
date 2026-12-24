package worker

import (
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc/test/bufconn"

	workerv1 "github.com/heracles-jo/ai-engineering-os/api/gen/worker/v1"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/keyfile"
)

// Use a single running server and ticket cache. Only the Worker's
// trust or its clock changes between the two TLS 1.3 handshakes.
func TestResumedGatewayVerification(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ca")
	if err := keyfile.MakeDir(dir); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	id, err := gateway.InitIdentity(dir, now)
	if err != nil {
		t.Fatal(err)
	}
	server := id.TLSConfig(nil)
	for _, scenario := range []string{"unchanged", "pin changed", "expired"} {
		t.Run(scenario, func(t *testing.T) {
			cache := tls.NewLRUClientSessionCache(1)
			for attempt := 1; attempt <= 2; attempt++ {
				pin, at := id.Pin(), now
				want := ""
				if attempt == 2 {
					switch scenario {
					case "pin changed":
						pin = "sha256:" + strings.Repeat("0", 64)
						want = "fingerprint mismatch"
					case "expired":
						at = id.NotAfter()
						want = "not valid now"
					}
				}
				cfg := serverTLS(pin, "", func() time.Time { return at })
				cfg.ServerName, cfg.ClientSessionCache = "gateway.test", cache
				var resumed bool
				verify := cfg.VerifyConnection
				cfg.VerifyConnection = func(cs tls.ConnectionState) error {
					resumed = cs.DidResume
					return verify(cs)
				}
				err := gatewayHandshake(t, server, cfg)
				if resumed != (attempt == 2) || (want == "" && err != nil) || (want != "" && (err == nil || !strings.Contains(err.Error(), want))) {
					t.Fatalf("attempt %d: resumed=%v error=%v, want %q", attempt, resumed, err, want)
				}
			}
		})
	}
}

func gatewayHandshake(t *testing.T, server, client *tls.Config) error {
	t.Helper()
	ln := bufconn.Listen(64 << 10)
	defer ln.Close()
	done := make(chan error, 1)
	go func() {
		raw, err := ln.Accept()
		if err == nil {
			defer raw.Close()
			_, err = tls.Server(raw, server).Write([]byte{1})
		}
		done <- err
	}()
	raw, err := ln.DialContext(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := raw.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// Reading application data processes the post-handshake ticket.
	_, err = io.ReadFull(tls.Client(raw, client), make([]byte, 1))
	_ = raw.Close()
	if serverErr := <-done; err == nil && serverErr != nil {
		t.Fatal(serverErr)
	}
	return err
}

// net/http caches the environment on first use. Run the proxy in a
// fresh test process so no other test can set or inherit that cache.
func TestGatewayProxyFromEnvironment(t *testing.T) {
	const child = "AEOS_TEST_PROXY_CHILD"
	if os.Getenv(child) != "1" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestGatewayProxyFromEnvironment$")
		cmd.Env = []string{child + "=1", "TMPDIR=" + t.TempDir()}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("proxy child: %v\n%s", err, out)
		}
		return
	}
	// An unspecified address avoids the loopback exemption. The proxy
	// rejects every tunnel and never opens an upstream connection.
	const target = "0.0.0.0:1"
	var connects atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != target {
			t.Errorf("proxy got %s for %s", r.Method, r.Host)
		} else {
			connects.Add(1)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()
	t.Setenv("HTTPS_PROXY", proxy.URL)
	pin := "sha256:" + strings.Repeat("a", 64)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	_, err := Enroll(ctx, EnrollOptions{Server: target, ServerPin: pin, StateDir: filepath.Join(t.TempDir(), "state"), KeyStorage: StorageFile, Code: testCode})
	if err == nil || connects.Load() != 1 {
		t.Fatalf("enroll: %v, tunnels %d", err, connects.Load())
	}
	for _, tr := range []Transport{GRPC, WSS} {
		before := connects.Load()
		conn, err := tr.client(target, serverTLS(pin, "", time.Now))
		if err != nil {
			t.Fatal(err)
		}
		stream, err := workerv1.NewWorkerGatewayClient(conn).Connect(ctx)
		if err == nil {
			_, err = stream.Recv()
		}
		_ = conn.Close()
		if err == nil || connects.Load() <= before || ctx.Err() != nil {
			t.Fatalf("%s: %v, new tunnels %d", tr, err, connects.Load()-before)
		}
	}
}
