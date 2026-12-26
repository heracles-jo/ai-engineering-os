package controlplane

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

// TrackWriteLimit lets fail tell a peer reset from our own HTTP/2 reset.
// Both otherwise arrive as context.Canceled. HTTP/1 write timeouts do
// not cancel requests. Call only for the REST API, never a Worker RPC.
func TrackWriteLimit(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if r.ProtoMajor != 2 {
		next.ServeHTTP(w, r)
		return
	}
	ctx := r.Context()
	limit := &writeLimit{ResponseWriter: w, rc: http.NewResponseController(w), ctx: ctx}
	if srv, _ := ctx.Value(http.ServerContextKey).(*http.Server); srv != nil && srv.WriteTimeout > 0 {
		// Take over the browser limit at handler entry. The gateway has
		// no server-wide limit and sets its own on enrollment below.
		until := time.Now().Add(srv.WriteTimeout)
		if err := limit.rc.SetWriteDeadline(time.Time{}); err == nil {
			_ = limit.SetWriteDeadline(until)
		}
	}
	defer limit.finish()
	next.ServeHTTP(limit, r.WithContext(context.WithValue(ctx, writeLimitKey{}, &limit.expired)))
}

type writeLimitKey struct{}

func writeLimitExpired(ctx context.Context) bool {
	expired, _ := ctx.Value(writeLimitKey{}).(*atomic.Bool)
	return expired != nil && expired.Load()
}

type writeLimit struct {
	http.ResponseWriter
	rc      *http.ResponseController
	ctx     context.Context
	expired atomic.Bool
	timer   *time.Timer
	done    chan struct{}
	until   time.Time
	started bool
}

func (w *writeLimit) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Until the response starts, put the mark BEFORE asking net/http to
// reset the stream. Do not cancel the context ourselves: the transport
// still sends INTERNAL_ERROR, and the store still sees context.Canceled.
func (w *writeLimit) SetWriteDeadline(until time.Time) error {
	if w.started {
		return w.rc.SetWriteDeadline(until)
	}
	w.stop()
	w.until = until
	if !until.IsZero() {
		w.done = make(chan struct{})
		w.timer = time.AfterFunc(time.Until(until), func() {
			defer close(w.done)
			if w.ctx.Err() == nil {
				w.expired.Store(true)
				_ = w.rc.SetWriteDeadline(until.Add(-time.Nanosecond))
			}
		})
	}
	return nil
}

// Join a running callback before changing the timer or returning the
// ResponseWriter to net/http.
func (w *writeLimit) stop() {
	if w.timer != nil && !w.timer.Stop() {
		<-w.done
	}
	w.timer = nil
}

// Once headers go out there is no REST failure left to classify. Give
// net/http the remaining time for writing (including its final flush).
// Event streams replace that deadline on each write as usual.
func (w *writeLimit) finish() {
	if !w.started {
		w.started = true
		w.stop()
		// A peer reset cancels the stream. Restoring its deadline would
		// arm a new timer on a closed stream. Our shutdown cut has a
		// distinct cause and can still leave a response to flush.
		if !w.until.IsZero() && !w.expired.Load() && context.Cause(w.ctx) != context.Canceled {
			_ = w.rc.SetWriteDeadline(w.until)
		}
	}
}

func (w *writeLimit) WriteHeader(status int) {
	w.finish()
	w.ResponseWriter.WriteHeader(status)
}

func (w *writeLimit) Write(b []byte) (int, error) {
	w.finish()
	return w.ResponseWriter.Write(b)
}
