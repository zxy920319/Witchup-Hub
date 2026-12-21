-- +goose Up
-- Existing pairings remain project-only. A new workspace connection has one
-- root and separately revocable project rows. Never copy a bearer credential.
ALTER TABLE assistant_devices ADD COLUMN workspace_root uuid;
ALTER TABLE assistant_devices ADD FOREIGN KEY(workspace_id,workspace_root,device_id)
 REFERENCES assistant_devices(workspace_id,project_id,device_id);
CREATE UNIQUE INDEX assistant_workspace_root ON assistant_devices(workspace_id,device_id)
 WHERE project_id=workspace_root;
-- +goose Down
UPDATE assistant_devices SET revoked_at=coalesce(revoked_at,clock_timestamp()),model=''
 WHERE workspace_root IS NOT NULL;
ALTER TABLE assistant_devices DROP COLUMN workspace_root;
