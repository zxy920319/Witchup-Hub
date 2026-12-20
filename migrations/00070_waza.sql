-- +goose Up
CREATE TABLE waza_prompts (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 id uuid NOT NULL,
 title text NOT NULL,
 body text NOT NULL,
 version bigint NOT NULL CHECK(version > 0),
 updated_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,id)
);

-- +goose Down
DROP TABLE waza_prompts;
