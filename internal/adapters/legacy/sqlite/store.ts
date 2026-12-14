import {candidatesMigration} from './candidate-schema.ts';
import {nativeToolMigration} from './native-tool-schema.ts';
import {recoveryMigration} from './recovery-schema.ts';
import {retrospectivesMigration} from './retrospective-schema.ts';
import {attentionMigration} from './attention-schema.ts';
import {decisionsMigration} from './decisions-schema.ts';
import {referencesMigration} from './references-schema.ts';
import {activityMigration} from './activity-schema.ts';
import {withRestoreActivitySuppressed,registerMutationFunctions} from './mutation-audit.ts';
import { createHash } from 'node:crypto';
import { DatabaseSync } from 'node:sqlite';

export type Migration = {version:number;sql:string};
export const migrations: Migration[] = [{version:1,sql:`
CREATE TABLE local_identity (
 singleton INTEGER PRIMARY KEY CHECK(singleton=1), owner_id TEXT NOT NULL UNIQUE,
 workspace_id TEXT NOT NULL UNIQUE, locale TEXT NOT NULL DEFAULT 'en' CHECK(locale IN ('en','zh-CN'))
) STRICT;
CREATE TABLE owner_sessions (
 token_hash TEXT PRIMARY KEY, created_at INTEGER NOT NULL, last_seen_at INTEGER NOT NULL,
 revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1))
) STRICT;
CREATE TABLE directory_grants (
 id TEXT PRIMARY KEY, canonical_root TEXT NOT NULL, revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1))
) STRICT;
CREATE TABLE projects (
 id TEXT PRIMARY KEY, workspace_id TEXT NOT NULL REFERENCES local_identity(workspace_id),
 key TEXT NOT NULL, name TEXT NOT NULL, description TEXT NOT NULL,
 default_ticket_type TEXT NOT NULL CHECK(default_ticket_type IN ('code','general')),
 directory_grant_id TEXT REFERENCES directory_grants(id), background TEXT NOT NULL,
 archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)), row_version INTEGER NOT NULL DEFAULT 1,
 created_at TEXT NOT NULL, UNIQUE(workspace_id,key)
) STRICT;
CREATE TABLE idempotency (
 scope TEXT NOT NULL, key TEXT NOT NULL, input_hash TEXT NOT NULL, response TEXT NOT NULL,
 PRIMARY KEY(scope,key)
) STRICT;
`},{version:2,sql:`
ALTER TABLE projects ADD COLUMN repository TEXT;
CREATE TABLE project_cursors (
 token_hash TEXT PRIMARY KEY, workspace_id TEXT NOT NULL, after_id TEXT NOT NULL,
 page_limit INTEGER NOT NULL, revision TEXT NOT NULL, expires_at INTEGER NOT NULL
) STRICT;
`},{version:3,sql:`
ALTER TABLE project_cursors ADD COLUMN token TEXT;
ALTER TABLE project_cursors ADD COLUMN after_created_at TEXT NOT NULL DEFAULT '';
ALTER TABLE project_cursors ADD COLUMN from_created_at TEXT NOT NULL DEFAULT '';
ALTER TABLE project_cursors ADD COLUMN from_id TEXT NOT NULL DEFAULT '';
`},{version:4,sql:`
ALTER TABLE projects ADD COLUMN next_ticket_number INTEGER NOT NULL DEFAULT 1;
CREATE TABLE nodes (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),parent_id TEXT,title TEXT NOT NULL,
 position INTEGER NOT NULL DEFAULT 0,archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)),row_version INTEGER NOT NULL DEFAULT 1,
 UNIQUE(id,project_id),FOREIGN KEY(parent_id,project_id) REFERENCES nodes(id,project_id)
) STRICT;
CREATE TABLE tickets (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),parent_ticket_id TEXT,node_id TEXT,
 position INTEGER NOT NULL,archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)),active_execution_id TEXT,
 record TEXT NOT NULL CHECK(json_valid(record)),UNIQUE(id,project_id),
 FOREIGN KEY(parent_ticket_id,project_id) REFERENCES tickets(id,project_id),FOREIGN KEY(node_id,project_id) REFERENCES nodes(id,project_id)
) STRICT;
CREATE TABLE hierarchy_events (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,project_id TEXT NOT NULL REFERENCES projects(id),object_id TEXT NOT NULL,
 action TEXT NOT NULL,actor_id TEXT NOT NULL,created_at TEXT NOT NULL,payload TEXT NOT NULL CHECK(json_valid(payload))
) STRICT;
CREATE TABLE hierarchy_cursors (
 token TEXT PRIMARY KEY,scope TEXT NOT NULL,signature TEXT NOT NULL,page_offset INTEGER NOT NULL,
 page_limit INTEGER NOT NULL,expires_at INTEGER NOT NULL
) STRICT;
`},{version:5,sql:`
CREATE TABLE specs (
 id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), node_id TEXT,
 title TEXT NOT NULL, draft_body TEXT, published_revision INTEGER, archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)),
 source_reference_id TEXT, language TEXT NOT NULL, row_version INTEGER NOT NULL DEFAULT 1,
 FOREIGN KEY(node_id,project_id) REFERENCES nodes(id,project_id)
) STRICT;
CREATE TABLE spec_revisions (
 id TEXT PRIMARY KEY, document_id TEXT NOT NULL REFERENCES specs(id), revision INTEGER NOT NULL,
 body TEXT NOT NULL, sha256 TEXT NOT NULL, published_at TEXT NOT NULL, actor_id TEXT NOT NULL,
 change_note TEXT NOT NULL, UNIQUE(document_id,revision)
) STRICT;
CREATE TRIGGER spec_revisions_immutable_update BEFORE UPDATE ON spec_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REVISION'); END;
CREATE TRIGGER spec_revisions_immutable_delete BEFORE DELETE ON spec_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REVISION'); END;
`},{version:6,sql:`
CREATE TABLE instructions (
 project_id TEXT PRIMARY KEY REFERENCES projects(id),draft_body TEXT,published_revision INTEGER,row_version INTEGER NOT NULL DEFAULT 1
) STRICT;
INSERT INTO instructions(project_id,draft_body) SELECT id,'' FROM projects;
CREATE TABLE instruction_revisions (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES instructions(project_id),revision INTEGER NOT NULL,
 body TEXT NOT NULL,sha256 TEXT NOT NULL,published_at TEXT NOT NULL,actor_id TEXT NOT NULL,change_note TEXT NOT NULL,
 UNIQUE(project_id,revision)
) STRICT;
CREATE TRIGGER instruction_revisions_immutable_update BEFORE UPDATE ON instruction_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REVISION'); END;
CREATE TRIGGER instruction_revisions_immutable_delete BEFORE DELETE ON instruction_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REVISION'); END;
`},{version:7,sql:`
CREATE TABLE agents (
 id TEXT PRIMARY KEY,workspace_id TEXT NOT NULL REFERENCES local_identity(workspace_id),name TEXT NOT NULL,
 disabled INTEGER NOT NULL DEFAULT 0 CHECK(disabled IN (0,1)),historical_only INTEGER NOT NULL DEFAULT 0 CHECK(historical_only IN (0,1)),row_version INTEGER NOT NULL DEFAULT 1
) STRICT;
CREATE TABLE agent_tokens (
 id TEXT PRIMARY KEY,agent_id TEXT NOT NULL REFERENCES agents(id),verifier TEXT NOT NULL UNIQUE,prefix TEXT NOT NULL,
 expires_at INTEGER NOT NULL,revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1)),row_version INTEGER NOT NULL DEFAULT 1
) STRICT;
CREATE TABLE token_grants (
 token_id TEXT NOT NULL REFERENCES agent_tokens(id),project_id TEXT NOT NULL REFERENCES projects(id),scopes TEXT NOT NULL,
 PRIMARY KEY(token_id,project_id)
) STRICT;
CREATE TABLE identity_events (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,object_id TEXT NOT NULL,actor_id TEXT NOT NULL,action TEXT NOT NULL,created_at TEXT NOT NULL,payload TEXT NOT NULL CHECK(json_valid(payload))
) STRICT;
`},{version:8,sql:`
CREATE TABLE collaboration_sessions (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),agent_id TEXT NOT NULL REFERENCES agents(id),
 record TEXT NOT NULL CHECK(json_valid(record)),active INTEGER NOT NULL DEFAULT 1 CHECK(active IN (0,1))
) STRICT;
CREATE TABLE session_credentials (
 id TEXT PRIMARY KEY,session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),token_id TEXT NOT NULL REFERENCES agent_tokens(id),
 verifier TEXT NOT NULL UNIQUE,prefix TEXT NOT NULL,expires_at INTEGER NOT NULL,revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1)),row_version INTEGER NOT NULL DEFAULT 1
) STRICT;
CREATE TABLE instruction_acks (
 project_id TEXT NOT NULL REFERENCES instructions(project_id),session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),revision INTEGER NOT NULL,
 sha256 TEXT NOT NULL,acknowledged_at TEXT NOT NULL,PRIMARY KEY(session_id,revision),
 FOREIGN KEY(project_id,revision) REFERENCES instruction_revisions(project_id,revision)
) STRICT;
`},{version:9,sql:`
ALTER TABLE specs ADD COLUMN published_title TEXT;
`},{version:10,sql:`
ALTER TABLE projects ADD COLUMN repository_revision INTEGER NOT NULL DEFAULT 0;
UPDATE projects SET repository_revision=1 WHERE repository IS NOT NULL;
UPDATE projects SET repository=json_set(repository,'$.id',id) WHERE repository IS NOT NULL AND json_extract(repository,'$.id') IS NULL;
ALTER TABLE projects ADD COLUMN tool_manifest TEXT NOT NULL DEFAULT '[]';
ALTER TABLE projects ADD COLUMN tool_manifest_revision INTEGER NOT NULL DEFAULT 0;
CREATE TABLE context_snapshots (
 id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),sha256 TEXT NOT NULL,content TEXT NOT NULL CHECK(json_valid(content)),created_at TEXT NOT NULL,
 UNIQUE(ticket_id,sha256)
) STRICT;
CREATE TRIGGER context_snapshots_immutable_update BEFORE UPDATE ON context_snapshots BEGIN SELECT RAISE(ABORT,'IMMUTABLE_SNAPSHOT'); END;
CREATE TRIGGER context_snapshots_immutable_delete BEFORE DELETE ON context_snapshots BEGIN SELECT RAISE(ABORT,'IMMUTABLE_SNAPSHOT'); END;
`},{version:11,sql:`
CREATE TABLE tool_manifest_revisions (
 project_id TEXT NOT NULL REFERENCES projects(id),revision INTEGER NOT NULL,sha256 TEXT NOT NULL,entries TEXT NOT NULL CHECK(json_valid(entries)),
 created_at TEXT NOT NULL,actor_id TEXT NOT NULL,PRIMARY KEY(project_id,revision)
) STRICT;
INSERT INTO tool_manifest_revisions SELECT p.id,0,'4f53cda18c2baa0c0354bb5f9a3ecbe5ed12ab4d8e11ba873c2f11161202b945','[]',p.created_at,i.owner_id FROM projects p CROSS JOIN local_identity i WHERE p.tool_manifest_revision=0 AND p.tool_manifest='[]';
CREATE TRIGGER tool_manifest_immutable_update BEFORE UPDATE ON tool_manifest_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_MANIFEST'); END;
CREATE TRIGGER tool_manifest_immutable_delete BEFORE DELETE ON tool_manifest_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_MANIFEST'); END;
CREATE TABLE tool_environment_reports (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,project_id TEXT NOT NULL REFERENCES projects(id),session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),
 manifest_revision INTEGER NOT NULL,actor_id TEXT NOT NULL,source TEXT NOT NULL CHECK(source IN ('session_reported','owner_confirmed')),reported_at TEXT NOT NULL,
 observations TEXT NOT NULL CHECK(json_valid(observations)),readiness TEXT NOT NULL CHECK(json_valid(readiness)),
 FOREIGN KEY(project_id,manifest_revision) REFERENCES tool_manifest_revisions(project_id,revision)
) STRICT;
CREATE TRIGGER tool_reports_immutable_update BEFORE UPDATE ON tool_environment_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REPORT'); END;
CREATE TRIGGER tool_reports_immutable_delete BEFORE DELETE ON tool_environment_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_REPORT'); END;
CREATE TABLE tool_sync_grants (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),manifest_revision INTEGER NOT NULL,entry_ids TEXT NOT NULL CHECK(json_valid(entry_ids)),created_at TEXT NOT NULL,actor_id TEXT NOT NULL,
 FOREIGN KEY(project_id,manifest_revision) REFERENCES tool_manifest_revisions(project_id,revision)
) STRICT;
CREATE TABLE tool_syncs (
 id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
`},{version:12,sql:`
ALTER TABLE tool_sync_grants ADD COLUMN revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1));
ALTER TABLE tool_sync_grants ADD COLUMN row_version INTEGER NOT NULL DEFAULT 1;
`},{version:13,sql:`
CREATE TABLE executions (
 id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),session_id TEXT REFERENCES collaboration_sessions(id),state TEXT NOT NULL CHECK(state IN ('active','completed','handed_off','stopped','cancelled')),record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE UNIQUE INDEX one_active_execution ON executions(ticket_id) WHERE state='active';
CREATE TABLE workspace_claims (
 project_id TEXT NOT NULL REFERENCES projects(id),host_label TEXT NOT NULL,workspace_label TEXT NOT NULL,execution_id TEXT NOT NULL UNIQUE REFERENCES executions(id),created_at TEXT NOT NULL,
 PRIMARY KEY(project_id,host_label,workspace_label)
) STRICT;
CREATE TABLE execution_acks (
 execution_id TEXT NOT NULL REFERENCES executions(id),snapshot_id TEXT NOT NULL REFERENCES context_snapshots(id),acknowledged_at TEXT NOT NULL,actor_id TEXT NOT NULL,PRIMARY KEY(execution_id,snapshot_id)
) STRICT;
CREATE TRIGGER execution_acks_immutable_update BEFORE UPDATE ON execution_acks BEGIN SELECT RAISE(ABORT,'IMMUTABLE_EXECUTION_ACK'); END;
CREATE TRIGGER execution_acks_immutable_delete BEFORE DELETE ON execution_acks BEGIN SELECT RAISE(ABORT,'IMMUTABLE_EXECUTION_ACK'); END;
`},{version:14,sql:`
CREATE TABLE execution_progress (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,execution_id TEXT NOT NULL REFERENCES executions(id),record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE TRIGGER execution_progress_immutable_update BEFORE UPDATE ON execution_progress BEGIN SELECT RAISE(ABORT,'IMMUTABLE_PROGRESS'); END;
CREATE TRIGGER execution_progress_immutable_delete BEFORE DELETE ON execution_progress BEGIN SELECT RAISE(ABORT,'IMMUTABLE_PROGRESS'); END;
`},{version:15,sql:`
CREATE TABLE execution_ack_reports (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,execution_id TEXT NOT NULL REFERENCES executions(id),snapshot_id TEXT NOT NULL REFERENCES context_snapshots(id),record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE TRIGGER execution_ack_reports_immutable_update BEFORE UPDATE ON execution_ack_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ACK_REPORT'); END;
CREATE TRIGGER execution_ack_reports_immutable_delete BEFORE DELETE ON execution_ack_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ACK_REPORT'); END;
`},{version:16,sql:`
CREATE TABLE completions (
 id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),execution_id TEXT NOT NULL UNIQUE REFERENCES executions(id),sha256 TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE TABLE parent_closures (
 id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),sha256 TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
ALTER TABLE tickets ADD COLUMN current_completion_id TEXT REFERENCES completions(id);
ALTER TABLE tickets ADD COLUMN current_closure_id TEXT REFERENCES parent_closures(id);
CREATE TABLE confirmations (
 id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),execution_id TEXT REFERENCES executions(id),completion_id TEXT REFERENCES completions(id),record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE TRIGGER completions_immutable_update BEFORE UPDATE ON completions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_COMPLETION'); END;
CREATE TRIGGER completions_immutable_delete BEFORE DELETE ON completions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_COMPLETION'); END;
CREATE TRIGGER closures_immutable_update BEFORE UPDATE ON parent_closures BEGIN SELECT RAISE(ABORT,'IMMUTABLE_CLOSURE'); END;
CREATE TRIGGER closures_immutable_delete BEFORE DELETE ON parent_closures BEGIN SELECT RAISE(ABORT,'IMMUTABLE_CLOSURE'); END;
CREATE TRIGGER confirmations_immutable_update BEFORE UPDATE ON confirmations BEGIN SELECT RAISE(ABORT,'IMMUTABLE_CONFIRMATION'); END;
CREATE TRIGGER confirmations_immutable_delete BEFORE DELETE ON confirmations BEGIN SELECT RAISE(ABORT,'IMMUTABLE_CONFIRMATION'); END;
`},{version:17,sql:`
CREATE TABLE delivery_reports (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,execution_id TEXT NOT NULL REFERENCES executions(id),sha256 TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE TABLE delivery_revisions (execution_id TEXT PRIMARY KEY REFERENCES executions(id),revision INTEGER NOT NULL DEFAULT 0) STRICT;
INSERT INTO delivery_revisions SELECT id,0 FROM executions;
ALTER TABLE confirmations ADD COLUMN sha256 TEXT;
CREATE TRIGGER delivery_reports_immutable_update BEFORE UPDATE ON delivery_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_DELIVERY_REPORT'); END;
CREATE TRIGGER delivery_reports_immutable_delete BEFORE DELETE ON delivery_reports BEGIN SELECT RAISE(ABORT,'IMMUTABLE_DELIVERY_REPORT'); END;
`},{version:18,sql:`
WITH ranked AS (SELECT id,1024*row_number() OVER (PARTITION BY project_id,parent_ticket_id,node_id,json_extract(record,'$.state'),json_extract(record,'$.board_column') ORDER BY position,id) next_position FROM tickets)
UPDATE tickets SET position=(SELECT next_position FROM ranked WHERE ranked.id=tickets.id),record=json_set(record,
 '$.tags',json(CASE WHEN json_type(record,'$.tags') IS NULL THEN '[]' WHEN json_type(record,'$.tags')='array' THEN json_extract(record,'$.tags') ELSE 'INVALID_LEGACY_TAGS' END),
 '$.position',(SELECT next_position FROM ranked WHERE ranked.id=tickets.id),'$.row_version',json_extract(record,'$.row_version')+1,'$.etag',printf('"ticket-%s-v%d"',id,json_extract(record,'$.row_version')+1));
ALTER TABLE tickets ADD COLUMN ticket_type TEXT GENERATED ALWAYS AS (json_extract(record,'$.type')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_state TEXT GENERATED ALWAYS AS (json_extract(record,'$.state')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_column TEXT GENERATED ALWAYS AS (json_extract(record,'$.board_column')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_revision INTEGER GENERATED ALWAYS AS (json_extract(record,'$.row_version')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_task_version INTEGER GENERATED ALWAYS AS (json_extract(record,'$.task_version')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_title TEXT GENERATED ALWAYS AS (json_extract(record,'$.title')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_key TEXT GENERATED ALWAYS AS (json_extract(record,'$.key')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_priority TEXT GENERATED ALWAYS AS (json_extract(record,'$.priority')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_tags TEXT GENERATED ALWAYS AS (json_extract(record,'$.tags')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_assignee TEXT GENERATED ALWAYS AS (json_extract(record,'$.assignee')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_session TEXT GENERATED ALWAYS AS (json_extract(record,'$.session_id')) VIRTUAL;
ALTER TABLE tickets ADD COLUMN ticket_attention TEXT GENERATED ALWAYS AS (json_extract(record,'$.attention')) VIRTUAL;
CREATE INDEX ticket_metadata ON tickets(project_id,parent_ticket_id,node_id,ticket_state,ticket_column,archived,position,id,ticket_revision,ticket_task_version,ticket_type,ticket_title,ticket_key,ticket_priority,ticket_tags,ticket_assignee,ticket_session,ticket_attention);
CREATE INDEX execution_ticket ON executions(ticket_id);
CREATE INDEX progress_execution_sequence ON execution_progress(execution_id,sequence);
CREATE INDEX hierarchy_object_action_sequence ON hierarchy_events(object_id,action,sequence);
`},{version:19,sql:`
CREATE TABLE spec_import_sources (
 id TEXT PRIMARY KEY, spec_id TEXT NOT NULL UNIQUE REFERENCES specs(id), record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
ALTER TABLE spec_revisions ADD COLUMN import_source_id TEXT REFERENCES spec_import_sources(id);
CREATE TRIGGER spec_import_sources_immutable_update BEFORE UPDATE ON spec_import_sources BEGIN SELECT RAISE(ABORT,'IMMUTABLE_IMPORT_SOURCE'); END;
CREATE TRIGGER spec_import_sources_immutable_delete BEFORE DELETE ON spec_import_sources BEGIN SELECT RAISE(ABORT,'IMMUTABLE_IMPORT_SOURCE'); END;
`},{version:20,sql:activityMigration},{version:21,sql:`
ALTER TABLE directory_grants ADD COLUMN access TEXT NOT NULL DEFAULT 'read' CHECK(access IN ('read','read_write'));
CREATE TABLE conversation_turns(session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),turn_id TEXT NOT NULL,ticket_id TEXT NOT NULL REFERENCES tickets(id),assignment_epoch INTEGER NOT NULL,snapshot_id TEXT NOT NULL REFERENCES context_snapshots(id),PRIMARY KEY(session_id,turn_id)) STRICT;
CREATE TABLE managed_threads(session_id TEXT PRIMARY KEY REFERENCES collaboration_sessions(id),thread_id TEXT NOT NULL UNIQUE,directory_grant_id TEXT NOT NULL REFERENCES directory_grants(id),connection_id TEXT NOT NULL,created_at TEXT NOT NULL) STRICT;
CREATE TABLE managed_bindings(id TEXT PRIMARY KEY,session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),thread_id TEXT NOT NULL,directory_grant_id TEXT NOT NULL REFERENCES directory_grants(id),connection_id TEXT NOT NULL,previous_thread_id TEXT,reason TEXT NOT NULL,created_at TEXT NOT NULL) STRICT;
CREATE TRIGGER managed_bindings_no_update BEFORE UPDATE ON managed_bindings BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER managed_bindings_no_delete BEFORE DELETE ON managed_bindings BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TABLE conversation_state(session_id TEXT PRIMARY KEY REFERENCES collaboration_sessions(id),event_sequence INTEGER NOT NULL DEFAULT 0,message_sequence INTEGER NOT NULL DEFAULT 0,order_revision INTEGER NOT NULL DEFAULT 0,runtime_sequence INTEGER NOT NULL DEFAULT 0) STRICT;
CREATE TABLE conversation_messages(session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),id TEXT NOT NULL,sequence INTEGER NOT NULL,record TEXT NOT NULL CHECK(json_valid(record)),native_connection_id TEXT NOT NULL DEFAULT '',complete INTEGER NOT NULL DEFAULT 0 CHECK(complete IN (0,1)),sort_order INTEGER NOT NULL,PRIMARY KEY(session_id,id),UNIQUE(session_id,sequence)) STRICT;
CREATE INDEX conversation_message_order ON conversation_messages(session_id,sort_order);
CREATE TABLE conversation_events(session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),sequence INTEGER NOT NULL,id TEXT NOT NULL UNIQUE,record TEXT NOT NULL CHECK(json_valid(record)),PRIMARY KEY(session_id,sequence)) STRICT;
CREATE TRIGGER conversation_events_no_update BEFORE UPDATE ON conversation_events BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER conversation_events_no_delete BEFORE DELETE ON conversation_events BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TABLE provider_requests(id TEXT PRIMARY KEY,session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),connection_id TEXT NOT NULL,provider_key TEXT NOT NULL,thread_id TEXT NOT NULL,turn_id TEXT NOT NULL,item_id TEXT NOT NULL,state TEXT NOT NULL CHECK(state IN ('pending','answered','expired')),record TEXT NOT NULL CHECK(json_valid(record))) STRICT;
CREATE UNIQUE INDEX provider_request_pending ON provider_requests(session_id,connection_id,provider_key) WHERE state='pending';
CREATE INDEX provider_requests_session ON provider_requests(session_id,state);
CREATE TABLE conversation_cursors(token TEXT PRIMARY KEY,session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),kind TEXT NOT NULL,last_sequence INTEGER NOT NULL,upper_sequence INTEGER NOT NULL,page_limit INTEGER NOT NULL,expires_at INTEGER NOT NULL,principal TEXT NOT NULL,direction TEXT NOT NULL CHECK(direction IN ('asc','desc')),order_revision INTEGER NOT NULL DEFAULT 0) STRICT;
CREATE TABLE conversation_history_sync(session_id TEXT PRIMARY KEY REFERENCES collaboration_sessions(id),connection_id TEXT NOT NULL,cursor TEXT,position INTEGER NOT NULL DEFAULT 0,complete INTEGER NOT NULL DEFAULT 0 CHECK(complete IN (0,1)),observed_at TEXT NOT NULL) STRICT;
CREATE TABLE provider_effects(id TEXT PRIMARY KEY,session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),kind TEXT NOT NULL,status TEXT NOT NULL CHECK(status IN ('saved','sending','accepted','failed','unknown')),scope TEXT NOT NULL,key TEXT NOT NULL,input_hash TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record)),UNIQUE(scope,key)) STRICT;
`},{version:22,sql:referencesMigration},{version:23,sql:decisionsMigration},{version:24,sql:attentionMigration},{version:25,sql:retrospectivesMigration},{version:26,sql:candidatesMigration},{version:27,sql:recoveryMigration},{version:28,sql:nativeToolMigration},{version:29,sql:`
UPDATE tickets SET record=json_set(record,'$.state','todo','$.board_column','todo','$.row_version',json_extract(record,'$.row_version')+1,'$.etag','"ticket-'||id||'-v'||(json_extract(record,'$.row_version')+1)||'"') WHERE json_extract(record,'$.state')='backlog';
WITH ranked AS (SELECT id,1024*ROW_NUMBER() OVER (PARTITION BY project_id,parent_ticket_id,node_id,json_extract(record,'$.state'),json_extract(record,'$.board_column') ORDER BY position,id) AS new_position FROM tickets)
UPDATE tickets SET position=(SELECT new_position FROM ranked WHERE ranked.id=tickets.id),record=json_set(record,'$.position',(SELECT new_position FROM ranked WHERE ranked.id=tickets.id),'$.row_version',json_extract(record,'$.row_version')+1,'$.etag','"ticket-'||id||'-v'||(json_extract(record,'$.row_version')+1)||'"') WHERE position<>(SELECT new_position FROM ranked WHERE ranked.id=tickets.id);
`},{version:30,sql:`CREATE TABLE merge_leases (target_key TEXT PRIMARY KEY,id TEXT NOT NULL UNIQUE,ticket_id TEXT NOT NULL REFERENCES tickets(id),expires_at INTEGER NOT NULL,record TEXT NOT NULL) STRICT;`},{version:31,sql:`
CREATE TABLE ticket_sessions(ticket_id TEXT NOT NULL REFERENCES tickets(id),session_id TEXT NOT NULL REFERENCES collaboration_sessions(id),linked_at TEXT NOT NULL,PRIMARY KEY(ticket_id,session_id)) STRICT;
INSERT OR IGNORE INTO ticket_sessions SELECT e.ticket_id,e.session_id,coalesce(json_extract(e.record,'$.started_at'),'1970-01-01T00:00:00.000Z') FROM executions e WHERE e.session_id IS NOT NULL;
INSERT OR IGNORE INTO ticket_sessions SELECT id,json_extract(record,'$.session_id'),'1970-01-01T00:00:00.000Z' FROM tickets WHERE json_extract(record,'$.session_id') IS NOT NULL;
DROP INDEX one_active_execution;
CREATE UNIQUE INDEX one_active_participant_execution ON executions(ticket_id,session_id) WHERE state='active' AND session_id IS NOT NULL;
CREATE UNIQUE INDEX one_active_owner_execution ON executions(ticket_id) WHERE state='active' AND session_id IS NULL;
CREATE TRIGGER execution_participant_link AFTER INSERT ON executions WHEN NEW.session_id IS NOT NULL BEGIN
 INSERT OR IGNORE INTO ticket_sessions VALUES(NEW.ticket_id,NEW.session_id,json_extract(NEW.record,'$.started_at'));
END;
CREATE TRIGGER claimed_participant_link AFTER INSERT ON hierarchy_events WHEN NEW.action='ticket.claimed' AND json_extract(NEW.payload,'$.target_session_id') IS NOT NULL BEGIN
 INSERT OR IGNORE INTO ticket_sessions SELECT NEW.object_id,s.id,NEW.created_at FROM collaboration_sessions s JOIN tickets t ON t.project_id=s.project_id WHERE t.id=NEW.object_id AND s.id=json_extract(NEW.payload,'$.target_session_id');
END;
`},{version:32,sql:`
CREATE TABLE local_agent_connections(provider TEXT PRIMARY KEY,agent_id TEXT NOT NULL REFERENCES agents(id),token_id TEXT NOT NULL REFERENCES agent_tokens(id),enabled INTEGER NOT NULL CHECK(enabled IN(0,1)),row_version INTEGER NOT NULL,scopes TEXT NOT NULL CHECK(json_valid(scopes))) STRICT;
`},{version:33,sql:`
CREATE TRIGGER linked_participant AFTER INSERT ON hierarchy_events WHEN NEW.action='ticket.session_linked' BEGIN
 INSERT OR IGNORE INTO ticket_sessions SELECT NEW.object_id,s.id,NEW.created_at FROM collaboration_sessions s JOIN tickets t ON t.project_id=s.project_id WHERE t.id=NEW.object_id AND s.id=json_extract(NEW.payload,'$.target_session_id');
END;
INSERT OR IGNORE INTO ticket_sessions SELECT e.object_id,s.id,e.created_at FROM hierarchy_events e JOIN collaboration_sessions s ON s.id=coalesce(json_extract(e.payload,'$.target_session_id'),json_extract(e.payload,'$.session_id')) JOIN tickets t ON t.id=e.object_id AND t.project_id=s.project_id WHERE e.action='ticket.claimed';
`}];

const digest=(sql:string)=>createHash('sha256').update(sql).digest('hex');

/** Each migration's DDL, data and version commit together, including on retry. */
export function migrate(db: DatabaseSync, steps: Migration[]): void {
  registerMutationFunctions(db);
  db.exec('BEGIN IMMEDIATE');
  try {
    migrateInTransaction(db,steps);
    db.exec('COMMIT');
  } catch(error) {db.exec('ROLLBACK');throw error;}
}

/** Startup holds a write fence across capture, migration and final validation. */
export function migrateInTransaction(db:DatabaseSync,steps:Migration[]):void {
    if(!db.isTransaction)throw Error('MIGRATION_TRANSACTION_REQUIRED');
    const expected=steps.at(-1)?.version ?? 0;
    const current=Number(db.prepare('PRAGMA user_version').get()?.user_version);
    if(current>expected) throw new Error('UNSUPPORTED_SCHEMA');
    db.exec('CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, checksum TEXT NOT NULL) STRICT');
    for(let i=0;i<steps.length;i++) {
      const step=steps[i]!;
      if(step.version!==i+1) throw new Error('MIGRATION_SEQUENCE');
      const checksum=digest(step.sql);
      if(step.version<=current) {
        if(db.prepare('SELECT checksum FROM schema_migrations WHERE version=?').get(step.version)?.checksum!==checksum)
          throw new Error('MIGRATION_CHECKSUM');
      } else {
        withRestoreActivitySuppressed(db,()=>db.exec(step.sql));
        db.prepare('INSERT INTO schema_migrations VALUES (?,?)').run(step.version,checksum);
        db.exec(`PRAGMA user_version=${step.version}`);
      }
    }
}

export type Store = {
  db: DatabaseSync;
  identity: {owner_id:string;workspace_id:string};
  close:()=>void;
};
