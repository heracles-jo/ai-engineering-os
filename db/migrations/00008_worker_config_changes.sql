-- +goose Up

-- What a Worker says of the changes made on its PC (ADR-016): how many
-- wait to be published, how many files conflict with the scope, how many
-- are not sent, and which files conflict. The columns belong to the row
-- of migration 00007 and are under its row security: written only with the
-- Worker's certificate, and read through the scope, so that the paths of a
-- member's own scope are that member's to see and nobody else's.
ALTER TABLE worker_config_states
  ADD COLUMN pending_count  integer NOT NULL DEFAULT 0 CHECK (pending_count BETWEEN 0 AND 100000),
  ADD COLUMN conflict_count integer NOT NULL DEFAULT 0 CHECK (conflict_count BETWEEN 0 AND 100000),
  ADD COLUMN unsynced_count integer NOT NULL DEFAULT 0 CHECK (unsynced_count BETWEEN 0 AND 100000),
  -- The first conflicts by path: [{"path", "base", "mine", "theirs"}],
  -- each of the three the SHA-256 of a content in hex or "". Never content.
  ADD COLUMN conflicts jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (
    CASE WHEN jsonb_typeof(conflicts) = 'array'
         THEN jsonb_array_length(conflicts) <= 50 AND pg_column_size(conflicts) <= 65536
         ELSE false END
  );

GRANT INSERT (pending_count, conflict_count, unsynced_count, conflicts) ON worker_config_states TO aeos_app;
GRANT UPDATE (pending_count, conflict_count, unsynced_count, conflicts) ON worker_config_states TO aeos_app;

-- A revision that a Worker published says which Worker (ADR-016). The
-- database takes that only as it takes a state: with a certificate of
-- that Worker that is not revoked, in the scope of the Worker's owner. And
-- it takes it only for the owner's own scope: no row says a Worker
-- published to the shared scope, whoever writes it.
--
-- The policy is restrictive: it is asked in addition to the policy of
-- migration 00006, and says nothing of a revision a person published.
ALTER TABLE config_revisions
  ADD COLUMN published_by_worker uuid,
  ADD CONSTRAINT config_revisions_published_by_worker_fkey
    FOREIGN KEY (tenant_id, published_by_worker) REFERENCES workers (tenant_id, id);

CREATE POLICY config_revisions_insert_by_worker ON config_revisions AS RESTRICTIVE FOR INSERT WITH CHECK (
  published_by_worker IS NULL
  OR (
    EXISTS (
      SELECT 1 FROM worker_certificates c JOIN workers w ON w.tenant_id = c.tenant_id AND w.id = c.worker_id
      WHERE c.tenant_id = config_revisions.tenant_id AND c.worker_id = config_revisions.published_by_worker
        AND c.fingerprint = app_auth_hash() AND c.revoked_at IS NULL
        AND w.owner_user_id = app_user_id()
    )
    AND EXISTS (
      SELECT 1 FROM config_scopes s
      WHERE s.tenant_id = config_revisions.tenant_id AND s.id = config_revisions.scope_id
        AND s.kind = 'user' AND s.owner_user_id = app_user_id()
    )
  )
);

GRANT INSERT (published_by_worker) ON config_revisions TO aeos_app;

-- +goose Down
DROP POLICY config_revisions_insert_by_worker ON config_revisions;
ALTER TABLE config_revisions DROP COLUMN published_by_worker;
ALTER TABLE worker_config_states
  DROP COLUMN pending_count,
  DROP COLUMN conflict_count,
  DROP COLUMN unsynced_count,
  DROP COLUMN conflicts;
