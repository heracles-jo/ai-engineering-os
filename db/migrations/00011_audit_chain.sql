-- +goose Up
-- ADR-024. Do not rewrite historical rows or give the application a way to
-- write a link. AFTER INSERT also covers INSERT ... ON CONFLICT DO NOTHING:
-- only rows actually inserted advance the chain.
LOCK TABLE audit_log IN SHARE ROW EXCLUSIVE MODE;
CREATE TABLE audit_heads (
  tenant_id uuid PRIMARY KEY REFERENCES tenants(id),
  seq bigint NOT NULL CHECK (seq >= 0),
  digest bytea NOT NULL CHECK (octet_length(digest) = 32)
);
CREATE TABLE audit_links (
  tenant_id uuid NOT NULL,
  id uuid NOT NULL,
  seq bigint NOT NULL CHECK (seq > 0),
  digest bytea NOT NULL CHECK (octet_length(digest) = 32),
  PRIMARY KEY (tenant_id, seq),
  UNIQUE (tenant_id, id),
  FOREIGN KEY (tenant_id, id) REFERENCES audit_log(tenant_id, id)
);

-- Fixed-width binary fields, explicit actor presence, UTF-8 text hashes.
-- No DateStyle, timezone, locale or delimiter dependence.
-- +goose StatementBegin
CREATE FUNCTION audit_row_hash(r audit_log) RETURNS bytea
  LANGUAGE sql IMMUTABLE STRICT SET search_path = pg_catalog
  AS $$
    SELECT sha256(uuid_send(r.tenant_id) || uuid_send(r.id)
      || CASE WHEN r.actor_user_id IS NULL THEN decode('00','hex')
              ELSE decode('01','hex') || uuid_send(r.actor_user_id) END
      || timestamptz_send(r.created_at)
      || sha256(convert_to(r.action,'UTF8')) || sha256(convert_to(r.target,'UTF8')))
  $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION audit_row_hash(audit_log) FROM PUBLIC;

-- +goose StatementBegin
CREATE FUNCTION audit_append(r audit_log) RETURNS void
  LANGUAGE plpgsql SET search_path = pg_catalog
AS $$
DECLARE n bigint;
        h bytea;
BEGIN
  INSERT INTO public.audit_heads(tenant_id,seq,digest)
    VALUES (r.tenant_id,0,decode(repeat('00',32),'hex'))
    ON CONFLICT (tenant_id) DO NOTHING;
  UPDATE public.audit_heads
     SET seq = seq + 1, digest = sha256(digest || int8send(seq + 1) || public.audit_row_hash(r))
   WHERE tenant_id = r.tenant_id RETURNING seq,digest INTO STRICT n,h;
  INSERT INTO public.audit_links (tenant_id,id,seq,digest) VALUES (r.tenant_id,r.id,n,h);
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION audit_append(audit_log) FROM PUBLIC;

-- Only in this migration transaction, under the table lock. The owner is
-- ordinarily subject to FORCE RLS too.
CREATE POLICY audit_backfill ON audit_log FOR SELECT TO CURRENT_USER USING (true);
-- +goose StatementBegin
DO $$
DECLARE r public.audit_log;
BEGIN
  FOR r IN SELECT * FROM public.audit_log ORDER BY tenant_id,created_at,id LOOP
    PERFORM public.audit_append(r);
  END LOOP;
END
$$;
-- +goose StatementEnd
DROP POLICY audit_backfill ON audit_log;

ALTER TABLE audit_heads ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_heads FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_links ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_links FORCE ROW LEVEL SECURITY;
CREATE POLICY audit_heads_owner ON audit_heads TO CURRENT_USER
  USING (tenant_id = app_tenant_id() AND app_scope_is_member());
CREATE POLICY audit_links_owner ON audit_links TO CURRENT_USER
  USING (tenant_id = app_tenant_id() AND app_scope_is_member());

-- +goose StatementBegin
CREATE FUNCTION audit_inserted() RETURNS trigger
  LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog
AS $$
BEGIN
  PERFORM public.audit_append(NEW);
  RETURN NULL;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION audit_inserted() FROM PUBLIC;
CREATE TRIGGER audit_inserted AFTER INSERT ON audit_log
  FOR EACH ROW EXECUTE FUNCTION audit_inserted();

-- An optional correlation reference from the enrollment REST request.
-- Existing clients need no change. No new privileges on workers.
ALTER TABLE workers ADD COLUMN enrollment_trace text NOT NULL DEFAULT '';
ALTER TABLE workers ALTER COLUMN enrollment_trace SET DEFAULT coalesce(current_setting('app.enrollment_trace', true),'');
ALTER TABLE workers ADD CONSTRAINT workers_trace_format CHECK
  (enrollment_trace = '' OR enrollment_trace ~ '^[0-9a-f]{32}/[0-9a-f]{16}$');

-- +goose Down
ALTER TABLE workers DROP COLUMN enrollment_trace;
DROP TRIGGER audit_inserted ON audit_log;
DROP FUNCTION audit_inserted();
DROP FUNCTION audit_append(audit_log);
DROP FUNCTION audit_row_hash(audit_log);
DROP TABLE audit_links, audit_heads;
