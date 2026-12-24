package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
)

// deadlineWriter is a ResponseWriter that counts the deadlines set on it.
type deadlineWriter struct {
	*httptest.ResponseRecorder
	reads, writes atomic.Int32
}

func (w *deadlineWriter) SetReadDeadline(time.Time) error  { w.reads.Add(1); return nil }
func (w *deadlineWriter) SetWriteDeadline(time.Time) error { w.writes.Add(1); return nil }

// Found by the race detector in the seventh round's checks: grpc's
// ServeHTTP returns when the request ends, while the method's goroutine
// goes on, and a deadline set then on the finished ResponseWriter is a
// data race and a nil dereference in net/http that stops the server. The
// stream's method is handed a controller that does nothing once the
// handler has returned: the Worker stream's (holdWrites) and a
// configuration call's (restartCallLimit).
func TestNoDeadlineAfterTheHandlerReturned(t *testing.T) {
	for _, path := range []string{connectMethod, configMethods + "Fetch"} {
		t.Run(path, func(t *testing.T) {
			var ctx atomic.Pointer[context.Context]
			srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
				c := stream.Context()
				ctx.Store(&c)
				return nil
			}))
			w := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
			r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(""))
			r.ProtoMajor, r.ProtoMinor, r.Proto = 2, 0, "HTTP/2"
			r.Header.Set("Content-Type", "application/grpc")
			handler(srv, nil, func() time.Duration { return time.Minute }).ServeHTTP(w, r)
			got := ctx.Load()
			if got == nil {
				t.Fatal("the method did not run")
			}
			reads, before := w.reads.Load(), w.writes.Load()
			// The method goes on after the handler returned.
			holdWrites(*got, time.Minute)
			restartCallLimit(*got)
			if after := w.writes.Load(); after != before || w.reads.Load() != reads {
				t.Fatalf("a deadline was set on the ResponseWriter after its handler returned (reads %d to %d, writes %d to %d)", reads, w.reads.Load(), before, after)
			}
		})
	}
}

// While the handler runs, the deadlines are set.
func TestDeadlinesWhileTheHandlerRuns(t *testing.T) {
	for _, path := range []string{connectMethod, configMethods + "Fetch"} {
		t.Run(path, func(t *testing.T) {
			w := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
			type counts struct{ read, write int32 }
			observed := make(chan [2]counts, 1)
			srv := grpc.NewServer(grpc.UnknownServiceHandler(func(_ any, stream grpc.ServerStream) error {
				before := counts{w.reads.Load(), w.writes.Load()}
				if path == connectMethod {
					holdWrites(stream.Context(), time.Minute)
				} else {
					restartCallLimit(stream.Context())
				}
				observed <- [2]counts{before, {w.reads.Load(), w.writes.Load()}}
				return nil
			}))
			defer srv.Stop()
			r := httptest.NewRequest(http.MethodPost, path, nil)
			r.ProtoMajor, r.ProtoMinor, r.Proto = 2, 0, "HTTP/2"
			r.Header.Set("Content-Type", "application/grpc")
			handler(srv, nil, func() time.Duration { return time.Minute }).ServeHTTP(w, r)
			want := [2]counts{{0, 0}, {0, 1}}
			if path != connectMethod {
				want = [2]counts{{1, 1}, {2, 2}}
			}
			select {
			case got := <-observed:
				if got != want {
					t.Fatalf("deadlines before and after method helper: %v, want %v", got, want)
				}
			default:
				t.Fatal("method did not run")
			}
		})
	}
}

func TestGatewayHandshakeBudget(t *testing.T) {
	gw, err := New(Options{Registry: &fakeRegistry{}})
	if err != nil {
		t.Fatal(err)
	}
	id, err := InitIdentity(caDir(t), testNow)
	if err != nil {
		t.Fatal(err)
	}
	srv := gw.HTTPServer("gateway.test:443", id, newTestCA(t).pool(), nil)
	// net/http bounds the handshake by the shortest positive header,
	// read or write timeout. Streams must not have a global I/O timeout.
	if srv.ReadHeaderTimeout != 5*time.Second || srv.ReadTimeout != 0 || srv.WriteTimeout != 0 {
		t.Fatalf("header/read/write timeouts = %v/%v/%v", srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout)
	}
}
