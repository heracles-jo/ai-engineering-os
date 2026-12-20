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
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// EventService is what the HTTP layer needs to serve the stream of events.
// *events.Service implements it. Every Scope passed to it comes from the
// authenticated session.
type EventService interface {
	Position(ctx context.Context, s tenant.Scope) (events.Position, error)
	Read(ctx context.Context, s tenant.Scope, managers bool, after int64, limit int) ([]events.Stored, events.Position, error)
	Subscribe(tenantID tenant.ID) (<-chan struct{}, func())
}

const (
	// defaultEventKeepalive is how often a stream that has nothing to say
	// says so, looks at its session again and reads the store whether or
	// not it was told to.
	defaultEventKeepalive = 15 * time.Second
	// eventWriteTimeout is how long one write to the browser may take. A
	// reader that does not take what it is sent is cut off.
	eventWriteTimeout = 10 * time.Second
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

// cursorID is the id of an event on the wire, the value a browser sends
// back as Last-Event-ID: the tenant and the event's number in it. The
// tenant is there so that a number of one tenant is never read as a
// number of another after the session moved.
func cursorID(tenantID tenant.ID, seq int64) string {
	return tenant.FormatID(tenantID) + ":" + strconv.FormatInt(seq, 10)
}

// parseCursor reads a Last-Event-ID. ok is false for anything this server
// did not send.
func parseCursor(s string) (tenantID tenant.ID, seq int64, ok bool) {
	id, number, found := strings.Cut(s, ":")
	if !found || len(number) == 0 || len(number) > 19 {
		return tenant.ID{}, 0, false
	}
	for _, c := range number {
		if c < '0' || c > '9' {
			return tenant.ID{}, 0, false
		}
	}
	seq, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return tenant.ID{}, 0, false
	}
	tenantID, ok = parseID(id)
	return tenantID, seq, ok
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
	ctx := r.Context()
	principal, _ := ctx.Value(principalKey).(identity.Principal)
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

	// Subscribed before the first read: an event that commits between the
	// read and the wait is one the stream is told of.
	wake, unsubscribe := h.events.Subscribe(scope.TenantID)
	defer unsubscribe()

	pos, err := h.events.Position(ctx, scope)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	cursor, first := pos.Head, "ready"
	reason, resumed := "", false
	if last := r.Header.Get("Last-Event-ID"); last != "" {
		switch tenantID, seq, ok := parseCursor(last); {
		case !ok:
			first, reason = "resync", resyncUnknown
		case tenantID != scope.TenantID:
			first, reason = "resync", resyncScope
		case seq > pos.Head:
			first, reason = "resync", resyncUnknown
		case seq < pos.Floor:
			first, reason = "resync", resyncGap
		default:
			cursor, resumed = seq, true
		}
	}

	rc := http.NewResponseController(w)
	// The server's limit on writing is for responses that end. This one
	// does not: each write gets its own limit instead. (The limit on
	// reading ended with the request: net/http lifts it once the request
	// is read.)
	send := func(frame []byte) error {
		if err := rc.SetWriteDeadline(time.Now().Add(eventWriteTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		if _, err := w.Write(frame); err != nil {
			return err
		}
		return rc.Flush()
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	// For a proxy that would otherwise hold the events back.
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	var out bytes.Buffer
	fmt.Fprintf(&out, "retry: %d\n\n", eventRetryMillis)
	if first == "ready" {
		control(&out, "ready", cursorID(scope.TenantID, cursor), fmt.Sprintf(`{"resumed":%t}`, resumed))
	} else {
		control(&out, "resync", cursorID(scope.TenantID, cursor), fmt.Sprintf(`{"reason":%q}`, reason))
	}
	if err := send(out.Bytes()); err != nil {
		return
	}

	managers := authz.Check(h.policy, principal.Role, authz.WorkerManage) == nil
	tick := time.NewTicker(h.keepalive)
	defer tick.Stop()
	for {
		// Everything after the cursor, until the store has no more.
		for {
			batch, pos, err := h.events.Read(ctx, scope, managers, cursor, eventBatch)
			if err != nil {
				if ctx.Err() == nil {
					h.log.Warn("event stream ended", "error", err.Error())
				}
				return
			}
			out.Reset()
			if cursor < pos.Floor {
				// What came after the cursor is partly gone. Nothing of
				// the rest is sent: the reader starts over from now.
				cursor = pos.Head
				control(&out, "resync", cursorID(scope.TenantID, cursor), fmt.Sprintf(`{"reason":%q}`, resyncGap))
				if err := send(out.Bytes()); err != nil {
					return
				}
				break
			}
			for _, e := range batch {
				body, err := e.Envelope()
				if err != nil {
					h.log.Error("event stream ended", "error", err.Error())
					return
				}
				fmt.Fprintf(&out, "id: %s\ndata: %s\n\n", cursorID(scope.TenantID, e.Seq), body)
				cursor = e.Seq
			}
			if out.Len() > 0 {
				if err := send(out.Bytes()); err != nil {
					return
				}
			}
			if len(batch) < eventBatch {
				// Nothing up to the head was left out but what is for
				// someone else.
				if pos.Head > cursor {
					cursor = pos.Head
				}
				break
			}
		}

		select {
		case <-ctx.Done():
			return
		case _, open := <-wake:
			if !open {
				return // the server is stopping
			}
		case <-tick.C:
			// The session is looked at again without being used.
			p, err := h.identity.Check(ctx, cookie.Value)
			if err != nil || p.TenantID != scope.TenantID || p.UserID != scope.UserID {
				if err != nil && !errors.Is(err, identity.ErrUnauthenticated) && ctx.Err() == nil {
					h.log.Warn("event stream ended", "error", err.Error())
				}
				return
			}
			managers = authz.Check(h.policy, p.Role, authz.WorkerManage) == nil
			out.Reset()
			control(&out, "keepalive", cursorID(scope.TenantID, cursor), "{}")
			if err := send(out.Bytes()); err != nil {
				return
			}
		}
	}
}

// control writes one of the stream's own messages.
func control(out *bytes.Buffer, name, id, data string) {
	fmt.Fprintf(out, "event: %s\nid: %s\ndata: %s\n\n", name, id, data)
}
