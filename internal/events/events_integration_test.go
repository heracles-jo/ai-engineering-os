//go:build integration

package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/events/eventstest"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/testdb"
)

var ctx = context.Background()

type fixture struct {
	t     *testing.T
	db    *testdb.DB
	store *events.Store
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db := testdb.New(t)
	return &fixture{t: t, db: db, store: events.NewStore(db.App)}
}

func (f *fixture) user(name string) tenant.Scope {
	f.t.Helper()
	s, err := tenant.EnsurePersonalTenant(ctx, f.db.App, "local:"+name, name)
	if err != nil {
		f.t.Fatalf("user %s: %v", name, err)
	}
	return s
}

func (f *fixture) org(owner tenant.Scope, name string) tenant.Scope {
	f.t.Helper()
	s, err := tenant.CreateOrganization(ctx, f.db.App, owner.UserID, name)
	if err != nil {
		f.t.Fatalf("organization %s: %v", name, err)
	}
	return s
}

func (f *fixture) join(org, user tenant.Scope, role string) tenant.Scope {
	f.t.Helper()
	if err := tenant.AddMember(ctx, f.db.App, org, user.UserID, role); err != nil {
		f.t.Fatalf("join as %s: %v", role, err)
	}
	return tenant.Scope{TenantID: org.TenantID, UserID: user.UserID}
}

// emit writes one event as the member of s, in a transaction of its own.
func (f *fixture) emit(s tenant.Scope, e events.Event) {
	f.t.Helper()
	if err := f.tryEmit(s, e); err != nil {
		f.t.Fatalf("Emit(%s): %v", e.Type, err)
	}
}

func (f *fixture) tryEmit(s tenant.Scope, e events.Event) error {
	return tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error { return events.Emit(ctx, tx, s.TenantID, e) })
}

func (f *fixture) read(s tenant.Scope, managers bool, after int64) ([]events.Stored, events.Position) {
	f.t.Helper()
	got, pos, err := f.store.Read(ctx, s, managers, after, events.MaxRead)
	if err != nil {
		f.t.Fatalf("Read: %v", err)
	}
	return got, pos
}

// exec runs one statement as the application in scope s.
func (f *fixture) exec(s tenant.Scope, sql string, args ...any) error {
	return tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	})
}

func (f *fixture) count(s tenant.Scope, sql string, args ...any) int {
	f.t.Helper()
	var n int
	if err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error { return tx.QueryRow(ctx, sql, args...).Scan(&n) }); err != nil {
		f.t.Fatalf("count %q: %v", sql, err)
	}
	return n
}

// ownerCount counts over every row, as the function that numbers events
// reads the tables.
func (f *fixture) ownerCount(sql string, args ...any) int {
	f.t.Helper()
	var n int
	err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, sql, args...).Scan(&n)
	})
	if err != nil {
		f.t.Fatalf("count as owner %q: %v", sql, err)
	}
	return n
}

func published(scope tenant.ID, to events.Audience, n int) events.Event {
	return events.Event{Type: events.ConfigPublished, AggregateID: events.ConfigScope(scope), Audience: to, Data: map[string]any{"n": n}}
}

// stands says whether pos is of a run that has a name and stands at head
// and floor.
func stands(pos events.Position, head, floor int64) bool {
	return pos.Epoch != (tenant.ID{}) && pos.Head == head && pos.Floor == floor
}

func types(got []events.Stored) string {
	out := make([]string, len(got))
	for i, e := range got {
		out[i] = fmt.Sprintf("%d:%s", e.Seq, e.Type)
	}
	return strings.Join(out, " ")
}

func wantSQL(t *testing.T, what string, err error, code string) {
	t.Helper()
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Fatalf("%s: got %v, want SQLSTATE %s", what, err, code)
	}
}

const (
	insufficientPrivilege = "42501" // no grant, or refused by row security
	checkViolation        = "23514"
	foreignKeyViolation   = "23503"
)

// AT-023: the events of a tenant are numbered from 1 in the order they
// commit, each tenant by itself, and a change that did not happen leaves
// no number behind.
func TestEventsAreNumberedPerTenant(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	scopeID := tenant.ID{0x5c}

	// A tenant without events stands at the start of the run.
	got, start := f.read(alice, true, 0)
	if len(got) != 0 || !stands(start, 0, 0) {
		t.Fatalf("a tenant without events: %v, %+v", got, start)
	}
	if pos, err := f.store.Position(ctx, alice); err != nil || pos != start {
		t.Fatalf("Position of a tenant without events: %+v, %v, Read said %+v", pos, err, start)
	}

	before := time.Now().Add(-time.Second)
	f.emit(alice, published(scopeID, events.ToMembers(), 1))
	f.emit(bob, published(scopeID, events.ToMembers(), 1))
	f.emit(alice, events.Event{Type: events.WorkerRevoked, AggregateID: events.Worker(tenant.ID{7}), Audience: events.ToUserAndManagers(alice.UserID)})

	// A change that is rolled back takes its event with it, and the number.
	boom := errors.New("the change failed")
	err := tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
		if err := events.Emit(ctx, tx, alice.TenantID, published(scopeID, events.ToMembers(), 99)); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("the failing change: %v", err)
	}
	// Several events of one change keep their order.
	err = tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
		traced := events.WithTraceID(ctx, "trace-1")
		for n := 3; n <= 4; n++ {
			if err := events.Emit(traced, tx, alice.TenantID, published(scopeID, events.ToUser(alice.UserID), n)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	got, pos := f.read(alice, true, 0)
	if types(got) != "1:config.published 2:worker.revoked 3:config.published 4:config.published" || !stands(pos, 4, 0) {
		t.Fatalf("alice's stream: %s, %+v", types(got), pos)
	}
	seen := map[tenant.ID]bool{}
	for i, e := range got {
		if e.TenantID != alice.TenantID || e.ID == (tenant.ID{}) || seen[e.ID] || e.ID[6]>>4 != 7 {
			t.Fatalf("event %d: id %x of tenant %x", e.Seq, e.ID, e.TenantID)
		}
		seen[e.ID] = true
		if e.OccurredAt.Before(before) || e.OccurredAt.After(time.Now().Add(time.Second)) {
			t.Fatalf("event %d occurred at %s", e.Seq, e.OccurredAt)
		}
		if i > 0 && e.OccurredAt.Before(got[i-1].OccurredAt) {
			t.Fatalf("event %d occurred before event %d", e.Seq, got[i-1].Seq)
		}
	}
	if got[0].TraceID != "" || got[2].TraceID != "trace-1" || string(got[2].Data) != `{"n": 3}` || string(got[1].Data) != `{}` {
		t.Fatalf("trace ids and data: %q %q %s %s", got[0].TraceID, got[2].TraceID, got[2].Data, got[1].Data)
	}
	if got, pos := f.read(bob, true, 0); types(got) != "1:config.published" || pos.Head != 1 {
		t.Fatalf("bob's stream: %s, %+v", types(got), pos)
	}
	// From a place in the stream on.
	if got, _ := f.read(alice, true, 2); types(got) != "3:config.published 4:config.published" {
		t.Fatalf("after 2: %s", types(got))
	}
	if got, pos := f.read(alice, true, 4); len(got) != 0 || pos.Head != 4 {
		t.Fatalf("after the head: %s, %+v", types(got), pos)
	}
	few, pos, err := f.store.Read(ctx, alice, true, 0, 2)
	if err != nil || types(few) != "1:config.published 2:worker.revoked" || pos.Head != 4 {
		t.Fatalf("the first two: %s, %+v, %v", types(few), pos, err)
	}
	for _, bad := range [][2]int64{{-1, 10}, {0, 0}, {0, events.MaxRead + 1}} {
		if _, _, err := f.store.Read(ctx, alice, true, bad[0], int(bad[1])); err == nil {
			t.Fatalf("Read(after %d, limit %d) was accepted", bad[0], bad[1])
		}
	}

	// The envelope of the contract.
	raw, err := got[2].Envelope()
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal(raw, &env); err != nil || strings.ContainsAny(string(raw), "\r\n") {
		t.Fatalf("envelope %s: %v", raw, err)
	}
	want := map[string]any{
		"eventId": tenant.FormatID(got[2].ID), "tenantId": tenant.FormatID(alice.TenantID), "type": "config.published",
		"schemaVersion": float64(1), "aggregateId": "config_scope:" + tenant.FormatID(scopeID), "sequence": float64(3),
		"occurredAt": got[2].OccurredAt.UTC().Format(time.RFC3339Nano), "traceId": "trace-1", "data": map[string]any{"n": float64(3)},
	}
	if fmt.Sprint(env) != fmt.Sprint(want) {
		t.Fatalf("envelope\n got %v\nwant %v", env, want)
	}
}

// AT-023: writers that race leave no gap and no event that shows up late:
// whoever has read up to n has everything up to n.
func TestConcurrentEventsLeaveNoGap(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "Acme")
	const writers, each = 8, 25

	stop := make(chan struct{})
	readerErr := make(chan error, 1)
	go func() {
		var cursor int64
		for {
			got, pos, err := f.store.Read(ctx, org, true, cursor, 50)
			if err != nil {
				readerErr <- err
				return
			}
			for i, e := range got {
				if e.Seq != cursor+int64(i)+1 {
					readerErr <- fmt.Errorf("after %d the reader got %s", cursor, types(got))
					return
				}
			}
			cursor += int64(len(got))
			if len(got) < 50 && cursor != pos.Head {
				readerErr <- fmt.Errorf("the reader stands at %d and the stream at %d with nothing between", cursor, pos.Head)
				return
			}
			select {
			case <-stop:
				if cursor == writers*each {
					readerErr <- nil
					return
				}
			default:
			}
		}
	}()

	var wg sync.WaitGroup
	failed := make(chan error, writers)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < each; n++ {
				if err := f.tryEmit(org, published(tenant.ID{byte(w + 1)}, events.ToMembers(), n)); err != nil {
					failed <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(failed)
	for err := range failed {
		t.Fatalf("a writer failed: %v", err)
	}
	close(stop)
	select {
	case err := <-readerErr:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the reader never reached the head")
	}
	if n := f.ownerCount(`SELECT count(*) FROM events WHERE tenant_id = $1`, org.TenantID); n != writers*each {
		t.Fatalf("%d events are kept, want %d", n, writers*each)
	}
	if n := f.ownerCount(`SELECT count(DISTINCT id) FROM events`); n != writers*each {
		t.Fatalf("%d distinct ids, want %d", n, writers*each)
	}
}

// AT-023, T-16: who is told of an event is decided in the database for what
// belongs to one member, and from the role for the rest.
func TestWhoIsToldOfAnEvent(t *testing.T) {
	f := setup(t)
	alice, bob, carol, dave, eve := f.user("alice"), f.user("bob"), f.user("carol"), f.user("dave"), f.user("eve")
	org := f.org(alice, "Acme")
	bobIn, carolIn, daveIn := f.join(org, bob, "admin"), f.join(org, carol, "member"), f.join(org, dave, "member")
	scopeID := tenant.ID{0x5c}

	f.emit(org, published(scopeID, events.ToMembers(), 1))                                                                                                 // 1
	f.emit(carolIn, published(scopeID, events.ToUser(carol.UserID), 2))                                                                                    // 2
	f.emit(carolIn, events.Event{Type: events.WorkerEnrolled, AggregateID: events.Worker(tenant.ID{7}), Audience: events.ToUserAndManagers(carol.UserID)}) // 3
	f.emit(org, published(scopeID, events.ToMembers(), 4))                                                                                                 // 4

	for _, tt := range []struct {
		who      string
		scope    tenant.Scope
		managers bool
		want     string
	}{
		{"the owner", org, true, "1:config.published 3:worker.enrolled 4:config.published"},
		{"an admin", bobIn, true, "1:config.published 3:worker.enrolled 4:config.published"},
		{"the member it is about", carolIn, false, "1:config.published 2:config.published 3:worker.enrolled 4:config.published"},
		{"another member", daveIn, false, "1:config.published 4:config.published"},
		// Whatever the caller says of the role, what is one member's own
		// stays that member's: the database does not hand it out.
		{"another member, were the role misread", daveIn, true, "1:config.published 3:worker.enrolled 4:config.published"},
		{"someone who is not a member", tenant.Scope{TenantID: org.TenantID, UserID: eve.UserID}, true, ""},
		{"a member, in their own tenant", carol, true, ""},
		{"nobody", tenant.Scope{TenantID: org.TenantID}, true, ""},
	} {
		got, pos := f.read(tt.scope, tt.managers, 0)
		if types(got) != tt.want {
			t.Errorf("%s is told %q, want %q", tt.who, types(got), tt.want)
		}
		wantHead := int64(4)
		if tt.want == "" {
			wantHead = 0 // and not even how many there were
		}
		if pos.Head != wantHead {
			t.Errorf("%s sees the stream at %d, want %d", tt.who, pos.Head, wantHead)
		}
	}

	// The same, asked of the database directly.
	for who, tt := range map[string]struct {
		scope tenant.Scope
		rows  int
	}{
		"the owner":                   {org, 3},
		"the member it is about":      {carolIn, 4},
		"another member":              {daveIn, 3},
		"someone who is not a member": {tenant.Scope{TenantID: org.TenantID, UserID: eve.UserID}, 0},
		"a member of another tenant":  {eve, 0},
	} {
		if n := f.count(tt.scope, `SELECT count(*) FROM events`); n != tt.rows {
			t.Errorf("%s reads %d rows of events, want %d", who, n, tt.rows)
		}
		streams := 1
		if tt.rows == 0 {
			streams = 0
		}
		if n := f.count(tt.scope, `SELECT count(*) FROM event_streams`); n != streams {
			t.Errorf("%s reads %d rows of event_streams, want %d", who, n, streams)
		}
	}
	// Without any scope nothing is read.
	var n int
	if err := f.db.App.QueryRow(ctx, `SELECT count(*) FROM events`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("without a scope: %d rows, %v", n, err)
	}

	// Someone who left is told nothing more, and nothing of before.
	if err := tenant.RemoveMember(ctx, f.db.App, org, authz.RolePolicy{}, dave.UserID); err != nil {
		t.Fatal(err)
	}
	if got, pos := f.read(daveIn, false, 0); len(got) != 0 || pos.Head != 0 {
		t.Fatalf("after leaving: %s, %+v", types(got), pos)
	}
}

// T-16: the application adds events and nothing else, and only for the
// tenant it acts in.
func TestTheDatabaseGuardsEvents(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "Acme")
	f.emit(org, published(tenant.ID{1}, events.ToMembers(), 1))
	const insert = `INSERT INTO events (tenant_id, type, aggregate_id, audience, audience_user_id, data) VALUES ($1, $2, $3, $4, $5, $6::jsonb)`
	aggregate := events.Worker(tenant.ID{7})

	// What the application may not write at all.
	for what, stmt := range map[string]string{
		"choosing the number":   `INSERT INTO events (tenant_id, seq, type, aggregate_id, audience) VALUES ($1, 99, 'config.published', 'worker:` + tenant.FormatID(tenant.ID{7}) + `', 'members')`,
		"choosing the id":       `INSERT INTO events (tenant_id, id, type, aggregate_id, audience) VALUES ($1, uuidv7(), 'config.published', 'worker:` + tenant.FormatID(tenant.ID{7}) + `', 'members')`,
		"choosing the time":     `INSERT INTO events (tenant_id, occurred_at, type, aggregate_id, audience) VALUES ($1, now(), 'config.published', 'worker:` + tenant.FormatID(tenant.ID{7}) + `', 'members')`,
		"changing an event":     `UPDATE events SET type = 'worker.revoked' WHERE tenant_id = $1`,
		"changing its audience": `UPDATE events SET audience = 'members', audience_user_id = NULL WHERE tenant_id = $1`,
		"removing an event":     `DELETE FROM events WHERE tenant_id = $1`,
		"starting a stream":     `INSERT INTO event_streams (tenant_id) VALUES ($1)`,
		"moving the head back":  `UPDATE event_streams SET last_seq = 0 WHERE tenant_id = $1`,
		"moving the floor":      `UPDATE event_streams SET floor_seq = 1 WHERE tenant_id = $1`,
		"removing a stream":     `DELETE FROM event_streams WHERE tenant_id = $1`,
	} {
		wantSQL(t, what, f.exec(org, stmt, org.TenantID), insufficientPrivilege)
	}
	if err := f.exec(org, `TRUNCATE events`); err == nil {
		t.Fatal("the application truncated events")
	}

	// Whose tenant an event may be written for.
	stranger := tenant.Scope{TenantID: org.TenantID, UserID: bob.UserID}
	for what, tt := range map[string]struct {
		scope  tenant.Scope
		tenant tenant.ID
	}{
		"for another tenant":          {bob, org.TenantID},
		"by someone not a member":     {stranger, org.TenantID},
		"for a tenant not acted in":   {org, bob.TenantID},
		"without a user":              {tenant.Scope{TenantID: org.TenantID}, org.TenantID},
		"without a tenant":            {tenant.Scope{UserID: alice.UserID}, org.TenantID},
		"as a Worker with no Worker":  {tenant.Scope{}, org.TenantID},
		"as a Worker, for a stranger": {tenant.Scope{}, bob.TenantID},
	} {
		wantSQL(t, what, f.exec(tt.scope, insert, tt.tenant, events.WorkerConnected, aggregate, "user_and_managers", alice.UserID, `{}`), insufficientPrivilege)
	}
	// And with a fingerprint that is no certificate's.
	err := pgx.BeginFunc(ctx, f.db.App, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_hash', $1, true)`, strings.Repeat("ab", 32)); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, insert, org.TenantID, events.WorkerConnected, aggregate, "user_and_managers", alice.UserID, `{}`)
		return err
	})
	wantSQL(t, "with a fingerprint that is no certificate's", err, insufficientPrivilege)

	// What an event must look like.
	for what, row := range map[string][5]any{
		"a type that is no type":           {"Config Published", aggregate, "members", nil, `{}`},
		"a type too long":                  {"config." + strings.Repeat("a", 60), aggregate, "members", nil, `{}`},
		"an aggregate that names nothing":  {events.ConfigPublished, "worker", "members", nil, `{}`},
		"an aggregate with a path":         {events.ConfigPublished, "file:/etc/passwd", "members", nil, `{}`},
		"an audience that is none":         {events.ConfigPublished, aggregate, "everyone", nil, `{}`},
		"members, and one of them":         {events.ConfigPublished, aggregate, "members", alice.UserID, `{}`},
		"one member, unnamed":              {events.ConfigPublished, aggregate, "user", nil, `{}`},
		"one member and managers, unnamed": {events.ConfigPublished, aggregate, "user_and_managers", nil, `{}`},
		"data that is a list":              {events.ConfigPublished, aggregate, "members", nil, `[]`},
		"data that is a text":              {events.ConfigPublished, aggregate, "members", nil, `"x"`},
		"data too large":                   {events.ConfigPublished, aggregate, "members", nil, `{"x":"` + strings.Repeat("y", 2*events.MaxDataBytes) + `"}`},
	} {
		wantSQL(t, what, f.exec(org, insert, org.TenantID, row[0], row[1], row[2], row[3], row[4]), checkViolation)
	}
	// An event is addressed to someone who exists.
	wantSQL(t, "an audience of nobody", f.exec(org, insert, org.TenantID, events.ConfigPublished, aggregate, "user", tenant.ID{0xff}, `{}`), foreignKeyViolation)

	// The same rules where the code can say more.
	for what, e := range map[string]events.Event{
		"an unknown type":          {Type: "config.deleted", AggregateID: aggregate, Audience: events.ToMembers()},
		"no audience":              {Type: events.ConfigPublished, AggregateID: aggregate},
		"one member, unnamed":      {Type: events.ConfigPublished, AggregateID: aggregate, Audience: events.ToUser(tenant.ID{})},
		"data that cannot be told": {Type: events.ConfigPublished, AggregateID: aggregate, Audience: events.ToMembers(), Data: map[string]any{"x": func() {}}},
		"data too large":           {Type: events.ConfigPublished, AggregateID: aggregate, Audience: events.ToMembers(), Data: map[string]any{"x": strings.Repeat("y", events.MaxDataBytes)}},
	} {
		err := f.tryEmit(org, e)
		var pgErr *pgconn.PgError
		if err == nil || errors.As(err, &pgErr) {
			t.Errorf("Emit with %s: %v, want it refused before the database", what, err)
		}
	}

	// What the code lets through, the database does too, however the data
	// is spelled there: jsonb as text is longer than the compact form the
	// code measures.
	wide := map[string]any{}
	for i := 0; len(wide) < 220; i++ {
		wide[fmt.Sprintf("k%03d", i)] = 1
	}
	if raw, _ := json.Marshal(wide); len(raw) > events.MaxDataBytes || len(raw) < events.MaxDataBytes-100 {
		t.Fatalf("the widest data is %d bytes", len(raw))
	}
	widest := events.Event{Type: events.ConfigPublished, AggregateID: aggregate, Audience: events.ToUser(bob.UserID), Data: wide}
	if err := f.tryEmit(bob, widest); err != nil {
		t.Fatalf("data of many small parts, within the bound of the code: %v", err)
	}

	// Nothing of all that was written, and the stream did not move.
	if n := f.ownerCount(`SELECT count(*) FROM events WHERE tenant_id = $1`, org.TenantID); n != 1 {
		t.Fatalf("%d events after the refused writes, want 1", n)
	}
	if pos, err := f.store.Position(ctx, org); err != nil || !stands(pos, 1, 0) {
		t.Fatalf("the stream after the refused writes: %+v, %v", pos, err)
	}

	// The function that numbers events runs as its owner with a fixed
	// search path, and nobody calls it by hand.
	var definer bool
	var config []string
	if err := f.db.Owner.QueryRow(ctx, `SELECT prosecdef, proconfig FROM pg_proc WHERE proname = 'events_assign'`).Scan(&definer, &config); err != nil {
		t.Fatal(err)
	}
	if !definer || len(config) != 1 || config[0] != "search_path=pg_catalog" {
		t.Fatalf("events_assign: security definer %v, config %v", definer, config)
	}
	if err := f.exec(org, `SELECT events_assign()`); err == nil {
		t.Fatal("the application called events_assign()")
	}
	// (PostgreSQL refuses a call of a trigger function by hand whoever
	// asks, so the privilege is read as well.)
	for _, role := range []string{"aeos_app", "public"} {
		var may bool
		if err := f.db.Owner.QueryRow(ctx, `SELECT has_function_privilege($1, 'events_assign()', 'EXECUTE')`, role).Scan(&may); err != nil || may {
			t.Fatalf("%s may execute events_assign(): %v, %v", role, may, err)
		}
	}

	// Row security holds for the owner of the tables too (T-15): one that
	// connects without a scope sees no event and no stream, and cannot
	// write one.
	for _, table := range []string{"events", "event_streams"} {
		var n int
		if err := f.db.Owner.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("the owner without a scope sees %d rows of %s: %v", n, table, err)
		}
		var forced bool
		if err := f.db.Owner.QueryRow(ctx, `SELECT relforcerowsecurity FROM pg_class WHERE oid = $1::regclass`, "public."+table).Scan(&forced); err != nil || !forced {
			t.Fatalf("%s: row security is forced = %v: %v", table, forced, err)
		}
	}
	_, err = f.db.Owner.Exec(ctx, `UPDATE event_streams SET last_seq = 100`)
	if n := f.ownerCount(`SELECT count(*) FROM event_streams WHERE last_seq <> 1`); err != nil || n != 0 {
		t.Fatalf("the owner without a scope moved %d streams: %v", n, err)
	}
	// What lets the function write is a setting of the owner's policies
	// alone. The application gains nothing by setting it: it still reads
	// its own scope only, and still cannot number, change or remove.
	mallory := f.user("mallory")
	var seen int
	err = tenant.InScope(ctx, f.db.App, mallory, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', 'on', true)`); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM events) + (SELECT count(*) FROM event_streams)`).Scan(&seen)
	})
	if err != nil || seen != 0 {
		t.Fatalf("a stranger with the setting sees %d rows: %v", seen, err)
	}
	for what, stmt := range map[string]string{
		"remove events":   `DELETE FROM events`,
		"change an event": `UPDATE events SET type = 'config.applied'`,
		"move a stream":   `UPDATE event_streams SET last_seq = 100`,
	} {
		refused := tenant.InScope(ctx, f.db.App, org, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', 'on', true)`); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, stmt)
			return err
		})
		wantSQL(t, "with the setting, to "+what, refused, insufficientPrivilege)
	}
	// Nor may it write, with the setting, an event it may not write
	// without: the one thing it has the privilege to try.
	refused := tenant.InScope(ctx, f.db.App, mallory, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', 'on', true)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, insert, org.TenantID, events.ConfigPublished, aggregate, "members", nil, `{}`)
		return err
	})
	wantSQL(t, "with the setting, to write an event of another tenant", refused, insufficientPrivilege)
	// The setting does not outlive the function inside a transaction.
	var left string
	err = tenant.InScope(ctx, f.db.App, org, func(tx pgx.Tx) error {
		if err := events.Emit(ctx, tx, org.TenantID, events.Event{Type: events.ConfigPublished, AggregateID: aggregate, Audience: events.ToMembers()}); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT current_setting('app.events_assign', true)`).Scan(&left)
	})
	if err != nil || left != "off" {
		t.Fatalf("after an event the setting is %q: %v", left, err)
	}
}

// The numbers of events are of one run, and the run has a name: a reader
// that names a place of a run that is over is not answered from the next
// one. The name is one for every tenant, also one that had no event yet;
// it stays while the streams count on, and changes when the owner renames
// the run (docs/runbooks/RECOVERY.md).
func TestTheRunOfNumbersHasAName(t *testing.T) {
	f := setup(t)
	alice, bob, carol := f.user("alice"), f.user("bob"), f.user("carol")
	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 1))
	f.emit(bob, published(tenant.ID{1}, events.ToMembers(), 1))
	first, err := f.store.Position(ctx, alice)
	if err != nil || !stands(first, 1, 0) {
		t.Fatalf("after the first event: %+v, %v", first, err)
	}
	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 2))
	_, read := f.read(alice, true, 0)
	if pos, _ := f.store.Position(ctx, alice); pos.Epoch != first.Epoch || read != pos || !stands(pos, 2, 0) {
		t.Fatalf("after the second event: Position %+v, Read %+v, first %+v", pos, read, first)
	}
	// One name for every tenant, with events or without.
	if other, _ := f.store.Position(ctx, bob); other.Epoch != first.Epoch || !stands(other, 1, 0) {
		t.Fatalf("another tenant: %+v, alice's %+v", other, first)
	}
	if none, _ := f.store.Position(ctx, carol); none.Epoch != first.Epoch || !stands(none, 0, 0) {
		t.Fatalf("a tenant without events: %+v, alice's %+v", none, first)
	}

	// The owner does not rename the run by accident: without the setting
	// the statement changes nothing.
	if _, err := f.db.Owner.Exec(ctx, `UPDATE event_epoch SET id = gen_random_uuid()`); err != nil {
		t.Fatalf("the statement without the setting: %v", err)
	}
	if pos, _ := f.store.Position(ctx, alice); pos != read {
		t.Fatalf("the run was renamed without the setting: %+v, before %+v", pos, read)
	}
	// What the runbook says to run after a restore, as the owner.
	if err := eventstest.RenewEpoch(ctx, f.db.Owner); err != nil {
		t.Fatalf("rename the run: %v", err)
	}
	renewed, _ := f.store.Position(ctx, alice)
	if renewed.Epoch == first.Epoch || !stands(renewed, 2, 0) {
		t.Fatalf("the renamed run: %+v, before %+v", renewed, first)
	}
	// Also for the tenant that had no event: its start is another place.
	if none, _ := f.store.Position(ctx, carol); none.Epoch != renewed.Epoch || !stands(none, 0, 0) {
		t.Fatalf("a tenant without events after the renaming: %+v, alice's %+v", none, renewed)
	}
	// The numbers count on from where they stood.
	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 3))
	if pos, _ := f.store.Position(ctx, alice); pos.Epoch != renewed.Epoch || !stands(pos, 3, 0) {
		t.Fatalf("after an event in the renamed run: %+v", pos)
	}

	// The run has one name: a second row is refused.
	err = eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO event_epoch (single) VALUES (true)`)
		return err
	})
	wantSQL(t, "a second name", err, "23505")
	err = eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO event_epoch (single) VALUES (false)`)
		return err
	})
	wantSQL(t, "a row that is not the one", err, "23514")
	// The application reads the name and cannot change it, with the
	// setting or without.
	for _, setting := range []string{"off", "on"} {
		refused := tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', $1, true)`, setting); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `UPDATE event_epoch SET id = gen_random_uuid()`)
			return err
		})
		wantSQL(t, "renaming the run as the application, setting "+setting, refused, insufficientPrivilege)
		// Nor can it take the name away or add one: without the row no
		// stream could say where it stands.
		for what, statement := range map[string]string{
			"removing the name": `DELETE FROM event_epoch`,
			"adding a name":     `INSERT INTO event_epoch (single) VALUES (true)`,
		} {
			refused := tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
				if _, err := tx.Exec(ctx, `SELECT set_config('app.events_assign', $1, true)`, setting); err != nil {
					return err
				}
				_, err := tx.Exec(ctx, statement)
				return err
			})
			wantSQL(t, what+" as the application, setting "+setting, refused, insufficientPrivilege)
		}
	}
}

// A database whose run has no name tells no place.
func TestWithoutANameNoPlaceIsTold(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 1))
	err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `DELETE FROM event_epoch`)
		return err
	})
	if err != nil {
		t.Fatalf("remove the name: %v", err)
	}
	if pos, err := f.store.Position(ctx, alice); err == nil {
		t.Fatalf("Position without a name: %+v", pos)
	}
	if got, pos, err := f.store.Read(ctx, alice, true, 0, 10); err == nil {
		t.Fatalf("Read without a name: %v, %+v", got, pos)
	}
}

// AT-023: the newest 1000 events of a tenant are kept. A reader that was
// away for longer is told so by the floor of the stream.
func TestOnlyTheNewestEventsAreKept(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	const kept, extra = 1000, 7
	f.emit(bob, published(tenant.ID{1}, events.ToMembers(), 0))

	emitMany := func(n int) {
		t.Helper()
		err := tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
			for i := 0; i < n; i++ {
				if err := events.Emit(ctx, tx, alice.TenantID, published(tenant.ID{1}, events.ToMembers(), i)); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	emitMany(kept)
	if pos, _ := f.store.Position(ctx, alice); !stands(pos, kept, 0) {
		t.Fatalf("with %d events: %+v", kept, pos)
	}
	if n := f.ownerCount(`SELECT count(*) FROM events WHERE tenant_id = $1`, alice.TenantID); n != kept {
		t.Fatalf("%d events are kept, want %d", n, kept)
	}
	emitMany(extra)
	pos, err := f.store.Position(ctx, alice)
	if err != nil || !stands(pos, kept+extra, extra) {
		t.Fatalf("with %d events: %+v, %v", kept+extra, pos, err)
	}
	var lowest, highest, n int64
	if err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT min(seq), max(seq), count(*) FROM events WHERE tenant_id = $1`, alice.TenantID).Scan(&lowest, &highest, &n)
	}); err != nil {
		t.Fatal(err)
	}
	if lowest != extra+1 || highest != kept+extra || n != kept {
		t.Fatalf("kept %d events from %d to %d", n, lowest, highest)
	}
	// A reader that stands at the floor misses nothing; one below it is
	// told where the floor is and must not trust what it gets.
	got, pos := f.read(alice, true, extra)
	if len(got) != events.MaxRead || got[0].Seq != extra+1 || pos.Floor != extra {
		t.Fatalf("from the floor: %d events from %d, %+v", len(got), got[0].Seq, pos)
	}
	if _, pos := f.read(alice, true, extra-1); pos.Floor != extra {
		t.Fatalf("from below the floor: %+v", pos)
	}
	// Another tenant's events are not counted and not removed.
	if n := f.ownerCount(`SELECT count(*) FROM events WHERE tenant_id = $1`, bob.TenantID); n != 1 {
		t.Fatalf("bob has %d events, want 1", n)
	}
	if pos, _ := f.store.Position(ctx, bob); !stands(pos, 1, 0) {
		t.Fatalf("bob's stream: %+v", pos)
	}
}

func woken(ch <-chan struct{}, within time.Duration) bool {
	select {
	case _, open := <-ch:
		return open
	case <-time.After(within):
		return false
	}
}

// AT-023: a reader waits for the database to say its tenant has something
// new, and for nothing else.
func TestTheHubHearsWhatCommits(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	hub := events.NewHub()
	listenCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- hub.Listen(listenCtx, events.FromPool(f.db.App), nil) }()

	listening := func() bool {
		// Asked as the application: a role reads the queries of its own
		// connections and of nobody else's.
		var n int
		if err := f.db.App.QueryRow(ctx,
			`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND query = 'LISTEN aeos_events'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	waitFor := func(what string, cond func() bool) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for !cond() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	waitFor("the listener", listening)

	forAlice, cancelAlice := hub.Subscribe(alice.TenantID)
	forBob, cancelBob := hub.Subscribe(bob.TenantID)
	defer cancelBob()
	if hub.Readers() != 2 {
		t.Fatalf("%d readers, want 2", hub.Readers())
	}

	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 1))
	if !woken(forAlice, 5*time.Second) {
		t.Fatal("alice's reader was not told")
	}
	if woken(forBob, 200*time.Millisecond) {
		t.Fatal("bob's reader was told of alice's event")
	}
	// Several events before the reader looks are one notice.
	for n := 0; n < 3; n++ {
		f.emit(alice, published(tenant.ID{1}, events.ToMembers(), n))
	}
	if !woken(forAlice, 5*time.Second) {
		t.Fatal("alice's reader was not told again")
	}
	time.Sleep(200 * time.Millisecond)
	select {
	case <-forAlice:
	default:
	}
	if woken(forAlice, 200*time.Millisecond) {
		t.Fatal("a notice was left over")
	}
	// A change that did not happen is not told.
	boom := errors.New("the change failed")
	_ = tenant.InScope(ctx, f.db.App, alice, func(tx pgx.Tx) error {
		if err := events.Emit(ctx, tx, alice.TenantID, published(tenant.ID{1}, events.ToMembers(), 9)); err != nil {
			t.Error(err)
		}
		return boom
	})
	if woken(forAlice, 300*time.Millisecond) {
		t.Fatal("a rolled back event was told")
	}

	// The listener loses its connection: it connects again and tells
	// every reader to look, because it cannot know what it missed.
	var killed int
	if err := f.db.App.QueryRow(ctx,
		`SELECT count(*) FROM (SELECT pg_terminate_backend(pid) FROM pg_stat_activity
		 WHERE datname = current_database() AND query = 'LISTEN aeos_events') t`).Scan(&killed); err != nil || killed != 1 {
		t.Fatalf("ended %d listeners: %v", killed, err)
	}
	if !woken(forAlice, 10*time.Second) || !woken(forBob, 10*time.Second) {
		t.Fatal("the readers were not told to look after the listener came back")
	}
	waitFor("the listener to come back", listening)
	f.emit(bob, published(tenant.ID{1}, events.ToMembers(), 1))
	if !woken(forBob, 5*time.Second) {
		t.Fatal("bob's reader was not told after the listener came back")
	}

	// A reader that left is not told and holds nothing.
	cancelAlice()
	cancelAlice() // twice is once
	if hub.Readers() != 1 {
		t.Fatalf("%d readers after one left, want 1", hub.Readers())
	}
	f.emit(alice, published(tenant.ID{1}, events.ToMembers(), 1))
	if woken(forAlice, 300*time.Millisecond) {
		t.Fatal("a reader that left was told")
	}

	// Closing the hub ends the readers; stopping the listener ends it.
	hub.Close()
	hub.Close()
	if _, open := <-forBob; open {
		t.Fatal("closing the hub left a reader waiting")
	}
	late, cancelLate := hub.Subscribe(alice.TenantID)
	defer cancelLate()
	if _, open := <-late; open || hub.Readers() != 0 {
		t.Fatal("a reader that came after the hub closed waits")
	}
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Listen ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Listen did not end")
	}
	waitFor("the listener's connection to close", func() bool { return !listening() })
}
