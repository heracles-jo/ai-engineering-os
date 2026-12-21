-- +goose Up
-- One durable delivery per Worker. The same certificate-bound UPDATE
-- policy as the heartbeat applies. No private key or CSR is persisted.
ALTER TABLE worker_sessions
 ADD COLUMN control_seq bigint NOT NULL DEFAULT 0 CHECK (control_seq >= 0),
 ADD COLUMN control_pin text NOT NULL DEFAULT '' CHECK (control_pin = '' OR control_pin ~ '^sha256:[0-9a-f]{64}$'),
 ADD COLUMN control_next text NOT NULL DEFAULT '' CHECK (control_next = '' OR control_next ~ '^sha256:[0-9a-f]{64}$'),
 ADD COLUMN control_cert bytea CHECK (octet_length(control_cert) BETWEEN 1 AND 8192),
 ADD COLUMN control_parent bytea CHECK (octet_length(control_parent) = 32),
 ADD CHECK ((control_parent IS NULL) = (control_cert IS NULL));
GRANT UPDATE (control_seq, control_pin, control_next, control_cert, control_parent)
 ON worker_sessions TO aeos_app;

-- +goose Down
ALTER TABLE worker_sessions DROP COLUMN control_seq, DROP COLUMN control_pin,
 DROP COLUMN control_next, DROP COLUMN control_cert, DROP COLUMN control_parent;
