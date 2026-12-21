-- +goose Up

-- Durable control updates and certificate renewal (ADR-031, P1-001D).
--
-- An update is a message of the Control Plane to one Worker that must
-- arrive even when the Worker was not connected when it was made: the
-- gateway certificate the Worker is to trust next, or the certificate the
-- Worker renewed. Updates are numbered per Worker, across streams. The
-- Worker acknowledges the last one it kept, and what it acknowledged is
-- removed: the table holds only what a Worker has not confirmed yet.
--
-- No private key, signing request or secret is stored. A certificate is
-- public: the Worker holds its key.

-- The last seq given to an update of the Worker, and the gateway pins it
-- was last told. Written like the rest of the row: by presenting a
-- certificate of the Worker that is not revoked (00005).
ALTER TABLE worker_sessions
  ADD COLUMN control_seq bigint NOT NULL DEFAULT 0 CHECK (control_seq >= 0),
  ADD COLUMN control_pin text NOT NULL DEFAULT ''
    CHECK (control_pin = '' OR control_pin ~ '^sha256:[0-9a-f]{64}$'),
  ADD COLUMN control_next_pin text NOT NULL DEFAULT ''
    CHECK (control_next_pin = '' OR control_next_pin ~ '^sha256:[0-9a-f]{64}$');
GRANT UPDATE (control_seq, control_pin, control_next_pin) ON worker_sessions TO aeos_app;

-- A certificate issued by renewal names the certificate it renews. That
-- one is revoked when the Worker first opens a stream with the new one.
ALTER TABLE worker_certificates
  ADD COLUMN renewed_from bytea REFERENCES worker_certificates (fingerprint)
    CHECK (octet_length(renewed_from) = 32 AND renewed_from <> fingerprint);
GRANT INSERT (renewed_from) ON worker_certificates TO aeos_app;

CREATE TABLE worker_control_updates (
  tenant_id        uuid NOT NULL,
  worker_id        uuid NOT NULL,
  seq              bigint NOT NULL CHECK (seq > 0),
  -- Gateway pins: the certificate the gateway presents now and the one it
  -- will present next ('' for none).
  gateway_pin      text CHECK (gateway_pin ~ '^sha256:[0-9a-f]{64}$'),
  next_gateway_pin text CHECK (next_gateway_pin = '' OR next_gateway_pin ~ '^sha256:[0-9a-f]{64}$'),
  -- Or a renewed certificate, DER.
  certificate      bytea CHECK (octet_length(certificate) BETWEEN 1 AND 8192),
  created_at       timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, worker_id, seq),
  FOREIGN KEY (tenant_id, worker_id) REFERENCES workers (tenant_id, id),
  CONSTRAINT worker_control_updates_kind CHECK (
    (gateway_pin IS NULL) = (next_gateway_pin IS NULL) AND (gateway_pin IS NULL) <> (certificate IS NULL)
  )
);

ALTER TABLE worker_control_updates ENABLE ROW LEVEL SECURITY;
ALTER TABLE worker_control_updates FORCE ROW LEVEL SECURITY;

-- Only by presenting a certificate of the Worker that is not revoked: the
-- gateway on the Worker's behalf. A member neither reads nor writes one.
CREATE POLICY worker_control_updates_worker ON worker_control_updates
  USING (
    EXISTS (
      SELECT 1 FROM worker_certificates c
      WHERE c.tenant_id = worker_control_updates.tenant_id AND c.worker_id = worker_control_updates.worker_id
        AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
    )
  )
  WITH CHECK (
    EXISTS (
      SELECT 1 FROM worker_certificates c
      WHERE c.tenant_id = worker_control_updates.tenant_id AND c.worker_id = worker_control_updates.worker_id
        AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
    )
  );

-- Least privilege: an update is written once and removed when it is
-- acknowledged or superseded. It is never changed.
GRANT SELECT, DELETE ON worker_control_updates TO aeos_app;
GRANT INSERT (tenant_id, worker_id, seq, gateway_pin, next_gateway_pin, certificate)
  ON worker_control_updates TO aeos_app;

-- +goose Down
-- Loses the updates no Worker confirmed and the link of a renewed
-- certificate to the one it renews (docs/runbooks/WORKER_RENEWAL.md).
-- The certificates themselves stay.
DROP TABLE worker_control_updates;
ALTER TABLE worker_certificates DROP COLUMN renewed_from;
ALTER TABLE worker_sessions DROP COLUMN control_seq, DROP COLUMN control_pin, DROP COLUMN control_next_pin;
