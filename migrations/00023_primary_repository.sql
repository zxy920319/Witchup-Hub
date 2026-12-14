-- +goose Up
-- Manual addresses do not certify provider access. A NULL binding means that
-- prior provider observations must no longer receive new deliveries.
CREATE TABLE project_repository_settings (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, version bigint NOT NULL CHECK(version>0),
 canonical_url text NOT NULL, integration_branch text NOT NULL,
 binding_revision bigint, actor_id uuid NOT NULL,
 updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,version),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id),
 FOREIGN KEY(workspace_id,project_id,binding_revision) REFERENCES repository_bindings,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
CREATE TRIGGER immutable_repository_setting BEFORE UPDATE OR DELETE ON project_repository_settings
 FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE VIEW effective_repositories AS
 SELECT p.workspace_id,p.id AS project_id,coalesce(m.version,0) AS version,
 coalesce(m.canonical_url,'https://github.com/'||b.full_name||'.git',CASE WHEN l.record->'repository'->>'canonical_url' !~* '(^[a-z]+://[^/]*:[^/]*@|^https?://[^/]*@|[?#])' THEN l.record->'repository'->>'canonical_url' END,'') AS canonical_url,
 coalesce(m.integration_branch,b.canonical_branch,l.record->'repository'->>'integration_branch','main') AS integration_branch,
 CASE WHEN m.version IS NULL THEN b.revision ELSE m.binding_revision END AS binding_revision
 FROM projects p
 LEFT JOIN LATERAL (SELECT * FROM project_repository_settings WHERE workspace_id=p.workspace_id AND project_id=p.id ORDER BY version DESC LIMIT 1)m ON true
 LEFT JOIN LATERAL (SELECT * FROM repository_bindings WHERE workspace_id=p.workspace_id AND project_id=p.id ORDER BY revision DESC LIMIT 1)b ON true
 LEFT JOIN legacy_records l ON l.workspace_id=p.workspace_id AND l.collection='projects' AND l.source_id=p.id::text;
CREATE VIEW active_repository_bindings AS
 SELECT b.* FROM repository_bindings b JOIN effective_repositories e
 ON (b.workspace_id,b.project_id,b.revision)=(e.workspace_id,e.project_id,e.binding_revision);
-- +goose Down
DROP VIEW active_repository_bindings;
DROP VIEW effective_repositories;
DROP TABLE project_repository_settings;
