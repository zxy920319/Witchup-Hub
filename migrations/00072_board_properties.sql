-- +goose Up
CREATE TABLE board_properties (
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 version bigint NOT NULL CHECK (version>0),
 data jsonb NOT NULL,
 PRIMARY KEY (workspace_id,project_id),
 FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
ALTER TABLE project_files ADD COLUMN archived_at timestamptz, ADD COLUMN archived_by uuid;
ALTER TABLE documents ADD COLUMN archived_at timestamptz, ADD COLUMN archived_by uuid;
-- +goose Down
ALTER TABLE documents DROP COLUMN archived_at, DROP COLUMN archived_by;
ALTER TABLE project_files DROP COLUMN archived_at, DROP COLUMN archived_by;
DROP TABLE board_properties;
