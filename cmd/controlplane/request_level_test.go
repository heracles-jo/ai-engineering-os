package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/gateway"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
)

// Stand in only for the database wait. ServeTLS, the transport, the
// enrollment wrapper and the REST handlers all run on the test clock.
type pendingLookup struct {
	controlplane.IdentityService
	controlplane.WorkerService
	entered chan context.Context
	release chan struct{}
}

func (p pendingLookup) wait(ctx context.Context) error {
	p.entered <- ctx
	<-ctx.Done()
	<-p.release // keep the transport cut independent of a handler return
	return ctx.Err()
}

func (p pendingLookup) Authenticate(ctx context.Context, _ string) (identity.Principal, error) {
	return identity.Principal{}, p.wait(ctx)
}

func (p pendingLookup) Enroll(ctx context.Context, _, _ string) (enrollment.Enrollment, error) {
	return enrollment.Enrollment{}, p.wait(ctx)
}

func TestListenerShutdownTiming(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gw, err := gateway.New(gateway.Options{Registry: struct{ gateway.Registry }{}})
		if err != nil {
			t.Fatal(err)
		}
		entered := make(chan struct{})
		release := make(chan struct{})
		defer close(release)
		server := func(ended chan<- time.Time) *http.Server {
			return &http.Server{Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				entered <- struct{}{}
				<-r.Context().Done()
				ended <- time.Now()
				<-release
			})}
		}
		browserEnd, gatewayEnd := make(chan time.Time, 1), make(chan time.Time, 1)
		browser, worker := server(browserEnd), server(gatewayEnd)
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		var start time.Time
		err = runListeners(ctx, browser, worker, gw, slog.New(slog.DiscardHandler), func(errs chan<- error) {
			for _, srv := range []*http.Server{browser, worker} {
				conn, client := net.Pipe()
				t.Cleanup(func() { client.Close() })
				ln := &pipeListener{conn: conn, closed: make(chan struct{})}
				go func() { errs <- srv.Serve(ln) }()
				if _, err := client.Write([]byte("GET / HTTP/1.0\r\n\r\n")); err != nil {
					t.Fatal(err)
				}
				<-entered
			}
			start = time.Now()
			stop()
		})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("shutdown: %v", err)
		}
		if g, b := (<-gatewayEnd).Sub(start), (<-browserEnd).Sub(start); g != 0 || b != 10*time.Second {
			t.Errorf("requests ended after gateway %s, browser %s, want 0s and 10s", g, b)
		}
	})
}

func TestListenerFailureLevel(t *testing.T) {
	for _, listener := range []string{"browser", "gateway"} {
		for _, end := range []string{"peer", "peer late return", "deadline", "shutdown", "shutdown response"} {
			if end == "shutdown response" && listener != "gateway" {
				continue
			}
			for _, proto := range []string{"HTTP/1.1", "HTTP/2.0"} {
				if end == "deadline" && proto == "HTTP/1.1" {
					continue // no stream reset on HTTP/1
				}
				t.Run(listener+"/"+end+"/"+proto, func(t *testing.T) {
					synctest.Test(t, func(t *testing.T) {
						testListenerFailure(t, listener, end, proto)
					})
				})
			}
		}
	}
}

func testListenerFailure(t *testing.T, listener, end, proto string) {
	var logs bytes.Buffer
	logger := slog.New(slog.DiscardHandler)
	p := pendingLookup{entered: make(chan context.Context), release: make(chan struct{})}
	router := controlplane.NewRouter(controlplane.Options{Identity: p, Workers: p,
		Logger: slog.New(slog.NewJSONHandler(&logs, nil))})
	finished := make(chan struct{})
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(finished)
		if r.Proto != proto {
			t.Errorf("got %s, want %s", r.Proto, proto)
		}
		router.ServeHTTP(w, r)
	})
	cert, key := browserPair(t, nil)
	cfg, err := browserOptions(cert, key).browserTLS()
	if err != nil {
		t.Fatal(err)
	}
	browser := browserServer("", api, cfg, logger)
	srv := browser
	clientCtx, leave := context.WithCancel(context.Background())
	defer leave()
	req, err := http.NewRequestWithContext(clientCtx, "GET", "https://localhost/v1/session", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: "aeos_session", Value: "test"})
	var gw *gateway.Server
	var worker *http.Server
	if listener == "gateway" {
		id, err := gateway.InitIdentity(t.TempDir(), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		gw, err = gateway.New(gateway.Options{Registry: struct{ gateway.Registry }{}})
		if err != nil {
			t.Fatal(err)
		}
		worker = gw.HTTPServer("", id, x509.NewCertPool(), api)
		srv = worker
		req, err = http.NewRequestWithContext(clientCtx, "POST", "https://aeos-gateway"+gateway.EnrollPath, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
	}
	roots := x509.NewCertPool()
	roots.AddCert(srv.TLSConfig.Certificates[0].Leaf)
	server, client := net.Pipe()
	defer client.Close()
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots},
		Protocols:       new(http.Protocols),
		DialContext:     func(context.Context, string, string) (net.Conn, error) { return client, nil },
	}
	tr.Protocols.SetHTTP1(proto == "HTTP/1.1")
	tr.Protocols.SetHTTP2(proto == "HTTP/2.0")
	defer tr.CloseIdleConnections()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var lookup context.Context
	ln := &pipeListener{conn: server, closed: make(chan struct{})}
	// Exercise both possible orders after the cut. A fast enrollment
	// failure can reach the client before Close reaches its connection.
	answered := make(chan struct{})
	if strings.HasPrefix(end, "shutdown") && worker != nil {
		ln.onClose = func() {
			if cause := context.Cause(lookup); cause != http.ErrServerClosed {
				t.Errorf("cause at gateway listener close: %v", cause)
			} else if end == "shutdown response" {
				<-answered
			}
		}
	}
	stopped := make(chan error, 1)
	go func() {
		stopped <- runListeners(ctx, browser, worker, gw, logger, func(errs chan<- error) {
			go func() { errs <- srv.ServeTLS(ln, "", "") }()
		})
	}()
	result := make(chan error, 1)
	go func() {
		defer close(answered)
		resp, err := tr.RoundTrip(req)
		if resp != nil {
			if end == "shutdown response" {
				var body struct{ Code, TraceID string }
				if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || resp.StatusCode != 503 || body.Code != "unavailable" || body.TraceID == "" {
					t.Errorf("enrollment response: %d, %+v, %v", resp.StatusCode, body, err)
				}
			}
			resp.Body.Close()
		}
		result <- err
	}()
	select {
	case lookup = <-p.entered:
	case err := <-result:
		t.Fatalf("request ended before lookup: %v", err)
	case <-finished:
		t.Fatalf("lookup not reached: %s", logs.String())
	}
	start := time.Now()
	want, cause := "ERROR", context.Canceled
	peer := end == "peer" || end == "peer late return"
	switch {
	case peer:
		want = "INFO"
		leave()
	case end == "shutdown" || end == "shutdown response":
		cause = http.ErrServerClosed
		stop()
	}
	<-lookup.Done()
	if got := context.Cause(lookup); got != cause {
		t.Errorf("cause %v, want %v", got, cause)
	}
	if end == "deadline" && time.Since(start) != 30*time.Second {
		t.Errorf("write limit after %s", time.Since(start))
	}
	if end == "peer late return" {
		if elapsed := time.Since(start); elapsed >= 30*time.Second {
			t.Fatalf("peer cancellation reached the store after %s", elapsed)
		}
		// The store sees the cancellation now but returns after the
		// write limit. The timer must not reclassify this peer reset.
		time.Sleep(31 * time.Second)
	}
	if end == "shutdown" {
		err := <-stopped
		if (worker == nil && !errors.Is(err, context.DeadlineExceeded)) || (worker != nil && err != nil) {
			t.Errorf("shutdown: %v", err)
		}
	}
	close(p.release)
	<-finished
	out := logs.String()
	if strings.Count(out, `"msg":"request failed"`) != 1 || !strings.Contains(out, `"level":"`+want+`","msg":"request failed","traceId":"`) || !strings.Contains(out, `"errorClass":"cancelled"`) {
		t.Errorf("want %s cancelled, got %s", want, out)
	}
	err = <-result
	if end == "deadline" && (err == nil || !strings.Contains(err.Error(), "INTERNAL_ERROR")) {
		t.Errorf("client got %v, want INTERNAL_ERROR", err)
	}
	if end == "shutdown response" && err != nil {
		t.Errorf("expected enrollment failure response: %v", err)
	}
	if end == "shutdown" && err == nil {
		t.Error("transport still answered after close")
	}
	if peer && !errors.Is(err, context.Canceled) {
		t.Errorf("client got %v, want cancellation", err)
	}
	if proto == "HTTP/2.0" && (peer || end == "deadline") {
		// A reset ends just this stream. Both ends of the pipe are still open.
		if err := client.SetReadDeadline(time.Time{}); err != nil {
			t.Errorf("HTTP/2 connection closed with stream: %v", err)
		}
	}
	client.Close()
	if end != "shutdown" {
		stop()
		if err := <-stopped; err != nil {
			t.Errorf("shutdown: %v", err)
		}
	}
}
