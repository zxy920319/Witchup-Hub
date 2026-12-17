-- +goose Up
CREATE TABLE ideas (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 id uuid NOT NULL,
 version bigint NOT NULL CHECK (version > 0),
 data jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,id)
);
CREATE INDEX ideas_recent ON ideas(workspace_id,updated_at DESC,id);
CREATE TABLE idea_events (
 workspace_id uuid NOT NULL,
 idea_id uuid NOT NULL,
 version bigint NOT NULL,
 id uuid NOT NULL,
 actor_id uuid NOT NULL,
 session_id uuid,
 kind text NOT NULL,
 snapshot jsonb NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,idea_id,version),
 UNIQUE(workspace_id,id),
 FOREIGN KEY(workspace_id,idea_id) REFERENCES ideas
);
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT FROM ideas) THEN
  RAISE EXCEPTION 'Preserve Idea Pocket data before downgrade';
 END IF;
END $$;
-- +goose StatementEnd
DROP TABLE idea_events,ideas;
