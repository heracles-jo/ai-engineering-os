package workertransport

import (
	"context"
	"crypto/tls"
	"net"
	"testing"
	"time"
)

// The TLS handshake of a WSS connection has its own bound, ten seconds,
// below the caller's deadline (the second review's Codex R1): a gateway
// that takes the socket and answers nothing does not hold the Worker for
// the whole of what gRPC gives the connection.
func TestTheHandshakeHasItsOwnBound(t *testing.T) {
	if handshakeTimeout != 10*time.Second {
		t.Fatalf("the handshake bound is %v, want 10s", handshakeTimeout)
	}
	defer func(d time.Duration) { handshakeTimeout = d }(handshakeTimeout)
	handshakeTimeout = 100 * time.Millisecond

	client, server := net.Pipe()
	defer server.Close()
	// The silent gateway: it reads what comes and never answers.
	go func() {
		buf := make([]byte, 4096)
		for {
			if _, err := server.Read(buf); err != nil {
				return
			}
		}
	}()
	const callerDeadline = time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), callerDeadline)
	defer cancel()
	creds := Credentials(&tls.Config{ServerName: "gateway.test"}, true)
	done := make(chan error, 1)
	go func() {
		_, _, err := creds.ClientHandshake(ctx, "gateway.test:443", client)
		done <- err
	}()
	// Well before the caller's deadline: the bound, not the deadline,
	// ended it. Half of it leaves room for a loaded machine.
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a handshake with a silent gateway succeeded")
		}
		if ctx.Err() != nil {
			t.Fatalf("the caller's deadline ended the handshake: %v", err)
		}
	case <-time.After(callerDeadline / 2):
		t.Fatal("the handshake waited past its own bound for the caller's deadline")
	}
}
