-- +goose Up
CREATE TABLE vault_pairs (
 workspace_id uuid NOT NULL, owner_id uuid NOT NULL, device uuid NOT NULL,
 code_hash bytea, expires timestamptz NOT NULL, token_hash bytea,
 project_id uuid, codex boolean NOT NULL DEFAULT false, seen timestamptz,
 revoked boolean NOT NULL DEFAULT false,
 PRIMARY KEY(workspace_id,device),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
-- +goose Down
DROP TABLE vault_pairs;
