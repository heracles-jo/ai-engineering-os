//go:build integration

package enrollment

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

var testHello = Hello{
	ProtocolVersion: workerproto.Version, WorkerVersion: "1.2.3", OSArch: "linux/amd64",
	CapabilityIDs: []string{workerproto.CapabilityKeyWeak},
}

func (f *fixture) peer(e enrolled) Peer {
	f.t.Helper()
	peer, err := f.svc.VerifyPeer(ctx, e.cert)
	if err != nil {
		f.t.Fatalf("VerifyPeer: %v", err)
	}
	return peer
}

// worker reads a Worker as a member of its tenant sees it.
func (f *fixture) worker(s tenant.Scope, id tenant.ID) Worker {
	f.t.Helper()
	workers, _, err := f.svc.List(ctx, s, tenant.ID{}, tenant.MaxPageSize)
	if err != nil {
		f.t.Fatalf("List: %v", err)
	}
	for _, w := range workers {
		if w.ID == id {
			return w
		}
	}
	f.t.Fatalf("worker %s is not listed", tenant.FormatID(id))
	return Worker{}
}

func (f *fixture) open(peer Peer) int64 {
	f.t.Helper()
	epoch, err := f.svc.OpenSession(ctx, peer, testHello)
	if err != nil {
		f.t.Fatalf("OpenSession: %v", err)
	}
	return epoch
}

// lastHeartbeat makes the Worker's last heartbeat look age old.
func (f *fixture) lastHeartbeat(id tenant.ID, age time.Duration) {
	f.t.Helper()
	f.asOwner([]string{"worker_sessions"}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE worker_sessions SET connected_at = now() - interval '1 hour', last_heartbeat_at = now() - make_interval(secs => $2)
			 WHERE worker_id = $1`, id, age.Seconds())
		if err == nil && tag.RowsAffected() != 1 {
			return fmt.Errorf("%d sessions were aged", tag.RowsAffected())
		}
		return err
	})
}

// presenting runs fn as the application with nothing but a certificate
// fingerprint, as the gateway does for a Worker.
func (f *fixture) presenting(fingerprint []byte, fn func(tx pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, f.db.App, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, fingerprint); err != nil {
			return err
		}
		return fn(tx)
	})
}

// AT-004: a Worker is connected while it holds a stream and reports in; a
// newer stream replaces an older one; a closed stream is not connected.
func TestWorkerSession(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)

	before := f.worker(alice, laptop.ID)
	if before.Connected || before.LastSeenAt != nil || before.ProtocolVersion != "" || before.WorkerVersion != "" ||
		before.OSArch != "" || len(before.CapabilityIDs) != 0 {
		t.Fatalf("a Worker that never connected: %+v", before)
	}
	if err := f.svc.Heartbeat(ctx, peer, 1); err != ErrSessionReplaced {
		t.Fatalf("a heartbeat without a session: %v", err)
	}

	if epoch := f.open(peer); epoch != 1 {
		t.Fatalf("the first stream has epoch %d", epoch)
	}
	w := f.worker(alice, laptop.ID)
	if !w.Connected || w.LastSeenAt == nil || time.Since(*w.LastSeenAt) > time.Minute || w.ProtocolVersion != testHello.ProtocolVersion ||
		w.WorkerVersion != testHello.WorkerVersion || w.OSArch != testHello.OSArch || !reflect.DeepEqual(w.CapabilityIDs, testHello.CapabilityIDs) {
		t.Fatalf("a connected Worker: %+v", w)
	}
	if err := f.svc.Heartbeat(ctx, peer, 1); err != nil {
		t.Fatalf("Heartbeat: %v", err)
	}
	if after := f.worker(alice, laptop.ID); after.LastSeenAt.Before(*w.LastSeenAt) {
		t.Fatalf("a heartbeat moved lastSeenAt back: %s to %s", w.LastSeenAt, after.LastSeenAt)
	}

	// A second stream replaces the first, which can then write nothing.
	hello := Hello{ProtocolVersion: workerproto.Version, WorkerVersion: "1.3.0", OSArch: "darwin/arm64"}
	epoch, err := f.svc.OpenSession(ctx, peer, hello)
	if err != nil || epoch != 2 {
		t.Fatalf("the second stream: epoch %d, %v", epoch, err)
	}
	if err := f.svc.Heartbeat(ctx, peer, 1); err != ErrSessionReplaced {
		t.Fatalf("a heartbeat of the replaced stream: %v, want ErrSessionReplaced", err)
	}
	if err := f.svc.CloseSession(ctx, peer, 1); err != nil {
		t.Fatalf("closing the replaced stream: %v", err)
	}
	w = f.worker(alice, laptop.ID)
	if !w.Connected || w.WorkerVersion != "1.3.0" || w.OSArch != "darwin/arm64" || len(w.CapabilityIDs) != 0 {
		t.Fatalf("after the replaced stream closed: %+v", w)
	}
	if err := f.svc.Heartbeat(ctx, peer, 2); err != nil {
		t.Fatalf("a heartbeat of the newer stream: %v", err)
	}

	// Closed: not connected, but what was last seen stays.
	if err := f.svc.CloseSession(ctx, peer, 2); err != nil {
		t.Fatal(err)
	}
	w = f.worker(alice, laptop.ID)
	if w.Connected || w.LastSeenAt == nil || w.WorkerVersion != "1.3.0" {
		t.Fatalf("after the stream closed: %+v", w)
	}
	if err := f.svc.Heartbeat(ctx, peer, 2); err != ErrSessionReplaced {
		t.Fatalf("a heartbeat of a closed stream: %v, want ErrSessionReplaced", err)
	}
	if err := f.svc.CloseSession(ctx, peer, 2); err != nil {
		t.Fatalf("closing a closed stream: %v", err)
	}
	if epoch := f.open(peer); epoch != 3 {
		t.Fatalf("the stream after a closed one has epoch %d", epoch)
	}
	if !f.worker(alice, laptop.ID).Connected {
		t.Fatal("a Worker that connected again is not connected")
	}

	// One Worker's stream says nothing about another's.
	desktop := f.enroll(alice, "desktop")
	if f.worker(alice, desktop.ID).Connected {
		t.Fatal("a Worker without a stream is connected")
	}
	if epoch := f.open(f.peer(desktop)); epoch != 1 {
		t.Fatalf("another Worker's first stream has epoch %d", epoch)
	}

	// What a Worker says about itself is bounded before it is stored.
	long := strings.Repeat("v", workerproto.MaxVersionLength+1)
	many := make([]string, workerproto.MaxCapabilities+1)
	for i := range many {
		many[i] = fmt.Sprintf("cap.%d", i)
	}
	for field, change := range map[string]func(*Hello){
		"protocol_version": func(h *Hello) { h.ProtocolVersion = "" },
		"worker_version":   func(h *Hello) { h.WorkerVersion = long },
		"os_arch":          func(h *Hello) { h.OSArch = "linux amd64" },
		"capability_ids":   func(h *Hello) { h.CapabilityIDs = many },
	} {
		h := testHello
		change(&h)
		_, err := f.svc.OpenSession(ctx, peer, h)
		wantInput(t, "a Hello with a bad "+field, err, field)
	}
	for _, ids := range [][]string{{"Upper"}, {"a", "a"}, {""}, {"has space"}, {strings.Repeat("c", workerproto.MaxCapabilityLength+1)}} {
		h := testHello
		h.CapabilityIDs = ids
		_, err := f.svc.OpenSession(ctx, peer, h)
		wantInput(t, fmt.Sprintf("capabilities %q", ids), err, "capability_ids")
	}
	if w := f.worker(alice, laptop.ID); w.WorkerVersion != testHello.WorkerVersion {
		t.Fatalf("a refused Hello changed the session: %+v", w)
	}
}

// AT-004, heartbeat 끊김 감지: without a heartbeat for the lease a Worker is
// not connected, whatever the gateway that held its stream did or did not
// record; a heartbeat brings it back.
func TestWorkerSessionLease(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)

	f.lastHeartbeat(laptop.ID, workerproto.Lease-5*time.Second)
	if !f.worker(alice, laptop.ID).Connected {
		t.Fatal("a Worker inside its lease is not connected")
	}
	f.lastHeartbeat(laptop.ID, workerproto.Lease+time.Second)
	w := f.worker(alice, laptop.ID)
	if w.Connected || w.LastSeenAt == nil || time.Since(*w.LastSeenAt) < workerproto.Lease {
		t.Fatalf("a Worker past its lease: %+v", w)
	}
	if err := f.svc.Heartbeat(ctx, peer, epoch); err != nil {
		t.Fatal(err)
	}
	if !f.worker(alice, laptop.ID).Connected {
		t.Fatal("a heartbeat did not bring the Worker back")
	}
}

// AT-004, 폐기 후 접속 실패: a revoked Worker is not connected and its
// certificate can open and keep no session, even past the gateway's check.
func TestRevokedWorkerHasNoSession(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop, desktop := f.enroll(alice, "laptop"), f.enroll(alice, "desktop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	other := f.peer(desktop)
	otherEpoch := f.open(other)

	f.revoke(alice, laptop.ID)
	w := f.worker(alice, laptop.ID)
	if w.Connected || w.Status != StatusRevoked || w.LastSeenAt == nil {
		t.Fatalf("a revoked Worker with an open stream: %+v", w)
	}
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); err == nil {
		t.Fatal("the revoked certificate is accepted")
	}
	// peer was verified before the revocation, as on a stream that is open.
	if err := f.svc.Heartbeat(ctx, peer, epoch); err != ErrSessionReplaced {
		t.Fatalf("a heartbeat with a revoked certificate: %v, want ErrSessionReplaced", err)
	}
	if _, err := f.svc.OpenSession(ctx, peer, testHello); err == nil {
		t.Fatal("a revoked certificate opened a session")
	}
	if err := f.svc.CloseSession(ctx, peer, epoch); err != nil {
		t.Fatalf("closing the stream of a revoked Worker: %v", err)
	}
	// The other Worker is untouched.
	if err := f.svc.Heartbeat(ctx, other, otherEpoch); err != nil || !f.worker(alice, desktop.ID).Connected {
		t.Fatalf("the other Worker after the revocation: %v", err)
	}

	// A certificate never issued, and one Worker's certificate for another
	// Worker's session.
	forged := other
	forged.Identity = peer.Identity
	unknown := other
	unknown.Fingerprint[0] ^= 0xff
	for name, p := range map[string]Peer{"another Worker's certificate": forged, "a certificate never issued": unknown} {
		if _, err := f.svc.OpenSession(ctx, p, testHello); err == nil {
			t.Errorf("%s opened a session", name)
		}
	}
	if err := f.svc.Heartbeat(ctx, unknown, otherEpoch); err != ErrSessionReplaced {
		t.Errorf("a heartbeat with a certificate never issued: %v", err)
	}
	// desktop's own certificate, claiming laptop's session.
	if err := f.svc.Heartbeat(ctx, forged, epoch); err != ErrSessionReplaced {
		t.Errorf("a heartbeat for another Worker's session: %v", err)
	}
}

func TestDatabaseGuardsWorkerSessions(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	org := f.org(alice, "acme")
	bobOrg := f.join(org, bob, "member")
	laptop, desktop, idle := f.enroll(org, "laptop"), f.enroll(bobOrg, "desktop"), f.enroll(org, "idle")
	f.open(f.peer(laptop))
	f.open(f.peer(desktop))
	laptopPrint, desktopPrint, idlePrint := sha256Of(laptop.cert.Raw), sha256Of(desktop.cert.Raw), sha256Of(idle.cert.Raw)

	// No column could hold a key.
	var columns string
	if err := f.db.Owner.QueryRow(ctx,
		`SELECT string_agg(column_name, ',' ORDER BY column_name) FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = 'worker_sessions'`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if want := "capability_ids,cert_fingerprint,connected_at,control_cert,control_next,control_parent,control_pin,control_seq,disconnected_at,epoch,last_heartbeat_at,os_arch,protocol_version,tenant_id,worker_id,worker_version"; columns != want {
		t.Errorf("worker_sessions has columns %s, want %s", columns, want)
	}

	insert := `INSERT INTO worker_sessions (tenant_id, worker_id, epoch, cert_fingerprint, protocol_version, worker_version, os_arch)
	           VALUES ($1, $2, 1, $3, '1', '1', 'x/y')`
	remove := `DELETE FROM worker_sessions`

	// Members read the sessions of their tenant. No one in a tenant can
	// write one: a session says a certificate was shown.
	stranger := f.user("erin")
	for _, scope := range []tenant.Scope{org, bobOrg} {
		if n := f.count(scope, `SELECT count(*) FROM worker_sessions`); n != 2 {
			t.Errorf("scope %+v sees %d sessions, want 2", scope, n)
		}
	}
	for _, scope := range []tenant.Scope{org, bobOrg, stranger, {}, {TenantID: org.TenantID}, {TenantID: org.TenantID, UserID: stranger.UserID}} {
		if member := scope == org || scope == bobOrg; !member {
			if n := f.count(scope, `SELECT count(*) FROM worker_sessions`); n != 0 {
				t.Errorf("scope %+v sees %d sessions", scope, n)
			}
		}
		_, err := f.exec(scope, insert, org.TenantID, idle.ID, idlePrint)
		wantSQL(t, fmt.Sprintf("scope %+v inserting a session", scope), err, denied, "")
		if n, err := f.exec(scope, `UPDATE worker_sessions SET last_heartbeat_at = now() + interval '1 day'`); err != nil || n != 0 {
			t.Errorf("scope %+v keeping sessions alive: %d rows, %v", scope, n, err)
		}
		_, err = f.exec(scope, remove)
		wantSQL(t, fmt.Sprintf("scope %+v deleting sessions", scope), err, denied, "")
	}

	// Presenting a certificate reaches the session of its Worker only.
	err := f.presenting(laptopPrint, func(tx pgx.Tx) error {
		var seen int
		var id tenant.ID
		if err := tx.QueryRow(ctx, `SELECT count(*), min(worker_id::text)::uuid FROM worker_sessions`).Scan(&seen, &id); err != nil {
			return err
		}
		if seen != 1 || id != laptop.ID {
			t.Errorf("presenting the laptop's certificate shows %d sessions (%s)", seen, tenant.FormatID(id))
		}
		tag, err := tx.Exec(ctx, `UPDATE worker_sessions SET last_heartbeat_at = now()`)
		if err != nil || tag.RowsAffected() != 1 {
			t.Errorf("a heartbeat by statement: %d rows, %v", tag.RowsAffected(), err)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, attempt := range map[string]struct {
		fingerprint []byte
		sql         string
		args        []any
	}{
		"a session for another Worker":               {laptopPrint, insert, []any{org.TenantID, idle.ID, laptopPrint}},
		"a session that records another certificate": {idlePrint, insert, []any{org.TenantID, idle.ID, laptopPrint}},
		"another certificate on its own session":     {laptopPrint, `UPDATE worker_sessions SET cert_fingerprint = $1`, []any{desktopPrint}},
		"its session moved to another Worker":        {laptopPrint, `UPDATE worker_sessions SET worker_id = $1`, []any{idle.ID}},
		"its session moved to another tenant":        {laptopPrint, `UPDATE worker_sessions SET tenant_id = $1`, []any{alice.TenantID}},
		"its session deleted":                        {laptopPrint, remove, nil},
	} {
		err := f.presenting(attempt.fingerprint, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, attempt.sql, attempt.args...)
			return err
		})
		wantSQL(t, name, err, denied, "")
	}

	// What the database itself refuses in a session.
	for name, attempt := range map[string]struct {
		constraint string
		sql        string
		args       []any
	}{
		"epoch 0": {"worker_sessions_epoch_check", `UPDATE worker_sessions SET epoch = 0`, nil},
		"a version longer than 64": {"worker_sessions_worker_version_check",
			`UPDATE worker_sessions SET worker_version = $1`, []any{strings.Repeat("v", 65)}},
		"an empty protocol version": {"worker_sessions_protocol_version_check", `UPDATE worker_sessions SET protocol_version = ''`, nil},
		"a platform longer than 64": {"worker_sessions_os_arch_check", `UPDATE worker_sessions SET os_arch = $1`, []any{strings.Repeat("o", 65)}},
		"33 capabilities": {"worker_sessions_capability_ids_check",
			`UPDATE worker_sessions SET capability_ids = array_fill('c'::text, ARRAY[33])`, nil},
		"a heartbeat before the stream opened": {"worker_sessions_order",
			`UPDATE worker_sessions SET last_heartbeat_at = connected_at - interval '1 second'`, nil},
		"closed before it opened": {"worker_sessions_order",
			`UPDATE worker_sessions SET disconnected_at = connected_at - interval '1 second'`, nil},
	} {
		err := f.presenting(laptopPrint, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, attempt.sql, attempt.args...)
			return err
		})
		wantSQL(t, name, err, checkViolation, attempt.constraint)
	}
	// Half a fingerprint is no fingerprint.
	err = f.presenting(idlePrint, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insert, org.TenantID, idle.ID, idlePrint[:16])
		return err
	})
	if err == nil {
		t.Error("a session with half a fingerprint was written")
	}

	// A revoked certificate still shows its session and writes nothing.
	f.revoke(org, laptop.ID)
	f.revoke(org, idle.ID)
	err = f.presenting(laptopPrint, func(tx pgx.Tx) error {
		var seen int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM worker_sessions`).Scan(&seen); err != nil {
			return err
		}
		if seen != 1 {
			t.Errorf("presenting a revoked certificate shows %d sessions, want its own", seen)
		}
		tag, err := tx.Exec(ctx, `UPDATE worker_sessions SET last_heartbeat_at = now(), disconnected_at = NULL`)
		if err != nil || tag.RowsAffected() != 0 {
			t.Errorf("a revoked certificate keeping its session alive: %d rows, %v", tag.RowsAffected(), err)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = f.presenting(idlePrint, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, insert, org.TenantID, idle.ID, idlePrint)
		return err
	})
	wantSQL(t, "a revoked certificate opening a session", err, denied, "")
}
