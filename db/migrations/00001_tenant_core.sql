-- +goose Up

-- Application role. Deployment provisions login roles and grants them
-- membership in aeos_app. It must never own tables, be superuser or hold
-- BYPASSRLS: PostgreSQL skips row security for those (ADR-006).
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'aeos_app') THEN
    CREATE ROLE aeos_app NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
  END IF;
END
$$;
-- +goose StatementEnd

-- Request scope, set per transaction with set_config(..., true) from
-- authenticated claims. Unset or empty means NULL, which matches no row.
CREATE FUNCTION app_tenant_id() RETURNS uuid LANGUAGE sql STABLE
  AS $$ SELECT NULLIF(current_setting('app.tenant_id', true), '')::uuid $$;
CREATE FUNCTION app_user_id() RETURNS uuid LANGUAGE sql STABLE
  AS $$ SELECT NULLIF(current_setting('app.user_id', true), '')::uuid $$;
CREATE FUNCTION app_subject() RETURNS text LANGUAGE sql STABLE
  AS $$ SELECT NULLIF(current_setting('app.subject', true), '') $$;

CREATE TABLE users (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  -- Identity provider subject. An identifier, not a credential.
  subject      text NOT NULL UNIQUE CHECK (length(subject) BETWEEN 1 AND 255),
  display_name text NOT NULL CHECK (length(display_name) BETWEEN 1 AND 200),
  status       text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
  version      bigint NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tenants (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  type              text NOT NULL CHECK (type IN ('personal', 'organization')),
  status            text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
  name              text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
  -- Exactly one personal tenant per user.
  personal_owner_id uuid UNIQUE REFERENCES users (id),
  version           bigint NOT NULL DEFAULT 1,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  CHECK ((type = 'personal') = (personal_owner_id IS NOT NULL))
);

CREATE TABLE memberships (
  tenant_id  uuid NOT NULL REFERENCES tenants (id),
  user_id    uuid NOT NULL REFERENCES users (id),
  role       text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, user_id)
);
CREATE INDEX memberships_user_id_idx ON memberships (user_id);

CREATE TABLE projects (
  tenant_id      uuid NOT NULL REFERENCES tenants (id),
  id             uuid NOT NULL DEFAULT uuidv7(),
  name           text NOT NULL CHECK (length(name) BETWEEN 1 AND 200),
  classification text NOT NULL DEFAULT 'INTERNAL'
    CHECK (classification IN ('PUBLIC', 'INTERNAL', 'CONFIDENTIAL', 'RESTRICTED')),
  version        bigint NOT NULL DEFAULT 1,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id),
  UNIQUE (tenant_id, name)
);

CREATE TABLE audit_log (
  tenant_id     uuid NOT NULL REFERENCES tenants (id),
  id            uuid NOT NULL DEFAULT uuidv7(),
  actor_user_id uuid REFERENCES users (id),
  action        text NOT NULL CHECK (length(action) BETWEEN 1 AND 100),
  target        text NOT NULL CHECK (length(target) BETWEEN 1 AND 500),
  created_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX audit_log_tenant_created_idx ON audit_log (tenant_id, created_at);

-- Membership checks used inside policies. SECURITY DEFINER so they read
-- memberships as the table owner; calling them from the memberships policies
-- themselves would otherwise recurse. They take no arguments and only answer
-- for the current scope.
CREATE FUNCTION app_scope_is_member() RETURNS boolean
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
  AS $$ SELECT EXISTS (SELECT 1 FROM public.memberships m WHERE m.tenant_id = public.app_tenant_id() AND m.user_id = public.app_user_id()) $$;
CREATE FUNCTION app_tenant_has_members() RETURNS boolean
  LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog
  AS $$ SELECT EXISTS (SELECT 1 FROM public.memberships m WHERE m.tenant_id = public.app_tenant_id()) $$;
REVOKE ALL ON FUNCTION app_scope_is_member(), app_tenant_has_members() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION app_scope_is_member(), app_tenant_has_members() TO aeos_app;

-- Row security. FORCE also subjects the table owner. memberships is not
-- forced because the owner-run functions above must read it.
ALTER TABLE users       ENABLE ROW LEVEL SECURITY;
ALTER TABLE users       FORCE ROW LEVEL SECURITY;
ALTER TABLE tenants     ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenants     FORCE ROW LEVEL SECURITY;
ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE projects    ENABLE ROW LEVEL SECURITY;
ALTER TABLE projects    FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_log   ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_log   FORCE ROW LEVEL SECURITY;

-- users: yourself, or people who share the tenant you are scoped to.
CREATE POLICY users_select ON users FOR SELECT USING (
  id = app_user_id()
  OR subject = app_subject()
  OR EXISTS (
    SELECT 1 FROM memberships m
    WHERE m.user_id = users.id AND m.tenant_id = app_tenant_id() AND app_scope_is_member()
  )
);
CREATE POLICY users_insert ON users FOR INSERT
  WITH CHECK (id = app_user_id() AND subject = app_subject());
CREATE POLICY users_update ON users FOR UPDATE
  USING (id = app_user_id()) WITH CHECK (id = app_user_id());

-- tenants: the ones you belong to. No DELETE policy: tenants are closed, not removed.
CREATE POLICY tenants_select ON tenants FOR SELECT USING (
  personal_owner_id = app_user_id()
  OR EXISTS (SELECT 1 FROM memberships m WHERE m.tenant_id = tenants.id AND m.user_id = app_user_id())
);
CREATE POLICY tenants_insert ON tenants FOR INSERT WITH CHECK (
  id = app_tenant_id() AND (personal_owner_id IS NULL OR personal_owner_id = app_user_id())
);
CREATE POLICY tenants_update ON tenants FOR UPDATE
  USING (id = app_tenant_id() AND app_scope_is_member())
  WITH CHECK (id = app_tenant_id() AND app_scope_is_member());

-- memberships: your own rows, or rows of the tenant you are a member of.
-- The first membership of a new tenant may only be the creator's own.
CREATE POLICY memberships_select ON memberships FOR SELECT USING (
  user_id = app_user_id() OR (tenant_id = app_tenant_id() AND app_scope_is_member())
);
CREATE POLICY memberships_insert ON memberships FOR INSERT WITH CHECK (
  tenant_id = app_tenant_id()
  AND (app_scope_is_member() OR (user_id = app_user_id() AND NOT app_tenant_has_members()))
);
CREATE POLICY memberships_update ON memberships FOR UPDATE
  USING (tenant_id = app_tenant_id() AND app_scope_is_member())
  WITH CHECK (tenant_id = app_tenant_id() AND app_scope_is_member());
CREATE POLICY memberships_delete ON memberships FOR DELETE
  USING (tenant_id = app_tenant_id() AND app_scope_is_member());

-- Tenant-owned data: scoped tenant only, and only for its members.
CREATE POLICY projects_all ON projects
  USING (tenant_id = app_tenant_id() AND app_scope_is_member())
  WITH CHECK (tenant_id = app_tenant_id() AND app_scope_is_member());

CREATE POLICY audit_log_select ON audit_log FOR SELECT
  USING (tenant_id = app_tenant_id() AND app_scope_is_member());
CREATE POLICY audit_log_insert ON audit_log FOR INSERT
  WITH CHECK (tenant_id = app_tenant_id() AND app_scope_is_member());

-- Least privilege. Identity columns (users.subject, tenants.type,
-- tenants.personal_owner_id) cannot be rewritten by the application, and
-- audit_log is append-only for it.
GRANT SELECT, INSERT ON users, tenants TO aeos_app;
GRANT UPDATE (display_name, version, updated_at) ON users TO aeos_app;
GRANT UPDATE (name, status, version, updated_at) ON tenants TO aeos_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON memberships, projects TO aeos_app;
GRANT SELECT, INSERT ON audit_log TO aeos_app;

-- +goose Down
DROP TABLE audit_log, projects, memberships, tenants, users;
DROP FUNCTION app_tenant_has_members(), app_scope_is_member(), app_subject(), app_user_id(), app_tenant_id();
-- The aeos_app role is cluster-wide and is left in place.
