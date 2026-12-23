// Package workertransport carries the same gRPC channel directly over TLS
// or over a binary WebSocket on the gateway's TLS listener (ADR-033).
package workertransport

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/grpc/credentials"
)

const (
	Path        = "/v1/workers/connect"
	Subprotocol = "aeos.worker.grpc.v1"
)

// handshakeTimeout bounds the TLS handshake of a WSS connection on its
// own, as net/http's TLSHandshakeTimeout did before the handshake moved
// here: a gateway that accepts the socket and says nothing costs this
// long, not the caller's whole deadline. A variable for tests only.
var handshakeTimeout = 10 * time.Second

// Credentials fixes the channel's transport for its whole life,
// including any new connections it makes for configuration calls.
func Credentials(config *tls.Config, wss bool) credentials.TransportCredentials {
	if wss {
		return &websocketTLS{config.Clone()}
	}
	return credentials.NewTLS(config)
}

// websocketTLS upgrades the very socket gRPC dialed (including through
// CONNECT). The TLS peer of that upgrade is the peer of every RPC on it.
type websocketTLS struct{ config *tls.Config }

func (c *websocketTLS) Info() credentials.ProtocolInfo {
	return credentials.ProtocolInfo{SecurityProtocol: "tls"}
}

func (c *websocketTLS) Clone() credentials.TransportCredentials {
	return &websocketTLS{c.config.Clone()}
}

func (*websocketTLS) OverrideServerName(string) error {
	return errors.New("worker: cannot override gateway authority")
}

func (*websocketTLS) ServerHandshake(net.Conn) (net.Conn, credentials.AuthInfo, error) {
	return nil, nil, errors.New("worker: client credentials only")
}

func (c *websocketTLS) ClientHandshake(ctx context.Context, authority string, raw net.Conn) (net.Conn, credentials.AuthInfo, error) {
	// The TLS handshake is this side's, as for direct gRPC: its checks
	// (pins or roots and name, the client key) and its errors are the
	// same, so a pin that does not match says so on either transport.
	// What the server says after it (HTTP, WebSocket) is not passed on.
	cfg := c.config.Clone()
	cfg.NextProtos = []string{"http/1.1"}
	cfg.MinVersion = tls.VersionTLS13
	if cfg.ServerName == "" {
		host, _, err := net.SplitHostPort(authority)
		if err != nil {
			host = authority
		}
		cfg.ServerName = host
	}
	conn := tls.Client(raw, cfg)
	hctx, cancel := context.WithTimeout(ctx, handshakeTimeout)
	err := conn.HandshakeContext(hctx)
	cancel()
	if err != nil {
		return nil, nil, err
	}
	// The Upgrade must never go to a different endpoint or follow a
	// redirect: net/http gets this one connection, once.
	var once sync.Once
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	tr := &http.Transport{
		Protocols: protocols, MaxResponseHeaderBytes: 64 << 10,
		DialTLSContext: func(context.Context, string, string) (net.Conn, error) {
			var given net.Conn
			once.Do(func() { given = conn })
			if given == nil {
				return nil, net.ErrClosed
			}
			return given, nil
		},
	}
	defer tr.CloseIdleConnections()
	u := url.URL{Scheme: "wss", Host: authority, Path: Path}
	ws, res, err := websocket.Dial(ctx, u.String(), &websocket.DialOptions{
		HTTPClient: &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		Subprotocols: []string{Subprotocol},
	})
	if err != nil {
		_ = conn.Close()
		// Do not propagate response headers, bodies or WebSocket errors.
		return nil, nil, errors.New("worker: WSS handshake failed")
	}
	if res.TLS == nil || res.TLS.Version != tls.VersionTLS13 || ws.Subprotocol() != Subprotocol {
		_ = ws.CloseNow()
		return nil, nil, errors.New("worker: WSS protocol not negotiated")
	}
	info := credentials.TLSInfo{
		State: *res.TLS, CommonAuthInfo: credentials.CommonAuthInfo{SecurityLevel: credentials.PrivacyAndIntegrity},
	}
	return BinaryConn(ws, *res.TLS), info, nil
}

// BinaryConn presents the ordered bytes of the binary messages as one
// connection. HTTP/2, not WebSocket message boundaries, frames the RPCs.
// NetConn streams reads. No entire WebSocket message is buffered.
func BinaryConn(ws *websocket.Conn, state tls.ConnectionState) net.Conn {
	conn := websocket.NetConn(context.Background(), ws, websocket.MessageBinary)
	// NetConn disables the library limit. Bound each carrier message
	// separately from the protobuf limits enforced inside the channel.
	ws.SetReadLimit(1 << 20)
	return &binaryConn{conn, ws, state}
}

type binaryConn struct {
	net.Conn
	ws    *websocket.Conn
	state tls.ConnectionState
}

// ServeConn uses this for Request.TLS, and thus the gRPC peer information.
func (c *binaryConn) ConnectionState() tls.ConnectionState { return c.state }

// Do not wait for the peer's close handshake on cancellation or shutdown.
func (c *binaryConn) Close() error {
	err := c.ws.CloseNow()
	_ = c.Conn.Close() // stop NetConn's deadline timers after the socket is closed
	return err
}
