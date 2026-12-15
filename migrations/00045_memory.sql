-- +goose Up
CREATE TABLE memory_sources (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 id uuid NOT NULL,
 repository_id bigint NOT NULL CHECK(repository_id>0),
 branch text NOT NULL CHECK(branch<>''),
 PRIMARY KEY(workspace_id,id),
 UNIQUE(workspace_id,repository_id,branch)
);

CREATE TABLE memory_snapshots (
 workspace_id uuid NOT NULL, source_id uuid NOT NULL, id uuid NOT NULL,
 commit_sha text NOT NULL CHECK(commit_sha ~ '^[0-9a-f]{40}([0-9a-f]{24})?$'),
 config_digest text NOT NULL CHECK(config_digest ~ '^[0-9a-f]{64}$'),
 config jsonb NOT NULL CHECK(jsonb_typeof(config)='object'),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 completed_at timestamptz,
 document_count integer NOT NULL DEFAULT 0 CHECK(document_count>=0),
 chunk_count integer NOT NULL DEFAULT 0 CHECK(chunk_count>=0),
 PRIMARY KEY(workspace_id,id),
 UNIQUE(workspace_id,source_id,id),
 UNIQUE(workspace_id,source_id,commit_sha,config_digest),
 FOREIGN KEY(workspace_id,source_id) REFERENCES memory_sources
);

CREATE TABLE memory_source_state (
 workspace_id uuid NOT NULL, source_id uuid NOT NULL,
 generation bigint NOT NULL DEFAULT 0 CHECK(generation>=0),
 target_commit text CHECK(target_commit ~ '^[0-9a-f]{40}([0-9a-f]{24})?$'),
 target_config text CHECK(target_config ~ '^[0-9a-f]{64}$'),
 active_snapshot uuid,
 PRIMARY KEY(workspace_id,source_id),
 FOREIGN KEY(workspace_id,source_id) REFERENCES memory_sources,
 FOREIGN KEY(workspace_id,source_id,active_snapshot) REFERENCES memory_snapshots(workspace_id,source_id,id)
);

CREATE TABLE memory_sync_runs (
 workspace_id uuid NOT NULL, source_id uuid NOT NULL, id uuid NOT NULL,
 generation bigint NOT NULL, target_commit text NOT NULL,
 started_at timestamptz NOT NULL DEFAULT clock_timestamp(), finished_at timestamptz,
 status text NOT NULL CHECK(status IN ('running','succeeded','failed','superseded')),
 error_code text,
 PRIMARY KEY(workspace_id,id),
 FOREIGN KEY(workspace_id,source_id) REFERENCES memory_sources
);
CREATE INDEX memory_run_history ON memory_sync_runs(workspace_id,source_id,started_at DESC);

CREATE TABLE memory_projects (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, project_id uuid NOT NULL,
 slug text NOT NULL, registry jsonb NOT NULL,
 PRIMARY KEY(workspace_id,snapshot_id,project_id),
 UNIQUE(workspace_id,snapshot_id,slug),
 FOREIGN KEY(workspace_id,snapshot_id) REFERENCES memory_snapshots ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TABLE memory_spaces (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, space_id text NOT NULL,
 name text NOT NULL, description text NOT NULL DEFAULT '',
 PRIMARY KEY(workspace_id,snapshot_id,space_id),
 FOREIGN KEY(workspace_id,snapshot_id) REFERENCES memory_snapshots ON DELETE CASCADE
);
CREATE TABLE memory_memberships (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, project_id uuid NOT NULL, space_id text NOT NULL,
 PRIMARY KEY(workspace_id,snapshot_id,project_id,space_id),
 FOREIGN KEY(workspace_id,snapshot_id,project_id) REFERENCES memory_projects ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,snapshot_id,space_id) REFERENCES memory_spaces ON DELETE CASCADE
);

CREATE TABLE memory_documents (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, document_id text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('project','instruction','spec','decision','change','knowledge','reference','note')),
 scope text NOT NULL CHECK(scope IN ('global','space','project','repository','component')),
 project_id uuid, space_id text, repository_id text, component_id text,
 title text NOT NULL, path text NOT NULL, metadata jsonb NOT NULL,
 markdown text NOT NULL, blob_sha text NOT NULL, content_hash text NOT NULL,
 PRIMARY KEY(workspace_id,snapshot_id,document_id),
 FOREIGN KEY(workspace_id,snapshot_id) REFERENCES memory_snapshots ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,snapshot_id,project_id) REFERENCES memory_projects ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,snapshot_id,space_id) REFERENCES memory_spaces ON DELETE CASCADE,
 CHECK((project_id IS NOT NULL)=(scope IN ('project','repository','component'))),
 CHECK((space_id IS NOT NULL)=(scope='space')),
 CHECK((repository_id IS NOT NULL)=(scope='repository')),
 CHECK((component_id IS NOT NULL)=(scope='component'))
);
CREATE INDEX memory_project_docs ON memory_documents(workspace_id,snapshot_id,project_id,kind);
CREATE INDEX memory_space_docs ON memory_documents(workspace_id,snapshot_id,space_id);
CREATE INDEX memory_paths ON memory_documents(workspace_id,snapshot_id,path);

CREATE TABLE memory_includes (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, project_id uuid NOT NULL, document_id text NOT NULL,
 PRIMARY KEY(workspace_id,snapshot_id,project_id,document_id),
 FOREIGN KEY(workspace_id,snapshot_id,project_id) REFERENCES memory_projects ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,snapshot_id,document_id) REFERENCES memory_documents ON DELETE CASCADE
);
CREATE TABLE memory_chunks (
 workspace_id uuid NOT NULL, snapshot_id uuid NOT NULL, chunk_id text NOT NULL,
 document_id text NOT NULL, heading_path text[] NOT NULL,
 section_ordinal integer NOT NULL CHECK(section_ordinal>=0),
 start_line integer NOT NULL CHECK(start_line>=1), end_line integer NOT NULL CHECK(end_line>=start_line),
 body text NOT NULL, content_hash text NOT NULL, token_count integer NOT NULL CHECK(token_count>=0),
 search_vector tsvector NOT NULL,
 PRIMARY KEY(workspace_id,snapshot_id,chunk_id),
 FOREIGN KEY(workspace_id,snapshot_id,document_id) REFERENCES memory_documents ON DELETE CASCADE
);
CREATE INDEX memory_chunk_document ON memory_chunks(workspace_id,snapshot_id,document_id,start_line);
CREATE INDEX memory_lexical ON memory_chunks USING gin(search_vector);

-- +goose Down
DROP TABLE memory_chunks,memory_includes,memory_memberships,memory_documents,
 memory_spaces,memory_projects,memory_sync_runs,memory_source_state,memory_snapshots,memory_sources;
