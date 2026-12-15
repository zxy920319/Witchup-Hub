-- +goose Up
ALTER TABLE vault_runs ADD COLUMN source_grant uuid,
 ADD FOREIGN KEY(workspace_id,source_grant) REFERENCES agent_grants(workspace_id,id);
CREATE TABLE device_consents (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 challenge text NOT NULL CHECK(length(challenge)=64),
 approved_by uuid NOT NULL,
 approved_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 selection jsonb NOT NULL,
 device uuid,
 redeemed_at timestamptz,
 PRIMARY KEY(workspace_id,challenge),
 UNIQUE(workspace_id,device),
 FOREIGN KEY(workspace_id,device) REFERENCES execution_devices
);
CREATE TABLE consent_projects (
 workspace_id uuid NOT NULL, device uuid NOT NULL, project_id uuid NOT NULL,
 grant_id uuid NOT NULL, memory_hash bytea,
 PRIMARY KEY(workspace_id,device,project_id),
 FOREIGN KEY(workspace_id,device) REFERENCES device_consents(workspace_id,device),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY(workspace_id,grant_id) REFERENCES agent_grants(workspace_id,id)
);
-- +goose Down
-- Removing the binding must never convert a paired device to legacy access.
ALTER TABLE device_consents ADD CONSTRAINT preserve_device_consent CHECK(device IS NULL);
DROP TABLE consent_projects,device_consents;
ALTER TABLE vault_runs DROP COLUMN source_grant;
