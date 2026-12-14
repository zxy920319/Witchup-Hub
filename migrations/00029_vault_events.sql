-- +goose Up
ALTER TABLE vault_runs ADD COLUMN control text, ADD COLUMN offered boolean NOT NULL DEFAULT false;
CREATE TABLE vault_events(
 workspace_id uuid NOT NULL,event uuid NOT NULL,execution uuid NOT NULL,
 seq bigint GENERATED ALWAYS AS IDENTITY,state text NOT NULL,at bigint NOT NULL,
 PRIMARY KEY(workspace_id,event),
 FOREIGN KEY(workspace_id,execution) REFERENCES vault_runs
);
CREATE INDEX vault_timeline ON vault_events(workspace_id,execution,seq);
-- +goose Down
DROP TABLE vault_events;
ALTER TABLE vault_runs DROP COLUMN control, DROP COLUMN offered;
