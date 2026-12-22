package gateway

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
	"google.golang.org/protobuf/proto"

	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

// The limits of ADR-033 decision 9 that belong to WSS alone, each on its
// own: the 1 MiB WebSocket message both ways, the idle time of the
// connection's HTTP/2, and its write progress. Each test also checks that
// what it ended is gone: the gateway's handler (Drain) and its goroutines.

const carrierLimit = 1 << 20

// rawWSS opens an upgraded connection with a valid certificate and
// returns the WebSocket itself, to send what a Worker would not.
func (h *harness) rawWSS(t *testing.T) *websocket.Conn {
	t.Helper()
	cert := h.ca.client(t)
	tr := &http.Transport{DialContext: h.dial, TLSClientConfig: h.clientTLS(&cert)}
	t.Cleanup(tr.CloseIdleConnections)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "wss://"+h.addr+workertransport.Path, &websocket.DialOptions{
		HTTPClient: &http.Client{Transport: tr}, Subprotocols: []string{workertransport.Subprotocol},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ws.CloseNow() })
	return ws
}

// drained says the gateway let go of every upgraded connection, and that
// the goroutines are back to what they were.
func (h *harness) drained(t *testing.T, goroutines int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if err := h.gw.Drain(ctx); err != nil {
		t.Fatalf("the upgraded connection was not let go: %v", err)
	}
	waitFor(t, "the goroutines of the connection to end", func() bool { return runtime.NumGoroutine() <= goroutines })
}

// frames returns HTTP/2 that the gateway reads and ignores, exactly n
// bytes long: the client preface, an empty SETTINGS, and frames of an
// unknown type (RFC 9113 §5.5).
func frames(t *testing.T, n int) []byte {
	t.Helper()
	var b bytes.Buffer
	b.WriteString(http2.ClientPreface)
	fr := http2.NewFramer(&b, nil)
	if err := fr.WriteSettings(); err != nil {
		t.Fatal(err)
	}
	for left := n - b.Len(); left > 0; left = n - b.Len() {
		size := min(16384, left-9)
		if size < 0 {
			t.Fatalf("%d bytes cannot end in a frame", left)
		}
		if err := fr.WriteRawFrame(0xff, 0, 0, make([]byte, size)); err != nil {
			t.Fatal(err)
		}
	}
	if b.Len() != n {
		t.Fatalf("built %d bytes, want %d", b.Len(), n)
	}
	return b.Bytes()
}

// A message of 1 MiB is read whole by the gateway; one byte more closes
// the connection with 1009 (message too big).
func TestWSSMessageLimitFromTheWorker(t *testing.T) {
	for _, tc := range []struct {
		size   int
		closed bool
	}{{carrierLimit, false}, {carrierLimit + 1, true}} {
		h := start(t, nil)
		before := runtime.NumGoroutine()
		ws := h.rawWSS(t)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		if err := ws.Write(ctx, websocket.MessageBinary, frames(t, tc.size)); err != nil {
			cancel()
			t.Fatal(err)
		}
		conn := websocket.NetConn(ctx, ws, websocket.MessageBinary)
		var err error
		if !tc.closed {
			// Then a PING: its answer means all of the message was read.
			var ping bytes.Buffer
			if err := http2.NewFramer(&ping, nil).WritePing(false, [8]byte{1, 0, 0, 9}); err != nil {
				t.Fatal(err)
			}
			if err := ws.Write(ctx, websocket.MessageBinary, ping.Bytes()); err != nil {
				t.Fatal(err)
			}
			err = waitPingAck(conn)
		} else {
			_, err = io.Copy(io.Discard, conn)
			if code := websocket.CloseStatus(err); code != websocket.StatusMessageTooBig {
				err = errors.Join(err, errors.New("not closed with 1009"))
			} else {
				err = nil
			}
		}
		cancel()
		if err != nil {
			t.Fatalf("a message of %d bytes: %v", tc.size, err)
		}
		_ = ws.CloseNow()
		h.drained(t, before)
	}
}

func waitPingAck(conn net.Conn) error {
	fr := http2.NewFramer(nil, conn)
	for {
		f, err := fr.ReadFrame()
		if err != nil {
			return err
		}
		if p, ok := f.(*http2.PingFrame); ok && p.IsAck() && p.Data == [8]byte{1, 0, 0, 9} {
			return nil
		}
	}
}

// The Worker's side: a message of 1 MiB from the gateway is read whole,
// one byte more ends the connection with 1009. The gateway's own side is
// a private endpoint here, so what is checked after is that both ends'
// goroutines ended, not the gateway's Drain.
func TestWSSMessageLimitFromTheGateway(t *testing.T) {
	for _, tc := range []struct {
		size int
		ok   bool
	}{{carrierLimit, true}, {carrierLimit + 1, false}} {
		h := start(t, nil)
		cert := h.ca.client(t)
		before := runtime.NumGoroutine()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		srv := h.gw.HTTPServer(h.addr, h.id, h.ca.pool(), nil)
		closed := make(chan websocket.StatusCode, 1)
		srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{workertransport.Subprotocol}})
			if err != nil {
				closed <- -1
				return
			}
			defer ws.CloseNow()
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()
			if err := ws.Write(ctx, websocket.MessageBinary, make([]byte, tc.size)); err != nil {
				closed <- -1
				return
			}
			_, _, err = ws.Read(ctx)
			closed <- websocket.CloseStatus(err)
		})
		go func() { _ = srv.ServeTLS(ln, "", "") }()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		var d net.Dialer
		raw, err := d.DialContext(ctx, "tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		conn, _, err := workertransport.Credentials(h.clientTLS(&cert), true).ClientHandshake(ctx, h.addr, raw)
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.ReadFull(conn, make([]byte, tc.size))
		if tc.ok {
			_ = conn.Close()
		} else if err == nil {
			// The library hands over the byte past the limit, and fails
			// the read that follows it: the message is not taken as
			// ended, and the connection closes with 1009.
			_, err = conn.Read(make([]byte, 1))
		}
		var code websocket.StatusCode
		select {
		case code = <-closed:
		case <-ctx.Done():
			t.Fatalf("size %d: the endpoint did not end (read %v)", tc.size, err)
		}
		_ = conn.Close()
		cancel()
		_ = srv.Close()
		// Both ends let go: the Worker's connection and the endpoint's
		// handler, and their goroutines with them.
		waitFor(t, "the goroutines of both ends to end", func() bool { return runtime.NumGoroutine() <= before })
		switch {
		case tc.ok && err != nil:
			t.Fatalf("a message of %d bytes: %v", tc.size, err)
		case !tc.ok && (err == nil || code != websocket.StatusMessageTooBig):
			t.Fatalf("a message of %d bytes: read %v, closed with %v; want 1009", tc.size, err, code)
		}
	}
}

// The limits the gateway runs with when no test shortens them: idle two
// minutes, write progress two leases (ADR-033 decision 9; the second
// review's Codex R2).
func TestWSSTimeoutsByDefault(t *testing.T) {
	h := start(t, nil)
	h2 := h.gw.tunnelServer()
	if h2.IdleTimeout != 2*time.Minute || h2.WriteByteTimeout != 2*h.gw.lease || h.gw.lease <= 0 {
		t.Fatalf("idle %v, write progress %v with a lease of %v; want 2m and two leases", h2.IdleTimeout, h2.WriteByteTimeout, h.gw.lease)
	}
	gw, err := New(Options{Registry: &fakeRegistry{}})
	if err != nil {
		t.Fatal(err)
	}
	if h2 := gw.tunnelServer(); h2.IdleTimeout != 2*time.Minute || h2.WriteByteTimeout != 2*workerproto.Lease {
		t.Fatalf("by default: idle %v, write progress %v; want 2m and %v", h2.IdleTimeout, h2.WriteByteTimeout, 2*workerproto.Lease)
	}
}

// An upgraded connection with no stream ends after the idle time.
func TestWSSIdleConnectionEnds(t *testing.T) {
	h := start(t, nil)
	h.gw.wssIdle.Store(int64(200 * time.Millisecond))
	before := runtime.NumGoroutine()
	ws := h.rawWSS(t)
	cc, err := (&http2.Transport{}).NewClientConn(websocket.NetConn(context.Background(), ws, websocket.MessageBinary))
	if err != nil {
		t.Fatal(err)
	}
	if err := cc.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the gateway to end the idle connection", func() bool {
		st := cc.State()
		return st.Closed || st.Closing
	})
	_ = cc.Close()
	h.drained(t, before)
}

// A Worker that stops reading its connection while the gateway writes
// to it loses the connection after the write-progress time, not only its
// stream: the connection is let go and its goroutines end.
func TestWSSStalledConnectionEnds(t *testing.T) {
	big := make([]byte, 8192)
	var updates []enrollment.Update
	for i := range 4000 {
		updates = append(updates, enrollment.Update{Seq: uint64(i + 1), Certificate: big})
	}
	reg := &updatingRegistry{updates: updates}
	h := startUpdating(t, reg, "", "")
	h.gw.wssWriteByte.Store(int64(300 * time.Millisecond))
	before := runtime.NumGoroutine()
	ws := h.rawWSS(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conn := websocket.NetConn(ctx, ws, websocket.MessageBinary)

	// A Connect stream by hand, with flow-control windows the gateway
	// never runs out of, so that only the socket holds it back.
	var b bytes.Buffer
	b.WriteString(http2.ClientPreface)
	fr := http2.NewFramer(&b, nil)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(fr.WriteSettings(http2.Setting{ID: http2.SettingInitialWindowSize, Val: 1<<31 - 1}))
	must(fr.WriteWindowUpdate(0, 1<<31-1-65535))
	var hb bytes.Buffer
	enc := hpack.NewEncoder(&hb)
	for _, f := range [][2]string{
		{":method", "POST"}, {":scheme", "https"}, {":path", connectMethod}, {":authority", h.addr},
		{"content-type", "application/grpc"}, {"te", "trailers"},
	} {
		must(enc.WriteField(hpack.HeaderField{Name: f[0], Value: f[1]}))
	}
	must(fr.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: hb.Bytes(), EndHeaders: true}))
	msg, err := proto.Marshal(resumingHello(0))
	must(err)
	prefix := make([]byte, 5)
	binary.BigEndian.PutUint32(prefix[1:], uint32(len(msg)))
	must(fr.WriteData(1, false, append(prefix, msg...)))
	if _, err := conn.Write(b.Bytes()); err != nil {
		t.Fatal(err)
	}
	// Nothing is read from here on.
	h.drained(t, before)
	if _, _, _, closed := reg.snapshot(); len(closed) != 1 {
		t.Fatalf("sessions closed: %v", closed)
	}
	_, err = io.Copy(io.Discard, conn)
	if err == nil || strings.Contains(err.Error(), "deadline") {
		t.Fatalf("the connection was not ended by the gateway: %v", err)
	}
}

// upgradeStatus sends a WebSocket upgrade as it is given, with a valid
// certificate, and returns the gateway's status.
func (h *harness) upgradeStatus(t *testing.T, method, target string, body string) int {
	t.Helper()
	cert := h.ca.client(t)
	cfg := h.clientTLS(&cert)
	cfg.NextProtos = []string{"http/1.1"}
	tr := &http.Transport{DialContext: h.dial, TLSClientConfig: cfg}
	defer tr.CloseIdleConnections()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, "https://"+h.addr+target, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	req.Header.Set("Sec-WebSocket-Protocol", workertransport.Subprotocol)
	res, err := (&http.Client{Transport: tr}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	return res.StatusCode
}

// ADR-033 decision 3: the upgrade is a GET of the path alone, with no
// query and no body; and none is taken once the gateway shuts down.
func TestWSSUpgradeIsExact(t *testing.T) {
	h := start(t, nil)
	for _, tc := range []struct {
		name, method, target, body string
		want                       int
	}{
		{"valid", http.MethodGet, workertransport.Path, "", http.StatusSwitchingProtocols},
		{"query", http.MethodGet, workertransport.Path + "?tenant=x", "", http.StatusBadRequest},
		{"body", http.MethodGet, workertransport.Path, "x", http.StatusBadRequest},
		{"POST", http.MethodPost, workertransport.Path, "", http.StatusBadRequest},
	} {
		if got := h.upgradeStatus(t, tc.method, tc.target, tc.body); got != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.want)
		}
	}
	h.gw.CloseWSS()
	if got := h.upgradeStatus(t, http.MethodGet, workertransport.Path, ""); got != http.StatusServiceUnavailable {
		t.Errorf("while shutting down: status %d, want 503", got)
	}
}

// Enrollment is served on the listener, never through the tunnel.
func TestWSSDoesNotCarryEnrollment(t *testing.T) {
	var asked atomic.Int32
	h := start(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.WriteHeader(http.StatusTeapot)
	}))
	cert := h.ca.client(t)
	post := func(rt http.RoundTripper) int {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+h.addr+EnrollPath, strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := rt.RoundTrip(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	// Directly: the enrollment API answers.
	direct := &http.Transport{DialContext: h.dial, TLSClientConfig: h.clientTLS(&cert), ForceAttemptHTTP2: true}
	defer direct.CloseIdleConnections()
	if got := post(direct); got != http.StatusTeapot || asked.Load() != 1 {
		t.Fatalf("directly: status %d, asked %d", got, asked.Load())
	}
	// Through the tunnel: not found, and the API is not asked.
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	raw, err := h.dial(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := workertransport.Credentials(h.clientTLS(&cert), true).ClientHandshake(ctx, h.addr, raw)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	cc, err := (&http2.Transport{}).NewClientConn(conn)
	if err != nil {
		t.Fatal(err)
	}
	defer cc.Close()
	if got := post(cc); got != http.StatusNotFound || asked.Load() != 1 {
		t.Fatalf("through WSS: status %d, asked %d", got, asked.Load())
	}
}
