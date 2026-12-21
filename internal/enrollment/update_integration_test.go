//go:build integration

package enrollment

import (
	"bytes"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Pins the tests tell the registry the gateway presents.
var (
	pinA = "sha256:" + strings.Repeat("a", 64)
	pinB = "sha256:" + strings.Repeat("b", 64)
	pinC = "sha256:" + strings.Repeat("c", 64)
)

// age makes the certificate with fingerprint look issued days earlier, as
// the registry sees it: the database clock cannot be moved, its rows can.
func (f *fixture) age(fingerprint []byte, days int) {
	f.t.Helper()
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE worker_certificates SET issued_at = issued_at - make_interval(days => $2),
			   not_before = not_before - make_interval(days => $2), not_after = not_after - make_interval(days => $2)
			 WHERE fingerprint = $1`, fingerprint, days)
		if err == nil && tag.RowsAffected() != 1 {
			return fmt.Errorf("%d certificates were aged", tag.RowsAffected())
		}
		return err
	})
}

func (f *fixture) exchange(p Peer, epoch int64, x Exchange) ExchangeResult {
	f.t.Helper()
	got, err := f.svc.Exchange(ctx, p, epoch, x)
	if err != nil {
		f.t.Fatalf("Exchange(%+v): %v", x, err)
	}
	return got
}

// seqs lists the seq of each update.
func seqs(updates []Update) []uint64 {
	out := []uint64{}
	for _, u := range updates {
		out = append(out, u.Seq)
	}
	return out
}

func (f *fixture) certificates(s tenant.Scope, workerID tenant.ID) int {
	f.t.Helper()
	return f.count(s, `SELECT count(*) FROM worker_certificates WHERE worker_id = $1`, workerID)
}

func (f *fixture) audits(s tenant.Scope, action string) int {
	f.t.Helper()
	return f.count(s, `SELECT count(*) FROM audit_log WHERE action = $1`, action)
}

// renewedWith turns a certificate update into the Worker that holds it.
func renewedWith(t *testing.T, e enrolled, u Update, key *ecdsa.PrivateKey) enrolled {
	t.Helper()
	if u.Certificate == nil {
		t.Fatalf("update %d is no certificate", u.Seq)
	}
	return enrolled{Worker: e.Worker, cert: mustParse(t, u.Certificate), key: key}
}

// AT-004 (P1-001D): a Worker renews its certificate while connected, with a
// key it made; a renewal that the stream lost on the way comes again; the
// renewed certificate retires the old one when it is first used.
func TestRenewal(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)

	if got := f.exchange(peer, epoch, Exchange{Opened: true}); len(got.Updates) != 0 || got.Renewal != RenewalNone || got.Retired {
		t.Fatalf("a fresh Worker: %+v", got)
	}

	// Too early: the certificate is not in its last third.
	early := newKey(t)
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, early, nil)}); got.Renewal != RenewalEarly || len(got.Updates) != 0 {
		t.Fatalf("an early request: %+v", got)
	}
	if n := f.certificates(alice, laptop.ID); n != 1 {
		t.Fatalf("an early request made %d certificates", n)
	}

	// Five days on, two remain of seven: in the window.
	f.age(sha256Of(laptop.cert.Raw), 5)
	// The key of the certificate in use is not a new key.
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, laptop.key, nil)}); got.Renewal != RenewalRefused {
		t.Fatalf("a request for the key in use: %+v", got)
	}
	next := newKey(t)
	got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, next, nil)})
	if got.Renewal != RenewalIssued || len(got.Updates) != 1 || got.Updates[0].Seq != 1 {
		t.Fatalf("a request in the window: %+v", got)
	}
	renewed := renewedWith(t, laptop, got.Updates[0], next)
	if public, ok := renewed.cert.PublicKey.(*ecdsa.PublicKey); !ok || !public.Equal(&next.PublicKey) {
		t.Fatal("the renewed certificate is not for the requested key")
	}
	// The registry saw the old one end two days from now; the renewal ends
	// seven days from now. (Its certificate says otherwise: only the row
	// was aged.)
	if len(renewed.cert.URIs) != 1 || renewed.cert.URIs[0].String() != laptop.cert.URIs[0].String() ||
		renewed.cert.NotAfter.Before(laptop.cert.NotAfter) || time.Until(renewed.cert.NotAfter) < 6*24*time.Hour {
		t.Fatalf("the renewed certificate names %v until %s; the old one %v until %s",
			renewed.cert.URIs, renewed.cert.NotAfter, laptop.cert.URIs, laptop.cert.NotAfter)
	}
	var from []byte
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT renewed_from FROM worker_certificates WHERE fingerprint = $1`, sha256Of(renewed.cert.Raw)).Scan(&from)
	})
	if !bytes.Equal(from, sha256Of(laptop.cert.Raw)) {
		t.Fatal("the renewed certificate does not name the one it renews")
	}
	if n := f.audits(alice, "worker.certificate.renewed"); n != 1 {
		t.Fatalf("%d renewal audit records", n)
	}

	// Asked again for the same key, nothing new is issued.
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, next, nil)}); got.Renewal != RenewalPending || !equal(seqs(got.Updates), 1) {
		t.Fatalf("the same request again: %+v", got)
	}

	// The stream breaks before the Worker kept it. The old certificate
	// still works, and the renewal comes again on the next stream.
	if err := f.svc.CloseSession(ctx, peer, epoch); err != nil {
		t.Fatal(err)
	}
	if again := f.peer(laptop); again.Fingerprint != peer.Fingerprint {
		t.Fatal("the old certificate changed")
	}
	epoch = f.open(peer)
	got = f.exchange(peer, epoch, Exchange{Opened: true})
	if !equal(seqs(got.Updates), 1) || !bytes.Equal(got.Updates[0].Certificate, renewed.cert.Raw) || got.Retired {
		t.Fatalf("after the stream broke: %+v", got)
	}
	if n := f.certificates(alice, laptop.ID); n != 2 {
		t.Fatalf("%d certificates after a replay, want 2", n)
	}

	// The Worker kept it: acknowledged, it is not sent again.
	if got := f.exchange(peer, epoch, Exchange{Acked: 1}); len(got.Updates) != 0 {
		t.Fatalf("after the ack: %+v", got)
	}
	// An ack of an update never made is refused.
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{Acked: 2}); !errors.Is(err, ErrCursor) {
		t.Fatalf("an ack ahead of the registry: %v", err)
	}

	// The Worker opens a stream with the renewed certificate: the old one
	// is revoked then, and only then.
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); err != nil {
		t.Fatalf("the old certificate before the switch: %v", err)
	}
	newPeer := f.peer(renewed)
	newEpoch := f.open(newPeer)
	if got := f.exchange(newPeer, newEpoch, Exchange{Opened: true, Acked: 1}); !got.Retired || len(got.Updates) != 0 {
		t.Fatalf("the first stream of the renewed certificate: %+v", got)
	}
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the old certificate after the switch: %v", err)
	}
	if n := f.audits(alice, "worker.certificate.activated"); n != 1 {
		t.Fatalf("%d activation audit records", n)
	}
	// The same Worker, connected, with its new certificate.
	w := f.worker(alice, laptop.ID)
	if !w.Connected || w.CertFingerprint != fmt.Sprintf("%x", sha256Of(renewed.cert.Raw)) {
		t.Fatalf("after the switch: %+v", w)
	}
	// Opened again, nothing more is retired.
	if got := f.exchange(newPeer, newEpoch, Exchange{Opened: true, Acked: 1}); got.Retired {
		t.Fatal("a second open retired again")
	}
}

func equal(got []uint64, want ...uint64) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// AT-004 (P1-001D): updates made while a Worker was away, or not yet
// acknowledged, come on the next stream after what it acknowledged, in
// order and once; pins replace pins.
func TestUpdatesReplayAfterTheAck(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)

	// A gateway with nothing prepared tells a new Worker nothing.
	if got := f.exchange(peer, epoch, Exchange{Opened: true, GatewayPin: pinA}); len(got.Updates) != 0 {
		t.Fatalf("pins with no next: %+v", got)
	}
	// A rotation is prepared: the Worker is told.
	got := f.exchange(peer, epoch, Exchange{GatewayPin: pinA, NextGatewayPin: pinB})
	if !equal(seqs(got.Updates), 1) || got.Updates[0].GatewayPin != pinA || got.Updates[0].NextGatewayPin != pinB {
		t.Fatalf("a prepared rotation: %+v", got.Updates)
	}
	// Told the same again, nothing new.
	if got := f.exchange(peer, epoch, Exchange{GatewayPin: pinA, NextGatewayPin: pinB}); !equal(seqs(got.Updates), 1) {
		t.Fatalf("the same pins again: %+v", got.Updates)
	}
	// Another is prepared before the Worker kept the first: the first is
	// not worth sending any more.
	got = f.exchange(peer, epoch, Exchange{GatewayPin: pinA, NextGatewayPin: pinC})
	if !equal(seqs(got.Updates), 2) || got.Updates[0].NextGatewayPin != pinC {
		t.Fatalf("a second prepared rotation: %+v", got.Updates)
	}
	// And a renewal.
	f.age(sha256Of(laptop.cert.Raw), 5)
	got = f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil), GatewayPin: pinA, NextGatewayPin: pinC})
	if got.Renewal != RenewalIssued || !equal(seqs(got.Updates), 2, 3) || got.Updates[1].Certificate == nil {
		t.Fatalf("a renewal after the pins: %+v", got)
	}

	// The Worker kept 2 and the stream broke. The next stream gets 3 only.
	if got := f.exchange(peer, epoch, Exchange{Acked: 2}); !equal(seqs(got.Updates), 3) {
		t.Fatalf("after acknowledging 2: %+v", seqs(got.Updates))
	}
	if err := f.svc.CloseSession(ctx, peer, epoch); err != nil {
		t.Fatal(err)
	}
	old := epoch
	epoch = f.open(peer)
	if got := f.exchange(peer, epoch, Exchange{Opened: true, Acked: 2, GatewayPin: pinA, NextGatewayPin: pinC}); !equal(seqs(got.Updates), 3) {
		t.Fatalf("the next stream after 2: %+v", seqs(got.Updates))
	}
	// A Worker that lost its record starts from zero and gets what is
	// left, not what it acknowledged before.
	if got := f.exchange(peer, epoch, Exchange{Acked: 0}); !equal(seqs(got.Updates), 3) {
		t.Fatalf("from zero: %+v", seqs(got.Updates))
	}
	// The old stream can neither acknowledge nor ask.
	if _, err := f.svc.Exchange(ctx, peer, old, Exchange{Acked: 3}); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("the replaced stream: %v", err)
	}
	if got := f.exchange(peer, epoch, Exchange{Acked: 3}); len(got.Updates) != 0 {
		t.Fatalf("after acknowledging 3: %+v", seqs(got.Updates))
	}
	// The rotation happened: the gateway presents C. The Worker is told.
	got = f.exchange(peer, epoch, Exchange{GatewayPin: pinC, Acked: 3})
	if !equal(seqs(got.Updates), 4) || got.Updates[0].GatewayPin != pinC || got.Updates[0].NextGatewayPin != "" {
		t.Fatalf("after the rotation: %+v", got.Updates)
	}
	// A Worker whose record is ahead of the registry is told so.
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{Acked: 9}); !errors.Is(err, ErrCursor) {
		t.Fatalf("an ack ahead: %v", err)
	}
}

// What refuses a renewal: a revoked Worker or certificate, a renewal that
// replaces one not taken up, and the bound on waiting updates.
func TestRenewalRefusals(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)

	// The Worker lost the key it asked with and asks with another: the
	// first renewal is revoked and its update goes.
	first := newKey(t)
	one := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, first, nil)})
	if one.Renewal != RenewalIssued {
		t.Fatalf("the first renewal: %+v", one)
	}
	two := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)})
	if two.Renewal != RenewalIssued || !equal(seqs(two.Updates), 2) {
		t.Fatalf("the second renewal: %+v", two)
	}
	lost := renewedWith(t, laptop, one.Updates[0], first)
	if _, err := f.svc.VerifyPeer(ctx, lost.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the replaced renewal: %v", err)
	}
	// Its key is not taken again.
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, first, nil)}); got.Renewal != RenewalRefused {
		t.Fatalf("the replaced key again: %+v", got)
	}

	// No more than MaxPendingUpdates wait.
	f.asOwner([]string{"worker_control_updates"}, func(tx pgx.Tx) error {
		for i := 0; i < MaxPendingUpdates; i++ {
			if _, err := tx.Exec(ctx,
				`INSERT INTO worker_control_updates (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin) VALUES ($1, $2, $3, $4, '')`,
				laptop.TenantID, laptop.ID, 100+i, pinA); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE worker_sessions SET control_seq = $2 WHERE worker_id = $1`, laptop.ID, 100+MaxPendingUpdates)
		return err
	})
	before := f.certificates(alice, laptop.ID)
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); got.Renewal != RenewalBacklog || len(got.Updates) != MaxPendingUpdates {
		t.Fatalf("with a full backlog: renewal %q, %d updates", got.Renewal, len(got.Updates))
	}
	if n := f.certificates(alice, laptop.ID); n != before {
		t.Fatalf("a full backlog issued a certificate: %d, was %d", n, before)
	}

	// Revoked, the Worker gets nothing, and its renewal is revoked too.
	pending := renewedWith(t, laptop, two.Updates[0], nil)
	f.revoke(alice, laptop.ID)
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("a revoked Worker asks: %v", err)
	}
	if _, err := f.svc.VerifyPeer(ctx, pending.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the renewal of a revoked Worker: %v", err)
	}
}

// What the database holds of updates, whatever the application does.
func TestDatabaseGuardsControlUpdates(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	laptop := f.enroll(alice, "laptop")
	other := f.enroll(bob, "other")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.exchange(peer, epoch, Exchange{GatewayPin: pinA, NextGatewayPin: pinB})

	var columns string
	if err := f.db.Owner.QueryRow(ctx,
		`SELECT string_agg(column_name, ',' ORDER BY column_name) FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = 'worker_control_updates'`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if want := "certificate,created_at,gateway_pin,next_gateway_pin,seq,tenant_id,worker_id"; columns != want {
		t.Errorf("worker_control_updates has columns %s, want %s", columns, want)
	}

	// A member, even the owner, neither reads nor writes one.
	if n := f.count(alice, `SELECT count(*) FROM worker_control_updates`); n != 0 {
		t.Errorf("the owner sees %d updates", n)
	}
	_, err := f.exec(alice, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin) VALUES ($1, $2, 50, $3, '')`,
		laptop.TenantID, laptop.ID, pinC)
	wantSQL(t, "the owner writing an update", err, denied, "")

	// Another Worker's certificate reaches nothing of this one.
	err = f.presenting(sha256Of(other.cert.Raw), func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM worker_control_updates`).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("another Worker sees %d updates", n)
		}
		tag, err := tx.Exec(ctx, `DELETE FROM worker_control_updates`)
		if err == nil && tag.RowsAffected() != 0 {
			t.Errorf("another Worker removed %d updates", tag.RowsAffected())
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	err = f.presenting(sha256Of(other.cert.Raw), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin) VALUES ($1, $2, 51, $3, '')`,
			laptop.TenantID, laptop.ID, pinC)
		return err
	})
	wantSQL(t, "another Worker writing an update", err, denied, "")

	// An update cannot be changed, and is one kind or the other.
	err = f.presenting(sha256Of(laptop.cert.Raw), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE worker_control_updates SET next_gateway_pin = $1`, pinC)
		return err
	})
	wantSQL(t, "changing an update", err, "42501", "")
	err = f.presenting(sha256Of(laptop.cert.Raw), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin, certificate) VALUES ($1, $2, 52, $3, '', '\x01')`,
			laptop.TenantID, laptop.ID, pinC)
		return err
	})
	wantSQL(t, "an update of both kinds", err, "23514", "worker_control_updates_kind")

	// Revoked, the Worker's own certificate reaches nothing either.
	f.revoke(alice, laptop.ID)
	err = f.presenting(sha256Of(laptop.cert.Raw), func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM worker_control_updates`).Scan(&n); err != nil {
			return err
		}
		if n != 0 {
			t.Errorf("a revoked certificate sees %d updates", n)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// No certificate, signing request or key is kept with an update.
	var leaked int
	f.asOwner([]string{"worker_control_updates"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM worker_control_updates WHERE certificate IS NOT NULL`).Scan(&leaked)
	})
	if leaked != 0 {
		t.Errorf("%d certificates kept without a renewal", leaked)
	}
}
