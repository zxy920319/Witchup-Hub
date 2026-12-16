-- +goose Up
CREATE TABLE assistant_devices (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, device_id uuid NOT NULL,
 fingerprint bytea NOT NULL UNIQUE CHECK(octet_length(fingerprint)=32),
 approved_by uuid NOT NULL, revoked_at timestamptz,
 generation bigint NOT NULL DEFAULT 0, instance_id uuid, lease_id uuid,
 expires_at timestamptz, model text NOT NULL DEFAULT '',
 PRIMARY KEY(workspace_id,project_id,device_id),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TABLE assistant_events (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, device_id uuid NOT NULL,
 request_id uuid NOT NULL, operation text NOT NULL, digest bytea NOT NULL,
 response jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,device_id,request_id),
 FOREIGN KEY(workspace_id,project_id,device_id) REFERENCES assistant_devices
);
-- +goose Down
DROP TABLE assistant_events, assistant_devices;
