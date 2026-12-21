//go:build integration

package enrollment

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/events/eventstest"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// told returns the events of the tenant of s that s is told of, as
// "<number>:<type>:<worker>".
func (f *fixture) told(s tenant.Scope, managers bool) string {
	f.t.Helper()
	got, _, err := events.NewStore(f.db.App).Read(ctx, s, managers, 0, events.MaxRead)
	if err != nil {
		f.t.Fatalf("read events: %v", err)
	}
	out := make([]string, len(got))
	for i, e := range got {
		envelope, err := e.Envelope()
		if err != nil {
			f.t.Fatal(err)
		}
		eventstest.Valid(f.t, envelope)
		want := fmt.Sprintf(`{"workerId": %q}`, strings.TrimPrefix(e.AggregateID, "worker:"))
		if !strings.HasPrefix(e.AggregateID, "worker:") || string(e.Data) != want {
			f.t.Fatalf("event %d: aggregate %q, data %s", e.Seq, e.AggregateID, e.Data)
		}
		out[i] = fmt.Sprintf("%d:%s:%s", e.Seq, e.Type, strings.TrimPrefix(e.AggregateID, "worker:"))
	}
	return strings.Join(out, " ")
}

func (f *fixture) eventRows() int {
	f.t.Helper()
	var n int
	if err := eventstest.AllRows(ctx, f.db.Owner, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM events`).Scan(&n)
	}); err != nil {
		f.t.Fatal(err)
	}
	return n
}

// AT-023: what happens to a Worker is told, once, to its owner and to the
// members who manage the tenant's Workers: the people who see it listed.
func TestWorkerEventsAreTold(t *testing.T) {
	f := setup(t)
	alice, bob, carol, dave := f.user("alice"), f.user("bob"), f.user("carol"), f.user("dave")
	org := f.org(alice, "Acme")
	bobIn, carolIn, daveIn := f.join(org, bob, "admin"), f.join(org, carol, "member"), f.join(org, dave, "member")

	laptop := f.enroll(carolIn, "laptop")
	id := tenant.FormatID(laptop.ID)
	want := "1:worker.enrolled:" + id
	check := func(what string) {
		t.Helper()
		for who, tt := range map[string]struct {
			scope    tenant.Scope
			managers bool
			want     string
		}{
			"the owner of the tenant": {org, true, want},
			"an admin":                {bobIn, true, want},
			"the Worker's owner":      {carolIn, false, want},
			"another member":          {daveIn, false, ""},
			"the Worker's owner, in their own tenant": {carol, true, ""},
		} {
			if got := f.told(tt.scope, tt.managers); got != tt.want {
				t.Fatalf("%s: %s is told %q, want %q", what, who, got, tt.want)
			}
		}
	}
	check("enrolled")

	// A code that enrolls nothing tells nothing.
	if _, err := f.svc.Enroll(ctx, "abcd-efgh-ijkl-mnop-qrst-uvwx-yz23-4567", signingRequest(t, newKey(t), nil)); err == nil {
		t.Fatal("a code that was never issued enrolled a Worker")
	}
	check("after a refused enrollment")

	peer := f.peer(laptop)
	f.open(peer)
	want += " 2:worker.connected:" + id
	check("connected")
	// Reporting in is not news.
	if err := f.svc.Heartbeat(ctx, peer, 1); err != nil {
		t.Fatal(err)
	}
	check("after a heartbeat")
	// A second stream replaces the first: connected again. The first one
	// closing afterwards changes nothing and tells nothing.
	f.open(peer)
	want += " 3:worker.connected:" + id
	if err := f.svc.CloseSession(ctx, peer, 1); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Heartbeat(ctx, peer, 1); err != ErrSessionReplaced {
		t.Fatalf("a heartbeat of the replaced stream: %v", err)
	}
	check("replaced")
	if err := f.svc.CloseSession(ctx, peer, 2); err != nil {
		t.Fatal(err)
	}
	want += " 4:worker.disconnected:" + id
	check("disconnected")
	// Closed twice is closed once.
	if err := f.svc.CloseSession(ctx, peer, 2); err != nil {
		t.Fatal(err)
	}
	check("closed again")

	f.open(peer)
	want += " 5:worker.connected:" + id
	// Revoked by a manager: told to the owner too. Revoked again: not news.
	f.revoke(bobIn, laptop.ID)
	want += " 6:worker.revoked:" + id
	check("revoked")
	if w, _, err := f.svc.Revoke(ctx, org, revocation(laptop.ID), laptop.ID); err != nil || w.Status != StatusRevoked {
		t.Fatalf("revoking a revoked Worker: %+v, %v", w, err)
	}
	check("revoked again")
	// A revoked Worker's stream writes nothing more, and its end is not
	// told: revoked is the last word.
	if _, err := f.svc.OpenSession(ctx, peer, testHello); err == nil {
		t.Fatal("a revoked Worker opened a stream")
	}
	if err := f.svc.CloseSession(ctx, peer, 3); err != nil {
		t.Fatal(err)
	}
	check("after the revoked Worker's stream ended")
	if n := f.eventRows(); n != 6 {
		t.Fatalf("%d events, want 6", n)
	}

	// A Worker of a personal tenant: its owner is told.
	own := f.enroll(alice, "desktop")
	f.open(f.peer(own))
	if got, want := f.told(alice, true), "1:worker.enrolled:"+tenant.FormatID(own.ID)+" 2:worker.connected:"+tenant.FormatID(own.ID); got != want {
		t.Fatalf("alice's own tenant: %q, want %q", got, want)
	}
}

// T-16: a Worker's certificate writes that this Worker connected or
// disconnected, to its owner and the managers, and nothing else. It reads
// no event.
func TestACertificateWritesOnlyItsWorkersConnection(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "Acme")
	bobIn := f.join(org, bob, "member")
	laptop, other, elsewhere := f.enroll(bobIn, "laptop"), f.enroll(org, "alice's"), f.enroll(bob, "home")
	peer := f.peer(laptop)
	before := f.eventRows()

	const insert = `INSERT INTO events (tenant_id, type, aggregate_id, audience, audience_user_id, data, trace_id)
	                VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7)`
	write := func(tenantID tenant.ID, kind string, worker tenant.ID, audience string, user any, data, trace string) error {
		return f.presenting(peer.Fingerprint[:], func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, insert, tenantID, kind, events.Worker(worker), audience, user, data, trace)
			return err
		})
	}
	// The data of such an event is the Worker's id and nothing else.
	try := func(tenantID tenant.ID, kind string, worker tenant.ID, audience string, user any) error {
		return write(tenantID, kind, worker, audience, user, fmt.Sprintf(`{"workerId":%q}`, tenant.FormatID(worker)), "")
	}
	own := fmt.Sprintf(`{"workerId":%q}`, tenant.FormatID(laptop.ID))
	for what, err := range map[string]error{
		"no data":           write(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID, `{}`, ""),
		"the id of another": write(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID, fmt.Sprintf(`{"workerId":%q}`, tenant.FormatID(other.ID)), ""),
		"more than its id":  write(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID, own[:len(own)-1]+`,"note":"a word of its own"}`, ""),
		"a trace id":        write(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID, own, "a-word-of-its-own"),
		// Its own id as data does not make another Worker its own.
		"another Worker as what it is about": write(org.TenantID, events.WorkerConnected, other.ID, "user_and_managers", bob.UserID, own, ""),
	} {
		wantSQL(t, "a certificate writing its connection with "+what, err, "42501", "")
	}
	for what, err := range map[string]error{
		"that it was revoked":              try(org.TenantID, events.WorkerRevoked, laptop.ID, "user_and_managers", bob.UserID),
		"that it was enrolled":             try(org.TenantID, events.WorkerEnrolled, laptop.ID, "user_and_managers", bob.UserID),
		"that a revision was published":    try(org.TenantID, events.ConfigPublished, laptop.ID, "user_and_managers", bob.UserID),
		"another Worker of the tenant":     try(org.TenantID, events.WorkerConnected, other.ID, "user_and_managers", alice.UserID),
		"another Worker, to its own owner": try(org.TenantID, events.WorkerConnected, other.ID, "user_and_managers", bob.UserID),
		"a Worker of another tenant":       try(bob.TenantID, events.WorkerConnected, elsewhere.ID, "user_and_managers", bob.UserID),
		"itself, in another tenant":        try(bob.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID),
		"to every member":                  try(org.TenantID, events.WorkerConnected, laptop.ID, "members", nil),
		"to its owner alone":               try(org.TenantID, events.WorkerConnected, laptop.ID, "user", bob.UserID),
		"to someone who is not its owner":  try(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", alice.UserID),
	} {
		wantSQL(t, "a certificate writing "+what, err, "42501", "")
	}
	if n := f.eventRows(); n != before {
		t.Fatalf("%d events after the refused writes, want %d", n, before)
	}
	// What it may write, written by hand, is what OpenSession writes.
	if err := try(org.TenantID, events.WorkerConnected, laptop.ID, "user_and_managers", bob.UserID); err != nil {
		t.Fatalf("the Worker's own connection: %v", err)
	}
	if err := try(org.TenantID, events.WorkerDisconnected, laptop.ID, "user_and_managers", bob.UserID); err != nil {
		t.Fatalf("the Worker's own disconnection: %v", err)
	}

	// It reads no event and no stream.
	var rows, streams int
	if err := f.presenting(peer.Fingerprint[:], func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM events`).Scan(&rows); err != nil {
			return err
		}
		return tx.QueryRow(ctx, `SELECT count(*) FROM event_streams`).Scan(&streams)
	}); err != nil || rows != 0 || streams != 0 {
		t.Fatalf("a certificate reads %d events and %d streams: %v", rows, streams, err)
	}

	// A revoked certificate writes nothing.
	f.revoke(org, laptop.ID)
	wantSQL(t, "a revoked certificate", try(org.TenantID, events.WorkerDisconnected, laptop.ID, "user_and_managers", bob.UserID), "42501", "")
	// And a fingerprint that is no certificate's neither.
	err := f.presenting(make([]byte, 32), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insert, org.TenantID, events.WorkerConnected, events.Worker(laptop.ID), "user_and_managers", bob.UserID, own, "")
		return err
	})
	wantSQL(t, "a fingerprint of no certificate", err, "42501", "")
}

// A Worker whose certificate is revoked while it opens a session is not
// told as connected after it was told as revoked. The statements that open
// the session see the certificate as it was when they started; the
// revocation that commits meanwhile holds the tenant's stream of events,
// and the session waits for it where it tells of itself.
func TestASessionIsNotOpenedAcrossARevocation(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	org := f.org(alice, "Acme")
	laptop := f.enroll(org, "laptop")
	peer := f.peer(laptop)

	// What Service.Revoke writes, by hand, so that it can be held before
	// it commits.
	held, commit, revoked := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	// The revocation is let go however the test ends: a transaction left
	// waiting would keep its connection, and the pool from closing.
	var let sync.Once
	release := func() { let.Do(func() { close(commit) }) }
	t.Cleanup(release)
	go func() {
		first := true
		revoked <- tenant.InScope(ctx, f.db.App, org, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx,
				`UPDATE workers SET status = 'revoked', revoked_at = now(), revoked_by = $3 WHERE tenant_id = $1 AND id = $2`,
				org.TenantID, laptop.ID, org.UserID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`UPDATE worker_certificates SET revoked_at = now() WHERE tenant_id = $1 AND worker_id = $2`,
				org.TenantID, laptop.ID); err != nil {
				return err
			}
			if err := emit(ctx, tx, org.TenantID, events.WorkerRevoked, laptop.ID, org.UserID); err != nil {
				return err
			}
			if first {
				first = false
				close(held)
			}
			<-commit
			return nil
		})
	}()
	select {
	case <-held:
	case err := <-revoked:
		t.Fatalf("the revocation ended early: %v", err)
	}

	opened := make(chan error, 1)
	go func() {
		_, err := f.svc.OpenSession(ctx, peer, testHello)
		opened <- err
	}()
	// The session has written its row and waits to tell of it.
	eventstest.Waiting(t, f.db.Owner, 1)
	release()
	if err := <-revoked; err != nil {
		t.Fatalf("the revocation: %v", err)
	}
	if err := <-opened; !errors.Is(err, ErrCertificateRejected) || RejectionReason(err) != "revoked while the session was being opened" {
		t.Fatalf("a session opened across a revocation: %v, want ErrCertificateRejected with its reason", err)
	}

	id := tenant.FormatID(laptop.ID)
	if got, want := f.told(org, true), "1:worker.enrolled:"+id+" 2:worker.revoked:"+id; got != want {
		t.Fatalf("told\n got %s\nwant %s", got, want)
	}
	if n := f.count(org, `SELECT count(*) FROM worker_sessions WHERE tenant_id = $1 AND worker_id = $2`, org.TenantID, laptop.ID); n != 0 {
		t.Fatalf("%d sessions of the revoked Worker were opened", n)
	}

	// The other order needs no care: a session that told of itself first
	// is followed by the revocation.
	desktop := f.enroll(org, "desktop")
	f.open(f.peer(desktop))
	f.revoke(org, desktop.ID)
	other := tenant.FormatID(desktop.ID)
	if got, want := f.told(org, true), "1:worker.enrolled:"+id+" 2:worker.revoked:"+id+
		" 3:worker.enrolled:"+other+" 4:worker.connected:"+other+" 5:worker.revoked:"+other; got != want {
		t.Fatalf("told\n got %s\nwant %s", got, want)
	}
}
