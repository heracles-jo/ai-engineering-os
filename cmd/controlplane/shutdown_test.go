package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
)

// A single HTTP connection entirely on the test clock.
type pipeListener struct {
	conn     net.Conn
	accepted bool
	closed   chan struct{}
	onClose  func()
}

func (l *pipeListener) Addr() net.Addr { return l.conn.LocalAddr() }
func (l *pipeListener) Close() error {
	if l.onClose != nil {
		l.onClose()
	}
	close(l.closed)
	return nil
}
func (l *pipeListener) Accept() (net.Conn, error) {
	if !l.accepted {
		l.accepted = true
		return l.conn, nil
	}
	<-l.closed
	return nil, net.ErrClosed
}

// Observe the cause synchronously at Close, before net/http or the
// handler can react to the closed transport.
type observedConn struct {
	net.Conn
	onClose func()
}

func (c observedConn) Close() error {
	c.onClose()
	return c.Conn.Close()
}

func TestBrowserShutdownCutsPendingRequests(t *testing.T) {
	for name, headers := range map[string]string{
		"opening stream": "GET /v1/events HTTP/1.1",
		"unread body":    "POST /v1/workers HTTP/1.1\r\nContent-Length: 1",
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				server, client := net.Pipe()
				entered := make(chan context.Context)
				ended := make(chan time.Time, 1)
				release := make(chan struct{})
				api := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					entered <- r.Context()
					select {
					case <-r.Context().Done(): // database wait, before reading any body
					case <-release:
						return
					}
					ended <- time.Now()
					<-release // handler return must not be what closes the connection
				})
				ctx, stop := context.WithCancel(context.Background())
				defer stop()
				logger := slog.New(slog.DiscardHandler)
				srv := browserServer("", api, nil, logger)
				closed := make(chan struct{})
				srv.ConnState = func(_ net.Conn, state http.ConnState) {
					if state == http.StateClosed {
						close(closed)
					}
				}
				var req context.Context
				conn := observedConn{server, func() {
					if cause := context.Cause(req); cause != http.ErrServerClosed {
						t.Errorf("cause at connection close: %v", cause)
					}
				}}
				result := make(chan error, 1)
				go func() {
					result <- runListeners(ctx, srv, nil, nil, logger, func(errs chan<- error) {
						go func() { errs <- srv.Serve(&pipeListener{conn: conn, closed: make(chan struct{})}) }()
					})
				}()
				if _, err := io.WriteString(client, headers+"\r\nHost: localhost\r\n\r\n"); err != nil {
					t.Fatal(err)
				}
				req = <-entered
				start := time.Now()
				defer func() {
					client.Close()
					close(release)
					<-closed
				}()
				stop()
				if err := <-result; !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("shutdown: %v", err)
				}
				if elapsed := time.Since(start); elapsed != 10*time.Second {
					t.Errorf("shutdown took %s, want 10s", elapsed)
				}
				if cause := context.Cause(req); cause != http.ErrServerClosed {
					t.Fatalf("request cancellation cause: %v", cause)
				}
				if elapsed := (<-ended).Sub(start); elapsed != 10*time.Second {
					t.Errorf("request ended after %s, want 10s", elapsed)
				}
				if err := client.SetReadDeadline(time.Time{}); !errors.Is(err, io.ErrClosedPipe) {
					t.Errorf("connection still open: %v", err)
				}
			})
		})
	}
}
