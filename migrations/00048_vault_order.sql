-- +goose Up
ALTER TABLE vault_events ADD COLUMN device_sequence bigint NOT NULL DEFAULT 0 CHECK(device_sequence>=0),
 ADD COLUMN disposition text NOT NULL DEFAULT 'legacy' CHECK(disposition IN ('legacy','applied','late','ambiguous','terminal'));

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS(SELECT FROM vault_events WHERE disposition<>'legacy' OR device_sequence<>0) THEN
  RAISE EXCEPTION 'Vault ordering history would be lost';
 END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE vault_events DROP COLUMN disposition, DROP COLUMN device_sequence;
