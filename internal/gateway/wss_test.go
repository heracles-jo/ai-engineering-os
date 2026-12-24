package gateway

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/test/bufconn"

	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

func bothTransports(t *testing.T, check func(*testing.T, bool)) {
	t.Helper()
	t.Run("grpc", func(t *testing.T) { check(t, false) })
	t.Run("wss", func(t *testing.T) { check(t, true) })
}

// Fail the test if a second transport creates a second session namespace.
// The fake applies the same epoch condition as the registry.
type fencedRegistry struct{ updatingRegistry }

func (r *fencedRegistry) Heartbeat(ctx context.Context, p enrollment.Peer, epoch int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if epoch != r.epoch {
		return enrollment.ErrSessionReplaced
	}
	r.heartbeats++
	return nil
}

func (r *fencedRegistry) Exchange(ctx context.Context, p enrollment.Peer, epoch int64, x enrollment.Exchange) (enrollment.ExchangeResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if epoch != r.epoch {
		return enrollment.ExchangeResult{}, enrollment.ErrSessionReplaced
	}
	return r.updatingRegistry.Exchange(ctx, p, epoch, x)
}

func TestCrossTransportReplayAndFencing(t *testing.T) {
	bothTransports(t, func(t *testing.T, wss bool) {
		for _, stale := range []string{"ack", "heartbeat"} {
			t.Run(stale, func(t *testing.T) {
				reg := &fencedRegistry{}
				reg.updates = []enrollment.Update{{Seq: 3, Certificate: []byte("renewal")}}
				h := startUpdating(t, reg, "", "")
				cert := h.ca.client(t)
				open := func(wss bool) stream {
					h.wss = wss
					s := h.connect(&cert)
					send(t, s, resumingHello(1))
					wantAck(t, s, 1, 1)
					if string(wantUpdate(t, s, 3).GetRenewedCertificate().GetCertificate()) != "renewal" {
						t.Fatal("lost update")
					}
					return s
				}
				old := open(wss)
				current := open(!wss)
				if stale == "ack" {
					send(t, old, workerAck(2, 3))
				} else {
					send(t, old, heartbeat(2))
				}
				wantEnd(t, old, codes.Aborted)
				send(t, current, workerAck(2, 3))
				send(t, current, heartbeat(3))
				wantAck(t, current, 3, 3)
				if _, beats, _, _ := reg.snapshot(); beats != 1 {
					t.Fatalf("recorded %d heartbeats", beats)
				}
				if x := reg.seen(); len(x) != 3 || x[2].Acked != 3 {
					t.Fatalf("unexpected exchanges: %+v", x)
				}
			})
		}
	})
}

func TestWSSUpgrade(t *testing.T) {
	h := start(t, nil)
	disabled := startGateway(t, nil, time.Nanosecond, nil, false)
	cert, other := h.ca.client(t), newTestCA(t).client(t)
	valid := h.clientTLS(&cert)
	old := valid.Clone()
	old.MinVersion, old.MaxVersion = tls.VersionTLS12, tls.VersionTLS12
	for _, tc := range []struct {
		name     string
		h        *harness
		cfg      *tls.Config
		protocol string
		headers  http.Header
		want     int
	}{
		{"off", disabled, disabled.clientTLS(nil), workertransport.Subprotocol, nil, 404},
		{"no certificate", h, h.clientTLS(nil), workertransport.Subprotocol, nil, 401},
		{"unknown CA", h, h.clientTLS(&other), workertransport.Subprotocol, nil, 0},
		{"old TLS", h, old, workertransport.Subprotocol, nil, 0},
		{"browser", h, valid, workertransport.Subprotocol, http.Header{"Origin": {"https://" + h.addr}}, 400},
		{"wrong protocol", h, valid, "other", nil, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			tr := &http.Transport{DialContext: tc.h.dial, TLSClientConfig: tc.cfg}
			defer tr.CloseIdleConnections()
			ws, resp, err := websocket.Dial(ctx, "wss://"+tc.h.addr+workertransport.Path, &websocket.DialOptions{
				HTTPClient: &http.Client{Transport: tr}, HTTPHeader: tc.headers, Subprotocols: []string{tc.protocol},
			})
			if err == nil {
				_ = ws.CloseNow()
				t.Fatal("accepted")
			}
			got := 0
			if resp != nil {
				got = resp.StatusCode
			}
			if got != tc.want || ctx.Err() != nil {
				t.Fatalf("status %d, want %d (%v)", got, tc.want, err)
			}
		})
	}
}

func TestWSSShutdown(t *testing.T) {
	h := start(t, nil)
	h.wss = true
	s := h.worker()
	send(t, s, hello(workerproto.Version))
	wantAck(t, s, 1, 1)
	p, ok := peer.FromContext(s.Context())
	if !ok {
		t.Fatal("missing gateway peer")
	}
	info, ok := p.AuthInfo.(credentials.TLSInfo)
	// A client offering only HTTP/1.1 may omit ALPN.
	if !ok || info.State.NegotiatedProtocol == "h2" || len(info.State.PeerCertificates) == 0 ||
		Pin(info.State.PeerCertificates[0]) != h.id.Pin() {
		t.Fatalf("connection TLS info: %v, ALPN %q, certificates %d", ok, info.State.NegotiatedProtocol, len(info.State.PeerCertificates))
	}
	_ = h.srv.Close()
	h.gw.CloseWSS()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := h.gw.Drain(ctx); err != nil {
		t.Fatal(err)
	}
	if _, _, _, closed := h.reg.snapshot(); len(closed) != 1 {
		t.Fatalf("closed %v", closed)
	}
}

func TestWSSRejectsText(t *testing.T) {
	h := start(t, nil)
	cert := h.ca.client(t)
	tr := &http.Transport{DialContext: h.dial, TLSClientConfig: h.clientTLS(&cert)}
	defer tr.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "wss://"+h.addr+workertransport.Path, &websocket.DialOptions{
		HTTPClient: &http.Client{Transport: tr}, Subprotocols: []string{workertransport.Subprotocol},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	if err := ws.Write(ctx, websocket.MessageText, []byte("text")); err != nil {
		t.Fatal(err)
	}
	for {
		_, _, err := ws.Read(ctx)
		if err != nil {
			if websocket.CloseStatus(err) != websocket.StatusUnsupportedData {
				t.Fatal(err)
			}
			break
		}
	}
}

// Exercise the credentials on a real TLS socket without trusting the
// server. A pin failure must end the handshake before the HTTP request.
func TestWSSChecksServer(t *testing.T) {
	id, err := InitIdentity(caDir(t), testNow)
	if err != nil {
		t.Fatal(err)
	}
	ca := newTestCA(t)
	cert := ca.client(t)
	cfg := (&harness{id: id}).clientTLS(&cert)
	var checked atomic.Bool
	cfg.VerifyConnection = func(tls.ConnectionState) error {
		checked.Store(true)
		return errors.New("wrong pin")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ln := bufconn.Listen(64 << 10)
	defer ln.Close()
	requests := make(chan int, 1)
	go func() {
		raw, err := ln.Accept()
		if err != nil {
			requests <- -1
			return
		}
		defer raw.Close()
		c := tls.Server(raw, id.TLSConfig(ca.pool()))
		if _, err := http.ReadRequest(bufio.NewReader(c)); err == nil {
			requests <- 1
			return
		}
		requests <- 0
	}()
	raw, err := ln.DialContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = workertransport.Credentials(cfg, true).ClientHandshake(ctx, "gateway.test:443", raw)
	_ = raw.Close()
	select {
	case n := <-requests:
		if n != 0 {
			t.Fatalf("HTTP requests after failed verification: %d", n)
		}
	case <-ctx.Done():
		t.Fatal("server did not finish reading")
	}
	if !checked.Load() || err == nil || ctx.Err() != nil {
		t.Fatalf("verified %v, result %v", checked.Load(), err)
	}
}

// Even a trusted gateway cannot redirect the Worker or select a different
// protocol. Use a private test endpoint on the same certificate.
func TestWSSRejectsRedirectAndMissingProtocol(t *testing.T) {
	for _, redirect := range []bool{true, false} {
		h := start(t, nil)
		cert := h.ca.client(t)
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := h.gw.HTTPServer(h.addr, h.id, h.ca.pool(), nil)
		var requests atomic.Int32
		srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			if redirect {
				http.Redirect(w, r, "/elsewhere", http.StatusFound)
				return
			}
			ws, err := websocket.Accept(w, r, nil)
			if err == nil {
				_ = ws.CloseNow()
			}
		})
		go func() { _ = srv.ServeTLS(ln, "", "") }()
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		var d net.Dialer
		raw, err := d.DialContext(ctx, "tcp", ln.Addr().String())
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		_, _, err = workertransport.Credentials(h.clientTLS(&cert), true).ClientHandshake(ctx, h.addr, raw)
		_ = raw.Close()
		_ = srv.Close()
		timedOut := ctx.Err() != nil
		cancel()
		if err == nil || timedOut || requests.Load() != 1 {
			t.Fatalf("redirect %v, result %v, requests %d", redirect, err, requests.Load())
		}
	}
}
