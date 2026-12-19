-- +goose Up

-- Versioned configuration (ADR-014). The content of a revision is a commit
-- in a Git repository on the Control Plane host; these tables hold the
-- order of the revisions and the Control Plane's signature on each. No
-- content and no key is stored here.

-- A scope is one line of revisions. A tenant has one shared scope, and each
-- member has one of their own in it.
CREATE TABLE config_scopes (
  tenant_id     uuid NOT NULL REFERENCES tenants (id),
  id            uuid NOT NULL DEFAULT uuidv7(),
  kind          text NOT NULL CHECK (kind IN ('user', 'tenant')),
  -- Whose scope it is. The shared scope has no owner.
  owner_user_id uuid REFERENCES users (id),
  created_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT config_scopes_owner CHECK ((kind = 'user') = (owner_user_id IS NOT NULL))
);
CREATE UNIQUE INDEX config_scopes_tenant_key ON config_scopes (tenant_id) WHERE kind = 'tenant';
CREATE UNIQUE INDEX config_scopes_user_key ON config_scopes (tenant_id, owner_user_id) WHERE kind = 'user';

-- The revisions of a scope are numbered 1, 2, 3 and so on. The primary key
-- and the reference of each revision to the one before it are the
-- compare-and-swap: a number is taken once, none is skipped and the line
-- never forks, whoever writes the row. The head of a scope is its highest
-- number.
CREATE TABLE config_revisions (
  tenant_id      uuid NOT NULL,
  scope_id       uuid NOT NULL,
  seq            bigint NOT NULL CHECK (seq >= 1),
  -- seq - 1. The first revision has none.
  parent_seq     bigint,
  id             uuid NOT NULL DEFAULT uuidv7(),
  git_commit     text NOT NULL CHECK (git_commit ~ '^[0-9a-f]{40}$'),
  -- SHA-256 of the manifest file in the commit.
  manifest_hash  bytea NOT NULL CHECK (octet_length(manifest_hash) = 32),
  -- The rules the revision was accepted under.
  policy_version text NOT NULL CHECK (length(policy_version) BETWEEN 1 AND 32),
  -- The Control Plane's Ed25519 signature on the revision record, and the
  -- id of the key that made it.
  key_id         text NOT NULL CHECK (key_id ~ '^sha256:[0-9a-f]{64}$'),
  signature      bytea NOT NULL CHECK (octet_length(signature) = 64),
  created_by     uuid NOT NULL REFERENCES users (id),
  created_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, scope_id, seq),
  UNIQUE (tenant_id, id),
  UNIQUE (tenant_id, scope_id, git_commit),
  FOREIGN KEY (tenant_id, scope_id) REFERENCES config_scopes (tenant_id, id),
  FOREIGN KEY (tenant_id, scope_id, parent_seq) REFERENCES config_revisions (tenant_id, scope_id, seq),
  -- IS NOT DISTINCT FROM, not =: a comparison with NULL is neither true nor
  -- false, and a CHECK lets through what is not false. Written with =, a
  -- revision 7 without a parent would pass, and the reference above does
  -- not look at a parent that is NULL.
  CONSTRAINT config_revisions_chain CHECK (parent_seq IS NOT DISTINCT FROM NULLIF(seq - 1, 0))
);

ALTER TABLE config_scopes    ENABLE ROW LEVEL SECURITY;
ALTER TABLE config_scopes    FORCE ROW LEVEL SECURITY;
ALTER TABLE config_revisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE config_revisions FORCE ROW LEVEL SECURITY;

-- The shared scope is reachable by every member of the tenant. A member's
-- own scope is reachable by that member only: not by an owner or an admin.
CREATE POLICY config_scopes_select ON config_scopes FOR SELECT USING (
  tenant_id = app_tenant_id() AND app_scope_is_member()
  AND (kind = 'tenant' OR owner_user_id = app_user_id())
);
CREATE POLICY config_scopes_insert ON config_scopes FOR INSERT WITH CHECK (
  tenant_id = app_tenant_id() AND app_scope_is_member()
  AND (kind = 'tenant' OR owner_user_id = app_user_id())
);

-- A revision is reachable through its scope: the inner query is itself
-- under the row security of config_scopes.
CREATE POLICY config_revisions_select ON config_revisions FOR SELECT USING (
  tenant_id = app_tenant_id() AND app_scope_is_member()
  AND EXISTS (
    SELECT 1 FROM config_scopes s
    WHERE s.tenant_id = config_revisions.tenant_id AND s.id = config_revisions.scope_id
  )
);
CREATE POLICY config_revisions_insert ON config_revisions FOR INSERT WITH CHECK (
  tenant_id = app_tenant_id() AND app_scope_is_member() AND created_by = app_user_id()
  AND EXISTS (
    SELECT 1 FROM config_scopes s
    WHERE s.tenant_id = config_revisions.tenant_id AND s.id = config_revisions.scope_id
  )
);

-- Least privilege: scopes and revisions are added and never changed or
-- removed.
--
-- As in ADR-006 and ADR-012 the database does not judge roles: that only an
-- owner or an admin publishes to the shared scope is decided in Go
-- (internal/configrepo). What the database cannot be made to accept from
-- anyone is a second revision with a number that is taken, or one that does
-- not follow the one before it.
GRANT SELECT ON config_scopes, config_revisions TO aeos_app;
GRANT INSERT (tenant_id, kind, owner_user_id) ON config_scopes TO aeos_app;
GRANT INSERT (tenant_id, scope_id, seq, parent_seq, id, git_commit, manifest_hash, policy_version,
              key_id, signature, created_by)
  ON config_revisions TO aeos_app;

-- +goose Down
DROP TABLE config_revisions, config_scopes;
