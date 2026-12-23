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
			before := w.writes.Load()
			// The method goes on after the handler returned.
			holdWrites(*got, time.Minute)
			restartCallLimit(*got)
			if after := w.writes.Load(); after != before {
				t.Fatalf("a deadline was set on the ResponseWriter after its handler returned (%d before, %d after)", before, after)
			}
		})
	}
}

// While the handler runs, the deadlines are set.
func TestDeadlinesWhileTheHandlerRuns(t *testing.T) {
	w := &deadlineWriter{ResponseRecorder: httptest.NewRecorder()}
	live := newLiveController(w)
	ctx := context.WithValue(context.Background(), writeLimitKey{}, live)
	holdWrites(ctx, time.Minute)
	if w.writes.Load() != 1 || w.reads.Load() != 0 {
		t.Fatalf("holdWrites set %d write and %d read deadlines, want 1 and 0", w.writes.Load(), w.reads.Load())
	}
	live.end()
	holdWrites(ctx, time.Minute)
	if w.writes.Load() != 1 {
		t.Fatalf("holdWrites after the end set a deadline")
	}
}
