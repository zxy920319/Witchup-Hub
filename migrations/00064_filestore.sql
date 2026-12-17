-- +goose Up
CREATE TABLE project_files(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,id uuid NOT NULL,
 current_version uuid NOT NULL, deleted_at timestamptz,
 PRIMARY KEY(workspace_id,project_id,id),
 UNIQUE(workspace_id,id),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TABLE file_versions(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,file_id uuid NOT NULL,id uuid NOT NULL,
 name text NOT NULL,mime text NOT NULL,bytes bigint NOT NULL CHECK(bytes BETWEEN 0 AND 8388608),
 sha256 text NOT NULL,actor_id uuid NOT NULL,created_at timestamptz NOT NULL DEFAULT now(),
 state text NOT NULL CHECK(state='ready'),
 PRIMARY KEY(workspace_id,project_id,file_id,id),
 FOREIGN KEY(workspace_id,project_id,file_id) REFERENCES project_files
);
ALTER TABLE project_files ADD FOREIGN KEY(workspace_id,project_id,id,current_version) REFERENCES file_versions DEFERRABLE INITIALLY DEFERRED;
CREATE TABLE file_refs(
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,file_id uuid NOT NULL,version_id uuid NOT NULL,
 kind text NOT NULL CHECK(kind IN ('ticket','delivery','memory','messenger','spec','idea')),
 target uuid NOT NULL,cover boolean NOT NULL DEFAULT false CHECK(NOT cover OR kind='ticket'),
 PRIMARY KEY(workspace_id,project_id,file_id,version_id,kind,target),
 FOREIGN KEY(workspace_id,project_id,file_id,version_id) REFERENCES file_versions
);
CREATE UNIQUE INDEX task_cover ON file_refs(workspace_id,project_id,target) WHERE cover;
CREATE INDEX file_target ON file_refs(workspace_id,project_id,target);
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS(SELECT FROM project_files) THEN RAISE EXCEPTION 'Preserve FileStore metadata before downgrade'; END IF;
END $$;
-- +goose StatementEnd
DROP TABLE file_refs,file_versions,project_files;
