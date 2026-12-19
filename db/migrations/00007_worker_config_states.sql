-- +goose Up

-- Where a Worker stands on a configuration scope (ADR-015): the revision
-- its directory holds, or the revision it could not apply and why. One row
-- per Worker and scope, written by the Worker through the gateway. It is
-- what the Worker says: a claim, like what it says in Hello.

-- A state names its revision together with the scope, so that a revision
-- of one scope cannot be recorded against another.
ALTER TABLE config_revisions ADD CONSTRAINT config_revisions_scope_id_key UNIQUE (tenant_id, scope_id, id);

CREATE TABLE worker_config_states (
  tenant_id           uuid NOT NULL,
  worker_id           uuid NOT NULL,
  scope_id            uuid NOT NULL,
  -- The revision the directory follows. NULL while nothing is applied.
  applied_revision_id uuid,
  status              text NOT NULL CHECK (status IN ('applied', 'failed')),
  -- When failed: the revision that was not applied and the rule that
  -- stopped it. A rule id, never a path or content.
  failed_revision_id  uuid,
  reason_code         text CHECK (reason_code ~ '^[a-z][a-z0-9_.]{0,63}$'),
  -- Files of the revision that differ in the directory because they were
  -- changed there.
  drift_count         integer NOT NULL DEFAULT 0 CHECK (drift_count BETWEEN 0 AND 100000),
  -- The certificate that reported it.
  cert_fingerprint    bytea NOT NULL CHECK (octet_length(cert_fingerprint) = 32),
  reported_at         timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, worker_id, scope_id),
  FOREIGN KEY (tenant_id, worker_id) REFERENCES workers (tenant_id, id),
  FOREIGN KEY (tenant_id, scope_id) REFERENCES config_scopes (tenant_id, id),
  FOREIGN KEY (tenant_id, scope_id, applied_revision_id) REFERENCES config_revisions (tenant_id, scope_id, id),
  FOREIGN KEY (tenant_id, scope_id, failed_revision_id) REFERENCES config_revisions (tenant_id, scope_id, id),
  CONSTRAINT worker_config_states_failure CHECK (
    (status = 'failed') = (failed_revision_id IS NOT NULL)
    AND (status = 'failed') = (reason_code IS NOT NULL)
  )
);

ALTER TABLE worker_config_states ENABLE ROW LEVEL SECURITY;
ALTER TABLE worker_config_states FORCE ROW LEVEL SECURITY;

-- A state is read through its scope, like a revision: the inner query is
-- under the row security of config_scopes, so the state of a member's own
-- scope is that member's to see and nobody else's.
CREATE POLICY worker_config_states_select ON worker_config_states FOR SELECT USING (
  tenant_id = app_tenant_id() AND app_scope_is_member()
  AND EXISTS (
    SELECT 1 FROM config_scopes s
    WHERE s.tenant_id = worker_config_states.tenant_id AND s.id = worker_config_states.scope_id
  )
);
-- It is written only by presenting a certificate of its Worker that is not
-- revoked, in the scope of the Worker's owner, about a scope that owner
-- reaches. A member cannot write one for a Worker: no state says a Worker
-- applied something unless its certificate was shown.
CREATE POLICY worker_config_states_insert ON worker_config_states FOR INSERT WITH CHECK (
  cert_fingerprint = app_auth_hash()
  AND tenant_id = app_tenant_id() AND app_scope_is_member()
  AND EXISTS (
    SELECT 1 FROM worker_certificates c JOIN workers w ON w.tenant_id = c.tenant_id AND w.id = c.worker_id
    WHERE c.tenant_id = worker_config_states.tenant_id AND c.worker_id = worker_config_states.worker_id
      AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
      AND w.owner_user_id = app_user_id()
  )
  AND EXISTS (
    SELECT 1 FROM config_scopes s
    WHERE s.tenant_id = worker_config_states.tenant_id AND s.id = worker_config_states.scope_id
  )
);
CREATE POLICY worker_config_states_update ON worker_config_states FOR UPDATE
  USING (
    tenant_id = app_tenant_id() AND app_scope_is_member()
    AND EXISTS (
      SELECT 1 FROM worker_certificates c JOIN workers w ON w.tenant_id = c.tenant_id AND w.id = c.worker_id
      WHERE c.tenant_id = worker_config_states.tenant_id AND c.worker_id = worker_config_states.worker_id
        AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
        AND w.owner_user_id = app_user_id()
    )
  )
  WITH CHECK (cert_fingerprint = app_auth_hash());

-- Least privilege: a state cannot be moved to another Worker or scope, or
-- deleted.
GRANT SELECT ON worker_config_states TO aeos_app;
GRANT INSERT (tenant_id, worker_id, scope_id, applied_revision_id, status, failed_revision_id, reason_code,
              drift_count, cert_fingerprint)
  ON worker_config_states TO aeos_app;
GRANT UPDATE (applied_revision_id, status, failed_revision_id, reason_code, drift_count, cert_fingerprint, reported_at)
  ON worker_config_states TO aeos_app;

-- +goose Down
DROP TABLE worker_config_states;
ALTER TABLE config_revisions DROP CONSTRAINT config_revisions_scope_id_key;
