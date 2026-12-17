-- +goose Up
-- Project-private provenance is never embedded in workspace-readable Idea snapshots.
CREATE TABLE idea_provenance (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, id uuid NOT NULL,
 idea_id uuid NOT NULL, idea_version bigint NOT NULL, topic text NOT NULL,
 session_id uuid NOT NULL, provider text NOT NULL, first_message text NOT NULL,
 last_message text NOT NULL, speaker text NOT NULL, availability text NOT NULL,
 relation text NOT NULL CHECK(relation IN ('produced','cites','adds','supersedes')),
 ticket_id uuid, ticket_version bigint, spec_id uuid, spec_revision bigint,
 replaces uuid, created_by uuid NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 removed_by uuid, removed_at timestamptz,
 PRIMARY KEY(workspace_id,project_id,id),
 FOREIGN KEY(workspace_id,idea_id,idea_version) REFERENCES idea_events(workspace_id,idea_id,version),
 FOREIGN KEY(workspace_id,project_id,session_id) REFERENCES collaboration_sessions,
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,project_id,spec_id,spec_revision) REFERENCES document_revisions,
 FOREIGN KEY(workspace_id,project_id,replaces) REFERENCES idea_provenance,
 CHECK((removed_by IS NULL)=(removed_at IS NULL))
);
CREATE UNIQUE INDEX idea_provenance_active ON idea_provenance
(workspace_id,project_id,idea_id,idea_version,session_id,first_message,last_message,speaker,relation,ticket_id,spec_id,spec_revision,replaces)
 NULLS NOT DISTINCT WHERE removed_at IS NULL;
CREATE INDEX idea_provenance_ticket ON idea_provenance(workspace_id,project_id,ticket_id);
CREATE INDEX idea_provenance_spec ON idea_provenance(workspace_id,project_id,spec_id);
CREATE INDEX idea_provenance_session ON idea_provenance(workspace_id,project_id,session_id);
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS(SELECT FROM idea_provenance) THEN
  RAISE EXCEPTION 'Preserve Idea provenance before downgrade';
 END IF;
END $$;
-- +goose StatementEnd
DROP TABLE idea_provenance;
