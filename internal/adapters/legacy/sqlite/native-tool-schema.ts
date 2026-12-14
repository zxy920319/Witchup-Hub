import {recoveryMigration} from './recovery-schema.ts';

// Reuse the frozen restore-aware audit writer verbatim. Earlier migration SQL
// and its checksum remain unchanged; rebuilding the report table must retain it.
const reportActivity=recoveryMigration.match(/CREATE TRIGGER activity_tool_environment_reports_insert[\s\S]*?END;/)?.[0];
if(!reportActivity)throw Error('MIGRATION_NATIVE_TOOL_AUDIT_REQUIRED');
export const nativeToolMigration=`
ALTER TABLE tool_environment_reports RENAME TO pre_native_tool_reports;
CREATE TABLE tool_environment_reports (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,project_id TEXT NOT NULL REFERENCES projects(id),session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),
 manifest_revision INTEGER NOT NULL,actor_id TEXT NOT NULL,source TEXT NOT NULL CHECK(source IN ('session_reported','owner_confirmed','native_observed')),reported_at TEXT NOT NULL,
 observations TEXT NOT NULL CHECK(json_valid(observations)),readiness TEXT NOT NULL CHECK(json_valid(readiness)),
 FOREIGN KEY(project_id,manifest_revision) REFERENCES tool_manifest_revisions(project_id,revision)
) STRICT;
INSERT INTO tool_environment_reports SELECT * FROM pre_native_tool_reports;
DROP TABLE pre_native_tool_reports;
CREATE TRIGGER tool_reports_immutable_update BEFORE UPDATE ON tool_environment_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REPORT'); END;
CREATE TRIGGER tool_reports_immutable_delete BEFORE DELETE ON tool_environment_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REPORT'); END;
${reportActivity}
CREATE TABLE native_tool_sync_intents (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),
 scope TEXT NOT NULL,request_key TEXT NOT NULL,input_hash TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('saved','downloading','published','completed','failed','unknown','inactive')),
 row_version INTEGER NOT NULL DEFAULT 1,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record)),
 UNIQUE(scope,request_key)
) STRICT;
CREATE INDEX native_tool_sync_project ON native_tool_sync_intents(project_id,session_id,state);
CREATE TABLE native_tool_thread_roots (
 session_id TEXT PRIMARY KEY REFERENCES collaboration_sessions(id),thread_id TEXT NOT NULL,had_tools INTEGER NOT NULL CHECK(had_tools IN (0,1))
) STRICT;
`;
