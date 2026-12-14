-- +goose Up
CREATE TABLE project_charters(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,slot text NOT NULL CHECK(slot IN ('inherited','local')),
 version bigint NOT NULL CHECK(version>0),request_id uuid NOT NULL,actor_id uuid NOT NULL,
 source_project uuid NOT NULL,document_id uuid NOT NULL,revision bigint NOT NULL,reason text NOT NULL,
 adopted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,slot,version),UNIQUE(workspace_id,project_id,request_id),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id),
 FOREIGN KEY(workspace_id,source_project,document_id,revision) REFERENCES document_revisions,
 CHECK((slot='local')=(source_project=project_id))
);
CREATE TRIGGER immutable_charter BEFORE UPDATE OR DELETE ON project_charters FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
DROP TABLE project_charters;
