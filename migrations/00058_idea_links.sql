-- +goose Up
CREATE TABLE idea_links (
 workspace_id uuid NOT NULL,
 src uuid NOT NULL,
 kind text NOT NULL,
 target uuid NOT NULL,
 project_id uuid NOT NULL,
 label text NOT NULL,
 address text NOT NULL,
 since_version bigint NOT NULL,
 until_version bigint,
 PRIMARY KEY(workspace_id,src,since_version),
 FOREIGN KEY(workspace_id,src) REFERENCES ideas,
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE UNIQUE INDEX idea_edge ON idea_links(workspace_id,src,kind,target) WHERE until_version IS NULL;
CREATE INDEX idea_inverse ON idea_links(workspace_id,target,kind) WHERE until_version IS NULL;
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT FROM idea_links) THEN
  RAISE EXCEPTION 'Preserve Idea links before downgrade';
 END IF;
END $$;
-- +goose StatementEnd
DROP TABLE idea_links;
