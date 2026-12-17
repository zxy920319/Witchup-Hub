-- +goose Up
CREATE TABLE idea_artifacts(
 workspace_id uuid NOT NULL, project_id uuid NOT NULL,id uuid NOT NULL,revision bigint NOT NULL CHECK(revision>0),
 idea_id uuid NOT NULL,content_version bigint NOT NULL,trace_id uuid,ticket_id uuid,
 metadata jsonb NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,project_id,id,revision),
 FOREIGN KEY(workspace_id,idea_id,content_version) REFERENCES idea_events(workspace_id,idea_id,version),
 FOREIGN KEY(workspace_id,project_id,trace_id) REFERENCES idea_provenance,
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE INDEX idea_artifact_content ON idea_artifacts(workspace_id,project_id,idea_id,content_version);
CREATE INDEX idea_artifact_ticket ON idea_artifacts(workspace_id,project_id,ticket_id);
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS(SELECT FROM idea_artifacts) THEN RAISE EXCEPTION 'Preserve artifact revisions'; END IF;
END $$;
-- +goose StatementEnd
DROP TABLE idea_artifacts;
