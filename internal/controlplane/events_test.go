package controlplane

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// fakeEvents is a stream of one tenant held in memory, with the real hub.
type fakeEvents struct {
	*events.Hub
	mu       sync.Mutex
	tenant   tenant.ID
	epoch    tenant.ID // the name of the run of numbers
	log      []fakeEvent
	head     int64
	floor    int64
	readErr  error
	managers []bool // what each Read was asked with
	// endless: there is always a full batch more to read.
	endless bool
	// stuck: a Read waits until its context ends, and says so on waiting
	// and on released.
	stuck             bool
	waiting, released chan struct{}
	// unbounded counts the looks at the store that had no limit of time;
	// longest is the longest limit one had.
	unbounded int
	longest   time.Duration
	// slow: every Read takes this long. onRead is called as each Read
	// begins, with its number.
	slow   time.Duration
	onRead func(n int)
	// onPosition is called as each look at where the stream stands
	// begins.
	onPosition func()
	reads      int
	// left counts the streams that ended: each gives its subscription up.
	left atomic.Int64
}

// Subscribe is the hub's, and counts the subscriptions given up.
func (f *fakeEvents) Subscribe(tenantID tenant.ID) (<-chan struct{}, func()) {
	wake, unsubscribe := f.Hub.Subscribe(tenantID)
	return wake, func() {
		unsubscribe()
		f.left.Add(1)
	}
}

// testEpoch names the run of numbers of a fakeEvents.
var testEpoch = tenant.ID{0x5e}

// limited notes whether a look at the store had a limit of time, and which.
func (f *fakeEvents) limited(ctx context.Context) {
	until, limited := ctx.Deadline()
	if !limited {
		f.unbounded++
		return
	}
	if d := time.Until(until); d > f.longest {
		f.longest = d
	}
}

type fakeEvent struct {
	events.Stored
	managersOnly bool // told only to a reader whose role manages Workers
	hidden       bool // addressed to someone else
}

func newFakeEvents(tenantID tenant.ID) *fakeEvents {
	return &fakeEvents{Hub: events.NewHub(), tenant: tenantID, epoch: testEpoch,
		waiting: make(chan struct{}, 1), released: make(chan struct{}, 1)}
}

// add appends an event and tells the readers, as a commit would.
func (f *fakeEvents) add(kind string, change func(*fakeEvent)) int64 {
	f.mu.Lock()
	f.head++
	e := fakeEvent{Stored: events.Stored{
		Seq: f.head, ID: tenant.ID{9, byte(f.head)}, TenantID: f.tenant, Type: kind,
		AggregateID: events.Worker(tenant.ID{7}), TraceID: "trace", OccurredAt: time.Unix(1700000000+f.head, 0),
		Data: json.RawMessage(fmt.Sprintf(`{"n":%d}`, f.head)),
	}}
	if change != nil {
		change(&e)
	}
	f.log = append(f.log, e)
	seq := f.head
	f.mu.Unlock()
	f.Notify(f.tenant)
	return seq
}

func (f *fakeEvents) Position(ctx context.Context, s tenant.Scope) (events.Position, error) {
	f.mu.Lock()
	onPosition := f.onPosition
	f.mu.Unlock()
	if onPosition != nil {
		onPosition()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limited(ctx)
	if s.TenantID != f.tenant {
		return events.Position{Epoch: f.epoch}, nil
	}
	return events.Position{Epoch: f.epoch, Head: f.head, Floor: f.floor}, nil
}

func (f *fakeEvents) Read(ctx context.Context, s tenant.Scope, managers bool, after int64, limit int) ([]events.Stored, events.Position, error) {
	f.mu.Lock()
	stuck, slow, onRead := f.stuck, f.slow, f.onRead
	f.reads++
	n := f.reads
	f.mu.Unlock()
	if onRead != nil {
		onRead(n)
	}
	time.Sleep(slow)
	if stuck {
		f.waiting <- struct{}{}
		<-ctx.Done()
		f.released <- struct{}{}
		return nil, events.Position{}, ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limited(ctx)
	f.managers = append(f.managers, managers)
	if f.readErr != nil {
		return nil, events.Position{}, f.readErr
	}
	if s.TenantID != f.tenant {
		return nil, events.Position{Epoch: f.epoch}, nil
	}
	var out []events.Stored
	if f.endless {
		for seq := after + 1; seq <= after+int64(limit); seq++ {
			out = append(out, events.Stored{Seq: seq, TenantID: f.tenant, Type: events.WorkerConnected,
				AggregateID: events.Worker(tenant.ID{7}), OccurredAt: time.Unix(1700000000, 0), Data: json.RawMessage(`{}`)})
		}
		return out, events.Position{Epoch: f.epoch, Head: after + int64(limit) + 1}, nil
	}
	for _, e := range f.log {
		if e.Seq <= after || e.Seq <= f.floor || e.hidden || (e.managersOnly && !managers) {
			continue
		}
		if len(out) == limit {
			break
		}
		out = append(out, e.Stored)
	}
	return out, events.Position{Epoch: f.epoch, Head: f.head, Floor: f.floor}, nil
}

func (f *fakeEvents) asked() []bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]bool(nil), f.managers...)
}

// frame is one message of a stream as a browser's EventSource parses it.
type frame struct {
	event string // "" for an event of the tenant
	id    string
	data  string
}

// stream is an open GET /v1/events.
type stream struct {
	t      *testing.T
	resp   *http.Response
	frames chan frame
	cancel context.CancelFunc
}

// eventServer serves the router on a real listener: a stream needs a
// connection that flushes and has deadlines.
type eventServer struct {
	*httptest.Server
	identity *fakeIdentity
	events   *fakeEvents
}

func newEventServer(t *testing.T, change func(*Options, *http.Server)) *eventServer {
	t.Helper()
	fake := newFakeIdentity()
	p := fake.principal()
	fake.put(testToken, p, true)
	ev := newFakeEvents(p.TenantID)
	o := Options{Identity: fake, Events: ev, Policy: authz.RolePolicy{}, EventKeepalive: 20 * time.Millisecond}
	srv := httptest.NewUnstartedServer(nil)
	if change != nil {
		change(&o, srv.Config)
	}
	srv.Config.Handler = NewRouter(o)
	srv.Start()
	t.Cleanup(func() {
		ev.Close()
		srv.Close()
	})
	return &eventServer{Server: srv, identity: fake, events: ev}
}

// open connects with the session of testToken and, when last is not
// empty, as a browser that saw the event last.
func (s *eventServer) open(t *testing.T, last string) *stream {
	t.Helper()
	st, status := s.connect(t, testToken, last)
	if status != http.StatusOK {
		t.Fatalf("GET /v1/events: status %d", status)
	}
	return st
}

func (s *eventServer) connect(t *testing.T, token, last string) (*stream, int) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL+"/v1/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: token})
	}
	if last != "" {
		req.Header.Set("Last-Event-ID", last)
	}
	resp, err := http.DefaultTransport.RoundTrip(req)
	if err != nil {
		cancel()
		t.Fatalf("GET /v1/events: %v", err)
	}
	st := &stream{t: t, resp: resp, frames: make(chan frame, 64), cancel: cancel}
	t.Cleanup(st.close)
	if resp.StatusCode != http.StatusOK {
		return st, resp.StatusCode
	}
	go func() {
		defer close(st.frames)
		var f frame
		var data []string
		lines := bufio.NewScanner(resp.Body)
		for lines.Scan() {
			line := lines.Text()
			switch {
			case line == "":
				if len(data) > 0 {
					f.data = strings.Join(data, "\n")
					st.frames <- f
				}
				f, data = frame{id: f.id}, nil // the id stays, as in a browser
			case strings.HasPrefix(line, "event: "):
				f.event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "id: "):
				f.id = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "data: "):
				data = append(data, strings.TrimPrefix(line, "data: "))
			}
		}
	}()
	return st, resp.StatusCode
}

func (s *stream) close() {
	s.cancel()
	_ = s.resp.Body.Close()
}

// next returns the next message that is not a keepalive.
func (s *stream) next() frame {
	s.t.Helper()
	began := time.Now()
	for {
		f, open := s.wait(2 * time.Second)
		if !open {
			s.t.Fatal("the stream ended")
		}
		if f.event != "keepalive" {
			return f
		}
		if time.Since(began) > 20*time.Second {
			s.t.Fatal("nothing but keepalives for 20 s")
		}
	}
}

// keepalive returns the next keepalive, skipping nothing else.
func (s *stream) keepalive() frame {
	s.t.Helper()
	f, open := s.wait(2 * time.Second)
	if !open || f.event != "keepalive" {
		s.t.Fatalf("got %+v (open %v), want a keepalive", f, open)
	}
	return f
}

func (s *stream) wait(d time.Duration) (frame, bool) {
	s.t.Helper()
	select {
	case f, open := <-s.frames:
		return f, open
	case <-time.After(d):
		s.t.Fatalf("no message within %s", d)
		return frame{}, false
	}
}

// ended waits for the server to end the stream.
func (s *stream) ended() {
	s.t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, open := <-s.frames:
			if !open {
				return
			}
		case <-deadline:
			s.t.Fatal("the stream was not ended")
		}
	}
}

// at is the id of the event numbered seq in the stream of a fakeEvents.
func at(tenantID tenant.ID, seq int64) string {
	return cursor{tenant: tenantID, epoch: testEpoch, seq: seq}.String()
}

// stem is an id of the stream without its number.
func stem(tenantID tenant.ID) string {
	return tenant.FormatID(tenantID) + ":" + tenant.FormatID(testEpoch)
}

func TestEventsNeedASession(t *testing.T) {
	s := newEventServer(t, nil)
	for name, token := range map[string]string{"no cookie": "", "a cookie of no session": "bm90LWEtc2Vzc2lvbi10b2tlbi1hdC1hbGwtMDAwMDAwMDAwMDAw"} {
		if _, status := s.connect(t, token, ""); status != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, status)
		}
	}
	if n := s.events.Readers(); n != 0 {
		t.Fatalf("%d readers were subscribed for callers without a session", n)
	}
	// Without the service the path is absent, like every other.
	fake := newFakeIdentity()
	fake.put(testToken, fake.principal(), true)
	rec := do(NewRouter(Options{Identity: fake}), request{method: http.MethodGet, path: "/v1/events", cookie: &http.Cookie{Name: loopbackCookieName, Value: testToken}})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("without the event service: status %d, want 404", rec.Code)
	}
	if rec := do(NewRouter(Options{Identity: fake}), request{method: http.MethodGet, path: "/v1/events"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("without the event service and without a session: status %d, want 401", rec.Code)
	}
}

func TestAStreamStartsFromNow(t *testing.T) {
	s := newEventServer(t, nil)
	tenantID := s.events.tenant
	s.events.add(events.WorkerConnected, nil)
	s.events.add(events.WorkerDisconnected, nil)

	st := s.open(t, "")
	if got := st.resp.Header.Get("Content-Type"); got != "text/event-stream; charset=utf-8" {
		t.Fatalf("Content-Type %q", got)
	}
	if got := st.resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control %q", got)
	}
	// What happened before is not told: the reader reads the state.
	if f := st.next(); f.event != "ready" || f.id != at(tenantID, 2) || f.data != `{"resumed":false}` {
		t.Fatalf("first message %+v", f)
	}
	seq := s.events.add(events.ConfigPublished, nil)
	f := st.next()
	if f.event != "" || f.id != at(tenantID, seq) {
		t.Fatalf("the event arrived as %+v", f)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(f.data), &got); err != nil {
		t.Fatalf("data is not JSON: %v", err)
	}
	want := map[string]any{
		"eventId": tenant.FormatID(tenant.ID{9, 3}), "tenantId": tenant.FormatID(tenantID), "type": "config.published",
		"schemaVersion": float64(1), "aggregateId": "worker:" + tenant.FormatID(tenant.ID{7}), "sequence": float64(3),
		"occurredAt": "2023-11-14T22:13:23Z", "traceId": "trace", "data": map[string]any{"n": float64(3)},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("envelope\n got %v\nwant %v", got, want)
	}
}

func TestAStreamReplaysWhatWasMissed(t *testing.T) {
	s := newEventServer(t, nil)
	tenantID := s.events.tenant
	for i := 0; i < 5; i++ {
		s.events.add(events.WorkerConnected, nil)
	}
	st := s.open(t, at(tenantID, 2))
	if f := st.next(); f.event != "ready" || f.id != at(tenantID, 2) || f.data != `{"resumed":true}` {
		t.Fatalf("first message %+v", f)
	}
	for seq := int64(3); seq <= 5; seq++ {
		if f := st.next(); f.event != "" || f.id != at(tenantID, seq) {
			t.Fatalf("replay: got %+v, want event %d", f, seq)
		}
	}
	// And then what happens now, once.
	seq := s.events.add(events.WorkerDisconnected, nil)
	if f := st.next(); f.id != at(tenantID, seq) {
		t.Fatalf("after the replay: %+v", f)
	}
	// The browser's place after a replay of more than one batch.
	big := newEventServer(t, nil)
	for i := 0; i < 2*eventBatch+7; i++ {
		big.events.add(events.WorkerConnected, nil)
	}
	st = big.open(t, at(big.events.tenant, 0))
	st.next() // ready
	for seq := int64(1); seq <= 2*eventBatch+7; seq++ {
		if f := st.next(); f.id != at(big.events.tenant, seq) {
			t.Fatalf("long replay: got %+v, want event %d", f, seq)
		}
	}
}

func TestAStreamThatCannotResumeSaysResync(t *testing.T) {
	other := tenant.ID{0xee}
	for name, tt := range map[string]struct {
		last   func(tenant.ID) string
		reason string
	}{
		"the event of another tenant":     {func(tenant.ID) string { return at(other, 3) }, "scope"},
		"an event that is no longer kept": {func(id tenant.ID) string { return at(id, 1) }, "gap"},
		"an event that was never sent":    {func(id tenant.ID) string { return at(id, 99) }, "unknown"},
		// The numbers started over: this one is kept, and is another event.
		"an event of the run before this one": {func(id tenant.ID) string {
			return cursor{tenant: id, epoch: tenant.ID{0x77}, seq: 3}.String()
		}, "unknown"},
		// A reader that saw the tenant before its first event, in a run
		// that ended since: what it read of the state then may be gone.
		"the start of the run before this one": {func(id tenant.ID) string {
			return cursor{tenant: id, epoch: tenant.ID{0x77}}.String()
		}, "unknown"},
		"the start, when the first events are gone": {func(id tenant.ID) string { return at(id, 0) }, "gap"},
		"not an event id":                    {func(tenant.ID) string { return "last" }, "unknown"},
		"an id without a run":                {func(id tenant.ID) string { return tenant.FormatID(id) + ":3" }, "unknown"},
		"an id with nothing for the run":     {func(id tenant.ID) string { return tenant.FormatID(id) + "::3" }, "unknown"},
		"the start with nothing for the run": {func(id tenant.ID) string { return tenant.FormatID(id) + "::0" }, "unknown"},
		"a number that is none":              {func(id tenant.ID) string { return stem(id) + ":-1" }, "unknown"},
		"a number with a sign":               {func(id tenant.ID) string { return stem(id) + ":+3" }, "unknown"},
		"a number spelled another way":       {func(id tenant.ID) string { return stem(id) + ":03" }, "unknown"},
		"a run spelled another way": {func(id tenant.ID) string {
			return tenant.FormatID(id) + ":" + strings.ToUpper(tenant.FormatID(testEpoch)) + ":3"
		}, "unknown"},
		"a run of zeros":    {func(id tenant.ID) string { return tenant.FormatID(id) + ":00000000-0000-0000-0000-000000000000:0" }, "unknown"},
		"no tenant":         {func(tenant.ID) string { return ":" + tenant.FormatID(testEpoch) + ":3" }, "unknown"},
		"a number too long": {func(id tenant.ID) string { return stem(id) + ":99999999999999999999" }, "unknown"},
		"the event of another tenant, of a run never seen": {func(tenant.ID) string {
			return cursor{tenant: other, epoch: tenant.ID{0x77}, seq: 3}.String()
		}, "scope"},
	} {
		t.Run(name, func(t *testing.T) {
			s := newEventServer(t, nil)
			tenantID := s.events.tenant
			for i := 0; i < 6; i++ {
				s.events.add(events.WorkerConnected, nil)
			}
			s.events.mu.Lock()
			s.events.floor = 2 // events 1 and 2 are gone
			s.events.mu.Unlock()

			st := s.open(t, tt.last(tenantID))
			// It is told why, and where the stream goes on from: now.
			if f := st.next(); f.event != "resync" || f.id != at(tenantID, 6) || f.data != fmt.Sprintf(`{"reason":%q}`, tt.reason) {
				t.Fatalf("first message %+v", f)
			}
			// Nothing of what is still kept is replayed after a resync.
			seq := s.events.add(events.WorkerDisconnected, nil)
			if f := st.next(); f.event != "" || f.id != at(tenantID, seq) {
				t.Fatalf("after the resync: %+v", f)
			}
		})
	}
	// The edge: the last event the reader saw is the newest one gone.
	s := newEventServer(t, nil)
	for i := 0; i < 4; i++ {
		s.events.add(events.WorkerConnected, nil)
	}
	s.events.mu.Lock()
	s.events.floor = 2
	s.events.mu.Unlock()
	st := s.open(t, at(s.events.tenant, 2))
	if f := st.next(); f.event != "ready" || f.data != `{"resumed":true}` {
		t.Fatalf("at the floor: %+v", f)
	}
	if f := st.next(); f.id != at(s.events.tenant, 3) {
		t.Fatalf("at the floor, first replayed: %+v", f)
	}
}

func TestAStreamThatFallsBehindSaysResync(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	tenantID := s.events.tenant
	st := s.open(t, "")
	st.next() // ready at 0
	// While the stream was not reading, more happened than is kept.
	s.events.mu.Lock()
	for i := 0; i < 5; i++ {
		s.events.head++
		s.events.log = append(s.events.log, fakeEvent{Stored: events.Stored{Seq: s.events.head, TenantID: tenantID, Type: events.WorkerConnected, Data: json.RawMessage(`{}`)}})
	}
	s.events.floor = 3
	s.events.mu.Unlock()
	s.events.Notify(tenantID)
	if f := st.next(); f.event != "resync" || f.id != at(tenantID, 5) || f.data != `{"reason":"gap"}` {
		t.Fatalf("got %+v, want a resync at the head", f)
	}
	seq := s.events.add(events.WorkerDisconnected, nil)
	if f := st.next(); f.event != "" || f.id != at(tenantID, seq) {
		t.Fatalf("after the resync: %+v", f)
	}
}

func TestAKeepaliveMovesThePlacePastWhatIsForOthers(t *testing.T) {
	s := newEventServer(t, nil)
	tenantID := s.events.tenant
	st := s.open(t, "")
	st.next()
	if f := st.keepalive(); f.id != at(tenantID, 0) || f.data != "{}" {
		t.Fatalf("keepalive of an idle stream: %+v", f)
	}
	// Events addressed to someone else: this reader gets none of them,
	// and its place moves all the same, so that it is not behind the
	// floor when it comes back.
	for i := 0; i < 3; i++ {
		s.events.add(events.ConfigPublished, func(e *fakeEvent) { e.hidden = true })
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		f, open := st.wait(2 * time.Second)
		if !open || f.event != "keepalive" {
			t.Fatalf("got %+v (open %v), want only keepalives", f, open)
		}
		if f.id == at(tenantID, 3) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the place stayed at %s", f.id)
		}
	}
}

func TestAStreamEndsWithItsSession(t *testing.T) {
	for name, change := range map[string]func(*fakeIdentity){
		"the session is gone": func(f *fakeIdentity) { f.put(testToken, identity.Principal{}, false) },
		"the session moved to another tenant": func(f *fakeIdentity) {
			p := f.principal()
			p.TenantID = tenant.ID{0xaa}
			f.put(testToken, p, true)
		},
		"the session is someone else's": func(f *fakeIdentity) {
			p := f.principal()
			p.UserID = tenant.ID{0xbb}
			f.put(testToken, p, true)
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newEventServer(t, nil)
			st := s.open(t, "")
			st.next()
			st.keepalive() // alive while the session is
			change(s.identity)
			st.ended()
			if n := s.events.Readers(); n != 0 {
				t.Fatalf("%d readers left after the stream ended", n)
			}
		})
	}
}

// A stream looks at its session again and again and never uses it: the
// idle timeout of a browser nobody touches keeps running.
func TestAStreamDoesNotUseItsSession(t *testing.T) {
	s := newEventServer(t, nil)
	st := s.open(t, "")
	st.next()
	for i := 0; i < 3; i++ {
		st.keepalive()
	}
	if n := s.identity.auths.Load(); n != 0 {
		t.Fatalf("the stream used its session %d times", n)
	}
	if n := s.identity.checks.Load(); n < 4 {
		t.Fatalf("the session was looked at %d times, want once to open and once for each keepalive", n)
	}
	// Any other request uses it.
	req, _ := http.NewRequest(http.MethodGet, s.URL+"/v1/session", nil)
	req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if n := s.identity.auths.Load(); n != 1 {
		t.Fatalf("GET /v1/session used the session %d times, want 1", n)
	}
}

func TestAStreamOutlivesTheLimitsOfTheServer(t *testing.T) {
	s := newEventServer(t, func(o *Options, srv *http.Server) {
		o.EventKeepalive = time.Hour // nothing is written unless something happens
		srv.ReadTimeout, srv.WriteTimeout = 100*time.Millisecond, 150*time.Millisecond
	})
	st := s.open(t, "")
	st.next()
	time.Sleep(500 * time.Millisecond) // several times both limits
	seq := s.events.add(events.WorkerConnected, nil)
	if f := st.next(); f.id != at(s.events.tenant, seq) {
		t.Fatalf("after the server's limits had passed: %+v", f)
	}
	// The limits still hold for a request that ends.
	req, _ := http.NewRequest(http.MethodGet, s.URL+"/v1/session", nil)
	req.AddCookie(&http.Cookie{Name: loopbackCookieName, Value: testToken})
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/session: %v, %v", resp, err)
	}
	_ = resp.Body.Close()
}

func TestStreamsAreBounded(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.MaxEventStreamsPerUser = 2 })
	first := s.open(t, "")
	first.next()
	second := s.open(t, "")
	second.next()
	third, status := s.connect(t, testToken, "")
	if status != http.StatusTooManyRequests || third.resp.Header.Get("Retry-After") == "" {
		t.Fatalf("a third stream of one user: status %d, Retry-After %q", status, third.resp.Header.Get("Retry-After"))
	}
	var body errorBody
	if err := json.NewDecoder(third.resp.Body).Decode(&body); err != nil || body.Code != "too_many_streams" || !body.Retryable {
		t.Fatalf("a third stream: %+v, %v", body, err)
	}
	// A stream that ends gives its place back.
	first.close()
	deadline := time.Now().Add(2 * time.Second)
	for s.events.Readers() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("the closed stream stayed subscribed")
		}
		time.Sleep(5 * time.Millisecond)
	}
	again := s.open(t, "")
	again.next()

	// The bound for everyone together.
	all := newEventServer(t, func(o *Options, _ *http.Server) { o.MaxEventStreams = 1 })
	one := all.open(t, "")
	one.next()
	p := all.identity.principal()
	p.UserID = tenant.ID{0x42}
	otherToken := testToken + "2" // another session; made here, not written down
	all.identity.put(otherToken, p, true)
	if _, status := all.connect(t, otherToken, ""); status != http.StatusTooManyRequests {
		t.Fatalf("a stream beyond the bound of the server: status %d", status)
	}
}

func TestClosingTheHubEndsEveryStream(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	a, b := s.open(t, ""), s.open(t, "")
	a.next()
	b.next()
	s.events.Close()
	a.ended()
	b.ended()
	// A stream opened while the server stops ends at once.
	c := s.open(t, "")
	c.next()
	c.ended()
}

func TestWhatARoleMayBeToldIsDecidedFromTheSession(t *testing.T) {
	for role, managers := range map[string]bool{authz.Owner: true, authz.Admin: true, authz.Member: false, "stranger": false} {
		s := newEventServer(t, nil)
		p := s.identity.principal()
		p.Role = role
		s.identity.put(testToken, p, true)
		s.events.add(events.WorkerConnected, func(e *fakeEvent) { e.managersOnly = true })
		st := s.open(t, at(s.events.tenant, 0))
		st.next()
		if managers {
			if f := st.next(); f.id != at(s.events.tenant, 1) {
				t.Fatalf("%s: got %+v, want the event of a Worker", role, f)
			}
		} else {
			st.keepalive()
		}
		for _, asked := range s.events.asked() {
			if asked != managers {
				t.Fatalf("%s: the store was asked as a manager=%v", role, asked)
			}
		}
	}
	// A role that changes while the stream is open counts from the next
	// look at the session.
	s := newEventServer(t, nil)
	p := s.identity.principal()
	p.Role = authz.Member
	s.identity.put(testToken, p, true)
	st := s.open(t, "")
	st.next()
	// The first frame may reach the client before the first store read.
	// Observe both roles on this stream, including the initial member read.
	waitForRead := func(manager bool) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for {
			asked := s.events.asked()
			if len(asked) > 0 && asked[len(asked)-1] == manager {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("store did not observe manager=%v, reads=%v", manager, asked)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}
	waitForRead(false)
	p.Role = authz.Admin
	s.identity.put(testToken, p, true)
	waitForRead(true)
}

func TestAStreamEndsWhenTheStoreFails(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	st := s.open(t, "")
	st.next()
	s.events.mu.Lock()
	s.events.readErr = errors.New("the database is away")
	s.events.mu.Unlock()
	s.events.Notify(s.events.tenant)
	st.ended()
	// The browser connects again and is refused in words, not a stream.
	s.identity.authErr = errors.New("the database is away")
	again, status := s.connect(t, testToken, "")
	if status != http.StatusInternalServerError && status != http.StatusServiceUnavailable {
		t.Fatalf("with the database away: status %d", status)
	}
	raw, _ := io.ReadAll(again.resp.Body)
	if strings.Contains(string(raw), "database is away") {
		t.Fatalf("the answer repeats the error: %s", raw)
	}
}

func TestCursorIDs(t *testing.T) {
	id := tenant.ID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	for _, seq := range []int64{0, 1, 1000, 1<<63 - 1} {
		want := cursor{tenant: id, epoch: testEpoch, seq: seq}
		got, ok := parseCursor(want.String())
		if !ok || got != want {
			t.Fatalf("parseCursor(%q) = %+v, %v", want, got, ok)
		}
	}
	if got, want := (cursor{tenant: id, epoch: testEpoch, seq: 7}).String(),
		"01020304-0506-0708-090a-0b0c0d0e0f10:5e000000-0000-0000-0000-000000000000:7"; got != want {
		t.Fatalf("an id is written %q, want %q", got, want)
	}
	good := stem(id)
	for _, bad := range []string{"", ":", "::", "1", tenant.FormatID(id), tenant.FormatID(id) + ":1", good, good + ":", good + ":1:2",
		good + ": 1", good + ":0x1", good + ":01", good + ":+1", good + ":-1", good + ":9223372036854775808",
		"zz" + good[2:] + ":1", strings.ToUpper(good) + ":1", ":" + tenant.FormatID(testEpoch) + ":1",
		tenant.FormatID(id) + ":00000000-0000-0000-0000-000000000000:0", tenant.FormatID(id) + "::0", tenant.FormatID(id) + "::1"} {
		if _, ok := parseCursor(bad); ok {
			t.Errorf("parseCursor(%q) was accepted", bad)
		}
	}
}

// A tenant that had no event yet has a place too: the start of the run.
// A reader that was there is told everything from the first event on.
func TestAReaderFromBeforeTheFirstEvent(t *testing.T) {
	s := newEventServer(t, nil)
	tenantID := s.events.tenant
	start := at(tenantID, 0)

	st := s.open(t, "")
	if f := st.next(); f.event != "ready" || f.id != start || f.data != `{"resumed":false}` {
		t.Fatalf("before the first event: %+v", f)
	}
	seq := s.events.add(events.WorkerConnected, nil)
	if f := st.next(); f.event != "" || f.id != at(tenantID, seq) {
		t.Fatalf("the first event arrived as %+v", f)
	}
	// And one that was away while the first events happened.
	s.events.add(events.WorkerDisconnected, nil)
	back := s.open(t, start)
	if f := back.next(); f.event != "ready" || f.data != `{"resumed":true}` {
		t.Fatalf("back from before the first event: %+v", f)
	}
	for seq := int64(1); seq <= 2; seq++ {
		if f := back.next(); f.event != "" || f.id != at(tenantID, seq) {
			t.Fatalf("replay from the start: got %+v, want event %d", f, seq)
		}
	}
}

// When the run of numbers ends while a reader is connected, the numbers
// that follow say nothing about what the reader saw: it is told to read
// the state.
func TestARunOfNumbersThatEndsSaysResync(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	tenantID := s.events.tenant
	for i := 0; i < 3; i++ {
		s.events.add(events.WorkerConnected, nil)
	}
	st := s.open(t, "")
	st.next() // ready at 3
	anew := tenant.ID{0x77}
	s.events.mu.Lock()
	s.events.epoch, s.events.head, s.events.floor = anew, 4, 0
	s.events.log = nil
	for seq := int64(1); seq <= 4; seq++ {
		s.events.log = append(s.events.log, fakeEvent{Stored: events.Stored{Seq: seq, TenantID: tenantID, Type: events.WorkerConnected, Data: json.RawMessage(`{}`)}})
	}
	s.events.mu.Unlock()
	s.events.Notify(tenantID)
	// Event 4 of the new run is not sent as "the one after 3".
	want := cursor{tenant: tenantID, epoch: anew, seq: 4}.String()
	if f := st.next(); f.event != "resync" || f.id != want || f.data != `{"reason":"gap"}` {
		t.Fatalf("got %+v, want a resync at %s", f, want)
	}
	seq := s.events.add(events.WorkerDisconnected, nil)
	if f := st.next(); f.event != "" || f.id != (cursor{tenant: tenantID, epoch: anew, seq: seq}).String() {
		t.Fatalf("after the resync: %+v", f)
	}
}

// A member who was taken out of the tenant no longer sees its stream: the
// store answers as for a tenant without events. That is not the run
// ending. The reader is told nothing, its place stays, and the look at
// the session ends the stream.
func TestAStreamThatIsHiddenIsNotARunThatEnded(t *testing.T) {
	s := newEventServer(t, nil)
	tenantID := s.events.tenant
	for i := 0; i < 3; i++ {
		s.events.add(events.WorkerConnected, nil)
	}
	st := s.open(t, "")
	st.next() // ready at 3
	s.events.mu.Lock()
	s.events.head, s.events.log = 0, nil
	s.events.mu.Unlock()
	s.events.Notify(tenantID)
	if f, open := st.wait(2 * time.Second); !open || f.event != "keepalive" || f.id != at(tenantID, 3) {
		t.Fatalf("got %+v (open %v), want only a keepalive at the place the reader had", f, open)
	}
}

// A reader with much to catch up on is sent batch after batch without a
// pause. Its session is looked at all the same, and what is read from the
// store is not sent on a look that is too old: a batch that was being read
// when the session ended is not sent.
func TestABusyStreamEndsWithItsSession(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = 30 * time.Millisecond })
	s.events.mu.Lock()
	s.events.endless = true
	s.events.slow = 50 * time.Millisecond // every batch is read for longer than a look lasts
	s.events.onRead = func(n int) {
		if n == 3 {
			s.identity.put(testToken, identity.Principal{}, false)
		}
	}
	s.events.mu.Unlock()
	st := s.open(t, at(s.events.tenant, 0))
	st.next() // ready
	last := int64(0)
	began := time.Now()
	for {
		f, open := st.wait(2 * time.Second)
		if !open {
			break
		}
		if time.Since(began) > 20*time.Second {
			t.Fatal("the stream is still open 20 s after its session ended")
		}
		if f.event == "keepalive" {
			continue
		}
		c, ok := parseCursor(f.id)
		if f.event != "" || !ok {
			t.Fatalf("got %+v, want events until the stream ends", f)
		}
		last = c.seq
		if last > 10*eventBatch {
			t.Fatalf("event %d was sent: the stream goes on after its session ended", last)
		}
	}
	// The first two batches were read while the session stood. The third
	// was read after it ended.
	if last != 2*eventBatch {
		t.Fatalf("the last event sent is %d, want %d: nothing of the batch read after the session ended", last, 2*eventBatch)
	}
	if n := s.events.Readers(); n != 0 {
		t.Fatalf("%d readers left after the stream ended", n)
	}
}

// The same holds for the role: what was read for a role the member lost
// while it was read is not sent, and is read again for the role they have.
func TestWhatWasReadForARoleThatWasLostIsNotSent(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = 30 * time.Millisecond })
	p := s.identity.principal()
	p.Role = authz.Admin
	s.identity.put(testToken, p, true)
	st := s.open(t, "")
	st.next() // ready
	s.events.mu.Lock()
	first := s.events.reads + 1
	s.events.slow = 50 * time.Millisecond
	s.events.onRead = func(n int) {
		if n == first {
			p.Role = authz.Member
			s.identity.put(testToken, p, true)
		}
	}
	s.events.mu.Unlock()
	hidden := s.events.add(events.WorkerConnected, func(e *fakeEvent) { e.managersOnly = true })
	shown := s.events.add(events.ConfigPublished, nil)
	if f := st.next(); f.event != "" || f.id != at(s.events.tenant, shown) {
		t.Fatalf("got %+v, want only event %d: event %d was read for a manager and the member is none any more", f, shown, hidden)
	}
	if asked := s.events.asked(); asked[len(asked)-1] {
		t.Fatalf("the store was last asked as a manager: %v", asked)
	}
}

// The look that let a request in is as old as the request, not as young as
// the stream: when the look itself was slow, or saying where the stream
// starts was, the first events wait for a new look at the session too.
func TestTheFirstEventsAreNotSentOnTheLookThatLetTheStreamIn(t *testing.T) {
	for name, slow := range map[string]func(s *eventServer, lose func()){
		"the look was slow to answer": func(s *eventServer, lose func()) {
			s.identity.mu.Lock()
			s.identity.checked = func(n int64) {
				if n == 1 {
					// The look read an admin. The answer is on its way
					// while the member loses the role.
					lose()
					time.Sleep(50 * time.Millisecond)
				}
			}
			s.identity.mu.Unlock()
		},
		"the store was slow to say where the stream stands": func(s *eventServer, lose func()) {
			s.events.mu.Lock()
			s.events.onPosition = func() {
				lose()
				time.Sleep(50 * time.Millisecond)
			}
			s.events.mu.Unlock()
		},
	} {
		t.Run(name, func(t *testing.T) {
			// A keepalive of 40 ms: what follows the slow step takes
			// far less, so only the age of the first look can call for
			// a new one.
			s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = 40 * time.Millisecond })
			p := s.identity.principal()
			p.Role = authz.Admin
			s.identity.put(testToken, p, true)
			hidden := s.events.add(events.WorkerConnected, func(e *fakeEvent) { e.managersOnly = true })
			shown := s.events.add(events.ConfigPublished, nil)
			slow(s, func() {
				member := p
				member.Role = authz.Member
				s.identity.put(testToken, member, true)
			})
			st := s.open(t, at(s.events.tenant, 0))
			if f := st.next(); f.event != "ready" {
				t.Fatalf("got %+v, want ready", f)
			}
			if f := st.next(); f.event != "" || f.id != at(s.events.tenant, shown) {
				t.Fatalf("got %+v, want only event %d: event %d is for a manager and the member was none when it was read", f, shown, hidden)
			}
		})
	}
}

// Not even where the stream starts is said on an old look: a request that
// took a keepalive or more to get there has its session looked at again
// first, and is refused like any other when the session is over.
func TestAStreamThatWasSlowToOpenIsNotOpenedOnAnOldLook(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = 30 * time.Millisecond })
	s.events.mu.Lock()
	s.events.onPosition = func() {
		s.identity.put(testToken, identity.Principal{}, false)
		time.Sleep(50 * time.Millisecond)
	}
	s.events.mu.Unlock()
	st, status := s.connect(t, testToken, "")
	if status != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401: the session ended while the stream was being opened", status)
	}
	if got := st.resp.Header.Get("Content-Type"); strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("Content-Type %q: a stream was started", got)
	}
	if n := s.events.Readers(); n != 0 {
		t.Fatalf("%d readers left", n)
	}
}

// Run the real route on the test clock. Only the delays deliberately
// introduced by the store and session and the handler's timers advance it.
func idleStream(fake *fakeIdentity, ev EventService, interval time.Duration) string {
	router := NewRouter(Options{Identity: fake, Events: ev, Policy: authz.RolePolicy{}, EventKeepalive: interval})
	rec := do(router, request{method: http.MethodGet, path: "/v1/events", cookie: &http.Cookie{Name: loopbackCookieName, Value: testToken}})
	return rec.Body.String()
}

func TestAnIdleStreamLooksAgainAKeepaliveAfterTheLookThatLetItIn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fake := newFakeIdentity()
		fake.put(testToken, fake.principal(), true)
		ev := newFakeEvents(fake.principal().TenantID)
		fake.checked = func(n int64) {
			if n == 1 {
				fake.put(testToken, identity.Principal{}, false)
				<-time.After(time.Second) // simulated opening look
			}
		}
		start := time.Now()
		body := idleStream(fake, ev, defaultEventKeepalive)
		if elapsed := time.Since(start); elapsed != 15*time.Second || fake.checks.Load() != 2 || !strings.Contains(body, "event: ready\n") || strings.Contains(body, "event: keepalive\n") {
			t.Fatalf("ended after %s and %d looks: %s", elapsed, fake.checks.Load(), body)
		}
	})
}

func TestLooksAreAKeepaliveApartFromWhenTheyBegan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fake := newFakeIdentity()
		fake.put(testToken, fake.principal(), true)
		ev := newFakeEvents(fake.principal().TenantID)
		start := time.Now()
		fake.checked = func(n int64) {
			if elapsed, want := time.Since(start), time.Duration(n-1)*15*time.Second; elapsed != want {
				t.Errorf("look %d began at %s, want %s", n, elapsed, want)
			}
			if n == 3 {
				fake.put(testToken, identity.Principal{}, false)
			}
			<-time.After(time.Second) // a slow answer must not move the next look
		}
		body := idleStream(fake, ev, defaultEventKeepalive)
		if fake.checks.Load() != 4 || strings.Count(body, "event: keepalive\n") != 2 {
			t.Fatalf("got %d looks: %s", fake.checks.Load(), body)
		}
	})
}

// Hold the cancellation watcher at its first Done call. The handler's
// own check still sees the real hub, even on a machine with many CPUs.
type delayedWatcher struct {
	*fakeEvents
	watching, release chan struct{}
	first             atomic.Bool
}

func (ev *delayedWatcher) Done() <-chan struct{} {
	if ev.first.CompareAndSwap(false, true) {
		close(ev.watching)
		<-ev.release
	}
	return ev.Hub.Done()
}

func TestNoKeepaliveAfterHubClosedDuringLook(t *testing.T) {
	for _, path := range []string{"after read", "timer"} {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fake := newFakeIdentity()
				fake.put(testToken, fake.principal(), true)
				ev := &delayedWatcher{fakeEvents: newFakeEvents(fake.principal().TenantID),
					watching: make(chan struct{}), release: make(chan struct{})}
				defer close(ev.release)
				ev.onRead = func(n int) {
					if n == 1 {
						<-ev.watching
						if path == "after read" {
							<-time.After(2 * time.Second)
						}
					}
				}
				fake.checked = func(n int64) {
					if n == 2 {
						ev.Close()
					}
				}
				body := idleStream(fake, ev, time.Second)
				if fake.checks.Load() != 2 || !strings.Contains(body, "event: ready\n") || strings.Contains(body, "event: keepalive\n") {
					t.Fatalf("got %d looks: %s", fake.checks.Load(), body)
				}
			})
		})
	}
}

// Every look is followed by a message. A look that fell after a read is
// one too: when the read had nothing for this reader a keepalive is said,
// or a stream whose looks keep falling after reads would say nothing.
func TestALookAfterAReadIsFollowedByAKeepalive(t *testing.T) {
	const keepalive = 300 * time.Millisecond
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = keepalive })
	// The look after the one that follows the first read does not come
	// back until the test is over: a keepalive seen before that followed
	// the look after the read. (Which look that is depends on how long
	// the stream took to open: one before the first message, or none.)
	var held atomic.Int64
	s.events.mu.Lock()
	s.events.onRead = func(n int) {
		if n == 1 {
			held.Store(s.identity.checks.Load() + 2)
			time.Sleep(keepalive + 50*time.Millisecond) // the look falls due during the read
		}
	}
	s.events.mu.Unlock()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	s.identity.mu.Lock()
	s.identity.checked = func(n int64) {
		if n == held.Load() {
			<-release
		}
	}
	s.identity.mu.Unlock()
	st := s.open(t, "")
	if f, open := st.wait(5 * time.Second); !open || f.event != "ready" {
		t.Fatalf("got %+v (open %t), want ready", f, open)
	}
	f, open := st.wait(5 * time.Second)
	if !open || f.event != "keepalive" {
		t.Fatalf("got %+v (open %t), want a keepalive after the look that followed the read", f, open)
	}
	if n, h := s.identity.checks.Load(), held.Load(); h == 0 || n < h-1 {
		t.Fatalf("a keepalive after %d looks, want it after look %d, the one that followed the read", n, h-1)
	}
}

// A stream that opens quickly is let in on one look: the time of that look
// reaches the stream (sessionLookTime), so none is due at once.
func TestAStreamThatOpensQuicklyLooksAtItsSessionOnce(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	st := s.open(t, "")
	st.next() // ready
	n := s.events.add(events.ConfigPublished, nil)
	if f := st.next(); f.id != at(s.events.tenant, n) {
		t.Fatalf("got %+v, want event %d", f, n)
	}
	if got := s.identity.checks.Load(); got != 1 {
		t.Fatalf("the session was looked at %d times, want once: the look that let the stream in", got)
	}
}

// A reader that takes nothing of what it is sent does not hold its stream
// open: the write that waits on it is given up.
func TestAReaderThatDoesNotReadIsCutOff(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) {
		o.EventKeepalive = time.Hour // nothing but the write ends this stream
		o.EventWriteTimeout = 100 * time.Millisecond
	})
	s.events.mu.Lock()
	s.events.endless = true
	s.events.mu.Unlock()
	st := s.open(t, at(s.events.tenant, 0))
	st.next() // ready; nothing more is read, and the connection stays open
	deadline := time.Now().Add(10 * time.Second)
	for s.events.Readers() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("the stream of a reader that does not read stayed open")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A stream that waits on the database when the server stops does not keep
// the server from stopping.
func TestClosingTheHubEndsAStreamThatWaitsOnTheStore(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) { o.EventKeepalive = time.Hour })
	st := s.open(t, "")
	st.next()
	s.events.mu.Lock()
	s.events.stuck = true
	s.events.mu.Unlock()
	s.events.Notify(s.events.tenant)
	select {
	case <-s.events.waiting:
	case <-time.After(2 * time.Second):
		t.Fatal("the stream did not read the store")
	}
	s.events.Close()
	select {
	case <-s.events.released:
	case <-time.After(2 * time.Second):
		t.Fatal("the read of the store was not given up when the server stopped")
	}
	st.ended()
}

// And one that waits on a reader that takes nothing: the write is given up
// when the server stops, long before its own limit.
func TestClosingTheHubEndsAStreamThatWaitsOnItsReader(t *testing.T) {
	s := newEventServer(t, func(o *Options, _ *http.Server) {
		o.EventKeepalive, o.EventWriteTimeout = time.Hour, time.Hour
	})
	s.events.mu.Lock()
	s.events.endless = true
	s.events.mu.Unlock()
	st := s.open(t, at(s.events.tenant, 0))
	st.next() // ready; nothing more is read
	// The stream writes until the connection takes no more: the store is
	// no longer read.
	reads := func() int {
		s.events.mu.Lock()
		defer s.events.mu.Unlock()
		return len(s.events.managers)
	}
	deadline := time.Now().Add(10 * time.Second)
	for n, still := reads(), 0; still < 10; {
		if time.Now().After(deadline) {
			t.Fatal("the stream never came to wait on its reader")
		}
		time.Sleep(20 * time.Millisecond)
		if now := reads(); now == n && now > 0 {
			still++
		} else {
			n, still = now, 0
		}
	}
	if n := s.events.left.Load(); n != 0 {
		t.Fatalf("%d streams ended before the server stopped", n)
	}
	s.events.Close()
	deadline = time.Now().Add(2 * time.Second)
	for s.events.left.Load() != 1 {
		if time.Now().After(deadline) {
			t.Fatal("the write that waited on the reader was not given up when the server stopped")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// No look of a stream at the store waits without end.
func TestAStreamLimitsItsLooksAtTheStore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fake := newFakeIdentity()
		fake.put(testToken, fake.principal(), true)
		ev := newFakeEvents(fake.principal().TenantID)
		fake.checked = func(n int64) {
			if n == 2 {
				fake.put(testToken, identity.Principal{}, false)
			}
		}
		if body := idleStream(fake, ev, defaultEventKeepalive); !strings.Contains(body, "event: keepalive\n") || ev.reads < 2 {
			t.Fatalf("got %d reads: %s", ev.reads, body)
		}
		if ev.unbounded != 0 {
			t.Fatalf("%d looks at the store had no limit of time", ev.unbounded)
		}
		if got := ev.longest; got <= 0 || got > eventStoreTimeout {
			t.Fatalf("the longest limit of a look at the store is %s, want at most %s", got, eventStoreTimeout)
		}
		if got := time.Duration(fake.longest.Load()); got <= 0 || got > eventStoreTimeout {
			t.Fatalf("the longest limit of a look at the session is %s, want at most %s", got, eventStoreTimeout)
		}
		// The limit itself: a look is over before the next one is due, and
		// before a server that stops gives up waiting for its requests (10 s).
		// The documents name the value (ADR-019 decision 8, T-41): it changes
		// with them.
		if eventStoreTimeout != 5*time.Second {
			t.Fatalf("a look may take %s, the documents say 5 s", eventStoreTimeout)
		}
		if eventStoreTimeout >= defaultEventKeepalive || eventStoreTimeout >= BrowserShutdownTimeout {
			t.Fatalf("a look may take %s: longer than a keepalive (%s) or than the server waits when it stops", eventStoreTimeout, defaultEventKeepalive)
		}
		// All but the one that opened the stream, which is the request's own
		// and waits like any other request.
		if n := fake.unbounded.Load(); n != 1 {
			t.Fatalf("%d looks at the session had no limit of time, want only the one that opened the stream", n)
		}
	})
}
