-- +goose Up

-- Worker enrollment and client certificates (ADR-011). No private key is
-- stored here: a Worker's key never leaves the Worker, and the CA key is a
-- file on the Control Plane host. An enrollment code is stored as its
-- SHA-256, a certificate as its fingerprint and the hash of its public key.

CREATE TABLE workers (
  tenant_id     uuid NOT NULL REFERENCES tenants (id),
  id            uuid NOT NULL DEFAULT uuidv7(),
  -- The member who enrolled the Worker. It runs on that person's machine.
  owner_user_id uuid NOT NULL REFERENCES users (id),
  name          text NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
  status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked')),
  created_at    timestamptz NOT NULL DEFAULT now(),
  revoked_at    timestamptz,
  revoked_by    uuid REFERENCES users (id),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT workers_revocation CHECK (
    (status = 'revoked') = (revoked_at IS NOT NULL) AND (status = 'revoked') = (revoked_by IS NOT NULL)
  )
);
CREATE INDEX workers_owner_idx ON workers (tenant_id, owner_user_id);

-- One-time codes a signed-in member issues to enroll a Worker of their own.
CREATE TABLE worker_enrollment_codes (
  code_hash   bytea PRIMARY KEY CHECK (octet_length(code_hash) = 32),
  tenant_id   uuid NOT NULL REFERENCES tenants (id),
  user_id     uuid NOT NULL REFERENCES users (id),
  worker_name text NOT NULL CHECK (length(worker_name) BETWEEN 1 AND 100),
  created_at  timestamptz NOT NULL DEFAULT now(),
  expires_at  timestamptz NOT NULL,
  used_at     timestamptz,
  -- The Worker the code enrolled.
  worker_id   uuid,
  -- The lifetime (enrollment.CodeTTL) holds whoever writes the row.
  CONSTRAINT worker_enrollment_codes_ttl CHECK (expires_at <= created_at + interval '10 minutes'),
  CONSTRAINT worker_enrollment_codes_use CHECK ((used_at IS NULL) = (worker_id IS NULL))
);
CREATE INDEX worker_enrollment_codes_issuer_idx ON worker_enrollment_codes (tenant_id, user_id);

-- The registry of issued certificates. A certificate that is not here is
-- refused even when its signature verifies, so a stolen CA key alone does
-- not make a usable certificate.
CREATE TABLE worker_certificates (
  -- SHA-256 of the DER certificate.
  fingerprint        bytea PRIMARY KEY CHECK (octet_length(fingerprint) = 32),
  tenant_id          uuid NOT NULL,
  worker_id          uuid NOT NULL,
  serial             bytea NOT NULL UNIQUE CHECK (octet_length(serial) BETWEEN 1 AND 20),
  -- SHA-256 of the SubjectPublicKeyInfo. A key is certified once: a Worker
  -- makes a new key for every certificate.
  public_key_hash    bytea NOT NULL UNIQUE CHECK (octet_length(public_key_hash) = 32),
  -- SHA-256 of the DER certificate of the CA that signed it.
  issuer_fingerprint bytea NOT NULL CHECK (octet_length(issuer_fingerprint) = 32),
  not_before         timestamptz NOT NULL,
  not_after          timestamptz NOT NULL,
  issued_at          timestamptz NOT NULL DEFAULT now(),
  revoked_at         timestamptz,
  FOREIGN KEY (tenant_id, worker_id) REFERENCES workers (tenant_id, id),
  -- The lifetime (enrollment.CertificateLifetime) holds whoever writes the row.
  -- Hours, not days: "7 days" is calendar days in the session time zone and
  -- is an hour short across a daylight saving change.
  CONSTRAINT worker_certificates_lifetime CHECK (not_before < not_after AND not_after <= issued_at + interval '168 hours')
);
CREATE INDEX worker_certificates_worker_idx ON worker_certificates (tenant_id, worker_id);

ALTER TABLE workers                 ENABLE ROW LEVEL SECURITY;
ALTER TABLE workers                 FORCE ROW LEVEL SECURITY;
ALTER TABLE worker_enrollment_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE worker_enrollment_codes FORCE ROW LEVEL SECURITY;
ALTER TABLE worker_certificates     ENABLE ROW LEVEL SECURITY;
ALTER TABLE worker_certificates     FORCE ROW LEVEL SECURITY;

-- A certificate is reachable in the scope of its tenant, or by presenting it
-- (app.auth_hash holds its fingerprint): the connection check has no scope
-- yet when a Worker connects.
CREATE POLICY worker_certificates_select ON worker_certificates FOR SELECT USING (
  fingerprint = app_auth_hash() OR (tenant_id = app_tenant_id() AND app_scope_is_member())
);
CREATE POLICY worker_certificates_insert ON worker_certificates FOR INSERT
  WITH CHECK (tenant_id = app_tenant_id() AND app_scope_is_member());
-- A revoked certificate cannot be updated, so it cannot be brought back.
CREATE POLICY worker_certificates_update ON worker_certificates FOR UPDATE
  USING (revoked_at IS NULL AND tenant_id = app_tenant_id() AND app_scope_is_member())
  WITH CHECK (tenant_id = app_tenant_id() AND app_scope_is_member());

-- A Worker is reachable in the scope of its tenant, or by presenting one of
-- its certificates. It is created by its owner and, once revoked, cannot be
-- updated again.
CREATE POLICY workers_select ON workers FOR SELECT USING (
  (tenant_id = app_tenant_id() AND app_scope_is_member())
  OR EXISTS (
    SELECT 1 FROM worker_certificates c
    WHERE c.tenant_id = workers.tenant_id AND c.worker_id = workers.id AND c.fingerprint = app_auth_hash()
  )
);
CREATE POLICY workers_insert ON workers FOR INSERT
  WITH CHECK (tenant_id = app_tenant_id() AND owner_user_id = app_user_id() AND app_scope_is_member());
CREATE POLICY workers_update ON workers FOR UPDATE
  USING (status = 'active' AND tenant_id = app_tenant_id() AND app_scope_is_member())
  WITH CHECK (
    tenant_id = app_tenant_id() AND app_scope_is_member()
    AND (revoked_by IS NULL OR revoked_by = app_user_id())
  );

-- A code is reachable by presenting it, or by its issuer. It is redeemed by
-- presenting it, once. The issuer may clear their own dead codes.
CREATE POLICY worker_enrollment_codes_select ON worker_enrollment_codes FOR SELECT USING (
  code_hash = app_auth_hash()
  OR (tenant_id = app_tenant_id() AND user_id = app_user_id() AND app_scope_is_member())
);
CREATE POLICY worker_enrollment_codes_insert ON worker_enrollment_codes FOR INSERT
  WITH CHECK (tenant_id = app_tenant_id() AND user_id = app_user_id() AND app_scope_is_member());
CREATE POLICY worker_enrollment_codes_update ON worker_enrollment_codes FOR UPDATE
  USING (code_hash = app_auth_hash() AND used_at IS NULL)
  WITH CHECK (code_hash = app_auth_hash());
CREATE POLICY worker_enrollment_codes_delete ON worker_enrollment_codes FOR DELETE USING (
  tenant_id = app_tenant_id() AND user_id = app_user_id() AND app_scope_is_member()
  AND (used_at IS NOT NULL OR expires_at <= now())
);

-- Least privilege. A Worker's tenant, owner and name, a code's issuer and
-- lifetime and everything in a certificate row except its revocation cannot
-- be rewritten. Workers and certificates are never deleted.
--
-- As in ADR-006 and ADR-012 the database does not judge roles: which member
-- may revoke whose Worker is decided in Go (internal/enrollment).
GRANT SELECT ON workers, worker_enrollment_codes, worker_certificates TO aeos_app;
GRANT INSERT (tenant_id, id, owner_user_id, name) ON workers TO aeos_app;
GRANT UPDATE (status, revoked_at, revoked_by) ON workers TO aeos_app;
GRANT INSERT (code_hash, tenant_id, user_id, worker_name, expires_at) ON worker_enrollment_codes TO aeos_app;
GRANT UPDATE (used_at, worker_id) ON worker_enrollment_codes TO aeos_app;
GRANT DELETE ON worker_enrollment_codes TO aeos_app;
GRANT INSERT (fingerprint, tenant_id, worker_id, serial, public_key_hash, issuer_fingerprint, not_before, not_after)
  ON worker_certificates TO aeos_app;
GRANT UPDATE (revoked_at) ON worker_certificates TO aeos_app;

-- +goose Down
DROP TABLE worker_certificates, worker_enrollment_codes, workers;
