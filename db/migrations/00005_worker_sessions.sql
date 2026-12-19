-- +goose Up

-- The stream a Worker holds to the gateway (ADR-013). One row per Worker:
-- its newest stream. epoch counts the streams a Worker has opened; a stream
-- whose epoch is no longer the row's has been replaced and can write
-- nothing. A Worker is connected while its row is not closed and its last
-- heartbeat is younger than the lease (workerproto.Lease); the lease is
-- judged when the row is read, so a gateway that dies leaves no Worker
-- connected for longer than that.
CREATE TABLE worker_sessions (
  tenant_id         uuid NOT NULL,
  worker_id         uuid NOT NULL,
  epoch             bigint NOT NULL CHECK (epoch > 0),
  -- The certificate that opened the stream.
  cert_fingerprint  bytea NOT NULL CHECK (octet_length(cert_fingerprint) = 32),
  -- What the Worker said about itself in Hello. Claims, not facts.
  protocol_version  text NOT NULL CHECK (length(protocol_version) BETWEEN 1 AND 64),
  worker_version    text NOT NULL CHECK (length(worker_version) BETWEEN 1 AND 64),
  os_arch           text NOT NULL CHECK (length(os_arch) BETWEEN 1 AND 64),
  capability_ids    text[] NOT NULL DEFAULT '{}' CHECK (cardinality(capability_ids) <= 32),
  connected_at      timestamptz NOT NULL DEFAULT now(),
  last_heartbeat_at timestamptz NOT NULL DEFAULT now(),
  disconnected_at   timestamptz,
  PRIMARY KEY (tenant_id, worker_id),
  FOREIGN KEY (tenant_id, worker_id) REFERENCES workers (tenant_id, id),
  CONSTRAINT worker_sessions_order CHECK (
    connected_at <= last_heartbeat_at AND (disconnected_at IS NULL OR connected_at <= disconnected_at)
  )
);

ALTER TABLE worker_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE worker_sessions FORCE ROW LEVEL SECURITY;

-- A session is read in the scope of its tenant, or by presenting a
-- certificate of its Worker.
CREATE POLICY worker_sessions_select ON worker_sessions FOR SELECT USING (
  (tenant_id = app_tenant_id() AND app_scope_is_member())
  OR EXISTS (
    SELECT 1 FROM worker_certificates c
    WHERE c.tenant_id = worker_sessions.tenant_id AND c.worker_id = worker_sessions.worker_id
      AND c.fingerprint = app_auth_hash()
  )
);
-- It is written only by presenting a certificate of its Worker that is not
-- revoked, and it records that certificate. A member cannot write one: no
-- session says a Worker is connected unless a certificate was shown.
CREATE POLICY worker_sessions_insert ON worker_sessions FOR INSERT WITH CHECK (
  cert_fingerprint = app_auth_hash()
  AND EXISTS (
    SELECT 1 FROM worker_certificates c
    WHERE c.tenant_id = worker_sessions.tenant_id AND c.worker_id = worker_sessions.worker_id
      AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
  )
);
CREATE POLICY worker_sessions_update ON worker_sessions FOR UPDATE
  USING (
    EXISTS (
      SELECT 1 FROM worker_certificates c
      WHERE c.tenant_id = worker_sessions.tenant_id AND c.worker_id = worker_sessions.worker_id
        AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
    )
  )
  WITH CHECK (cert_fingerprint = app_auth_hash());

-- Least privilege: a session cannot be moved to another Worker or deleted.
GRANT SELECT ON worker_sessions TO aeos_app;
GRANT INSERT (tenant_id, worker_id, epoch, cert_fingerprint, protocol_version, worker_version, os_arch, capability_ids)
  ON worker_sessions TO aeos_app;
GRANT UPDATE (epoch, cert_fingerprint, protocol_version, worker_version, os_arch, capability_ids,
              connected_at, last_heartbeat_at, disconnected_at)
  ON worker_sessions TO aeos_app;

-- +goose Down
DROP TABLE worker_sessions;
