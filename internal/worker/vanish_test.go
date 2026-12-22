package worker

import (
	"net"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// cutProxy stands between the Worker and the gateway. Until it is cut it
// passes bytes both ways; cut, the connections it holds then go one of
// two ways, while new ones pass again:
//   - silent: the gateway is gone without a word and TCP stays open. The
//     proxy keeps taking what the Worker writes, so every write succeeds,
//     and sends nothing back.
//   - fin: the gateway's side ends with a FIN and no RST, and without the
//     WebSocket close frame or HTTP/2 GOAWAY a gateway would send.
type cutProxy struct {
	t       *testing.T
	ln      net.Listener
	target  string
	accepts atomic.Int32

	mu    sync.Mutex
	pairs [][2]net.Conn
	cut   map[net.Conn]bool // client sides that are cut
	ended map[net.Conn]bool // client sides whose copying stopped
	// fins counts the half-closes (FIN) sent to the Worker by a cut.
	fins int
}

func newCutProxy(t *testing.T, target string) *cutProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &cutProxy{t: t, ln: ln, target: target, cut: map[net.Conn]bool{}, ended: map[net.Conn]bool{}}
	t.Cleanup(func() {
		_ = ln.Close()
		p.mu.Lock()
		defer p.mu.Unlock()
		for _, pair := range p.pairs {
			_ = pair[0].Close()
			_ = pair[1].Close()
		}
	})
	go p.serve()
	return p
}

func (p *cutProxy) addr() string { return p.ln.Addr().String() }

func (p *cutProxy) serve() {
	for {
		client, err := p.ln.Accept()
		if err != nil {
			return
		}
		p.accepts.Add(1)
		upstream, err := net.Dial("tcp", p.target)
		if err != nil {
			_ = client.Close()
			continue
		}
		p.mu.Lock()
		p.pairs = append(p.pairs, [2]net.Conn{client, upstream})
		p.mu.Unlock()
		go p.pass(client, upstream, client)
		go p.pass(upstream, client, client)
	}
}

// pass copies from src to dst until the pair is cut; from then on it
// reads and drops what src sends.
func (p *cutProxy) pass(src, dst, client net.Conn) {
	defer func() {
		p.mu.Lock()
		p.ended[client] = true
		p.mu.Unlock()
	}()
	buf := make([]byte, 32<<10)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			p.mu.Lock()
			cut := p.cut[client]
			p.mu.Unlock()
			if !cut {
				if _, werr := dst.Write(buf[:n]); werr != nil {
					return
				}
			}
		}
		if err != nil {
			return
		}
	}
}

// cutAll cuts every connection the proxy holds, silently or with a FIN.
// A FIN goes to each connection still open; it must leave.
func (p *cutProxy) cutAll(fin bool) {
	p.t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, pair := range p.pairs {
		client, upstream := pair[0], pair[1]
		open := !p.cut[client] && !p.ended[client]
		p.cut[client] = true
		// The gateway never hears from this Worker again.
		_ = upstream.Close()
		if fin && open {
			if err := client.(*net.TCPConn).CloseWrite(); err != nil {
				p.t.Fatalf("the FIN to an open connection: %v", err)
			}
			p.fins++
		}
	}
}

func (p *cutProxy) finsSent() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fins
}

// A gateway that is gone without a word, or with only a FIN, is noticed by
// the heartbeats' silence on either transport, and the Worker dials again
// without waiting on a close that no one answers: no close frame, no
// GOAWAY. Measured on an idle and on a loaded machine (load about 21) the
// next dial comes 0.21-0.23 s after a silent cut (the silence of two
// intervals and the backoff) and 0.011-0.024 s after a FIN, on both
// transports; a WebSocket close that waits for the peer's close frame (in
// place of CloseNow) makes the silent cut 1.2 s over WSS.
//
// What is checked, apart from the times: the gateway saw each stream on
// the transport asked for, before the cut and after it; a FIN case sent a
// FIN to the open connection and a silent one sent none. The times: never
// more than a second (which tells CloseNow from a close that waits); a FIN
// is noticed within one interval (0.1 s, four times what was measured),
// so it is not the silence that noticed it; a silent cut is not noticed
// before half an interval, because only the silence can notice it and the
// last answer came at most an interval before the cut. Load only makes a
// notice later, so the lower bound does not move with it; the upper ones
// have the margins above.
func TestAVanishedGatewayIsNoticedOnEitherTransport(t *testing.T) {
	for _, tr := range []Transport{GRPC, WSS} {
		for _, fin := range []bool{false, true} {
			name := string(tr) + "/silent"
			if fin {
				name = string(tr) + "/fin"
			}
			t.Run(name, func(t *testing.T) {
				p := startPlane(t)
				proxy := newCutProxy(t, p.addr)
				dir := filepath.Join(t.TempDir(), "state")
				if _, err := Enroll(ctx, EnrollOptions{StateDir: dir, Server: proxy.addr(), ServerPin: p.pin, Code: testCode, KeyStorage: StorageFile}); err != nil {
					t.Fatal(err)
				}
				r := start(t, dir, func(o *RunOptions) { o.Transport = tr })
				connected := func() int { return strings.Count(r.logs.String(), `"msg":"connected"`) }
				waitFor(t, "the first stream", func() bool { return connected() == 1 })
				if seen := p.transportsSeen(); !slices.Equal(seen, []Transport{tr}) {
					t.Fatalf("the gateway saw %v before the cut, want [%s]", seen, tr)
				}
				before := proxy.accepts.Load()
				cutAt := time.Now()
				proxy.cutAll(fin)
				waitFor(t, "the next dial", func() bool { return proxy.accepts.Load() > before })
				took := time.Since(cutAt)
				t.Logf("%s: the next dial came %v after the cut", name, took)
				if limit := time.Second; took > limit {
					t.Fatalf("the next dial came %v after the cut; the silence is %v. Log:\n%s", took, 2*testInterval, r.logs)
				}
				switch fins := proxy.finsSent(); {
				case fin && fins == 0:
					t.Fatal("no FIN was sent to the open connection")
				case !fin && fins != 0:
					t.Fatalf("a silent cut sent %d FINs", fins)
				case fin && took >= testInterval:
					t.Fatalf("a FIN was noticed %v after the cut, not within an interval (%v): the silence, not the FIN, ended the stream", took, testInterval)
				case !fin && took < testInterval/2:
					t.Fatalf("a silent cut was noticed %v after it, before the silence could end the stream", took)
				}
				waitFor(t, "the Worker on the gateway again", func() bool { return connected() == 2 })
				if seen := p.transportsSeen(); !slices.Equal(seen, []Transport{tr, tr}) {
					t.Fatalf("the gateway saw %v, want [%s %s]", seen, tr, tr)
				}
				r.stop()
			})
		}
	}
}
