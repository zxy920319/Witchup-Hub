-- +goose Up
CREATE TABLE owner_memory_reads (
 workspace_id uuid NOT NULL, session_id uuid NOT NULL, project_id uuid NOT NULL,
 PRIMARY KEY(workspace_id,session_id,project_id),
 FOREIGN KEY(workspace_id,session_id) REFERENCES owner_sessions(workspace_id,id) ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id) ON DELETE CASCADE
);
-- +goose Down
DROP TABLE owner_memory_reads;
