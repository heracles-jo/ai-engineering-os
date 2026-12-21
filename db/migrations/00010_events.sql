-- +goose Up

-- Events (ADR-019): what changed in a tenant, kept for a while so that a
-- browser that was cut off can be told what it missed (GET /v1/events).
-- An event is a notice. The state it speaks of lives in the tables it was
-- written with, in the same transaction; nothing is rebuilt from events,
-- and they are not the audit log.

-- One row for the whole database: the name of this run of event numbers.
-- Every place a reader is given carries it (the id of a message of GET
-- /v1/events). When the numbers cannot be trusted to go on from where a
-- reader left them (this migration taken down and up, a database restored
-- from a backup: docs/runbooks/RECOVERY.md), the run gets another name,
-- and a reader that names a place of the run before is told to read the
-- state again instead of being answered from this one. It is one name for
-- all tenants, so that it also covers a tenant that had no event yet.
CREATE TABLE event_epoch (
  single boolean PRIMARY KEY DEFAULT true CHECK (single),
  id     uuid NOT NULL DEFAULT gen_random_uuid()
);
INSERT INTO event_epoch DEFAULT VALUES;

-- One row per tenant that has had an event: the number of its newest
-- event, and the number below which events are no longer kept. Writing an
-- event takes this row's lock until the transaction ends, so the events of
-- a tenant are numbered in the order they commit and without a gap: a
-- reader that has seen number n has seen everything up to n.
CREATE TABLE event_streams (
  tenant_id uuid PRIMARY KEY REFERENCES tenants (id),
  last_seq  bigint NOT NULL DEFAULT 0 CHECK (last_seq >= 0),
  -- Events numbered floor_seq or lower are gone.
  floor_seq bigint NOT NULL DEFAULT 0 CHECK (floor_seq >= 0 AND floor_seq <= last_seq)
);

CREATE TABLE events (
  tenant_id    uuid NOT NULL REFERENCES tenants (id),
  seq          bigint NOT NULL CHECK (seq > 0),
  id           uuid NOT NULL,
  type         text NOT NULL CHECK (type ~ '^[a-z]+\.[a-z_]+$' AND length(type) <= 64),
  -- What the event is about, as "<kind>:<uuid>".
  aggregate_id text NOT NULL CHECK (aggregate_id ~ '^[a-z_]+:[0-9a-f-]{36}$'),
  -- Who is told. 'members': every member of the tenant. 'user': one
  -- member and nobody else. 'user_and_managers': that member, and the
  -- members whose role manages what the event is about.
  audience         text NOT NULL CHECK (audience IN ('members', 'user', 'user_and_managers')),
  audience_user_id uuid REFERENCES users (id),
  trace_id     text NOT NULL DEFAULT '' CHECK (length(trace_id) <= 64),
  -- References and counts. No content, no path, no secret. The
  -- application keeps it to 2048 bytes of compact JSON; the bound here is
  -- wider because jsonb is spelled with a space after each ':' and ','.
  data         jsonb NOT NULL DEFAULT '{}'::jsonb
               CHECK (jsonb_typeof(data) = 'object' AND octet_length(data::text) <= 4096),
  occurred_at  timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, seq),
  CONSTRAINT events_audience_names_a_user CHECK ((audience = 'members') = (audience_user_id IS NULL))
);

-- The number, the id and the time of an event are the database's, whatever
-- the insert says. The last 1000 events of a tenant are kept; the one that
-- falls out is removed here, so no job has to. Every session listening on
-- aeos_events is told the tenant has something new when the transaction
-- commits: the notice carries the tenant's id and nothing of the event.
-- PostgreSQL has no permission on listening: any role that can connect to
-- this database learns from the notices which tenant had an event and when
-- (ADR-019, limit 12). That is accepted on one condition, which this
-- migration does not enforce: that only the application's login and the
-- owner can connect (docs/runbooks/RECOVERY.md).
--
-- SECURITY DEFINER: the application role cannot write event_streams and
-- cannot delete events; this function does, as the owner of the tables.
-- Row security is forced on both tables, so the owner is under it too. The
-- owner's own policies (below) hold only while app.events_assign is 'on',
-- and this function sets that for its own statements and clears it before
-- it returns: an owner that connects and sets no such thing sees nothing.
-- +goose StatementBegin
CREATE FUNCTION events_assign() RETURNS trigger
  LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog
AS $$
DECLARE
  keep CONSTANT bigint := 1000;
BEGIN
  PERFORM set_config('app.events_assign', 'on', true);
  INSERT INTO public.event_streams AS s (tenant_id, last_seq) VALUES (NEW.tenant_id, 1)
  ON CONFLICT (tenant_id) DO UPDATE
    SET last_seq = s.last_seq + 1, floor_seq = GREATEST(s.floor_seq, s.last_seq + 1 - keep)
  RETURNING s.last_seq INTO NEW.seq;
  NEW.id := uuidv7();
  NEW.occurred_at := clock_timestamp();
  DELETE FROM public.events e WHERE e.tenant_id = NEW.tenant_id AND e.seq <= NEW.seq - keep;
  PERFORM pg_notify('aeos_events', NEW.tenant_id::text);
  PERFORM set_config('app.events_assign', 'off', true);
  RETURN NEW;
END
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION events_assign() FROM PUBLIC;

CREATE TRIGGER events_assign BEFORE INSERT ON events
  FOR EACH ROW EXECUTE FUNCTION events_assign();

ALTER TABLE event_epoch   ENABLE ROW LEVEL SECURITY;
ALTER TABLE event_epoch   FORCE ROW LEVEL SECURITY;
ALTER TABLE event_streams ENABLE ROW LEVEL SECURITY;
ALTER TABLE event_streams FORCE ROW LEVEL SECURITY;
ALTER TABLE events        ENABLE ROW LEVEL SECURITY;
ALTER TABLE events        FORCE ROW LEVEL SECURITY;

-- What events_assign() does as the owner: it moves the number of a stream
-- and removes the events that fall out. CURRENT_USER is the role that runs
-- this migration, the owner of the tables; the policies are for that role
-- alone, so the setting gives the application role nothing.
CREATE POLICY event_streams_assign ON event_streams FOR ALL TO CURRENT_USER
  USING (current_setting('app.events_assign', true) = 'on')
  WITH CHECK (current_setting('app.events_assign', true) = 'on');
CREATE POLICY events_assign ON events FOR ALL TO CURRENT_USER
  USING (current_setting('app.events_assign', true) = 'on')
  WITH CHECK (current_setting('app.events_assign', true) = 'on');

-- The name of the run is no tenant's and says nothing of any: whoever may
-- read events reads it. The owner renews it by hand, under the setting.
CREATE POLICY event_epoch_select ON event_epoch FOR SELECT USING (true);
CREATE POLICY event_epoch_assign ON event_epoch FOR ALL TO CURRENT_USER
  USING (current_setting('app.events_assign', true) = 'on')
  WITH CHECK (current_setting('app.events_assign', true) = 'on');

CREATE POLICY event_streams_select ON event_streams FOR SELECT
  USING (tenant_id = app_tenant_id() AND app_scope_is_member());

-- An event is read in the scope of its tenant by a member. One that is for
-- one member only is read by nobody else. Which of the others a member's
-- role lets them see is the application's answer (as for the list of
-- Workers): the role table is not in the database.
CREATE POLICY events_select ON events FOR SELECT USING (
  tenant_id = app_tenant_id() AND app_scope_is_member()
  AND (audience <> 'user' OR audience_user_id = app_user_id())
);

-- An event is written in the scope of its tenant by a member, with what
-- the event is about. A stream of a Worker has no such scope: it writes,
-- by presenting a certificate of the Worker that is not revoked, that this
-- Worker connected or disconnected, addressed to the Worker's owner, with
-- the Worker's id as its only data and no trace id, and nothing else.
CREATE POLICY events_insert ON events FOR INSERT WITH CHECK (
  (tenant_id = app_tenant_id() AND app_scope_is_member())
  OR (
    type IN ('worker.connected', 'worker.disconnected')
    AND audience = 'user_and_managers'
    AND trace_id = ''
    AND EXISTS (
      SELECT 1 FROM worker_certificates c JOIN workers w ON w.tenant_id = c.tenant_id AND w.id = c.worker_id
      WHERE c.tenant_id = events.tenant_id AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
        AND events.aggregate_id = 'worker:' || c.worker_id::text
        AND events.audience_user_id = w.owner_user_id
        AND events.data = jsonb_build_object('workerId', c.worker_id::text)
    )
  )
);

-- Least privilege: events are added and never changed or removed by the
-- application, and it does not choose their number, id or time.
GRANT SELECT ON event_epoch, event_streams, events TO aeos_app;
GRANT INSERT (tenant_id, type, aggregate_id, audience, audience_user_id, trace_id, data) ON events TO aeos_app;

-- +goose Down
DROP TABLE events;
DROP FUNCTION events_assign();
DROP TABLE event_streams;
DROP TABLE event_epoch;
