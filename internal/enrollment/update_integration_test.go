//go:build integration

package enrollment

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/x509"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/heracles-jo/ai-engineering-os/db/migrations"
	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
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

func (f *fixture) activate(p Peer, epoch int64) bool {
	f.t.Helper()
	retired, err := f.svc.Activate(ctx, p, epoch)
	if err != nil {
		f.t.Fatalf("Activate: %v", err)
	}
	return retired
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

func (f *fixture) audits(s tenant.Scope, action string) []string {
	f.t.Helper()
	var targets []string
	err := tenant.InScope(ctx, f.db.App, s, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT target FROM audit_log WHERE action = $1 ORDER BY created_at`, action)
		if err != nil {
			return err
		}
		targets, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return targets
}

// renewedWith turns a certificate update into the Worker that holds it.
func renewedWith(t *testing.T, e enrolled, u Update, key *ecdsa.PrivateKey) enrolled {
	t.Helper()
	if u.Certificate == nil {
		t.Fatalf("update %d is no certificate", u.Seq)
	}
	return enrolled{Worker: e.Worker, cert: mustParse(t, u.Certificate), key: key}
}

// revokeCertificate revokes one certificate and leaves its Worker active.
func (f *fixture) revokeCertificate(fingerprint []byte) {
	f.t.Helper()
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE worker_certificates SET revoked_at = now() WHERE fingerprint = $1`, fingerprint)
		return err
	})
}

// AT-004 (P1-001D): a Worker renews its certificate while connected, with a
// key it made; a renewal that the stream lost on the way comes again; the
// renewed certificate retires the old one when a stream opens with it.
func TestRenewal(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)

	if f.activate(peer, epoch) {
		t.Fatal("an enrolled certificate retired something")
	}
	if got := f.exchange(peer, epoch, Exchange{}); len(got.Updates) != 0 || got.Renewal != RenewalNone {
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
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, laptop.key, nil)}); got.Renewal != RenewalSpent {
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
	// The audit record says which certificate renews which.
	wantRenewed := fmt.Sprintf("worker:%s certificate:%x renews:%x", tenant.FormatID(laptop.ID), sha256Of(renewed.cert.Raw), sha256Of(laptop.cert.Raw))
	if got := f.audits(alice, "worker.certificate.renewed"); len(got) != 1 || got[0] != wantRenewed {
		t.Fatalf("renewal audit records %q, want %q", got, wantRenewed)
	}

	// Asked again for the same key while its update waits, nothing new is
	// issued.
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
	if f.activate(peer, epoch) {
		t.Fatal("reopening with the old certificate retired something")
	}
	got = f.exchange(peer, epoch, Exchange{})
	if !equal(seqs(got.Updates), 1) || !bytes.Equal(got.Updates[0].Certificate, renewed.cert.Raw) {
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
	if !f.activate(newPeer, newEpoch) {
		t.Fatal("the first stream of the renewed certificate retired nothing")
	}
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the old certificate after the switch: %v", err)
	}
	wantActivated := fmt.Sprintf("worker:%s certificate:%x retires:%x", tenant.FormatID(laptop.ID), sha256Of(renewed.cert.Raw), sha256Of(laptop.cert.Raw))
	if got := f.audits(alice, "worker.certificate.activated"); len(got) != 1 || got[0] != wantActivated {
		t.Fatalf("activation audit records %q, want %q", got, wantActivated)
	}
	// The same Worker, connected, with its new certificate.
	w := f.worker(alice, laptop.ID)
	if !w.Connected || w.CertFingerprint != fmt.Sprintf("%x", sha256Of(renewed.cert.Raw)) {
		t.Fatalf("after the switch: %+v", w)
	}
	// Opened again, nothing more is retired.
	if f.activate(newPeer, f.open(newPeer)) {
		t.Fatal("a second open retired again")
	}
}

// The fifth review's coverage note (B, section 6): TestRenewal acknowledges
// the update before the renewed certificate opens a stream, so it does not
// show that the activation itself removes an update the Worker never
// acknowledged. Here the Worker keeps the renewal and opens a stream with
// it without having said so.
func TestActivationRemovesTheUpdateItDelivers(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)
	next := newKey(t)
	got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, next, nil)})
	if got.Renewal != RenewalIssued || len(got.Updates) != 1 {
		t.Fatalf("a request in the window: %+v", got)
	}
	renewed := renewedWith(t, laptop, got.Updates[0], next)
	waiting := func() (n int) {
		f.asOwner([]string{"worker_control_updates"}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2`,
				laptop.TenantID, laptop.ID).Scan(&n)
		})
		return n
	}
	if n := waiting(); n != 1 {
		t.Fatalf("%d updates wait before the switch, want 1", n)
	}

	newPeer := f.peer(renewed)
	if !f.activate(newPeer, f.open(newPeer)) {
		t.Fatal("the first stream of the renewed certificate retired nothing")
	}
	if n := waiting(); n != 0 {
		t.Errorf("%d updates wait after the renewed certificate opened a stream, unacknowledged; want 0", n)
	}
}

// A renewal that the Worker was given and did not use (its key is gone,
// or the certificate did not do for it) is not given again: the Worker
// asks with a new key, and that renewal replaces the first.
func TestRenewalGivenAndNotUsed(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)

	first := newKey(t)
	one := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, first, nil)})
	if one.Renewal != RenewalIssued {
		t.Fatalf("the first renewal: %+v", one)
	}
	// Acknowledged and not used: the same key is not answered again.
	f.exchange(peer, epoch, Exchange{Acked: 1})
	if got := f.exchange(peer, epoch, Exchange{Acked: 1, CSR: signingRequest(t, first, nil)}); got.Renewal != RenewalSpent || len(got.Updates) != 0 {
		t.Fatalf("the key of a renewal given already: %+v", got)
	}
	two := f.exchange(peer, epoch, Exchange{Acked: 1, CSR: signingRequest(t, newKey(t), nil)})
	if two.Renewal != RenewalIssued || !equal(seqs(two.Updates), 2) {
		t.Fatalf("a new key after the first was not used: %+v", two)
	}
	if _, err := f.svc.VerifyPeer(ctx, renewedWith(t, laptop, one.Updates[0], first).cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the renewal that was not used: %v", err)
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
// order and once; a renewal replaces one not taken up, so seqs skip.
func TestUpdatesReplayAfterTheAck(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)

	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); !equal(seqs(got.Updates), 1) {
		t.Fatalf("a renewal: %+v", got)
	}
	// Another before the Worker kept the first: the first is not worth
	// sending any more.
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); !equal(seqs(got.Updates), 2) {
		t.Fatalf("a second renewal: %+v", seqs(got.Updates))
	}

	// The stream broke. The next stream gets 2, from zero or from 1.
	if err := f.svc.CloseSession(ctx, peer, epoch); err != nil {
		t.Fatal(err)
	}
	old := epoch
	epoch = f.open(peer)
	if got := f.exchange(peer, epoch, Exchange{}); !equal(seqs(got.Updates), 2) {
		t.Fatalf("the next stream: %+v", seqs(got.Updates))
	}
	if got := f.exchange(peer, epoch, Exchange{Acked: 1}); !equal(seqs(got.Updates), 2) {
		t.Fatalf("after 1: %+v", seqs(got.Updates))
	}
	// The old stream can neither acknowledge nor ask.
	if _, err := f.svc.Exchange(ctx, peer, old, Exchange{Acked: 2}); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("the replaced stream: %v", err)
	}

	// Many waiting updates come in order, a page at a time, and what is
	// acknowledged goes. (A renewal leaves one; these rows stand for the
	// updates P3 adds.)
	f.asOwner([]string{"worker_control_updates", "worker_sessions"}, func(tx pgx.Tx) error {
		for seq := 12; seq >= 3; seq-- {
			if _, err := tx.Exec(ctx, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, certificate) VALUES ($1, $2, $3, '\x01')`,
				laptop.TenantID, laptop.ID, seq); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `UPDATE worker_sessions SET control_seq = 12 WHERE worker_id = $1`, laptop.ID)
		return err
	})
	if got := f.exchange(peer, epoch, Exchange{Acked: 1}); !equal(seqs(got.Updates), 2, 3, 4, 5, 6, 7, 8, 9) {
		t.Fatalf("a page: %v", seqs(got.Updates))
	}
	if got := f.exchange(peer, epoch, Exchange{Acked: 10}); !equal(seqs(got.Updates), 11, 12) {
		t.Fatalf("after 10: %v", seqs(got.Updates))
	}
	// A Worker that lost its record starts from zero and gets what is
	// left, not what it acknowledged before.
	if got := f.exchange(peer, epoch, Exchange{}); !equal(seqs(got.Updates), 11, 12) {
		t.Fatalf("from zero: %v", seqs(got.Updates))
	}
	if got := f.exchange(peer, epoch, Exchange{Acked: 12}); len(got.Updates) != 0 {
		t.Fatalf("after 12: %v", seqs(got.Updates))
	}
	// A Worker whose record is ahead of the registry is told so.
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{Acked: 13}); !errors.Is(err, ErrCursor) {
		t.Fatalf("an ack ahead: %v", err)
	}
}

// denyEnroll is the role table without the right to enroll Workers.
type denyEnroll struct{}

func (denyEnroll) Allow(role string, action authz.Action) bool {
	return action != authz.WorkerEnroll && authz.RolePolicy{}.Allow(role, action)
}

// What refuses a renewal or an exchange: a renewal that replaces one not
// taken up, an owner who may not enroll Workers, a CA that cannot outlive
// the certificate in use, a revoked, expired or other certificate, a
// closed or replaced stream, a revoked Worker.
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
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, first, nil)}); got.Renewal != RenewalSpent {
		t.Fatalf("the replaced key again: %+v", got)
	}

	// An owner whose role may not enroll Workers gets no renewal.
	closed, err := NewService(f.db.App, f.ca, denyEnroll{})
	if err != nil {
		t.Fatal(err)
	}
	before := f.certificates(alice, laptop.ID)
	if got, err := closed.Exchange(ctx, peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); err != nil || got.Renewal != RenewalRefused {
		t.Fatalf("without the right to enroll: %+v, %v", got, err)
	}
	// A CA whose certificates end before the one in use does not renew.
	short, err := f.ca.WithLifetime(time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	shortLived, err := NewService(f.db.App, short, roles)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := shortLived.Exchange(ctx, peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); err != nil || got.Renewal != RenewalRefused {
		t.Fatalf("a renewal that ends first: %+v, %v", got, err)
	}
	if n := f.certificates(alice, laptop.ID); n != before {
		t.Fatalf("refused renewals made certificates: %d, was %d", n, before)
	}
	// A key certified in a tenant this scope does not see is spent too, and
	// the renewal that waits is not replaced by asking with it.
	bob := f.user("bob")
	bobs := f.enroll(bob, "desk of bob")
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, bobs.key, nil)}); got.Renewal != RenewalSpent || !equal(seqs(got.Updates), 2) {
		t.Fatalf("a key certified in another tenant: %+v", got)
	}
	if n := f.certificates(alice, laptop.ID); n != before {
		t.Fatalf("a key of another tenant made certificates: %d, was %d", n, before)
	}

	// A stream opened with another certificate of the Worker, or closed,
	// is not this one's.
	pending := renewedWith(t, laptop, two.Updates[0], nil)
	if _, err := f.svc.Exchange(ctx, f.peer(pending), epoch, Exchange{}); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("another certificate on the stream: %v", err)
	}
	if err := f.svc.CloseSession(ctx, peer, epoch); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{}); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("a closed stream: %v", err)
	}
	if _, err := f.svc.Activate(ctx, peer, epoch); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("activating a closed stream: %v", err)
	}

	// The certificate of the stream, revoked by itself with its Worker
	// still active, is refused as revoked.
	desk := f.enroll(alice, "desk")
	deskPeer := f.peer(desk)
	deskEpoch := f.open(deskPeer)
	f.revokeCertificate(sha256Of(desk.cert.Raw))
	if _, err := f.svc.Exchange(ctx, deskPeer, deskEpoch, Exchange{}); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("a revoked certificate of an active Worker: %v", err)
	}
	// An expired one too, though its stream is open.
	tablet := f.enroll(alice, "tablet")
	tabletPeer := f.peer(tablet)
	tabletEpoch := f.open(tabletPeer)
	f.age(sha256Of(tablet.cert.Raw), 8)
	if _, err := f.svc.Exchange(ctx, tabletPeer, tabletEpoch, Exchange{}); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("an expired certificate: %v", err)
	}

	// Revoked, the Worker gets nothing, and its renewal is revoked too.
	epoch = f.open(peer)
	f.revoke(alice, laptop.ID)
	if _, err := f.svc.Exchange(ctx, peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)}); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("a revoked Worker asks: %v", err)
	}
	if _, err := f.svc.Activate(ctx, peer, epoch); !errors.Is(err, ErrCertificateRejected) {
		t.Fatalf("a revoked Worker opens: %v", err)
	}
	if _, err := f.svc.VerifyPeer(ctx, pending.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the renewal of a revoked Worker: %v", err)
	}
}

// Of two streams of one Worker opened at the same time, one with the old
// certificate and one with the renewed: once the renewed one is activated,
// the old certificate is revoked and its stream gets nothing more.
func TestOldAndRenewedOpenTogether(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)
	key := newKey(t)
	got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, key, nil)})
	renewed := renewedWith(t, laptop, got.Updates[0], key)
	newPeer := f.peer(renewed)

	oldEpoch := f.open(peer)
	newEpoch := f.open(newPeer)
	// The old stream was replaced by the newer, and is the old certificate's.
	if _, err := f.svc.Activate(ctx, peer, oldEpoch); !errors.Is(err, ErrSessionReplaced) {
		t.Fatalf("the older stream activates: %v", err)
	}
	if !f.activate(newPeer, newEpoch) {
		t.Fatal("the renewed certificate retired nothing")
	}
	// Opened after that, the old certificate opens nothing.
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); RejectionReason(err) != string(reasonRevoked) {
		t.Fatalf("the old certificate: %v", err)
	}
}

// What the database holds of updates, whatever the application does.
func TestDatabaseGuardsControlUpdates(t *testing.T) {
	f := setup(t)
	alice, bob := f.user("alice"), f.user("bob")
	laptop := f.enroll(alice, "laptop")
	other := f.enroll(bob, "other")
	desk := f.enroll(alice, "desk")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)
	f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)})

	var columns string
	if err := f.db.Owner.QueryRow(ctx,
		`SELECT string_agg(column_name, ',' ORDER BY column_name) FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = 'worker_control_updates'`).Scan(&columns); err != nil {
		t.Fatal(err)
	}
	if want := "certificate,created_at,seq,tenant_id,worker_id"; columns != want {
		t.Errorf("worker_control_updates has columns %s, want %s", columns, want)
	}

	// A member, even the owner, neither reads nor writes one.
	if n := f.count(alice, `SELECT count(*) FROM worker_control_updates`); n != 0 {
		t.Errorf("the owner sees %d updates", n)
	}
	_, err := f.exec(alice, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, certificate) VALUES ($1, $2, 50, '\x01')`,
		laptop.TenantID, laptop.ID)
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
		_, err := tx.Exec(ctx, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, certificate) VALUES ($1, $2, 51, '\x01')`,
			laptop.TenantID, laptop.ID)
		return err
	})
	wantSQL(t, "another Worker writing an update", err, denied, "")

	// An update cannot be changed, and carries a certificate.
	err = f.presenting(sha256Of(laptop.cert.Raw), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE worker_control_updates SET certificate = '\x02'`)
		return err
	})
	wantSQL(t, "changing an update", err, "42501", "")
	err = f.presenting(sha256Of(laptop.cert.Raw), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO worker_control_updates (tenant_id, worker_id, seq, certificate) VALUES ($1, $2, 52, NULL)`,
			laptop.TenantID, laptop.ID)
		return err
	})
	wantSQL(t, "an update without a certificate", err, "23502", "")

	// A renewal names a certificate of its own Worker, not of another
	// Worker of the tenant.
	_, err = f.exec(alice, `UPDATE worker_certificates SET renewed_from = $1 WHERE fingerprint = $2`,
		sha256Of(desk.cert.Raw), sha256Of(laptop.cert.Raw))
	wantSQL(t, "rewriting renewed_from", err, denied, "")
	f.asOwner([]string{"worker_certificates"}, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SAVEPOINT s`)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE worker_certificates SET renewed_from = $1 WHERE fingerprint = $2`,
			sha256Of(desk.cert.Raw), sha256Of(laptop.cert.Raw))
		wantSQL(t, "a renewal of another Worker's certificate", err, "23503", "worker_certificates_renewed_from")
		_, err = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT s`)
		return err
	})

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
}

// A-N3 of the second review (docs/runbooks/WORKER_RENEWAL.md): a rollback
// of 00012 and the migration again, with a renewal given and not yet
// taken. The renewed certificate stays, valid and no longer linked to the
// one it renews; its update is gone. The Worker that asks again for that
// key is told it is spent, and its next request, for a new key, is
// answered.
func TestRenewalAcrossARollback(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)
	waiting := newKey(t)
	given := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, waiting, nil)})
	if given.Renewal != RenewalIssued || !equal(seqs(given.Updates), 1) {
		t.Fatalf("the renewal before the rollback: %+v", given)
	}
	lost := renewedWith(t, laptop, given.Updates[0], waiting)

	owner := stdlib.OpenDBFromPool(f.db.Owner)
	defer owner.Close()
	if err := migrations.DownTo(ctx, owner, 11); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, owner); err != nil {
		t.Fatal(err)
	}

	// What the rollback left: the certificate, not revoked, and nothing
	// that carries it to the Worker or says what it renews.
	if _, err := f.svc.VerifyPeer(ctx, lost.cert); err != nil {
		t.Fatalf("the renewed certificate after the rollback: %v", err)
	}
	var updates, linked int
	f.asOwner([]string{"worker_control_updates", "worker_certificates"}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM worker_control_updates),
		                                (SELECT count(*) FROM worker_certificates WHERE renewed_from IS NOT NULL)`).Scan(&updates, &linked)
	})
	if updates != 0 || linked != 0 {
		t.Fatalf("after the rollback: %d updates, %d linked certificates", updates, linked)
	}

	// The Worker, which never got it, asks again for the same key.
	epoch = f.open(peer)
	if got := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, waiting, nil)}); got.Renewal != RenewalSpent || len(got.Updates) != 0 {
		t.Fatalf("the key of the renewal the rollback lost: %+v", got)
	}
	next := newKey(t)
	again := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, next, nil)})
	if again.Renewal != RenewalIssued || len(again.Updates) != 1 {
		t.Fatalf("a new key after the rollback: %+v", again)
	}
	renewed := renewedWith(t, laptop, again.Updates[0], next)
	renewedPeer := f.peer(renewed)
	if retired := f.activate(renewedPeer, f.open(renewedPeer)); !retired {
		t.Fatal("the renewal after the rollback retired nothing")
	}
	// The one the rollback lost is not revoked by that: it stays valid
	// until it ends, for whoever holds its key (the runbook says how to
	// find it).
	if _, err := f.svc.VerifyPeer(ctx, lost.cert); err != nil {
		t.Fatalf("the lost renewal after the next one: %v", err)
	}
	// What the runbook does after such a rollback: revoke the Worker. Every
	// certificate of it is refused then, the one whose lineage the rollback
	// removed too, in the schema of the rollback and after it.
	f.revokedAcrossARollback(alice, laptop.ID, laptop.cert, lost.cert, renewed.cert)
}

// revokedAcrossARollback rolls 00012 back again, revokes the Worker there,
// and checks that each certificate is refused as revoked, with 00012 rolled
// back and up again.
func (f *fixture) revokedAcrossARollback(s tenant.Scope, id tenant.ID, certs ...*x509.Certificate) {
	f.t.Helper()
	owner := stdlib.OpenDBFromPool(f.db.Owner)
	defer owner.Close()
	if err := migrations.DownTo(ctx, owner, 11); err != nil {
		f.t.Fatal(err)
	}
	f.revoke(s, id)
	refused := func(when string) {
		f.t.Helper()
		for i, c := range certs {
			if _, err := f.svc.VerifyPeer(ctx, c); RejectionReason(err) != string(reasonRevoked) {
				f.t.Errorf("%s: certificate %d of the revoked Worker: %v", when, i, err)
			}
		}
	}
	refused("with 00012 rolled back")
	if err := migrations.Up(ctx, owner); err != nil {
		f.t.Fatal(err)
	}
	refused("with 00012 up again")
}

// A-N7 of the third review: the rollback came after the Worker took up a
// renewal and before a stream opened with it. The renewal is the
// certificate in use; with renewed_from gone, opening the stream retires
// nothing, and the certificate it renewed stays valid, unrevoked, until it
// ends (ADR-031 limitation 15, the runbook's second case).
func TestRollbackAfterTheWorkerMoved(t *testing.T) {
	f := setup(t)
	alice := f.user("alice")
	laptop := f.enroll(alice, "laptop")
	peer := f.peer(laptop)
	epoch := f.open(peer)
	f.age(sha256Of(laptop.cert.Raw), 5)
	key := newKey(t)
	given := f.exchange(peer, epoch, Exchange{CSR: signingRequest(t, key, nil)})
	if given.Renewal != RenewalIssued || !equal(seqs(given.Updates), 1) {
		t.Fatalf("the renewal: %+v", given)
	}
	// The Worker keeps it and acknowledges it.
	if got := f.exchange(peer, epoch, Exchange{Acked: 1}); len(got.Updates) != 0 {
		t.Fatalf("after the acknowledgement: %+v", got)
	}
	moved := renewedWith(t, laptop, given.Updates[0], key)

	owner := stdlib.OpenDBFromPool(f.db.Owner)
	defer owner.Close()
	if err := migrations.DownTo(ctx, owner, 11); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, owner); err != nil {
		t.Fatal(err)
	}

	movedPeer := f.peer(moved)
	if retired := f.activate(movedPeer, f.open(movedPeer)); retired {
		t.Fatal("a renewal whose link the rollback removed retired its parent")
	}
	if _, err := f.svc.VerifyPeer(ctx, laptop.cert); err != nil {
		t.Fatalf("the parent after the rollback: %v, want it valid", err)
	}
	if got := f.audits(alice, "worker.certificate.activated"); len(got) != 0 {
		t.Fatalf("activations after the rollback: %v", got)
	}
	// The Worker renews on from the renewal, as from any certificate.
	f.age(sha256Of(moved.cert.Raw), 5)
	epoch = f.open(movedPeer)
	next := f.exchange(movedPeer, epoch, Exchange{CSR: signingRequest(t, newKey(t), nil)})
	if next.Renewal != RenewalIssued {
		t.Fatalf("the next renewal: %+v", next)
	}
	// Revoking the Worker refuses the parent the rollback left unrevoked,
	// the renewal it moved to, and the one issued after (the runbook).
	certs := []*x509.Certificate{laptop.cert, moved.cert}
	for _, u := range next.Updates {
		if u.Certificate != nil {
			certs = append(certs, mustParse(t, u.Certificate))
		}
	}
	if len(certs) != 3 {
		t.Fatalf("the next renewal carries no certificate: %+v", next)
	}
	f.revokedAcrossARollback(alice, laptop.ID, certs...)
}
