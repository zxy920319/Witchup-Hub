-- +goose Up
CREATE TABLE calendar_feeds (
 workspace_id uuid NOT NULL,
 owner_id uuid NOT NULL,
 id uuid NOT NULL,
 project_id uuid,
 item_id uuid,
 verifier bytea NOT NULL UNIQUE CHECK (octet_length(verifier)=32),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 revoked_at timestamptz,
 PRIMARY KEY (workspace_id,id),
 CHECK ((project_id IS NULL) <> (item_id IS NULL)),
 FOREIGN KEY (workspace_id,owner_id) REFERENCES actors(workspace_id,id),
 FOREIGN KEY (workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY (workspace_id,owner_id,item_id) REFERENCES calendar_items(workspace_id,owner_id,id)
);

-- +goose Down
DROP TABLE calendar_feeds;
