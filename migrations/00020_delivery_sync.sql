-- +goose Up
CREATE TABLE delivery_inbox (
 workspace_id uuid NOT NULL, delivery_id uuid NOT NULL, github_id bigint NOT NULL CHECK(github_id>0),
 pr bigint NOT NULL CHECK(pr>0), full_name text NOT NULL, project_id uuid,
 received_at timestamptz NOT NULL DEFAULT clock_timestamp(), completed_at timestamptz,
 outcome text NOT NULL CHECK(outcome IN ('received','unmapped','retry','processed')),
 PRIMARY KEY(workspace_id,delivery_id),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TABLE delivery_sync (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, revision bigint NOT NULL,
 cursor_at timestamptz NOT NULL, success_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,revision),
 FOREIGN KEY(workspace_id,project_id,revision) REFERENCES repository_bindings
);
-- +goose Down
DROP TABLE delivery_sync;
DROP TABLE delivery_inbox;
