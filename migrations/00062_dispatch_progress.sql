-- +goose Up
ALTER TABLE assistant_dispatches DROP CONSTRAINT assistant_dispatches_state_check,
 ADD COLUMN phase text NOT NULL DEFAULT '',
 ADD COLUMN seq bigint NOT NULL DEFAULT 0,
 ADD COLUMN execution uuid,
 ADD COLUMN tests text NOT NULL DEFAULT '',
 ADD COLUMN updated_at timestamptz,
 ADD CONSTRAINT dispatch_state CHECK(state IN ('queued','cancelled','expired','claimed','reported'));
DROP INDEX one_queued_development;
CREATE UNIQUE INDEX one_queued_development ON assistant_dispatches(workspace_id,project_id,ticket_id) WHERE state IN ('queued','claimed');
-- +goose Down
DROP INDEX one_queued_development;
CREATE UNIQUE INDEX one_queued_development ON assistant_dispatches(workspace_id,project_id,ticket_id) WHERE state='queued';
ALTER TABLE assistant_dispatches DROP CONSTRAINT dispatch_state, DROP COLUMN phase, DROP COLUMN seq, DROP COLUMN execution, DROP COLUMN tests, DROP COLUMN updated_at;
UPDATE assistant_dispatches SET state='expired' WHERE state IN ('claimed','reported');
ALTER TABLE assistant_dispatches ADD CONSTRAINT assistant_dispatches_state_check CHECK(state IN ('queued','cancelled','expired'));
