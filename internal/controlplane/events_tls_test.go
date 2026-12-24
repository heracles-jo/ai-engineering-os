package controlplane

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
)

// One TLS connection on the test clock, including net/http's stream timers.
type eventListener struct {
	net.Conn
	accepted bool
	closed   chan struct{}
}

func (l *eventListener) Addr() net.Addr { return l.LocalAddr() }
func (l *eventListener) Close() error   { close(l.closed); return nil }
func (l *eventListener) Accept() (net.Conn, error) {
	if !l.accepted {
		l.accepted = true
		return l.Conn, nil
	}
	<-l.closed
	return nil, net.ErrClosed
}

func openEventTLS(t *testing.T, proto string, handler http.Handler) *http.Response {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ip := net.IPv6loopback
	cert := &x509.Certificate{IPAddresses: []net.IP{ip}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	server, client := net.Pipe()
	ln := &eventListener{Conn: server, closed: make(chan struct{})}
	srv := &http.Server{
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}},
		Handler:   handler,
	}
	go func() {
		if err := srv.ServeTLS(ln, "", ""); err != http.ErrServerClosed {
			t.Errorf("ServeTLS: %v", err)
		}
	}()
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots},
		Protocols:       new(http.Protocols),
		HTTP2:           &http.HTTP2Config{MaxReceiveBufferPerStream: 256}, // room for ready, less than one event
		DialContext:     func(context.Context, string, string) (net.Conn, error) { return client, nil },
	}
	tr.Protocols.SetHTTP1(proto == "HTTP/1.1")
	tr.Protocols.SetHTTP2(proto == "HTTP/2.0")
	t.Cleanup(func() {
		client.Close()
		tr.CloseIdleConnections()
		srv.Close()
	})
	req, err := http.NewRequestWithContext(t.Context(), "GET", "https://"+net.JoinHostPort(ip.String(), "443")+"/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.Proto != proto || resp.TLS == nil || resp.StatusCode != http.StatusOK ||
		resp.Header.Get("Content-Type") != "text/event-stream; charset=utf-8" || resp.Header.Get("X-Accel-Buffering") != "no" ||
		resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("want SSE over %s with TLS, got %s %s %v", proto, resp.Proto, resp.Status, resp.Header)
	}
	return resp
}

func TestIdleEventStreamTLS(t *testing.T) {
	for _, proto := range []string{"HTTP/1.1", "HTTP/2.0"} {
		for _, end := range []string{"session", "shutdown"} {
			t.Run(proto+"/"+end, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					testIdleEventStreamTLS(t, proto, end)
				})
			})
		}
	}
}

func testIdleEventStreamTLS(t *testing.T, proto, end string) {
	fake := newFakeIdentity()
	fake.put(testToken, fake.principal(), true)
	ev := newFakeEvents(fake.principal().TenantID)
	defer ev.Close()
	interval, count := 15*time.Second, 3
	if end == "shutdown" {
		// Leave a single gap longer than the server limit handed
		// back at headers, with no intervening deadline updates.
		interval, count = 40*time.Second, 1
	}
	router := NewRouter(Options{Identity: fake, Events: ev, EventWriteTimeout: 10 * time.Second, EventKeepalive: interval})
	start := time.Now()
	resp := openEventTLS(t, proto, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		TrackWriteLimit(w, r, router)
	}))
	id := at(ev.tenant, 0)
	for i := 0; i <= count; i++ {
		name, want := "keepalive", "event: keepalive\nid: "+id+"\ndata: {}\n\n"
		if i == 0 {
			name, want = "ready", "retry: 3000\n\nevent: ready\nid: "+id+"\ndata: {\"resumed\":false}\n\n"
		}
		got := make([]byte, len(want))
		if _, err := io.ReadFull(resp.Body, got); err != nil {
			t.Fatalf("waiting for %s after %s: stream ended: %v", name, time.Since(start), err)
		}
		if string(got) != want || time.Since(start) != time.Duration(i)*interval || fake.checks.Load() != int64(i+1) {
			t.Fatalf("at %s got %q after %d checks", time.Since(start), got, fake.checks.Load())
		}
	}
	synctest.Wait()
	elapsed, checks := time.Duration(count)*interval, int64(count+1)
	if end == "shutdown" {
		ev.Close()
	} else {
		fake.put(testToken, identity.Principal{}, false)
		elapsed += interval
		checks++
	}
	if n, err := resp.Body.Read(make([]byte, 1)); n != 0 || err != io.EOF {
		t.Fatalf("stream ended at %s after %d checks: %d bytes, %v", time.Since(start), fake.checks.Load(), n, err)
	}
	if time.Since(start) != elapsed || fake.checks.Load() != checks || ev.left.Load() != 1 || fake.auths.Load() != 0 {
		t.Fatalf("ended at %s: checks=%d, left=%d, session uses=%d", time.Since(start), fake.checks.Load(), ev.left.Load(), fake.auths.Load())
	}
}

// Observe the actual transport flush without changing its deadlines.
type eventFlush struct {
	http.ResponseWriter
	calls int
	err   error
}

func (w *eventFlush) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *eventFlush) Flush()                      { _ = w.FlushError() }
func (w *eventFlush) FlushError() error {
	w.calls++
	w.err = http.NewResponseController(w.ResponseWriter).Flush()
	return w.err
}

func TestBlockedEventStreamTLS(t *testing.T) {
	for _, proto := range []string{"HTTP/1.1", "HTTP/2.0"} {
		for _, end := range []string{"deadline", "shutdown"} {
			t.Run(proto+"/"+end, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					fake := newFakeIdentity()
					fake.put(testToken, fake.principal(), true)
					ev := newFakeEvents(fake.principal().TenantID)
					defer ev.Close()
					router := NewRouter(Options{Identity: fake, Events: ev, EventKeepalive: time.Hour})
					var flush eventFlush
					done := make(chan struct{})
					resp := openEventTLS(t, proto, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						defer close(done)
						flush.ResponseWriter = w
						TrackWriteLimit(&flush, r, router)
					}))
					// Leave the body unread. The next frame fits in the
					// server buffer but cannot flush through the pipe
					// (HTTP/1) or the stream flow-control window (HTTP/2).
					start := time.Now()
					ev.add(events.WorkerConnected, nil)
					synctest.Wait()
					if flush.calls != 2 || ev.left.Load() != 0 {
						t.Fatalf("expected blocked second flush, calls=%d left=%d", flush.calls, ev.left.Load())
					}
					want := 10 * time.Second
					if end == "shutdown" {
						ev.Close()
						want = 0
					}
					select {
					case <-done:
					case <-time.After(11 * time.Second):
						t.Fatal("still blocked past the write limit")
					}
					if time.Since(start) != want || ev.left.Load() != 1 || flush.err == nil {
						t.Fatalf("after %s: left=%d, flush error=%v", time.Since(start), ev.left.Load(), flush.err)
					}
					if proto == "HTTP/1.1" {
						if !errors.Is(flush.err, os.ErrDeadlineExceeded) {
							t.Errorf("flush: %v, want timeout", flush.err)
						}
					} else if _, err := io.Copy(io.Discard, resp.Body); err == nil || !strings.Contains(err.Error(), "INTERNAL_ERROR") {
						t.Errorf("want HTTP/2 reset, got %v", err)
					}
				})
			})
		}
	}
}
