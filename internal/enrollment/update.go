package enrollment

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Update is a durable message of the Control Plane to one Worker
// (ADR-031): a renewed certificate. Seq counts the Worker's updates across
// streams and only grows.
type Update struct {
	Seq uint64
	// Certificate is DER. It is public: the Worker holds its key.
	Certificate []byte
}

// Exchange is what the gateway brings to the registry for one Worker
// stream: what the Worker acknowledged and what it asked for.
type Exchange struct {
	// Acked is the seq of the last update the Worker kept.
	Acked uint64
	// CSR is the Worker's request for its next certificate, PEM, or empty.
	CSR string
}

// Renewal is what became of a renewal request.
type Renewal string

const (
	// RenewalNone: no request came.
	RenewalNone Renewal = ""
	// RenewalIssued: a certificate was issued; it is among the updates.
	RenewalIssued Renewal = "issued"
	// RenewalPending: the key has its certificate already, and the update
	// that carries it waits for the Worker.
	RenewalPending Renewal = "pending"
	// RenewalEarly: the certificate in use is not in its renewal window.
	RenewalEarly Renewal = "early"
	// RenewalSpent: the key was certified before, and no update carries
	// that certificate to the Worker any more. It is never certified
	// again; the Worker must ask with a new key.
	RenewalSpent Renewal = "spent"
	// RenewalRefused: the owner's role may not enroll Workers any more, or
	// the CA cannot sign a certificate that outlives the one in use. Either
	// may pass; the same key may ask again.
	RenewalRefused Renewal = "refused"
)

// ExchangeResult is the registry's answer.
type ExchangeResult struct {
	// Updates are those after Acked, in seq order, updatePage at most.
	Updates []Update
	Renewal Renewal
}

// updatePage bounds the updates one answer carries. A renewal replaces a
// renewal not taken up, so a Worker has one waiting; the bound is a guard.
const updatePage = 8

// ErrCursor is returned when a Worker acknowledges an update that was
// never made: its record is ahead of the registry's, after a restore of
// the database for one. The gateway tells it OutOfRange, and the Worker
// starts again from zero.
var ErrCursor = errors.New("enrollment: the Worker acknowledges an update that was never made")

// held is what onStream found, with the rows of the Worker and its stream
// locked.
type held struct {
	tx                  pgx.Tx
	scope               tenant.Scope
	mayEnroll           bool
	notBefore, notAfter time.Time
	now                 time.Time
	seq                 int64
}

// onStream runs fn for the stream with epoch of the Worker of p, by
// presenting the certificate of p and in the scope of the Worker's owner.
// It takes the membership and then the Worker's row, in the order Revoke
// takes them, so a Worker that is being revoked waits and then gets
// nothing; then the row of the stream, which must still be the Worker's
// newest and opened with this certificate.
func (s *Service) onStream(ctx context.Context, p Peer, epoch int64, fn func(h *held) error) error {
	scope := tenant.Scope{TenantID: p.TenantID, UserID: p.OwnerUserID}
	return tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, p.Fingerprint[:]); err != nil {
			return err
		}
		if err := activeMember(ctx, tx, scope); errors.Is(err, ErrInvalidCode) {
			return reject(reasonOwnerGone)
		} else if err != nil {
			return err
		}
		_, err := s.access(ctx, tx, scope)
		h := &held{tx: tx, scope: scope, mayEnroll: err == nil}
		if err != nil && !errors.Is(err, authz.ErrForbidden) {
			return err
		}
		err = tx.QueryRow(ctx,
			`SELECT c.not_before, c.not_after, now() FROM workers w
			 JOIN worker_certificates c ON c.tenant_id = w.tenant_id AND c.worker_id = w.id
			 WHERE w.tenant_id = $1 AND w.id = $2 AND c.fingerprint = $3
			   AND w.status = 'active' AND c.revoked_at IS NULL AND c.not_after > now()
			 FOR UPDATE OF w`,
			p.TenantID, p.WorkerID, p.Fingerprint[:]).Scan(&h.notBefore, &h.notAfter, &h.now)
		if errors.Is(err, pgx.ErrNoRows) {
			return reject(reasonRevoked)
		}
		if err != nil {
			return fmt.Errorf("enrollment: read the certificate: %w", err)
		}
		err = tx.QueryRow(ctx,
			`SELECT control_seq FROM worker_sessions
			 WHERE tenant_id = $1 AND worker_id = $2 AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL
			 FOR UPDATE`,
			p.TenantID, p.WorkerID, epoch, p.Fingerprint[:]).Scan(&h.seq)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionReplaced
		}
		if err != nil {
			return fmt.Errorf("enrollment: read the session: %w", err)
		}
		return fn(h)
	})
}

// fp is a fingerprint as an audit target writes it.
func fp(b []byte) string { return hex.EncodeToString(b) }

// Activate is what opening the stream with epoch settles: when its
// certificate was issued by renewal, the Worker holds the new key and the
// certificate works, so the certificate it renews is revoked now, and the
// update that carried it goes. retired says one was revoked. The gateway
// calls it before it acknowledges Hello, for every Worker: what a renewed
// certificate retires does not depend on what the Worker negotiates.
//
// p must come from VerifyPeer.
func (s *Service) Activate(ctx context.Context, p Peer, epoch int64) (retired bool, err error) {
	err = s.onStream(ctx, p, epoch, func(h *held) error {
		retired = false
		rows, err := h.tx.Query(ctx,
			`UPDATE worker_certificates parent SET revoked_at = now()
			 FROM worker_certificates c
			 WHERE c.tenant_id = $1 AND c.worker_id = $2 AND c.fingerprint = $3
			   AND parent.tenant_id = $1 AND parent.worker_id = $2 AND parent.fingerprint = c.renewed_from
			   AND parent.revoked_at IS NULL
			 RETURNING parent.fingerprint`,
			p.TenantID, p.WorkerID, p.Fingerprint[:])
		if err != nil {
			return fmt.Errorf("enrollment: activate: retire the renewed certificate: %w", err)
		}
		var parents [][]byte
		for rows.Next() {
			var parent []byte
			if err := rows.Scan(&parent); err != nil {
				rows.Close()
				return fmt.Errorf("enrollment: activate: %w", err)
			}
			parents = append(parents, parent)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return fmt.Errorf("enrollment: activate: %w", err)
		}
		for _, parent := range parents {
			retired = true
			if err := tenant.Audit(ctx, h.tx, h.scope, "worker.certificate.activated",
				"worker:"+tenant.FormatID(p.WorkerID)+" certificate:"+fp(p.Fingerprint[:])+" retires:"+fp(parent)); err != nil {
				return err
			}
		}
		if _, err := h.tx.Exec(ctx,
			`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND sha256(certificate) = $3`,
			p.TenantID, p.WorkerID, p.Fingerprint[:]); err != nil {
			return fmt.Errorf("enrollment: activate: remove the delivered certificate: %w", err)
		}
		return nil
	})
	return retired, err
}

// Exchange records what the Worker of p acknowledged on the stream with
// epoch, issues a renewed certificate when the Worker asked for one in its
// window, and returns the updates the Worker has not confirmed.
//
// p must come from VerifyPeer. Like the session it runs by presenting the
// certificate of p, and like an enrollment it writes a certificate in the
// scope of the Worker's owner.
func (s *Service) Exchange(ctx context.Context, p Peer, epoch int64, x Exchange) (ExchangeResult, error) {
	var req *Request
	if x.CSR != "" {
		r, err := ParseRequest(x.CSR)
		if err != nil {
			return ExchangeResult{}, err
		}
		req = &r
	}
	var out ExchangeResult
	err := s.onStream(ctx, p, epoch, func(h *held) error {
		out = ExchangeResult{}
		if x.Acked > uint64(h.seq) {
			return ErrCursor
		}
		if _, err := h.tx.Exec(ctx,
			`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND seq <= $3`,
			p.TenantID, p.WorkerID, int64(x.Acked)); err != nil {
			return fmt.Errorf("enrollment: exchange: remove acknowledged updates: %w", err)
		}
		if req != nil {
			renewal, err := s.renew(ctx, h, p, *req)
			if err != nil {
				return err
			}
			out.Renewal = renewal
		}
		rows, err := h.tx.Query(ctx,
			`SELECT seq, certificate FROM worker_control_updates
			 WHERE tenant_id = $1 AND worker_id = $2 AND seq > $3 ORDER BY seq LIMIT $4`,
			p.TenantID, p.WorkerID, int64(x.Acked), updatePage)
		if err != nil {
			return fmt.Errorf("enrollment: exchange: read updates: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var u Update
			var useq int64
			if err := rows.Scan(&useq, &u.Certificate); err != nil {
				return fmt.Errorf("enrollment: exchange: read updates: %w", err)
			}
			u.Seq = uint64(useq)
			out.Updates = append(out.Updates, u)
		}
		return rows.Err()
	})
	if err != nil {
		return ExchangeResult{}, err
	}
	return out, nil
}

// renew issues the certificate a Worker asked for with req, if it may
// have one now. The certificate in use must be in its renewal window by
// the database clock.
func (s *Service) renew(ctx context.Context, h *held, p Peer, req Request) (Renewal, error) {
	if !workerproto.RenewalDue(h.notBefore, h.notAfter, h.now) {
		return RenewalEarly, nil
	}
	// A key is certified once. A renewal of the certificate in use for this
	// key, not revoked and still waiting for the Worker, is the answer
	// already. Any other certificate of the key spends it: the certificate
	// in use, a renewal the Worker was given and did not use, and one whose
	// update a rollback of the schema took away. The Worker is told, and
	// asks with a new key.
	var waiting bool
	err := h.tx.QueryRow(ctx,
		`SELECT c.tenant_id = $2 AND c.worker_id = $3 AND c.revoked_at IS NULL AND c.renewed_from = $4
		   AND EXISTS (SELECT 1 FROM worker_control_updates u
		               WHERE u.tenant_id = $2 AND u.worker_id = $3 AND sha256(u.certificate) = c.fingerprint)
		 FROM worker_certificates c WHERE c.public_key_hash = $1`,
		req.KeyHash[:], p.TenantID, p.WorkerID, p.Fingerprint[:]).Scan(&waiting)
	switch {
	case err == nil && waiting:
		return RenewalPending, nil
	case err == nil:
		return RenewalSpent, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return "", fmt.Errorf("enrollment: renew: read the key: %w", err)
	}
	if !h.mayEnroll {
		return RenewalRefused, nil
	}
	cert, err := s.ca.issue(req, p.Identity, h.now)
	if err != nil {
		return "", err
	}
	// A renewal that ends no later than the certificate in use would not
	// keep the Worker connected: the CA itself ends first. Rotate it.
	if !cert.NotAfter.After(h.notAfter) {
		return RenewalRefused, nil
	}
	// A key certified in a tenant this scope does not see fails the insert
	// below. A savepoint keeps that from undoing the rest.
	sp, err := h.tx.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("enrollment: renew: savepoint: %w", err)
	}
	defer func() { _ = sp.Rollback(ctx) }()
	// A renewal replaces one the Worker did not take up. Only one renewed
	// certificate of a certificate is usable at a time.
	rows, err := sp.Query(ctx,
		`UPDATE worker_certificates SET revoked_at = now()
		 WHERE tenant_id = $1 AND worker_id = $2 AND renewed_from = $3 AND revoked_at IS NULL
		 RETURNING fingerprint`,
		p.TenantID, p.WorkerID, p.Fingerprint[:])
	if err != nil {
		return "", fmt.Errorf("enrollment: renew: replace an earlier renewal: %w", err)
	}
	var replaced [][]byte
	for rows.Next() {
		var f []byte
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return "", fmt.Errorf("enrollment: renew: replace an earlier renewal: %w", err)
		}
		replaced = append(replaced, f)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("enrollment: renew: replace an earlier renewal: %w", err)
	}
	for _, f := range replaced {
		if _, err := sp.Exec(ctx,
			`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND sha256(certificate) = $3`,
			p.TenantID, p.WorkerID, f); err != nil {
			return "", fmt.Errorf("enrollment: renew: remove the replaced certificate: %w", err)
		}
	}
	issuer := s.ca.Fingerprint()
	_, err = sp.Exec(ctx,
		`INSERT INTO worker_certificates
		   (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after, renewed_from)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		cert.Fingerprint[:], p.TenantID, p.WorkerID, cert.Serial, req.KeyHash[:], issuer[:], cert.NotBefore, cert.NotAfter, p.Fingerprint[:])
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == publicKeyConstraint {
		// Certified in a tenant this scope does not see.
		return RenewalSpent, nil
	}
	if err != nil {
		return "", fmt.Errorf("enrollment: renew: record the certificate: %w", err)
	}
	if err := sp.Commit(ctx); err != nil {
		return "", fmt.Errorf("enrollment: renew: release the savepoint: %w", err)
	}
	// The audit record carries the lineage: which certificate renews which.
	if err := tenant.Audit(ctx, h.tx, h.scope, "worker.certificate.renewed",
		"worker:"+tenant.FormatID(p.WorkerID)+" certificate:"+fp(cert.Fingerprint[:])+" renews:"+fp(p.Fingerprint[:])); err != nil {
		return "", err
	}
	h.seq++
	if _, err := h.tx.Exec(ctx,
		`INSERT INTO worker_control_updates (tenant_id, worker_id, seq, certificate) VALUES ($1, $2, $3, $4)`,
		p.TenantID, p.WorkerID, h.seq, cert.DER); err != nil {
		return "", fmt.Errorf("enrollment: renew: record the update: %w", err)
	}
	if _, err := h.tx.Exec(ctx,
		`UPDATE worker_sessions SET control_seq = $3 WHERE tenant_id = $1 AND worker_id = $2`,
		p.TenantID, p.WorkerID, h.seq); err != nil {
		return "", fmt.Errorf("enrollment: renew: count the update: %w", err)
	}
	return RenewalIssued, nil
}
