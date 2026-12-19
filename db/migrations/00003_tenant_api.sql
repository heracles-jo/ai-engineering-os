-- +goose Up

-- Tenant API support (ADR-012): the idempotency store for mutations, and
-- the rule that a tenant always keeps an owner.

-- One row per completed mutation, kept for the retention time. The key is
-- scoped to tenant, actor, method and path (api/CONTRACTS.md). request_hash
-- is the SHA-256 of the request body; result is what the mutation returned,
-- replayed when the same request is sent again. It holds resource
-- representations only, never credentials.
CREATE TABLE idempotency_keys (
  tenant_id     uuid NOT NULL REFERENCES tenants (id),
  actor_user_id uuid NOT NULL REFERENCES users (id),
  method        text NOT NULL CHECK (method IN ('POST', 'PUT', 'PATCH', 'DELETE')),
  path          text NOT NULL CHECK (length(path) BETWEEN 1 AND 500),
  key           text NOT NULL CHECK (length(key) BETWEEN 16 AND 128),
  request_hash  bytea NOT NULL CHECK (octet_length(request_hash) = 32),
  result        jsonb NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now(),
  expires_at    timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, actor_user_id, method, path, key),
  CONSTRAINT idempotency_keys_retention CHECK (expires_at <= created_at + interval '24 hours')
);

ALTER TABLE idempotency_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE idempotency_keys FORCE ROW LEVEL SECURITY;

-- A record is reachable only by the actor who made the request, in the
-- tenant it was made in. It cannot be changed, and it can be removed only
-- after it has expired.
CREATE POLICY idempotency_keys_select ON idempotency_keys FOR SELECT
  USING (tenant_id = app_tenant_id() AND actor_user_id = app_user_id() AND app_scope_is_member());
CREATE POLICY idempotency_keys_insert ON idempotency_keys FOR INSERT
  WITH CHECK (tenant_id = app_tenant_id() AND actor_user_id = app_user_id() AND app_scope_is_member());
CREATE POLICY idempotency_keys_delete ON idempotency_keys FOR DELETE
  USING (tenant_id = app_tenant_id() AND actor_user_id = app_user_id() AND app_scope_is_member()
         AND expires_at <= now());

GRANT SELECT, DELETE ON idempotency_keys TO aeos_app;
GRANT INSERT (tenant_id, actor_user_id, method, path, key, request_hash, result, expires_at)
  ON idempotency_keys TO aeos_app;

-- A tenant always has an owner. The first member must be an owner, and the
-- last owner cannot be removed or given another role. The check takes a
-- per-tenant lock so that two owners removing each other at the same time
-- cannot both pass. The lock is the two-key advisory lock (1002, hash of the
-- tenant id); 1002 is this rule's own namespace (internal/tenant uses the
-- same one), so no other lock in the application can collide with it.
-- SECURITY DEFINER: it must count the owners whatever scope the caller has
-- set.
-- +goose StatementBegin
CREATE FUNCTION memberships_keep_an_owner() RETURNS trigger
  LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog
  AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    PERFORM pg_advisory_xact_lock(1002, hashtext(NEW.tenant_id::text));
    IF NEW.role <> 'owner'
       AND NOT EXISTS (SELECT 1 FROM public.memberships m WHERE m.tenant_id = NEW.tenant_id) THEN
      RAISE EXCEPTION 'the first member of a tenant must be its owner'
        USING ERRCODE = 'check_violation', CONSTRAINT = 'memberships_first_owner';
    END IF;
    RETURN NEW;
  END IF;

  IF OLD.role = 'owner' AND (TG_OP = 'DELETE' OR NEW.role <> 'owner') THEN
    PERFORM pg_advisory_xact_lock(1002, hashtext(OLD.tenant_id::text));
    IF NOT EXISTS (SELECT 1 FROM public.memberships m
                   WHERE m.tenant_id = OLD.tenant_id AND m.role = 'owner' AND m.user_id <> OLD.user_id) THEN
      RAISE EXCEPTION 'a tenant must keep at least one owner'
        USING ERRCODE = 'check_violation', CONSTRAINT = 'memberships_last_owner';
    END IF;
  END IF;
  IF TG_OP = 'DELETE' THEN
    RETURN OLD;
  END IF;
  RETURN NEW;
END
$$;
-- +goose StatementEnd

CREATE TRIGGER memberships_keep_an_owner
  BEFORE INSERT OR UPDATE OR DELETE ON memberships
  FOR EACH ROW EXECUTE FUNCTION memberships_keep_an_owner();

-- A membership can change its role and nothing else: it cannot be moved to
-- another tenant or another user.
REVOKE UPDATE ON memberships FROM aeos_app;
GRANT UPDATE (role) ON memberships TO aeos_app;

-- +goose Down
REVOKE UPDATE (role) ON memberships FROM aeos_app;
GRANT UPDATE ON memberships TO aeos_app;
DROP TRIGGER memberships_keep_an_owner ON memberships;
DROP FUNCTION memberships_keep_an_owner();
DROP TABLE idempotency_keys;
