package enrollment

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/events"
	"github.com/heracles-jo/ai-engineering-os/internal/workerproto"
)

// Hello is what a Worker says about itself when it opens a stream. Every
// field is the Worker's claim and is stored as that.
type Hello struct {
	ProtocolVersion string
	WorkerVersion   string
	OSArch          string
	CapabilityIDs   []string
}

// ErrSessionReplaced is returned for a stream that is no longer the
// Worker's newest: a later stream took its place, it was closed, or the
// certificate that opened it has been revoked. The stream must end.
var ErrSessionReplaced = errors.New("enrollment: the session was replaced or closed")

func (h Hello) validate() error {
	switch {
	case !workerproto.ValidLabel(h.ProtocolVersion):
		return invalid("protocol_version", "must be a short version string")
	case !workerproto.ValidLabel(h.WorkerVersion):
		return invalid("worker_version", "must be a short version string")
	case !workerproto.ValidLabel(h.OSArch):
		return invalid("os_arch", "must be a short platform string")
	case len(h.CapabilityIDs) > workerproto.MaxCapabilities:
		return invalid("capability_ids", fmt.Sprintf("must hold at most %d ids", workerproto.MaxCapabilities))
	}
	seen := make(map[string]bool, len(h.CapabilityIDs))
	for _, id := range h.CapabilityIDs {
		if !workerproto.ValidCapability(id) || seen[id] {
			return invalid("capability_ids", "must hold distinct lowercase ids")
		}
		seen[id] = true
	}
	return nil
}

// OpenSession records that the Worker of peer opened a stream and returns
// the stream's epoch. A stream the Worker opened before is replaced: its
// epoch is no longer current, so its Heartbeat and CloseSession do nothing.
//
// peer must come from VerifyPeer. The database refuses the write unless the
// certificate of peer belongs to the Worker and is not revoked. A
// certificate that was revoked while the session was being opened opens
// none: ErrCertificateRejected.
func (s *Service) OpenSession(ctx context.Context, peer Peer, h Hello) (epoch int64, err error) {
	if err := h.validate(); err != nil {
		return 0, err
	}
	capabilities := h.CapabilityIDs
	if capabilities == nil {
		capabilities = []string{}
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, peer.Fingerprint[:]); err != nil {
			return err
		}
		err := tx.QueryRow(ctx,
			`INSERT INTO worker_sessions AS s
			   (tenant_id, worker_id, epoch, cert_fingerprint, protocol_version, worker_version, os_arch, capability_ids)
			 VALUES ($1, $2, 1, $3, $4, $5, $6, $7)
			 ON CONFLICT (tenant_id, worker_id) DO UPDATE SET
			   epoch = s.epoch + 1, cert_fingerprint = EXCLUDED.cert_fingerprint,
			   protocol_version = EXCLUDED.protocol_version, worker_version = EXCLUDED.worker_version,
			   os_arch = EXCLUDED.os_arch, capability_ids = EXCLUDED.capability_ids,
			   connected_at = now(), last_heartbeat_at = now(), disconnected_at = NULL
			 RETURNING s.epoch`,
			peer.TenantID, peer.WorkerID, peer.Fingerprint[:], h.ProtocolVersion, h.WorkerVersion, h.OSArch, capabilities).
			Scan(&epoch)
		if err != nil {
			return fmt.Errorf("enrollment: open session: %w", err)
		}
		if err := emit(ctx, tx, peer.TenantID, events.WorkerConnected, peer.WorkerID, peer.OwnerUserID); err != nil {
			return err
		}
		// The statements above saw the certificate as it was when each of
		// them started. A revocation that was committing meanwhile held the
		// tenant's stream of events, and the emit waited for it: only now,
		// with the stream held here, is the answer final. Without this look
		// a revoked Worker would be told as connected after it was told as
		// revoked.
		var valid bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM worker_certificates
			  WHERE tenant_id = $1 AND worker_id = $2 AND fingerprint = $3 AND revoked_at IS NULL)`,
			peer.TenantID, peer.WorkerID, peer.Fingerprint[:]).Scan(&valid); err != nil {
			return fmt.Errorf("enrollment: open session: read the certificate: %w", err)
		}
		if !valid {
			return reject("revoked while the session was being opened")
		}
		return nil
	})
	return epoch, err
}

// Heartbeat records that the stream with epoch is alive. It returns
// ErrSessionReplaced when that stream is no longer the Worker's newest.
func (s *Service) Heartbeat(ctx context.Context, peer Peer, epoch int64) error {
	return s.touchSession(ctx, peer, epoch,
		`UPDATE worker_sessions SET last_heartbeat_at = now()
		 WHERE tenant_id = $1 AND worker_id = $2 AND epoch = $3 AND disconnected_at IS NULL`, "heartbeat", "")
}

// CloseSession records that the stream with epoch ended. Closing a stream
// that was replaced changes nothing and is not an error: the Worker is
// connected through its newer stream. Only a close that changed the row
// is told as an event.
func (s *Service) CloseSession(ctx context.Context, peer Peer, epoch int64) error {
	err := s.touchSession(ctx, peer, epoch,
		`UPDATE worker_sessions SET disconnected_at = now()
		 WHERE tenant_id = $1 AND worker_id = $2 AND epoch = $3 AND disconnected_at IS NULL`, "close session",
		events.WorkerDisconnected)
	if errors.Is(err, ErrSessionReplaced) {
		return nil
	}
	return err
}

// touchSession changes the row of the stream with epoch and, when event is
// not empty, says so as an event in the same transaction.
func (s *Service) touchSession(ctx context.Context, peer Peer, epoch int64, sql, what, event string) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := setAuthHash(ctx, tx, peer.Fingerprint[:]); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, sql, peer.TenantID, peer.WorkerID, epoch)
		if err != nil {
			return fmt.Errorf("enrollment: %s: %w", what, err)
		}
		if tag.RowsAffected() == 0 {
			return ErrSessionReplaced
		}
		if event == "" {
			return nil
		}
		return emit(ctx, tx, peer.TenantID, event, peer.WorkerID, peer.OwnerUserID)
	})
}
