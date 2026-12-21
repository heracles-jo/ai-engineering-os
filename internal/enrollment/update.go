package enrollment

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/heracles-jo/ai-engineering-os/internal/authz"
	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Update is a durable message of the Control Plane to one Worker
// (ADR-031). It is either gateway pins (GatewayPin set) or a renewed
// certificate (Certificate set). Seq counts the Worker's updates across
// streams and only grows.
type Update struct {
	Seq            uint64
	GatewayPin     string
	NextGatewayPin string
	// Certificate is DER. It is public: the Worker holds its key.
	Certificate []byte
}

// Exchange is what the gateway brings to the registry for one Worker
// stream: what the Worker acknowledged, what it asked for, and what the
// gateway presents.
type Exchange struct {
	// Acked is the seq of the last update the Worker kept.
	Acked uint64
	// Opened says the stream was just opened. Its certificate is in use
	// then, and a certificate issued by renewal retires the one it renews.
	Opened bool
	// GatewayPin and NextGatewayPin are the pins of the certificate the
	// gateway presents now and of the one it presents after its rotation.
	// Both are empty for a gateway that Workers verify with the roots of
	// their system: such a gateway tells no pins.
	GatewayPin, NextGatewayPin string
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
	// RenewalPending: the key has its certificate already. It is among
	// the updates until the Worker keeps it.
	RenewalPending Renewal = "pending"
	// RenewalEarly: the certificate in use is not in its renewal window.
	RenewalEarly Renewal = "early"
	// RenewalRefused: the key was certified before, the owner's role may
	// not enroll Workers any more, or the CA cannot sign a certificate
	// that outlives the one in use.
	RenewalRefused Renewal = "refused"
	// RenewalBacklog: MaxPendingUpdates updates wait to be confirmed.
	RenewalBacklog Renewal = "backlog"
)

// ExchangeResult is the registry's answer.
type ExchangeResult struct {
	// Updates are those after Acked, in seq order.
	Updates []Update
	Renewal Renewal
	// Retired says that the certificate of the stream was issued by
	// renewal and the one it renews was revoked now.
	Retired bool
}

// MaxPendingUpdates bounds the updates one Worker has not confirmed. Pins
// replace pins and a renewal replaces a renewal not taken up, so a Worker
// has two at most; the bound is a guard.
const MaxPendingUpdates = 8

// ErrCursor is returned when a Worker acknowledges an update that was
// never made: its record is ahead of the registry's, after a restore of
// the database for one. The gateway tells it OutOfRange, and the Worker
// starts again from zero.
var ErrCursor = errors.New("enrollment: the Worker acknowledges an update that was never made")

var pinPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// Exchange records what the Worker of p acknowledged on the stream with
// epoch, retires the certificate a renewed one replaces when the stream
// was just opened with it, tells the Worker the gateway pins when they
// changed, issues a renewed certificate when the Worker asked for one in
// its window, and returns the updates the Worker has not confirmed.
//
// p must come from VerifyPeer. Like the session it runs by presenting the
// certificate of p, and like an enrollment it writes a certificate in the
// scope of the Worker's owner. It takes the Worker's row first, as Revoke
// does, so a Worker that is being revoked gets no certificate.
func (s *Service) Exchange(ctx context.Context, p Peer, epoch int64, x Exchange) (ExchangeResult, error) {
	if x.GatewayPin == "" {
		x.NextGatewayPin = ""
	}
	if x.NextGatewayPin == x.GatewayPin {
		x.NextGatewayPin = ""
	}
	if (x.GatewayPin != "" && !pinPattern.MatchString(x.GatewayPin)) || (x.NextGatewayPin != "" && !pinPattern.MatchString(x.NextGatewayPin)) {
		return ExchangeResult{}, errors.New("enrollment: a gateway pin is malformed")
	}
	var req *Request
	if x.CSR != "" {
		r, err := ParseRequest(x.CSR)
		if err != nil {
			return ExchangeResult{}, err
		}
		req = &r
	}
	scope := tenant.Scope{TenantID: p.TenantID, UserID: p.OwnerUserID}
	var out ExchangeResult
	err := tenant.InScope(ctx, s.db, scope, func(tx pgx.Tx) error {
		out = ExchangeResult{}
		if err := setAuthHash(ctx, tx, p.Fingerprint[:]); err != nil {
			return err
		}
		if err := activeMember(ctx, tx, scope); errors.Is(err, ErrInvalidCode) {
			return reject(reasonOwnerGone)
		} else if err != nil {
			return err
		}
		// The membership before the Worker, in the order Revoke takes them.
		_, err := s.access(ctx, tx, scope)
		mayEnroll := err == nil
		if err != nil && !errors.Is(err, authz.ErrForbidden) {
			return err
		}
		var notBefore, notAfter, now time.Time
		err = tx.QueryRow(ctx,
			`SELECT c.not_before, c.not_after, now() FROM workers w
			 JOIN worker_certificates c ON c.tenant_id = w.tenant_id AND c.worker_id = w.id
			 WHERE w.tenant_id = $1 AND w.id = $2 AND c.fingerprint = $3
			   AND w.status = 'active' AND c.revoked_at IS NULL AND c.not_after > now()
			 FOR UPDATE OF w`,
			p.TenantID, p.WorkerID, p.Fingerprint[:]).Scan(&notBefore, &notAfter, &now)
		if errors.Is(err, pgx.ErrNoRows) {
			return reject(reasonRevoked)
		}
		if err != nil {
			return fmt.Errorf("enrollment: exchange: read the certificate: %w", err)
		}
		var seq int64
		var pin, next string
		err = tx.QueryRow(ctx,
			`SELECT control_seq, control_pin, control_next_pin FROM worker_sessions
			 WHERE tenant_id = $1 AND worker_id = $2 AND epoch = $3 AND cert_fingerprint = $4 AND disconnected_at IS NULL
			 FOR UPDATE`,
			p.TenantID, p.WorkerID, epoch, p.Fingerprint[:]).Scan(&seq, &pin, &next)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionReplaced
		}
		if err != nil {
			return fmt.Errorf("enrollment: exchange: read the session: %w", err)
		}
		if x.Acked > uint64(seq) {
			return ErrCursor
		}
		if _, err := tx.Exec(ctx,
			`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND seq <= $3`,
			p.TenantID, p.WorkerID, int64(x.Acked)); err != nil {
			return fmt.Errorf("enrollment: exchange: remove acknowledged updates: %w", err)
		}

		if x.Opened {
			// The Worker opened a stream with a renewed certificate: it
			// holds the new key and the certificate works. The one it
			// renews goes now, and so does the update that carried it.
			tag, err := tx.Exec(ctx,
				`UPDATE worker_certificates p SET revoked_at = now()
				 FROM worker_certificates c
				 WHERE c.fingerprint = $3 AND c.tenant_id = $1 AND c.worker_id = $2
				   AND p.fingerprint = c.renewed_from AND p.tenant_id = $1 AND p.worker_id = $2 AND p.revoked_at IS NULL`,
				p.TenantID, p.WorkerID, p.Fingerprint[:])
			if err != nil {
				return fmt.Errorf("enrollment: exchange: retire the renewed certificate: %w", err)
			}
			if tag.RowsAffected() > 0 {
				out.Retired = true
				if err := tenant.Audit(ctx, tx, scope, "worker.certificate.activated", "worker:"+tenant.FormatID(p.WorkerID)); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx,
				`DELETE FROM worker_control_updates
				 WHERE tenant_id = $1 AND worker_id = $2 AND certificate IS NOT NULL AND sha256(certificate) = $3`,
				p.TenantID, p.WorkerID, p.Fingerprint[:]); err != nil {
				return fmt.Errorf("enrollment: exchange: remove the delivered certificate: %w", err)
			}
		}

		enqueue := func(u Update) error {
			seq++
			var gatewayPin, nextPin *string
			var certificate []byte
			if u.Certificate == nil {
				gatewayPin, nextPin = &u.GatewayPin, &u.NextGatewayPin
			} else {
				certificate = u.Certificate
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO worker_control_updates (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin, certificate)
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				p.TenantID, p.WorkerID, seq, gatewayPin, nextPin, certificate); err != nil {
				return fmt.Errorf("enrollment: exchange: record an update: %w", err)
			}
			_, err := tx.Exec(ctx,
				`UPDATE worker_sessions SET control_seq = $3 WHERE tenant_id = $1 AND worker_id = $2`,
				p.TenantID, p.WorkerID, seq)
			if err != nil {
				return fmt.Errorf("enrollment: exchange: count the update: %w", err)
			}
			return nil
		}

		// A Worker is told the pins when they changed since it was last
		// told them. A gateway that never prepared a rotation has nothing
		// to tell a Worker that was never told anything.
		if x.GatewayPin != "" && (x.GatewayPin != pin || x.NextGatewayPin != next) &&
			!(pin == "" && next == "" && x.NextGatewayPin == "") {
			// Pins replace pins: a Worker needs only the newest.
			if _, err := tx.Exec(ctx,
				`DELETE FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2 AND gateway_pin IS NOT NULL`,
				p.TenantID, p.WorkerID); err != nil {
				return fmt.Errorf("enrollment: exchange: remove older pins: %w", err)
			}
			if err := enqueue(Update{GatewayPin: x.GatewayPin, NextGatewayPin: x.NextGatewayPin}); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx,
				`UPDATE worker_sessions SET control_pin = $3, control_next_pin = $4 WHERE tenant_id = $1 AND worker_id = $2`,
				p.TenantID, p.WorkerID, x.GatewayPin, x.NextGatewayPin); err != nil {
				return fmt.Errorf("enrollment: exchange: record the pins: %w", err)
			}
		}

		if req != nil {
			renewal, err := s.renew(ctx, tx, scope, p, *req, mayEnroll, notBefore, notAfter, now, enqueue)
			if err != nil {
				return err
			}
			out.Renewal = renewal
		}

		rows, err := tx.Query(ctx,
			`SELECT seq, COALESCE(gateway_pin, ''), COALESCE(next_gateway_pin, ''), certificate FROM worker_control_updates
			 WHERE tenant_id = $1 AND worker_id = $2 AND seq > $3 ORDER BY seq LIMIT $4`,
			p.TenantID, p.WorkerID, int64(x.Acked), MaxPendingUpdates)
		if err != nil {
			return fmt.Errorf("enrollment: exchange: read updates: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var u Update
			var useq int64
			if err := rows.Scan(&useq, &u.GatewayPin, &u.NextGatewayPin, &u.Certificate); err != nil {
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
// have one now. The certificate in use, valid from notBefore to notAfter,
// must be in its renewal window by the database clock.
func (s *Service) renew(ctx context.Context, tx pgx.Tx, scope tenant.Scope, p Peer, req Request, mayEnroll bool,
	notBefore, notAfter, now time.Time, enqueue func(Update) error) (Renewal, error) {
	if !workerproto.RenewalDue(notBefore, notAfter, now) {
		return RenewalEarly, nil
	}
	// A key is certified once. A renewal of the certificate in use for
	// this key, not revoked, is the answer already: it is among the
	// updates, or the Worker kept it. Any other certificate of the key is
	// a refusal, the certificate in use first of all.
	var renews bool
	err := tx.QueryRow(ctx,
		`SELECT tenant_id = $2 AND worker_id = $3 AND revoked_at IS NULL AND renewed_from IS NOT DISTINCT FROM $4
		 FROM worker_certificates WHERE public_key_hash = $1`,
		req.KeyHash[:], p.TenantID, p.WorkerID, p.Fingerprint[:]).Scan(&renews)
	switch {
	case err == nil && renews:
		return RenewalPending, nil
	case err == nil:
		return RenewalRefused, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return "", fmt.Errorf("enrollment: renew: read the key: %w", err)
	}
	if !mayEnroll {
		return RenewalRefused, nil
	}
	var pending int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM worker_control_updates WHERE tenant_id = $1 AND worker_id = $2`,
		p.TenantID, p.WorkerID).Scan(&pending); err != nil {
		return "", fmt.Errorf("enrollment: renew: count updates: %w", err)
	}
	if pending >= MaxPendingUpdates {
		return RenewalBacklog, nil
	}
	cert, err := s.ca.issue(req, p.Identity, now)
	if err != nil {
		return "", err
	}
	// A renewal that ends no later than the certificate in use would not
	// keep the Worker connected: the CA itself ends first. Rotate it.
	if !cert.NotAfter.After(notAfter) {
		return RenewalRefused, nil
	}
	// A key certified in a tenant this scope does not see fails the
	// insert below. A savepoint keeps that from undoing the rest.
	sp, err := tx.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("enrollment: renew: savepoint: %w", err)
	}
	defer func() { _ = sp.Rollback(ctx) }()
	// A renewal replaces one the Worker did not take up: it lost that key.
	// Only one renewed certificate of a certificate is usable at a time.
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
		var fp []byte
		if err := rows.Scan(&fp); err != nil {
			rows.Close()
			return "", fmt.Errorf("enrollment: renew: replace an earlier renewal: %w", err)
		}
		replaced = append(replaced, fp)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("enrollment: renew: replace an earlier renewal: %w", err)
	}
	for _, fp := range replaced {
		if _, err := sp.Exec(ctx,
			`DELETE FROM worker_control_updates
			 WHERE tenant_id = $1 AND worker_id = $2 AND certificate IS NOT NULL AND sha256(certificate) = $3`,
			p.TenantID, p.WorkerID, fp); err != nil {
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
		return RenewalRefused, nil
	}
	if err != nil {
		return "", fmt.Errorf("enrollment: renew: record the certificate: %w", err)
	}
	if err := sp.Commit(ctx); err != nil {
		return "", fmt.Errorf("enrollment: renew: release the savepoint: %w", err)
	}
	if err := tenant.Audit(ctx, tx, scope, "worker.certificate.renewed", "worker:"+tenant.FormatID(p.WorkerID)); err != nil {
		return "", err
	}
	if err := enqueue(Update{Certificate: cert.DER}); err != nil {
		return "", err
	}
	return RenewalIssued, nil
}
