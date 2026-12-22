package events

import (
	"context"
	"encoding/hex"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/heracles-jo/ai-engineering-os/internal/telemetry"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Channel is the PostgreSQL notification channel the trigger of the events
// table notifies (migration 00010). A notice carries the id of the tenant
// and nothing of the event.
const Channel = "aeos_events"

// Hub tells the readers of a tenant that the tenant has new events. It
// carries no event: a reader that is told reads the store, in its own
// scope. A reader that is not told (the listener was down, the notice was
// lost) loses nothing but time, as long as it also reads on a timer.
type Hub struct {
	mu     sync.Mutex
	subs   map[tenant.ID]map[chan struct{}]struct{}
	closed bool
	done   chan struct{}
}

// NewHub returns a Hub with no reader.
func NewHub() *Hub {
	return &Hub{subs: map[tenant.ID]map[chan struct{}]struct{}{}, done: make(chan struct{})}
}

// Subscribe returns a channel that receives when the tenant may have new
// events, and a function that ends the subscription. Several notices
// become one. The channel is closed when the Hub is: the reader must stop.
func (h *Hub) Subscribe(tenantID tenant.ID) (<-chan struct{}, func()) {
	ch := make(chan struct{}, 1)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(ch)
		return ch, func() {}
	}
	if h.subs[tenantID] == nil {
		h.subs[tenantID] = map[chan struct{}]struct{}{}
	}
	h.subs[tenantID][ch] = struct{}{}
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subs[tenantID], ch)
		if len(h.subs[tenantID]) == 0 {
			delete(h.subs, tenantID)
		}
	}
}

// Notify tells the readers of tenantID to read.
func (h *Hub) Notify(tenantID tenant.ID) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[tenantID] {
		wake(ch)
	}
}

// NotifyAll tells every reader to read. The listener calls it when it has
// connected again: what was notified meanwhile is unknown.
func (h *Hub) NotifyAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, subs := range h.subs {
		for ch := range subs {
			wake(ch)
		}
	}
}

func wake(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default: // a notice is already waiting
	}
}

// Done is closed when the Hub is. A reader that is busy, and so is not
// looking at its subscription, stops what it is doing when it is.
func (h *Hub) Done() <-chan struct{} { return h.done }

// Close ends every subscription. Readers see their channel closed and
// stop; later subscriptions are closed at once.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	close(h.done)
	for _, subs := range h.subs {
		for ch := range subs {
			close(ch)
		}
	}
	h.subs = map[tenant.ID]map[chan struct{}]struct{}{}
}

// Readers is how many subscriptions are open.
func (h *Hub) Readers() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, subs := range h.subs {
		n += len(subs)
	}
	return n
}

// Connector gives the listener a connection of its own. *pgxpool.Pool
// does, through Acquire and Hijack; see Listen.
type Connector func(ctx context.Context) (*pgx.Conn, error)

// listenRetry is how long the listener waits before it connects again.
const listenRetry = time.Second

// Listen holds one connection that listens on Channel and passes each
// notice to the readers of its tenant, until ctx ends. When the connection
// is lost it connects again and tells every reader to read. It returns
// ctx's error.
func (h *Hub) Listen(ctx context.Context, connect Connector, log *slog.Logger) error {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	for {
		err := h.listen(ctx, connect)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Warn("the event listener lost its connection", "errorClass", telemetry.Class(err))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(listenRetry):
		}
	}
}

func (h *Hub) listen(ctx context.Context, connect Connector) error {
	conn, err := connect(ctx)
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = conn.Close(closeCtx)
	}()
	if _, err := conn.Exec(ctx, "LISTEN "+Channel); err != nil {
		return err
	}
	// Whatever was notified before this connection listened was not heard.
	h.NotifyAll()
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		if id, ok := parseTenant(n.Payload); ok {
			h.Notify(id)
		}
	}
}

// parseTenant reads the canonical text of a uuid.
func parseTenant(s string) (tenant.ID, bool) {
	var id tenant.ID
	raw, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if err != nil || len(raw) != len(id) || len(s) != 36 {
		return tenant.ID{}, false
	}
	copy(id[:], raw)
	return id, tenant.FormatID(id) == s
}

// FromPool gives the listener a connection taken out of pool: it is the
// listener's for as long as it lives and does not count against the pool.
func FromPool(pool *pgxpool.Pool) Connector {
	return func(ctx context.Context) (*pgx.Conn, error) {
		c, err := pool.Acquire(ctx)
		if err != nil {
			return nil, err
		}
		return c.Hijack(), nil
	}
}

// Service is the store and the hub together: what the HTTP layer needs to
// serve the stream of events.
type Service struct {
	*Store
	*Hub
}
