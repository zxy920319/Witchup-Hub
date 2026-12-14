-- +goose Up
CREATE TABLE project_records (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, id uuid NOT NULL,
 version bigint NOT NULL CHECK(version>0), kind text NOT NULL,
 actor_id uuid NOT NULL, session_id uuid, recipient uuid,
 title text NOT NULL, body text NOT NULL, source text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,id,version),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id),
 FOREIGN KEY(workspace_id,project_id,session_id) REFERENCES collaboration_sessions,
 FOREIGN KEY(workspace_id,project_id,recipient) REFERENCES collaboration_sessions
);
-- +goose Down
ALTER TABLE project_records ADD CONSTRAINT empty_before_downgrade CHECK(false);
DROP TABLE project_records;
