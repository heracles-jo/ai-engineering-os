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
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
)

// One connection on the test clock, including net/http's stream timers.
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

// Inspect the pipe below TLS, including writes after ServeHTTP returns.
// Tests read these fields only after synctest.Wait.
type eventPipe struct {
	net.Conn
	writing  atomic.Bool
	firstErr error
	failedAt time.Time
}

func (p *eventPipe) Write(b []byte) (int, error) {
	p.writing.Store(true)
	n, err := p.Conn.Write(b)
	p.writing.Store(false)
	if err != nil && p.firstErr == nil {
		p.firstErr, p.failedAt = err, time.Now()
	}
	return n, err
}

// The HTTP/2 transport reads ahead even when nobody reads the body.
type eventReader struct {
	net.Conn
	pause, resume chan struct{}
}

func (c *eventReader) Read(b []byte) (int, error) {
	select {
	case <-c.pause:
		<-c.resume
	default:
	}
	return c.Conn.Read(b)
}

type eventTransport struct {
	plain  bool
	window int
	server *http.Server
	pipe   *eventPipe
	reader *eventReader
	state  atomic.Int32
}

func (trp *eventTransport) connState() http.ConnState {
	return http.ConnState(trp.state.Load())
}

func openEventTLS(t *testing.T, proto string, handler http.Handler) *http.Response {
	t.Helper()
	return new(eventTransport).open(t, proto, handler)
}

func (trp *eventTransport) open(t *testing.T, proto string, handler http.Handler) *http.Response {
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
	trp.pipe = &eventPipe{Conn: server}
	trp.reader = &eventReader{Conn: client, pause: make(chan struct{}), resume: make(chan struct{})}
	ln := &eventListener{Conn: trp.pipe, closed: make(chan struct{})}
	srv := &http.Server{
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second,
		TLSConfig:   &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}},
		Handler:     handler,
		IdleTimeout: 60 * time.Second,
		ConnState:   func(_ net.Conn, state http.ConnState) { trp.state.Store(int32(state)) },
	}
	trp.server = srv
	scheme := "https"
	serve := func() error { return srv.ServeTLS(ln, "", "") }
	if trp.plain {
		scheme = "http"
		srv.TLSConfig = nil
		serve = func() error { return srv.Serve(ln) }
	}
	go func() {
		if err := serve(); err != http.ErrServerClosed {
			t.Errorf("serve: %v", err)
		}
	}()
	if trp.window == 0 {
		trp.window = 256 // room for ready, less than one event
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots},
		Protocols:       new(http.Protocols),
		HTTP2:           &http.HTTP2Config{MaxReceiveBufferPerStream: trp.window},
		DialContext:     func(context.Context, string, string) (net.Conn, error) { return trp.reader, nil },
	}
	tr.Protocols.SetHTTP1(proto == "HTTP/1.1")
	tr.Protocols.SetHTTP2(proto == "HTTP/2.0")
	t.Cleanup(func() {
		client.Close()
		tr.CloseIdleConnections()
		srv.Close()
	})
	req, err := http.NewRequestWithContext(t.Context(), "GET", scheme+"://"+net.JoinHostPort(ip.String(), "443")+"/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.Proto != proto || (resp.TLS == nil) != trp.plain || resp.StatusCode != http.StatusOK ||
		resp.Header.Get("Content-Type") != "text/event-stream; charset=utf-8" || resp.Header.Get("X-Accel-Buffering") != "no" ||
		resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("want SSE over %s (%s), got %s %s %v", proto, scheme, resp.Proto, resp.Status, resp.Header)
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

// Observe handler return separately from the connection's final write.
type endingStream struct {
	eventTransport
	fake     *fakeIdentity
	ev       *fakeEvents
	flush    eventFlush
	returned bool
	cancel   context.CancelFunc
	ready    string
}

func (s *endingStream) start(t *testing.T, proto string, timeout time.Duration) *http.Response {
	t.Helper()
	s.fake = newFakeIdentity()
	s.fake.put(testToken, s.fake.principal(), true)
	s.ev = newFakeEvents(s.fake.principal().TenantID)
	t.Cleanup(s.ev.Close)
	s.ready = "retry: 3000\n\nevent: ready\nid: " + at(s.ev.tenant, 0) + "\ndata: {\"resumed\":false}\n\n"
	if s.window == 0 {
		s.window = len(s.ready)
	}
	opts := Options{Identity: s.fake, Events: s.ev, EventWriteTimeout: timeout}
	if proto == "HTTP/2.0" {
		opts.EventKeepalive = 3 * time.Second // end before even the original frame deadline
	}
	router := NewRouter(opts)
	resp := s.open(t, proto, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.flush.ResponseWriter = w
		ctx, cancel := context.WithCancel(r.Context())
		s.cancel = cancel
		defer cancel()
		TrackWriteLimit(&s.flush, r.WithContext(ctx), router)
		s.returned = true
	}))
	synctest.Wait()
	return resp
}

func (s *endingStream) checkBlocked(t *testing.T, calls int) {
	t.Helper()
	synctest.Wait()
	if !s.returned || s.ev.left.Load() != 1 || s.flush.calls != calls || s.flush.err != nil || !s.pipe.writing.Load() {
		t.Fatalf("returned=%v left=%d flushes=%d err=%v writing=%v", s.returned, s.ev.left.Load(), s.flush.calls, s.flush.err, s.pipe.writing.Load())
	}
}

// Mirror shutdownBrowser's grace and Close for a blocked connection.
// The handler has already returned by the time the grace expires.
func (s *endingStream) shutdown(t *testing.T, calls int) {
	t.Helper()
	start := time.Now()
	ctx, cancel := context.WithTimeout(t.Context(), BrowserShutdownTimeout)
	defer cancel()
	s.server.RegisterOnShutdown(s.ev.Close)
	err := s.server.Shutdown(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 10*time.Second {
		t.Fatalf("shutdown after %v: %v", time.Since(start), err)
	}
	s.checkBlocked(t, calls)
	if err := s.server.Close(); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	if s.connState() != http.StateClosed || s.pipe.writing.Load() || time.Since(start) != 10*time.Second {
		t.Fatalf("after %v: state=%v writing=%v", time.Since(start), s.connState(), s.pipe.writing.Load())
	}
}

func TestHTTP1EventTermination(t *testing.T) {
	for _, transport := range []string{"plain", "tls"} {
		for _, end := range []string{"session", "hub", "cancel", "shutdown"} {
			t.Run(transport+"/"+end, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					var s endingStream
					s.plain = transport == "plain"
					limit := 10 * time.Second
					if end == "shutdown" {
						limit = 20 * time.Second // isolate Close from the write timeout
					} else if end == "cancel" {
						limit = 4 * time.Second // use the configured limit
					}
					resp := s.start(t, "HTTP/1.1", limit)
					b := make([]byte, len(s.ready))
					if _, err := io.ReadFull(resp.Body, b); err != nil || string(b) != s.ready {
						t.Fatalf("ready %q: %v", b, err)
					}
					// Stop reading before the terminating chunk.
					switch end {
					case "shutdown":
						s.shutdown(t, 1)
						return
					case "cancel":
						time.Sleep(time.Second)
						s.cancel()
					case "session":
						s.fake.put(testToken, identity.Principal{}, false)
						time.Sleep(15 * time.Second)
					case "hub":
						time.Sleep(3 * time.Second)
						s.ev.Close()
					}
					start := time.Now()
					s.checkBlocked(t, 1)
					time.Sleep(limit + time.Second)
					synctest.Wait()
					if !errors.Is(s.pipe.firstErr, os.ErrDeadlineExceeded) || s.pipe.failedAt.Sub(start) != limit {
						t.Fatalf("after %s: state=%v writing=%v first write error=%v at %v", time.Since(start), s.connState(), s.pipe.writing.Load(), s.pipe.firstErr, s.pipe.failedAt)
					}
					time.Sleep(4 * time.Second) // allow 5s total for TLS close_notify
					synctest.Wait()
					if s.connState() != http.StateClosed {
						t.Fatalf("connection still %v", s.connState())
					}
				})
			})
		}
	}
}

func TestHTTP2EventTermination(t *testing.T) {
	t.Run("zero window", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var s endingStream
			resp := s.start(t, "HTTP/2.0", 0)
			// Ready consumed the entire window. Do not read the body
			// (return credit) until after the server closes the stream.
			s.ev.Close()
			synctest.Wait()
			if !s.returned || s.connState() != http.StateIdle || s.flush.calls != 1 || s.flush.err != nil {
				t.Fatalf("at zero credit: returned=%v state=%v", s.returned, s.connState())
			}
			if b, err := io.ReadAll(resp.Body); err != nil || string(b) != s.ready {
				t.Fatalf("body %q, error %v", b, err)
			}
		})
	})
	for _, mode := range []string{"final flush", "earlier flush"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var s endingStream
				s.window = 4096
				s.start(t, "HTTP/2.0", 0)
				// Let the pending Read take one keepalive, then stop the
				// transport before the next connection write.
				close(s.reader.pause)
				defer close(s.reader.resume)
				time.Sleep(3 * time.Second)
				want, calls := http.StateIdle, 2
				if mode == "earlier flush" {
					// One more keepalive puts a blocked connection
					// flush ahead of END_STREAM in the scheduler.
					time.Sleep(3 * time.Second)
					want, calls = http.StateActive, 3
				}
				synctest.Wait()
				if s.pipe.writing.Load() != (want == http.StateActive) {
					t.Fatalf("before hub close: writing=%v", s.pipe.writing.Load())
				}
				s.ev.Close()
				s.checkBlocked(t, calls)
				// Even IdleTimeout's GOAWAY needs the connection writer.
				time.Sleep(65 * time.Second)
				synctest.Wait()
				if s.connState() != want || !s.pipe.writing.Load() || s.pipe.firstErr != nil {
					t.Fatalf("state=%v writing=%v err=%v", s.connState(), s.pipe.writing.Load(), s.pipe.firstErr)
				}
				// HTTP/2 reports Idle to the hook, but the outer
				// net/http connection still waits for ServeConn.
				s.shutdown(t, calls)
			})
		})
	}
}
