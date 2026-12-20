-- +goose Up

-- A revision that was made by a rollback says which revision it restores
-- (ADR-017): its content is that revision's. The number is one of the same
-- scope and an earlier one. Like every column of a revision it is written
-- once: revisions are added and never changed or removed.
--
-- The column is a record for people. The signature of a revision does not
-- cover it and a Worker does not read it: to a Worker a rollback is the
-- next revision.
ALTER TABLE config_revisions
  ADD COLUMN restores_seq bigint,
  ADD CONSTRAINT config_revisions_restores_fkey
    FOREIGN KEY (tenant_id, scope_id, restores_seq) REFERENCES config_revisions (tenant_id, scope_id, seq),
  ADD CONSTRAINT config_revisions_restores_earlier CHECK (restores_seq IS NULL OR restores_seq < seq);

GRANT INSERT (restores_seq) ON config_revisions TO aeos_app;

-- +goose Down
ALTER TABLE config_revisions DROP COLUMN restores_seq;
