package gateway

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"golang.org/x/net/http2"

	"github.com/heracles-jo/ai-engineering-os/internal/workertransport"
)

// wssIdleTimeout ends an upgraded connection with no stream (ADR-033
// decision 9).
const wssIdleTimeout = 2 * time.Minute

// CloseWSS stops upgraded connections, which http.Server.Close no longer
// owns. Call after closing the listener and before Drain.
func (s *Server) CloseWSS() {
	if s.closeWSS != nil {
		s.closeWSS()
	}
}

func (s *Server) withWSS(direct, rpc http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != workertransport.Path {
			direct.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet || r.Proto != "HTTP/1.1" || r.RequestURI != workertransport.Path ||
			len(r.Header.Values("Origin")) != 0 || r.ContentLength != 0 || len(r.TransferEncoding) != 0 ||
			len(r.Header.Values("Sec-WebSocket-Protocol")) != 1 || r.Header.Get("Sec-WebSocket-Protocol") != workertransport.Subprotocol {
			http.Error(w, "invalid upgrade", http.StatusBadRequest)
			return
		}
		// Enrollment shares this listener and may omit a certificate.
		// Require a verified chain here. As for direct connections, the
		// registry judges the leaf on every RPC and heartbeat.
		if r.TLS == nil || r.TLS.Version != tls.VersionTLS13 || len(r.TLS.VerifiedChains) == 0 || len(r.TLS.PeerCertificates) == 0 {
			http.Error(w, "client certificate required", http.StatusUnauthorized)
			return
		}
		s.streams.Add(1)
		defer s.streams.Add(-1)
		if s.wss.Err() != nil {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
			return
		}
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{workertransport.Subprotocol}})
		if err != nil {
			return
		}
		conn := workertransport.BinaryConn(ws, *r.TLS)
		defer conn.Close()
		stop := context.AfterFunc(s.wss, func() { _ = conn.Close() })
		defer stop()
		h2 := s.tunnelServer()
		h2.ServeConn(conn, &http2.ServeConnOpts{
			Context: s.wss, Handler: rpc,
			BaseConfig: &http.Server{ErrorLog: log.New(errorLog{s.log}, "", 0)},
		})
	})
}

// tunnelServer is the HTTP/2 server of one upgraded connection: idle two
// minutes, and a write that makes no progress for two leases ends the
// connection (ADR-033 decision 9). Tests may shorten either.
func (s *Server) tunnelServer() *http2.Server {
	idle, writeByte := wssIdleTimeout, 2*s.lease
	if d := time.Duration(s.wssIdle.Load()); d > 0 {
		idle = d
	}
	if d := time.Duration(s.wssWriteByte.Load()); d > 0 {
		writeByte = d
	}
	return &http2.Server{IdleTimeout: idle, WriteByteTimeout: writeByte}
}
