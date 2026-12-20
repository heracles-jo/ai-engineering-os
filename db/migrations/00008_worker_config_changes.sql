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

-- +goose Down
ALTER TABLE worker_config_states
  DROP COLUMN pending_count,
  DROP COLUMN conflict_count,
  DROP COLUMN unsynced_count,
  DROP COLUMN conflicts;
