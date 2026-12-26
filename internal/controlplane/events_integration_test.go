//go:build integration

package controlplane_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/audit"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/controlplane"
	"github.com/heracles-jo/ai-engineering-os/internal/enrollment"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/events/eventstest"
	"github.com/heracles-jo/ai-engineering-os/internal/identity"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

// message is one message of an event stream as a browser parses it.
type message struct {
	event string // "" for an event of the tenant
	id    string
	data  map[string]any
	raw   string // data as it was sent
}

// feed is an open GET /v1/events.
type feed struct {
	t        *testing.T
	status   int
	messages chan message
	cancel   context.CancelFunc
	// err is how reading the stream ended, set before messages is closed:
	// nil when the server ended the response as a whole.
	err error
}

// events opens the stream at base as this client, as a browser that saw
// the event last when last is not empty.
func (c *client) events(base, last string) *feed {
	c.t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/events", nil)
	if err != nil {
		c.t.Fatal(err)
	}
	if last != "" {
		req.Header.Set("Last-Event-ID", last)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		cancel()
		c.t.Fatalf("GET /v1/events: %v", err)
	}
	f := &feed{t: c.t, status: resp.StatusCode, messages: make(chan message, 64), cancel: cancel}
	c.t.Cleanup(func() {
		cancel()
		_ = resp.Body.Close()
	})
	if resp.StatusCode != http.StatusOK {
		close(f.messages)
		return f
	}
	if got := resp.Header.Get("Content-Type"); got != "text/event-stream; charset=utf-8" {
		c.t.Fatalf("Content-Type %q", got)
	}
	go func() {
		defer close(f.messages)
		var m message
		var data string
		lines := bufio.NewScanner(resp.Body)
		defer func() { f.err = lines.Err() }()
		for lines.Scan() {
			line := lines.Text()
			switch {
			case line == "":
				if data != "" {
					if err := json.Unmarshal([]byte(data), &m.data); err != nil {
						c.t.Errorf("data is not JSON: %s", data)
					}
					m.raw = data
					f.messages <- m
				}
				m, data = message{id: m.id}, ""
			case strings.HasPrefix(line, "event: "):
				m.event = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "id: "):
				m.id = strings.TrimPrefix(line, "id: ")
			case strings.HasPrefix(line, "data: "):
				data += strings.TrimPrefix(line, "data: ")
			}
		}
	}()
	return f
}

// next returns the next message that is not a keepalive.
func (f *feed) next() message {
	f.t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case m, open := <-f.messages:
			if !open {
				f.t.Fatal("the stream ended")
			}
			if m.event != "keepalive" {
				return m
			}
		case <-deadline:
			f.t.Fatal("no message within 10s")
		}
	}
}

// place splits the id of a message into its tenant, the name of the run of
// numbers and its number.
func place(id string) (tenantID, epoch, seq string) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return "", "", ""
	}
	return parts[0], parts[1], parts[2]
}

// at says whether the id of a message is the place seq in the stream of
// the tenant.
func at(id, tenantID string, seq int) bool {
	gotTenant, epoch, number := place(id)
	return gotTenant == tenantID && epoch != "" && number == strings.TrimSpace(jsonNumber(seq))
}

// elsewhere is the id with another number: a place in the same stream.
func elsewhere(id string, seq int) string {
	tenantID, epoch, _ := place(id)
	return tenantID + ":" + epoch + ":" + strings.TrimSpace(jsonNumber(seq))
}

// event returns the next event of the tenant and checks what every
// envelope must hold.
func (f *feed) event(tenantID, kind string, seq int) message {
	f.t.Helper()
	m := f.next()
	if m.event != "" || !at(m.id, tenantID, seq) || m.data["type"] != kind ||
		m.data["tenantId"] != tenantID || m.data["sequence"] != float64(seq) || m.data["schemaVersion"] != float64(1) {
		f.t.Fatalf("got %+v, want event %d %s of %s", m, seq, kind, tenantID)
	}
	eventstest.Valid(f.t, []byte(m.raw))
	trace, _ := m.data["traceId"].(string)
	id, _ := m.data["eventId"].(string)
	at, _ := m.data["occurredAt"].(string)
	if when, err := time.Parse(time.RFC3339Nano, at); err != nil || time.Since(when) > time.Minute || time.Since(when) < -time.Minute {
		f.t.Fatalf("event %d occurred at %q", seq, at)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(trace) || !regexp.MustCompile(`^[0-9a-f-]{36}$`).MatchString(id) {
		f.t.Fatalf("event %d: traceId %q, eventId %q", seq, trace, id)
	}
	if len(m.data) != 9 {
		f.t.Fatalf("event %d has %d fields, want the nine of the envelope: %v", seq, len(m.data), m.data)
	}
	return m
}

func jsonNumber(n int) string {
	raw, _ := json.Marshal(n)
	return string(raw)
}

// quiet requires that nothing but keepalives arrives for a while.
func (f *feed) quiet(d time.Duration) {
	f.t.Helper()
	deadline := time.After(d)
	for {
		select {
		case m, open := <-f.messages:
			if !open {
				f.t.Fatal("the stream ended")
			}
			if m.event != "keepalive" {
				f.t.Fatalf("got %+v, want nothing", m)
			}
		case <-deadline:
			return
		}
	}
}

// ended waits for the server to end the stream.
func (f *feed) ended(what string) {
	f.t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case _, open := <-f.messages:
			if !open {
				return
			}
		case <-deadline:
			f.t.Fatalf("the stream was not ended %s", what)
		}
	}
}

// endedQuietly waits for the server to end the stream, and requires that it
// said nothing but keepalives before it did.
func (f *feed) endedQuietly(what string) {
	f.t.Helper()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case m, open := <-f.messages:
			if !open {
				if f.err != nil {
					f.t.Fatalf("the stream broke %s instead of being ended: %v", what, f.err)
				}
				return
			}
			if m.event != "keepalive" {
				f.t.Fatalf("got %+v before the stream ended %s, want nothing", m, what)
			}
		case <-deadline:
			f.t.Fatalf("the stream was not ended %s", what)
		}
	}
}

func (f *feed) close() { f.cancel() }

func (c *client) enroll(name string) string {
	c.t.Helper()
	code := c.enrollmentCode(name)
	_, csr := workerKey(c.t)
	machine := newClient(c.t, c.base)
	enrolled := machine.want(http.MethodPost, "/v1/workers/enroll", enrollBody(c.t, code, csr), http.StatusCreated, "")
	return enrolled["worker"].(map[string]any)["id"].(string)
}

// One stream only. Wait for the initial read before removing its member.
// After a successful read of the hidden stream, wake the handler once
// more. Reaching that next read means any resync has already been flushed.
type removalProbe struct {
	*events.Service
	initial, processed chan struct{}
	hidden             bool
}

func (p *removalProbe) Read(ctx context.Context, scope tenant.Scope, managers bool, after int64, limit int) ([]events.Stored, events.Position, error) {
	if p.hidden {
		if after == 1 {
			close(p.processed)
		}
		return nil, events.Position{}, io.EOF
	}
	batch, pos, err := p.Store.Read(ctx, scope, managers, after, limit)
	if err == nil && after == 1 {
		if pos.Head == 1 {
			select {
			case <-p.initial:
			default:
				close(p.initial)
			}
		} else if pos.Head == 0 && len(batch) == 0 {
			p.hidden = true
			p.Notify(scope.TenantID)
		}
	}
	return batch, pos, err
}

// AT-023 over HTTP against a real database: what changes in a tenant
// reaches its members' browsers as it commits, a browser that was cut off
// is told what it missed, another tenant's browser is told nothing, and a
// stream lives exactly as long as its session without keeping it alive.
func TestEventsOverHTTP(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	ids, err := identity.NewService(db.App, fastParams)
	if err != nil {
		t.Fatal(err)
	}
	ca, err := enrollment.InitAuthority(filepath.Join(t.TempDir(), "ca"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	workers, err := enrollment.NewService(db.App, ca, authz.RolePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	hub := events.NewHub()
	listenCtx, stopListening := context.WithCancel(ctx)
	listened := make(chan error, 1)
	go func() { listened <- hub.Listen(listenCtx, events.FromPool(db.App), nil) }()
	options := func(keepalive time.Duration) controlplane.Options {
		return controlplane.Options{
			Identity: ids, Tenants: tenant.NewService(db.App, authz.RolePolicy{}), Workers: workers, Policy: authz.RolePolicy{},
			Events: &events.Service{Store: events.NewStore(db.App), Hub: hub}, EventKeepalive: keepalive,
		}
	}
	// Two servers on the same services. On the first a stream that has
	// nothing to say stays silent for an hour: what arrives there was
	// told by the database, not found on a timer. The second looks at its
	// sessions often.
	live := httptest.NewServer(controlplane.NewRouter(options(time.Hour)))
	ticking := httptest.NewServer(controlplane.NewRouter(options(50 * time.Millisecond)))
	t.Cleanup(func() {
		hub.Close()
		stopListening()
		<-listened
		live.Close()
		ticking.Close()
	})
	// The listener is up before anything is expected of it.
	deadline := time.Now().Add(10 * time.Second)
	for {
		var n int
		if err := db.App.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND query = 'LISTEN aeos_events'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the listener did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}

	if f := newClient(t, live.URL).events(live.URL, ""); f.status != http.StatusUnauthorized {
		t.Fatalf("without a session: status %d", f.status)
	}

	code, _, err := identity.IssueSetupCode(ctx, db.Owner, "")
	if err != nil {
		t.Fatal(err)
	}
	alice := newClient(t, live.URL)
	setup := alice.want(http.MethodPost, "/v1/auth/setup",
		`{"code":"`+code+`","loginName":"alice","displayName":"Alice Kim","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	personalID := setup["tenant"].(map[string]any)["id"].(string)
	aliceUser, _ := parseUUID(setup["user"].(map[string]any)["id"].(string))
	bobScope := testdb.AddLocalUser(t, db, "bob", "Bob Lee", aliceUser)
	bob := newClient(t, live.URL)
	bob.want(http.MethodPost, "/v1/auth/login", `{"loginName":"bob","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	bobPersonal := tenant.FormatID(bobScope.TenantID)

	// --- live: an event arrives as its change commits ---------------------
	aliceFeed, bobFeed := alice.events(live.URL, ""), bob.events(live.URL, "")
	// A tenant that never had an event has a place too: the start of the
	// run of numbers, which has one name for every tenant.
	ready := aliceFeed.next()
	_, epoch, _ := place(ready.id)
	start := func(tenantID string) string { return tenantID + ":" + epoch + ":0" }
	if ready.event != "ready" || epoch == "" || ready.id != start(personalID) || ready.data["resumed"] != false {
		t.Fatalf("alice's stream starts with %+v", ready)
	}
	if m := bobFeed.next(); m.event != "ready" || m.id != start(bobPersonal) {
		t.Fatalf("bob's stream starts with %+v", m)
	}
	laptop := alice.enroll("laptop")
	m := aliceFeed.event(personalID, events.WorkerEnrolled, 1)
	first := m.id // alice's place after the first event of her tenant
	if m.data["aggregateId"] != "worker:"+laptop || m.data["data"].(map[string]any)["workerId"] != laptop {
		t.Fatalf("the enrollment was told as %+v", m)
	}
	// A request that is refused tells nothing.
	alice.refused(http.MethodPost, "/v1/workers/"+laptop+"/revoke", "", "", http.StatusBadRequest, "invalid_request")
	if status, body, _ := alice.send(http.MethodPost, "/v1/workers/"+laptop+"/revoke", "key-revoke-laptop-01", ""); status != http.StatusOK {
		t.Fatalf("revoke: %d %v", status, body)
	}
	aliceFeed.event(personalID, events.WorkerRevoked, 2)
	// Asked again under the same key: answered, not told again.
	if status, _, _ := alice.send(http.MethodPost, "/v1/workers/"+laptop+"/revoke", "key-revoke-laptop-01", ""); status != http.StatusOK {
		t.Fatalf("revoke again: %d", status)
	}
	aliceFeed.quiet(300 * time.Millisecond)
	// Another tenant's browser was told nothing of all that.
	bobFeed.quiet(100 * time.Millisecond)

	// --- replay: what a browser missed while it was cut off ---------------
	aliceFeed.close()
	desktop := alice.enroll("desktop")
	again := alice.events(live.URL, first)
	if m := again.next(); m.event != "ready" || m.id != first || m.data["resumed"] != true {
		t.Fatalf("the resumed stream starts with %+v", m)
	}
	again.event(personalID, events.WorkerRevoked, 2)
	if m := again.event(personalID, events.WorkerEnrolled, 3); m.data["aggregateId"] != "worker:"+desktop {
		t.Fatalf("the missed enrollment: %+v", m)
	}
	// And it goes on live from there.
	alice.enroll("tablet")
	fourth := again.event(personalID, events.WorkerEnrolled, 4).id
	again.close()
	// One that was away since before the first event is told all of it.
	whole := alice.events(live.URL, start(personalID))
	if m := whole.next(); m.event != "ready" || m.data["resumed"] != true {
		t.Fatalf("from before the first event: %+v", m)
	}
	for seq, kind := range []string{events.WorkerEnrolled, events.WorkerRevoked, events.WorkerEnrolled, events.WorkerEnrolled} {
		whole.event(personalID, kind, seq+1)
	}
	whole.close()
	// A place this server never gave out, a place in no run, a place in
	// the form of an earlier version, a place and the start of a run that
	// is not this one, and the place of another tenant: told to read the
	// state again, and nothing is replayed.
	for last, reason := range map[string]string{
		elsewhere(first, 99): "unknown", personalID + "::2": "unknown", personalID + "::0": "unknown", personalID + ":2": "unknown",
		personalID + ":" + bobPersonal + ":2": "unknown", personalID + ":" + bobPersonal + ":0": "unknown",
		start(bobPersonal): "scope", "nonsense": "unknown",
	} {
		f := alice.events(live.URL, last)
		if m := f.next(); m.event != "resync" || m.id != fourth || m.data["reason"] != reason {
			t.Fatalf("Last-Event-ID %q: %+v, want resync %s", last, m, reason)
		}
		f.quiet(100 * time.Millisecond)
		f.close()
	}
	// Bob cannot resume in alice's stream by naming her tenant.
	f := bob.events(live.URL, first)
	if m := f.next(); m.event != "resync" || m.id != start(bobPersonal) || m.data["reason"] != "scope" {
		t.Fatalf("bob naming alice's tenant: %+v", m)
	}
	f.quiet(200 * time.Millisecond)
	f.close()
	bobFeed.close()

	// --- roles: an organization's Worker is told to its owner and to the
	// managers, and to no other member ---------------------------------------
	org, _ := alice.create("/v1/tenants", "key-create-acme-0001", `{"name":"Acme"}`)
	orgID := org["id"].(string)
	orgTenant, _ := parseUUID(orgID)
	orgScope := tenant.Scope{TenantID: orgTenant, UserID: aliceUser}
	carolScope := testdb.AddLocalUser(t, db, "carol", "Carol Oh", aliceUser)
	for _, member := range []tenant.ID{bobScope.UserID, carolScope.UserID} {
		if err := tenant.AddMember(ctx, db.App, orgScope, member, authz.Member); err != nil {
			t.Fatal(err)
		}
	}
	carol := newClient(t, live.URL)
	carol.want(http.MethodPost, "/v1/auth/login", `{"loginName":"carol","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	for _, c := range []*client{alice, bob, carol} {
		c.want(http.MethodPut, "/v1/session/tenant/"+orgID, "", http.StatusOK, "")
	}
	ownerFeed, bobFeed, carolFeed := alice.events(live.URL, ""), bob.events(live.URL, ""), carol.events(live.URL, "")
	for who, f := range map[string]*feed{"alice": ownerFeed, "bob": bobFeed, "carol": carolFeed} {
		if m := f.next(); m.event != "ready" || m.id != start(orgID) {
			t.Fatalf("%s's stream in the organization starts with %+v", who, m)
		}
	}
	bobs := bob.enroll("bob's laptop")
	for who, f := range map[string]*feed{"the owner of the tenant": ownerFeed, "the Worker's owner": bobFeed} {
		if m := f.event(orgID, events.WorkerEnrolled, 1); m.data["aggregateId"] != "worker:"+bobs {
			t.Fatalf("%s was told %+v", who, m)
		}
	}
	carolFeed.quiet(300 * time.Millisecond)
	ownerFeed.close()
	bobFeed.close()
	carolFeed.close()
	// Carol comes back later and asks for everything: still nothing.
	f = carol.events(live.URL, start(orgID))
	if m := f.next(); m.event != "ready" || m.data["resumed"] != true {
		t.Fatalf("carol resuming: %+v", m)
	}
	f.quiet(200 * time.Millisecond)
	f.close()

	// --- sessions: a stream does not keep its session alive, and ends
	// with it -----------------------------------------------------------------
	// carol's newest session: the one her browser holds.
	const newest = `SELECT id FROM sessions WHERE user_id = $1 AND revoked_at IS NULL ORDER BY created_at DESC, id DESC LIMIT 1`
	sessions := func(where string) int {
		t.Helper()
		var n int
		err := tenant.InScope(ctx, db.Owner, tenant.Scope{UserID: carolScope.UserID}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE id = (`+newest+`) AND `+where, carolScope.UserID).Scan(&n)
		})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	age := func(d time.Duration) {
		t.Helper()
		err := tenant.InScope(ctx, db.Owner, tenant.Scope{UserID: carolScope.UserID}, func(tx pgx.Tx) error {
			tag, err := tx.Exec(ctx,
				`UPDATE sessions SET last_seen_at = now() - make_interval(secs => $2) WHERE id = (`+newest+`)`,
				carolScope.UserID, d.Seconds())
			if err == nil && tag.RowsAffected() != 1 {
				t.Fatalf("%d sessions were aged", tag.RowsAffected())
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// Two minutes before the idle timeout, with a stream open that looks
	// at the session twenty times a second: it stays two minutes before.
	age(identity.IdleTimeout - 2*time.Minute)
	idle := carol.events(ticking.URL, "")
	if m := idle.next(); m.event != "ready" {
		t.Fatalf("carol's stream starts with %+v", m)
	}
	idle.quiet(500 * time.Millisecond)
	if sessions(`last_seen_at < now() - interval '20 minutes'`) != 1 {
		t.Fatal("an open stream renewed the idle clock of its session")
	}
	// The idle timeout passes: the stream ends, and a new one is refused.
	age(identity.IdleTimeout + time.Second)
	idle.ended("when its session timed out")
	if f := carol.events(ticking.URL, ""); f.status != http.StatusUnauthorized {
		t.Fatalf("a stream of a timed out session: status %d", f.status)
	}
	// Any other request does renew it (the contrast the stream is held to).
	carol.want(http.MethodPost, "/v1/auth/login", `{"loginName":"carol","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	age(identity.IdleTimeout - 2*time.Minute)
	carol.want(http.MethodGet, "/v1/session", "", http.StatusOK, "")
	if sessions(`last_seen_at > now() - interval '1 minute'`) != 1 {
		t.Fatal("a request did not renew the idle clock")
	}

	// A member who is removed from the tenant is told nothing more of it.
	removed := bob.events(ticking.URL, "")
	if m := removed.next(); m.event != "ready" || !at(m.id, orgID, 1) {
		t.Fatalf("bob's stream in the organization: %+v", m)
	}
	// A second stream of bob's, on the server that looks at a session
	// once an hour: it stays open, and shows what a stream reads between
	// the removal and its next look.
	probe := &removalProbe{Service: &events.Service{Store: events.NewStore(db.App), Hub: hub}, initial: make(chan struct{}), processed: make(chan struct{})}
	o := options(time.Hour)
	o.Events = probe
	observed := httptest.NewServer(controlplane.NewRouter(o))
	t.Cleanup(observed.Close)
	unlooked := bob.events(observed.URL, "")
	if m := unlooked.next(); m.event != "ready" || !at(m.id, orgID, 1) {
		t.Fatalf("bob's second stream in the organization: %+v", m)
	}
	select {
	case <-probe.initial:
	case <-time.After(10 * time.Second):
		t.Fatal("the second stream did not read before removal")
	}
	if err := tenant.RemoveMember(ctx, db.App, orgScope, authz.RolePolicy{}, bobScope.UserID); err != nil {
		t.Fatal(err)
	}
	// Nothing is said first: to the one who was removed the stream looks
	// empty, and an empty stream is not a run of numbers that ended.
	removed.endedQuietly("when its member was removed")
	// The same when the stream reads before it looks: a notice for the
	// tenant makes it read, and what it reads is a stream it cannot see.
	if _, err := db.App.Exec(ctx, `SELECT pg_notify('aeos_events', $1)`, orgID); err != nil {
		t.Fatal(err)
	}
	unlooked.endedQuietly("after reading the hidden stream")
	select {
	case <-probe.processed:
	default:
		t.Fatal("the second stream did not process a hidden read and keep its cursor")
	}
	if f := bob.events(ticking.URL, start(orgID)); f.status != http.StatusUnauthorized {
		t.Fatalf("a stream of a removed member: status %d", f.status)
	}

	// Signing out ends the stream.
	out := carol.events(ticking.URL, "")
	out.next()
	carol.want(http.MethodPost, "/v1/auth/logout", "", http.StatusNoContent, "")
	out.ended("when its session signed out")

	// Moving to another tenant ends the stream of the tenant left: the
	// browser gets a new session there and opens a new stream.
	moving := alice.events(ticking.URL, "")
	inOrg := moving.next()
	if inOrg.event != "ready" || !at(inOrg.id, orgID, 1) {
		t.Fatalf("alice's stream in the organization: %+v", inOrg)
	}
	alice.want(http.MethodPut, "/v1/session/tenant/"+personalID, "", http.StatusOK, "")
	moving.ended("when its session moved to another tenant")
	// With the place it held in the organization it is told to start over.
	moved := alice.events(ticking.URL, inOrg.id)
	if m := moved.next(); m.event != "resync" || m.id != fourth || m.data["reason"] != "scope" {
		t.Fatalf("after moving: %+v", m)
	}
	moved.close()

	// The run of numbers is renamed, as the runbook says to after a
	// restore: the numbers go on, and a place in the run before is no
	// place in this one. A browser that is connected is told to read the
	// state again, and so is one that comes back with what it last saw:
	// also one whose tenant never had an event, which may have read state
	// that the restore took away.
	carolPersonal := tenant.FormatID(carolScope.TenantID)
	carol.want(http.MethodPost, "/v1/auth/login", `{"loginName":"carol","passphrase":"`+passphrase+`"}`, http.StatusOK, "")
	carol.want(http.MethodPut, "/v1/session/tenant/"+carolPersonal, "", http.StatusOK, "")
	none := carol.events(live.URL, "")
	if m := none.next(); m.event != "ready" || m.id != start(carolPersonal) {
		t.Fatalf("carol's stream before the renaming: %+v", m)
	}
	none.close()
	open := alice.events(ticking.URL, "")
	if m := open.next(); m.event != "ready" || m.id != fourth {
		t.Fatalf("alice's stream before the renaming: %+v", m)
	}
	if err := eventstest.RenewEpoch(ctx, db.Owner); err != nil {
		t.Fatalf("rename the run: %v", err)
	}
	renewed := open.next()
	_, after, _ := place(renewed.id)
	if renewed.event != "resync" || renewed.data["reason"] != "gap" || !at(renewed.id, personalID, 4) || after == epoch {
		t.Fatalf("a stream that was open across the renaming: %+v", renewed)
	}
	open.close()
	back := alice.events(live.URL, fourth)
	if m := back.next(); m.event != "resync" || m.data["reason"] != "unknown" || m.id != renewed.id {
		t.Fatalf("back with a place of the run before: %+v", m)
	}
	none = carol.events(live.URL, start(carolPersonal))
	if m := none.next(); m.event != "resync" || m.data["reason"] != "unknown" || m.id != carolPersonal+":"+after+":0" {
		t.Fatalf("back with the start of the run before, in a tenant without events: %+v", m)
	}
	none.close()
	back.quiet(100 * time.Millisecond)
	alice.enroll("phone")
	back.event(personalID, events.WorkerEnrolled, 5)
	back.close()

	// Stopping the server ends every stream.
	last := alice.events(live.URL, "")
	last.next()
	hub.Close()
	last.ended("when the hub closed")
}

// Start the writers after Export has read the head but before it reads
// the links. They must all commit before that query proceeds.
type beforeLinks struct{ write func() }

func (b *beforeLinks) TraceQueryStart(ctx context.Context, _ *pgx.Conn, q pgx.TraceQueryStartData) context.Context {
	if b.write != nil && strings.Contains(q.SQL, "audit_links") {
		b.write()
		b.write = nil
	}
	return ctx
}

func (*beforeLinks) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestConcurrentWorkerEventsDuringAuditExport(t *testing.T) {
	ctx := t.Context()
	db := testdb.New(t)
	scope, err := tenant.EnsurePersonalTenant(ctx, db.App, "alice", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	ca, err := enrollment.InitAuthority(filepath.Join(t.TempDir(), "ca"), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	service, err := enrollment.NewService(db.App, ca, authz.RolePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	const writers = 5
	var jobs []func() error
	for i := range writers {
		code, err := service.IssueCode(ctx, scope, fmt.Sprintf("worker-%d", i))
		if err != nil {
			t.Fatal(err)
		}
		_, csr := workerKey(t)
		jobs = append(jobs, func() error {
			result, err := service.Enroll(ctx, code.Code, csr)
			if err != nil {
				return err
			}
			id := result.Worker.ID
			m := tenant.Mutation{Method: http.MethodPost, Path: "/v1/workers/" + tenant.FormatID(id) + "/revoke", Key: tenant.FormatID(id)}
			_, _, err = service.Revoke(ctx, scope, m, id)
			return err
		})
	}
	var before, during bytes.Buffer
	cp, err := audit.Export(ctx, db.Owner, scope.TenantID, &before)
	if err != nil {
		t.Fatal(err)
	}
	hook := &beforeLinks{write: func() {
		done := make(chan error, writers)
		for _, job := range jobs {
			go func() { done <- job() }()
		}
		for range jobs {
			if err := <-done; err != nil {
				t.Error(err)
			}
		}
	}}
	cfg := db.Owner.Config().ConnConfig
	cfg.Tracer = hook
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	got, err := audit.Export(ctx, conn, scope.TenantID, &during)
	if err != nil || hook.write != nil || got != cp || !bytes.Equal(before.Bytes(), during.Bytes()) {
		t.Fatalf("snapshot during writes: %+v, %v; want %+v", got, err, cp)
	}
	after, err := audit.Export(ctx, db.Owner, scope.TenantID, nil)
	if err != nil || after.Count != cp.Count+2*writers {
		t.Fatalf("audit after writes: %+v, %v", after, err)
	}
	batch, pos, err := events.NewStore(db.App).Read(ctx, scope, true, 0, 2*writers)
	if err != nil || len(batch) != 2*writers || pos.Head != 2*writers {
		t.Fatalf("events after writes: %d, %+v, %v", len(batch), pos, err)
	}
	state := map[string]string{}
	for i, e := range batch {
		previous := state[e.AggregateID]
		if e.Seq != int64(i+1) || !(previous == "" && e.Type == events.WorkerEnrolled || previous == events.WorkerEnrolled && e.Type == events.WorkerRevoked) {
			t.Fatalf("event %d: %s after %s for %s", e.Seq, e.Type, previous, e.AggregateID)
		}
		state[e.AggregateID] = e.Type
	}
	if len(state) != writers {
		t.Fatalf("events for %d workers, want %d", len(state), writers)
	}
}
