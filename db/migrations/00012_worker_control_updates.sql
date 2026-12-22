-- +goose Up

-- Durable control updates and certificate renewal (ADR-031, P1-001D).
--
-- An update is a message of the Control Plane to one Worker that must
-- arrive even when the Worker was not connected when it was made. The one
-- kind there is now is the certificate the Worker renewed. Updates are
-- numbered per Worker, across streams. The Worker acknowledges the last one
-- it kept, and what it acknowledged is removed: the table holds only what a
-- Worker has not confirmed yet.
--
-- Gateway pins are not kept here: the gateway tells them from the
-- certificates it loaded, on every stream, and a value in the database
-- never decides what a Worker trusts (THREAT_MODEL T-23, T-32).
--
-- No private key, signing request or secret is stored. A certificate is
-- public: the Worker holds its key.

-- The last seq given to an update of the Worker. Written like the rest of
-- the row: by presenting a certificate of the Worker that is not revoked
-- (00005).
ALTER TABLE worker_sessions
  ADD COLUMN control_seq bigint NOT NULL DEFAULT 0 CHECK (control_seq >= 0);
GRANT UPDATE (control_seq) ON worker_sessions TO aeos_app;

-- A certificate issued by renewal names the certificate it renews, of the
-- same tenant and Worker. That one is revoked when the Worker first opens a
-- stream with the new one.
ALTER TABLE worker_certificates
  ADD CONSTRAINT worker_certificates_worker_fingerprint UNIQUE (tenant_id, worker_id, fingerprint);
ALTER TABLE worker_certificates
  ADD COLUMN renewed_from bytea
    CHECK (octet_length(renewed_from) = 32 AND renewed_from <> fingerprint);
ALTER TABLE worker_certificates
  ADD CONSTRAINT worker_certificates_renewed_from
    FOREIGN KEY (tenant_id, worker_id, renewed_from) REFERENCES worker_certificates (tenant_id, worker_id, fingerprint);
GRANT INSERT (renewed_from) ON worker_certificates TO aeos_app;

CREATE TABLE worker_control_updates (
  tenant_id   uuid NOT NULL,
  worker_id   uuid NOT NULL,
  seq         bigint NOT NULL CHECK (seq > 0),
  -- A renewed certificate, DER.
  certificate bytea NOT NULL CHECK (octet_length(certificate) BETWEEN 1 AND 8192),
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, worker_id, seq),
  FOREIGN KEY (tenant_id, worker_id) REFERENCES workers (tenant_id, id)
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
GRANT INSERT (tenant_id, worker_id, seq, certificate) ON worker_control_updates TO aeos_app;

-- +goose Down
-- Loses the updates no Worker confirmed and the link of a renewed
-- certificate to the one it renews (docs/runbooks/WORKER_RENEWAL.md).
-- The certificates themselves stay.
DROP TABLE worker_control_updates;
ALTER TABLE worker_certificates
  DROP CONSTRAINT worker_certificates_renewed_from,
  DROP COLUMN renewed_from,
  DROP CONSTRAINT worker_certificates_worker_fingerprint;
ALTER TABLE worker_sessions DROP COLUMN control_seq;
