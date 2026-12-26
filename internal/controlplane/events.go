package controlplane

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// EventService is what the HTTP layer needs to serve the stream of events.
// *events.Service implements it. Every Scope passed to it comes from the
// authenticated session.
type EventService interface {
	Position(ctx context.Context, s tenant.Scope) (events.Position, error)
	Read(ctx context.Context, s tenant.Scope, managers bool, after int64, limit int) ([]events.Stored, events.Position, error)
	Subscribe(tenantID tenant.ID) (<-chan struct{}, func())
	// Done is closed when the server stops serving events.
	Done() <-chan struct{}
}

// BrowserShutdownTimeout bounds the wait for browser requests on shutdown (ADR-019).
const BrowserShutdownTimeout = 10 * time.Second

const (
	// defaultEventKeepalive is how often a stream that has nothing to say
	// says so, looks at its session again and reads the store whether or
	// not it was told to.
	defaultEventKeepalive = 15 * time.Second
	// defaultEventWriteTimeout is how long one write to the browser may
	// take. A reader that does not take what it is sent is cut off.
	defaultEventWriteTimeout = 10 * time.Second
	// eventStoreTimeout is how long one look at the store or at the session
	// may take. A stream does not wait on the database without end, and
	// not as long as the server waits for its requests when it stops.
	eventStoreTimeout = 5 * time.Second
	// eventBatch is how many events are read from the store at a time.
	eventBatch = 200
	// eventRetryMillis is how long the browser waits before it connects
	// again after the stream ends.
	eventRetryMillis = 3000

	defaultMaxEventStreams        = 256
	defaultMaxEventStreamsPerUser = 8
)

// Why a stream tells its reader to resync.
const (
	// resyncGap: events after the reader's last one are no longer kept.
	resyncGap = "gap"
	// resyncScope: the reader's last event is of another tenant, the one
	// the session was in before.
	resyncScope = "scope"
	// resyncUnknown: the reader's last event is not one this server sent.
	resyncUnknown = "unknown"
)

// streamCounter bounds the streams that are open at once, in all and for
// one user: each holds a goroutine and reads the database on a timer.
type streamCounter struct {
	mu      sync.Mutex
	total   int
	perUser map[tenant.ID]int
}

func (c *streamCounter) enter(user tenant.ID, max, maxPerUser int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.total >= max || c.perUser[user] >= maxPerUser {
		return false
	}
	if c.perUser == nil {
		c.perUser = map[tenant.ID]int{}
	}
	c.total++
	c.perUser[user]++
	return true
}

func (c *streamCounter) leave(user tenant.ID) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.total--
	if c.perUser[user]--; c.perUser[user] == 0 {
		delete(c.perUser, user)
	}
}

// cursor is a place in the events of a tenant: the id of an event on the
// wire, the value a browser sends back as Last-Event-ID. The tenant is
// there so that a number of one tenant is never read as a number of
// another after the session moved; the epoch, the name of the run of
// numbers (events.Position), so that a number of a run that ended is never
// read as a number of the one that followed it. A tenant that had no event
// yet has a place too: number zero of the run.
type cursor struct {
	tenant tenant.ID
	epoch  tenant.ID
	seq    int64
}

// String spells the cursor "<tenant>:<epoch>:<number>".
func (c cursor) String() string {
	return tenant.FormatID(c.tenant) + ":" + tenant.FormatID(c.epoch) + ":" + strconv.FormatInt(c.seq, 10)
}

// parseCursor reads a Last-Event-ID. ok is false for anything this server
// does not write: only the exact spelling of String is read.
func parseCursor(s string) (c cursor, ok bool) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 || len(parts[2]) == 0 || len(parts[2]) > 19 {
		return cursor{}, false
	}
	seq, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || seq < 0 {
		return cursor{}, false
	}
	tenantID, okTenant := parseID(parts[0])
	epoch, okEpoch := parseID(parts[1])
	c = cursor{tenant: tenantID, epoch: epoch, seq: seq}
	if !okTenant || !okEpoch || c.String() != s {
		return cursor{}, false
	}
	return c, true
}

// follows says whether a reader whose last place is c can be told what came
// after it in the stream at pos: the place is of the same run of numbers
// and not beyond its newest one.
func (c cursor) follows(pos events.Position) bool {
	return c.epoch == pos.Epoch && c.seq <= pos.Head
}

// sessionLookTime notes, before the session of a request for the stream
// is looked at, when that look began. The stream counts the age of what it
// knows about the session from there, not from when it starts to send.
func sessionLookTime(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionLookKey, time.Now())))
	})
}

// streamEvents serves GET /v1/events: the events of the session's tenant
// that the member may be told of, as server-sent events, from now on or
// from the event the browser names in Last-Event-ID.
//
// The stream says three things besides events. "ready": it is live, and
// from where. "resync": what the reader missed cannot be told any more;
// it must read the state again through the API, and the stream goes on
// from now. "keepalive": nothing happened; its id moves the reader's
// place past events that were addressed to someone else.
//
// A stream does not keep its session alive (identity.Service.Check): it
// ends when the session does, and when the session moves to another
// tenant.
func (h *handler) streamEvents(w http.ResponseWriter, r *http.Request) {
	principal, _ := r.Context().Value(principalKey).(identity.Principal)
	scope := tenant.Scope{TenantID: principal.TenantID, UserID: principal.UserID}
	cookie, err := r.Cookie(h.cookieName())
	if err != nil {
		writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.", false)
		return
	}
	if !h.streams.enter(scope.UserID, h.maxStreams, h.maxStreamsPerUser) {
		w.Header().Set("Retry-After", "5")
		writeError(w, r, http.StatusTooManyRequests, "too_many_streams", "Too many event streams are open.", true)
		return
	}
	defer h.streams.leave(scope.UserID)

	// The stream ends with the request and, once it has said where it
	// starts, when the server stops serving events, whatever it is doing
	// then: a read of the store that waits on the database is given up,
	// and so is a write the browser does not take.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	managers := authz.Check(h.policy, principal.Role, authz.WorkerManage) == nil
	// The session is looked at again, without being used, once in every
	// keepalive: checked is when the last good look began, and the next
	// one is due a keepalive after that. Nothing starts to be sent on a
	// look older than a keepalive: what was read from the store waits
	// for a new look first, so that a reader with much to catch up on,
	// or a store that answers slowly, is not told more after its session
	// ended, moved to another tenant or changed its role.
	//
	// At first the last good look is the one that let the request in. It
	// is older than the stream by as long as it took to say where the
	// stream starts, so its age is counted from when it began
	// (sessionLookTime), not from when the stream begins to send.
	// (Without that time a look is due at once.)
	checked, _ := r.Context().Value(sessionLookKey).(time.Time)
	due := time.NewTimer(time.Until(checked.Add(h.keepalive)))
	defer due.Stop()
	// owed: a look was made since the last message. Every look is
	// followed by a message, a keepalive when there is nothing else, so
	// that a stream is not silent for longer than a keepalive because
	// its looks fell after reads that had nothing for it.
	owed := false
	// look says whether the session still stands; an error is a look that
	// could not be made.
	look := func() (bool, error) {
		began := time.Now()
		p, err := h.checkSession(ctx, cookie.Value)
		if errors.Is(err, identity.ErrUnauthenticated) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if p.TenantID != scope.TenantID || p.UserID != scope.UserID {
			return false, nil
		}
		managers = authz.Check(h.policy, p.Role, authz.WorkerManage) == nil
		checked = began
		due.Reset(time.Until(checked.Add(h.keepalive)))
		owed = true
		return true, nil
	}
	current := func() bool {
		ok, err := look()
		if err != nil && ctx.Err() == nil {
			h.log.Warn("event stream ended", "errorClass", telemetry.Class(err))
		}
		return ok
	}

	// Subscribed before the first read: an event that commits between the
	// read and the wait is one the stream is told of.
	wake, unsubscribe := h.events.Subscribe(scope.TenantID)
	defer unsubscribe()

	pos, err := h.eventPosition(ctx, scope)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	at := cursor{tenant: scope.TenantID, epoch: pos.Epoch, seq: pos.Head}
	first, reason, resumed := "ready", "", false
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		switch c, ok := parseCursor(last); {
		case !ok:
			first, reason = "resync", resyncUnknown
		case c.tenant != scope.TenantID:
			first, reason = "resync", resyncScope
		case !c.follows(pos):
			first, reason = "resync", resyncUnknown
		case c.seq < pos.Floor:
			first, reason = "resync", resyncGap
		default:
			at.seq, resumed = c.seq, true
		}
	}

	// Where the stream starts is not said on an old look either: when
	// the request took a keepalive or more to get here, its session is
	// looked at again before the first word.
	if time.Since(checked) >= h.keepalive {
		ok, err := look()
		if err != nil {
			h.fail(w, r, err)
			return
		}
		if !ok {
			writeError(w, r, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.", false)
			return
		}
	}

	rc := http.NewResponseController(w)
	// The server's limit on writing is for responses that end. This one
	// does not: each write gets its own limit instead. (The limit on
	// reading ended with the request: net/http lifts it once the request
	// is read.) When the stream ends, stop sending events and give up
	// any pending frame write.
	var writing sync.Mutex
	ended, inWrite := false, false
	stop := context.AfterFunc(ctx, func() {
		writing.Lock()
		defer writing.Unlock()
		ended = true
		if inWrite {
			_ = rc.SetWriteDeadline(time.Now())
		}
	})
	defer stop()
	send := func(frame []byte) error {
		writing.Lock()
		if ended {
			writing.Unlock()
			return context.Canceled
		}
		err := rc.SetWriteDeadline(time.Now().Add(h.writeTimeout))
		inWrite = true
		writing.Unlock()
		defer func() {
			writing.Lock()
			// HTTP/2 resets even an idle stream when the deadline
			// fires. Clear it after Write and Flush, including on
			// failure, under the same lock as the shutdown cut.
			_ = rc.SetWriteDeadline(time.Time{})
			inWrite = false
			writing.Unlock()
		}()
		if err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		if _, err := w.Write(frame); err != nil {
			return err
		}
		owed = false
		return rc.Flush()
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	// For a proxy that would otherwise hold the events back.
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if r.ProtoMajor == 1 {
		// net/http writes the terminating chunk after we return, then
		// clears the connection deadline. Give that flush its own limit.
		defer func() {
			_ = rc.SetWriteDeadline(time.Now().Add(h.writeTimeout))
		}()
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, "retry: %d\n\n", eventRetryMillis)
	if first == "ready" {
		control(&out, "ready", at.String(), fmt.Sprintf(`{"resumed":%t}`, resumed))
	} else {
		control(&out, "resync", at.String(), fmt.Sprintf(`{"reason":%q}`, reason))
	}
	if err := send(out.Bytes()); err != nil {
		return
	}
	// A browser that is told where the stream starts and then sees it end
	// connects again by itself; one that is refused does not. So a stream
	// opened while the server stops says that much before it ends.
	go func() {
		select {
		case <-h.events.Done():
			cancel()
		case <-ctx.Done():
		}
	}()

	// A session check may finish after the hub closed but before its
	// cancellation goroutine ran. Do not start another keepalive then.
	keepalive := func() error {
		select {
		case <-h.events.Done():
			return context.Canceled
		default:
		}
		out.Reset()
		control(&out, "keepalive", at.String(), "{}")
		return send(out.Bytes())
	}

	for {
		// Everything after the cursor, until the store has no more.
		for {
			batch, pos, err := h.readEvents(ctx, scope, managers, at.seq)
			if err != nil {
				if ctx.Err() == nil {
					h.log.Warn("event stream ended", "errorClass", telemetry.Class(err))
				}
				return
			}
			if time.Since(checked) >= h.keepalive {
				was := managers
				if !current() {
					return
				}
				if managers != was {
					continue // read for the role the member has now
				}
			}
			out.Reset()
			if pos.Epoch != at.epoch || at.seq < pos.Floor {
				// What came after the cursor is partly gone, or the run
				// of numbers ended. Nothing of the rest is sent: the
				// reader starts over from now.
				at.epoch, at.seq = pos.Epoch, pos.Head
				control(&out, "resync", at.String(), fmt.Sprintf(`{"reason":%q}`, resyncGap))
				if err := send(out.Bytes()); err != nil {
					return
				}
				break
			}
			for _, e := range batch {
				body, err := e.Envelope()
				if err != nil {
					h.log.Error("event stream ended", "errorClass", telemetry.Class(err))
					return
				}
				at.seq = e.Seq
				fmt.Fprintf(&out, "id: %s\ndata: %s\n\n", at, body)
			}
			if out.Len() > 0 {
				if err := send(out.Bytes()); err != nil {
					return
				}
			}
			if len(batch) < eventBatch {
				// Nothing up to the head was left out but what is for
				// someone else.
				if pos.Head > at.seq {
					at.seq = pos.Head
				}
				break
			}
		}
		if owed {
			// The look fell after a read, and what was read had
			// nothing for this reader.
			if err := keepalive(); err != nil {
				return
			}
		}

		select {
		case <-ctx.Done():
			return // the request ended, or the server is stopping
		case _, open := <-wake:
			if !open {
				return // the server is stopping
			}
		case <-due.C:
			if !current() {
				return
			}
			if err := keepalive(); err != nil {
				return
			}
		}
	}
}

// The looks of a stream at the store and at its session each have a limit
// of their own: the request they belong to has none.

func (h *handler) eventPosition(ctx context.Context, scope tenant.Scope) (events.Position, error) {
	ctx, cancel := context.WithTimeout(ctx, eventStoreTimeout)
	defer cancel()
	return h.events.Position(ctx, scope)
}

func (h *handler) readEvents(ctx context.Context, scope tenant.Scope, managers bool, after int64) ([]events.Stored, events.Position, error) {
	ctx, cancel := context.WithTimeout(ctx, eventStoreTimeout)
	defer cancel()
	return h.events.Read(ctx, scope, managers, after, eventBatch)
}

func (h *handler) checkSession(ctx context.Context, token string) (identity.Principal, error) {
	ctx, cancel := context.WithTimeout(ctx, eventStoreTimeout)
	defer cancel()
	return h.identity.Check(ctx, token)
}

// control writes one of the stream's own messages.
func control(out *bytes.Buffer, name, id, data string) {
	fmt.Fprintf(out, "event: %s\nid: %s\ndata: %s\n\n", name, id, data)
}
