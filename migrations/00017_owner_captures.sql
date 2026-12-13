-- +goose Up
CREATE TABLE owner_captures (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    id uuid NOT NULL,
    owner_id uuid NOT NULL,
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (workspace_id,project_id,id),
    FOREIGN KEY (workspace_id,project_id,id) REFERENCES ticket_work,
    FOREIGN KEY (workspace_id,owner_id) REFERENCES actors(workspace_id,id)
);

-- +goose Down
-- Refuse to discard titles of captured work.
ALTER TABLE owner_captures ADD CONSTRAINT empty_before_downgrade CHECK (false);
DROP TABLE owner_captures;
