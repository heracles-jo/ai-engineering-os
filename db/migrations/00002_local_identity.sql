-- +goose Up

-- Local identity and sessions (ADR-010). These tables hold verifiers and
-- hashes only: a passphrase, a setup code or a session token is never stored.

-- SHA-256 of the setup code or session token the current transaction
-- presents, set with set_config('app.auth_hash', <hex>, true). A row keyed by
-- such a hash is visible only to a caller that already knows the value.
CREATE FUNCTION app_auth_hash() RETURNS bytea LANGUAGE sql STABLE
  AS $$ SELECT decode(NULLIF(current_setting('app.auth_hash', true), ''), 'hex') $$;

CREATE TABLE local_credentials (
  user_id         uuid PRIMARY KEY REFERENCES users (id),
  -- argon2id verifier in PHC string format.
  passphrase_hash text NOT NULL CHECK (passphrase_hash LIKE '$argon2id$%'),
  failed_attempts integer NOT NULL DEFAULT 0 CHECK (failed_attempts >= 0),
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);

-- One-time codes issued by the operator on the host. 'bootstrap' creates the
-- first identity, 'reset' replaces the passphrase of an existing one.
CREATE TABLE setup_codes (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  code_hash  bytea NOT NULL UNIQUE CHECK (octet_length(code_hash) = 32),
  purpose    text NOT NULL CHECK (purpose IN ('bootstrap', 'reset')),
  user_id    uuid REFERENCES users (id),
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((purpose = 'reset') = (user_id IS NOT NULL))
);
-- The first identity is created once. A second bootstrap code cannot be
-- redeemed, whoever inserted it.
CREATE UNIQUE INDEX setup_codes_single_bootstrap_idx ON setup_codes (purpose)
  WHERE purpose = 'bootstrap' AND used_at IS NOT NULL;

CREATE TABLE sessions (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  token_hash   bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
  user_id      uuid NOT NULL REFERENCES users (id),
  -- The tenant the session acts in. Membership is checked on every request.
  tenant_id    uuid NOT NULL REFERENCES tenants (id),
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_seen_at timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,
  revoked_at   timestamptz,
  -- The absolute timeout (identity.AbsoluteTimeout) holds whoever writes the row.
  CONSTRAINT sessions_absolute_timeout CHECK (expires_at <= created_at + interval '12 hours')
);
CREATE INDEX sessions_user_id_idx ON sessions (user_id);

ALTER TABLE local_credentials ENABLE ROW LEVEL SECURITY;
ALTER TABLE local_credentials FORCE ROW LEVEL SECURITY;
ALTER TABLE sessions          ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions          FORCE ROW LEVEL SECURITY;
-- setup_codes is not forced: the operator CLI manages it as the table owner.
-- The application role is still bound by the policies below.
ALTER TABLE setup_codes       ENABLE ROW LEVEL SECURITY;

-- A credential is reachable only in the scope of its own user.
CREATE POLICY local_credentials_select ON local_credentials FOR SELECT
  USING (user_id = app_user_id());
CREATE POLICY local_credentials_insert ON local_credentials FOR INSERT
  WITH CHECK (user_id = app_user_id());
CREATE POLICY local_credentials_update ON local_credentials FOR UPDATE
  USING (user_id = app_user_id()) WITH CHECK (user_id = app_user_id());

-- A code is reachable only by presenting it. The application cannot list
-- codes and has no privilege to create them.
CREATE POLICY setup_codes_select ON setup_codes FOR SELECT
  USING (code_hash = app_auth_hash());
CREATE POLICY setup_codes_update ON setup_codes FOR UPDATE
  USING (code_hash = app_auth_hash()) WITH CHECK (code_hash = app_auth_hash());

-- A session is reachable by presenting its token, or in the scope of its
-- user. It can only be created for a tenant the user belongs to.
CREATE POLICY sessions_select ON sessions FOR SELECT
  USING (token_hash = app_auth_hash() OR user_id = app_user_id());
CREATE POLICY sessions_insert ON sessions FOR INSERT WITH CHECK (
  user_id = app_user_id()
  AND EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = sessions.tenant_id AND m.user_id = app_user_id())
);
-- A revoked session cannot be updated, so it cannot be brought back.
CREATE POLICY sessions_update ON sessions FOR UPDATE
  USING (revoked_at IS NULL AND (token_hash = app_auth_hash() OR user_id = app_user_id()))
  WITH CHECK (token_hash = app_auth_hash() OR user_id = app_user_id());

-- Least privilege. No DELETE anywhere; a session ends by revocation or
-- expiry, and its owner, token hash and tenant cannot be rewritten. A new
-- session takes created_at, last_seen_at and revoked_at from the defaults.
--
-- These policies guard against application mistakes: a query without a
-- scope, or with the scope of another user, reaches nothing. They do not
-- stop someone who can run arbitrary SQL as the application role, because
-- that role sets app.user_id itself (ADR-006, ADR-010).
GRANT SELECT, INSERT ON local_credentials TO aeos_app;
GRANT UPDATE (passphrase_hash, failed_attempts, locked_until, updated_at) ON local_credentials TO aeos_app;
GRANT SELECT ON setup_codes TO aeos_app;
GRANT UPDATE (used_at) ON setup_codes TO aeos_app;
GRANT SELECT ON sessions TO aeos_app;
GRANT INSERT (token_hash, user_id, tenant_id, expires_at) ON sessions TO aeos_app;
GRANT UPDATE (last_seen_at, revoked_at) ON sessions TO aeos_app;

-- +goose Down
DROP TABLE sessions, setup_codes, local_credentials;
DROP FUNCTION app_auth_hash();
