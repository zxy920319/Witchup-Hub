-- +goose Up
ALTER TABLE assistant_devices ADD COLUMN development boolean NOT NULL DEFAULT false;
CREATE TABLE assistant_dispatches (
 request_id uuid PRIMARY KEY,
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, ticket_id uuid NOT NULL,
 device_id uuid NOT NULL, lease_id uuid NOT NULL, snapshot_id uuid NOT NULL,
 ticket_version bigint NOT NULL, requested_by uuid NOT NULL, agent text NOT NULL CHECK(agent='codex'),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL DEFAULT clock_timestamp()+interval '2 minutes',
 state text NOT NULL DEFAULT 'queued' CHECK(state IN ('queued','cancelled','expired')),
 FOREIGN KEY(workspace_id,project_id,device_id) REFERENCES assistant_devices,
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work(workspace_id,project_id,id)
);
CREATE UNIQUE INDEX one_queued_development ON assistant_dispatches(workspace_id,project_id,ticket_id) WHERE state='queued';
-- +goose Down
DROP TABLE assistant_dispatches;
ALTER TABLE assistant_devices DROP COLUMN development;
