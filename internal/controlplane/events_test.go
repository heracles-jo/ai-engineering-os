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
	"testing"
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
	log      []fakeEvent
	head     int64
	floor    int64
	readErr  error
	managers []bool // what each Read was asked with
}

type fakeEvent struct {
	events.Stored
	managersOnly bool // told only to a reader whose role manages Workers
	hidden       bool // addressed to someone else
}

func newFakeEvents(tenantID tenant.ID) *fakeEvents {
	return &fakeEvents{Hub: events.NewHub(), tenant: tenantID}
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

func (f *fakeEvents) Position(_ context.Context, s tenant.Scope) (events.Position, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s.TenantID != f.tenant {
		return events.Position{}, nil
	}
	return events.Position{Head: f.head, Floor: f.floor}, nil
}

func (f *fakeEvents) Read(_ context.Context, s tenant.Scope, managers bool, after int64, limit int) ([]events.Stored, events.Position, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.managers = append(f.managers, managers)
	if f.readErr != nil {
		return nil, events.Position{}, f.readErr
	}
	if s.TenantID != f.tenant {
		return nil, events.Position{}, nil
	}
	var out []events.Stored
	for _, e := range f.log {
		if e.Seq <= after || e.Seq <= f.floor || e.hidden || (e.managersOnly && !managers) {
			continue
		}
		if len(out) == limit {
			break
		}
		out = append(out, e.Stored)
	}
	return out, events.Position{Head: f.head, Floor: f.floor}, nil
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
	for {
		f, open := s.wait(2 * time.Second)
		if !open {
			s.t.Fatal("the stream ended")
		}
		if f.event != "keepalive" {
			return f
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

func at(tenantID tenant.ID, seq int64) string { return cursorID(tenantID, seq) }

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
		"not an event id":                 {func(tenant.ID) string { return "last" }, "unknown"},
		"a number that is none":           {func(id tenant.ID) string { return tenant.FormatID(id) + ":-1" }, "unknown"},
		"a number with a sign":            {func(id tenant.ID) string { return tenant.FormatID(id) + ":+3" }, "unknown"},
		"no tenant":                       {func(tenant.ID) string { return ":3" }, "unknown"},
		"a number too long":               {func(id tenant.ID) string { return tenant.FormatID(id) + ":99999999999999999999" }, "unknown"},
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
	p.Role = authz.Admin
	s.identity.put(testToken, p, true)
	deadline := time.Now().Add(2 * time.Second)
	for {
		asked := s.events.asked()
		if asked[len(asked)-1] {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the store was never asked as a manager after the role changed")
		}
		time.Sleep(5 * time.Millisecond)
	}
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
		gotTenant, gotSeq, ok := parseCursor(cursorID(id, seq))
		if !ok || gotTenant != id || gotSeq != seq {
			t.Fatalf("parseCursor(cursorID(%d)) = %v, %d, %v", seq, gotTenant, gotSeq, ok)
		}
	}
	for _, bad := range []string{"", ":", "1", tenant.FormatID(id), tenant.FormatID(id) + ":", tenant.FormatID(id) + ":1:2", tenant.FormatID(id) + ": 1", tenant.FormatID(id) + ":0x1", "zz" + tenant.FormatID(id)[2:] + ":1"} {
		if _, _, ok := parseCursor(bad); ok {
			t.Errorf("parseCursor(%q) was accepted", bad)
		}
	}
}
