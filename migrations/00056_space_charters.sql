-- +goose Up
-- Bind to the stable source and space, never to a disposable index snapshot.
CREATE TABLE space_charters (
 workspace_id uuid NOT NULL, source_id uuid NOT NULL, space_id text NOT NULL,
 version bigint NOT NULL CHECK(version>0), request_id uuid NOT NULL,
 actor_id uuid NOT NULL, source_project uuid NOT NULL, document_id uuid NOT NULL,
 revision bigint NOT NULL, reason text NOT NULL CHECK(btrim(reason)<>''),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,source_id,space_id,version),
 UNIQUE(workspace_id,request_id),
 FOREIGN KEY(workspace_id,source_id) REFERENCES memory_sources,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id),
 FOREIGN KEY(workspace_id,source_project,document_id,revision) REFERENCES document_revisions
);
CREATE TRIGGER hub_change AFTER INSERT ON space_charters FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_spaces AFTER UPDATE OF active_snapshot,target_commit,target_config ON memory_source_state FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');

CREATE VIEW charter_members AS
 SELECT m.workspace_id,s.source_id,m.project_id,m.space_id,r.repository_id,r.branch
 FROM memory_source_state s JOIN memory_memberships m
 ON (m.workspace_id,m.snapshot_id)=(s.workspace_id,s.active_snapshot)
 JOIN memory_snapshots active ON active.workspace_id=s.workspace_id AND active.id=s.active_snapshot
 AND active.completed_at IS NOT NULL AND active.commit_sha=s.target_commit AND active.config_digest=s.target_config
 JOIN memory_sources r ON (r.workspace_id,r.id)=(s.workspace_id,s.source_id)
 JOIN projects p ON (p.workspace_id,p.id)=(m.workspace_id,m.project_id) AND NOT p.archived;

CREATE VIEW effective_space_charters AS
 SELECT m.*,c.version,c.source_project,c.document_id,d.published AS revision,c.reason
 FROM charter_members m JOIN LATERAL (
 SELECT * FROM space_charters b WHERE (b.workspace_id,b.source_id,b.space_id)=(m.workspace_id,m.source_id,m.space_id)
 ORDER BY b.version DESC LIMIT 1
 ) c ON true
 JOIN charter_members origin ON (origin.workspace_id,origin.source_id,origin.space_id,origin.project_id)
 =(m.workspace_id,m.source_id,m.space_id,c.source_project)
 JOIN documents d ON (d.workspace_id,d.project_id,d.id)=(c.workspace_id,c.source_project,c.document_id)
 WHERE NOT d.archived AND d.published IS NOT NULL AND d.kind='spec';

-- Retain immutable references, never duplicate document bodies into other projects.
CREATE TABLE execution_charters (
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,execution_id uuid NOT NULL,
 source_id uuid NOT NULL,space_id text NOT NULL,version bigint NOT NULL,
 source_project uuid NOT NULL,document_id uuid NOT NULL,revision bigint NOT NULL,
 PRIMARY KEY(workspace_id,project_id,execution_id,source_id,space_id),
 FOREIGN KEY(workspace_id,project_id,execution_id) REFERENCES executions ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,source_id,space_id,version) REFERENCES space_charters,
 FOREIGN KEY(workspace_id,source_project,document_id,revision) REFERENCES document_revisions
);
-- +goose StatementBegin
CREATE FUNCTION capture_space_charters() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO execution_charters
 SELECT workspace_id,project_id,NEW.id,source_id,space_id,version,source_project,document_id,revision
 FROM effective_space_charters WHERE workspace_id=NEW.workspace_id AND project_id=NEW.project_id;
 RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER capture_charters AFTER INSERT ON executions FOR EACH ROW EXECUTE FUNCTION capture_space_charters();

-- +goose Down
ALTER TABLE space_charters ADD CONSTRAINT empty_before_downgrade CHECK (false);
DROP TRIGGER capture_charters ON executions;
DROP FUNCTION capture_space_charters();
DROP TABLE execution_charters;
DROP VIEW effective_space_charters, charter_members;
DROP TRIGGER hub_spaces ON memory_source_state;
DROP TABLE space_charters;
