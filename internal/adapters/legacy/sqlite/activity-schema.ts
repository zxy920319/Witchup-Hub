// Static descriptors generate deterministic migration SQL; request data never constructs SQL.
type Descriptor={table:string;projects:string;type:string;id:string;version?:string;insert?:string;update?:string;payload?:Record<string,string>;when?:string};
const one=(expression:string)=>`SELECT ${expression} project_id`,ticketProject=(id:string)=>`SELECT project_id FROM tickets WHERE id=${id}`,executionProject=(id:string)=>`SELECT t.project_id FROM executions e JOIN tickets t ON t.id=e.ticket_id WHERE e.id=${id}`,executionTicket=(id:string)=>`(SELECT ticket_id FROM executions WHERE id=${id})`;
const etagVersion=(kind:string)=>`NULLIF(CAST(substr(json_extract(NEW.record,'$.etag'),length('"${kind}-'||NEW.id||'-v')+1) AS INTEGER),0)`;
const descriptors:Descriptor[]=[
 {table:'projects',projects:one('NEW.id'),type:'project',id:'NEW.id',version:'NEW.row_version',insert:'project.created',update:'project.updated'},
 {table:'nodes',projects:one('NEW.project_id'),type:'node',id:'NEW.id',version:'NEW.row_version',insert:'node.created',update:'node.updated'},
 {table:'tickets',projects:one('NEW.project_id'),type:'ticket',id:'NEW.id',version:"json_extract(NEW.record,'$.row_version')",insert:'ticket.created',update:'ticket.updated',payload:{assignment_epoch:"json_extract(NEW.record,'$.assignment_epoch')",completion_id:'NEW.current_completion_id',closure_id:'NEW.current_closure_id'},when:'NEW.record<>OLD.record OR NEW.active_execution_id IS NOT OLD.active_execution_id OR NEW.current_completion_id IS NOT OLD.current_completion_id OR NEW.current_closure_id IS NOT OLD.current_closure_id'},
 {table:'instructions',projects:one('NEW.project_id'),type:'instruction',id:'NEW.project_id',version:'NEW.row_version',insert:'instruction.created',update:'instruction.updated'},
 {table:'instruction_revisions',projects:one('NEW.project_id'),type:'instruction',id:'NEW.project_id',version:'NEW.revision',insert:'instruction.published',payload:{revision_id:'NEW.id'}},
 {table:'specs',projects:one('NEW.project_id'),type:'spec',id:'NEW.id',version:'NEW.row_version',insert:'spec.created',update:'spec.updated'},
 {table:'spec_import_sources',projects:'SELECT project_id FROM specs WHERE id=NEW.spec_id',type:'spec_source',id:'NEW.id',insert:'spec.source_imported',payload:{spec_id:'NEW.spec_id',import_source_id:'NEW.id'}},
 {table:'spec_revisions',projects:'SELECT project_id FROM specs WHERE id=NEW.document_id',type:'spec',id:'NEW.document_id',version:'NEW.revision',insert:'spec.published',payload:{revision_id:'NEW.id',import_source_id:'NEW.import_source_id'}},
 {table:'collaboration_sessions',projects:one('NEW.project_id'),type:'session',id:'NEW.id',version:etagVersion('session'),insert:'session.created',update:'session.updated',payload:{session_id:'NEW.id'},when:'NEW.record<>OLD.record OR NEW.active<>OLD.active'},
 {table:'session_credentials',projects:'SELECT project_id FROM collaboration_sessions WHERE id=NEW.session_id',type:'credential',id:'NEW.id',version:'NEW.row_version',insert:'session.credential_created',update:'session.credential_updated',payload:{session_id:'NEW.session_id'}},
 {table:'agents',projects:'SELECT project_id FROM collaboration_sessions WHERE agent_id=NEW.id UNION SELECT g.project_id FROM token_grants g JOIN agent_tokens t ON t.id=g.token_id WHERE t.agent_id=NEW.id',type:'agent',id:'NEW.id',version:'NEW.row_version',update:'agent.updated'},
 {table:'agent_tokens',projects:'SELECT project_id FROM token_grants WHERE token_id=NEW.id',type:'credential',id:'NEW.id',version:'NEW.row_version',update:'token.updated'},
 {table:'token_grants',projects:one('NEW.project_id'),type:'credential',id:'NEW.token_id',insert:'token.project_granted'},
 {table:'instruction_acks',projects:one('NEW.project_id'),type:'instruction_ack',id:'NEW.session_id',version:'NEW.revision',insert:'instruction.acknowledged',payload:{session_id:'NEW.session_id',acknowledged_revision:'NEW.revision'}},
 {table:'tool_manifest_revisions',projects:one('NEW.project_id'),type:'project_tools',id:'NEW.project_id',version:'NEW.revision',insert:'tools.manifest_published',payload:{manifest_revision:'NEW.revision'}},
 {table:'tool_environment_reports',projects:one('NEW.project_id'),type:'tool_report',id:'NEW.id',insert:'tools.environment_reported',payload:{session_id:'NEW.session_id',manifest_revision:'NEW.manifest_revision',report_source:'NEW.source'}},
 {table:'tool_sync_grants',projects:one('NEW.project_id'),type:'tool_grant',id:'NEW.id',version:'NEW.row_version',insert:'tools.sync_authorized',update:'tools.sync_grant_updated'},
 {table:'tool_syncs',projects:one('NEW.project_id'),type:'tool_sync',id:'NEW.id',insert:'tools.sync_attempted'},
 {table:'executions',projects:ticketProject('NEW.ticket_id'),type:'execution',id:'NEW.id',version:etagVersion('execution'),insert:'execution.started',update:'execution.updated',payload:{ticket_id:'NEW.ticket_id',execution_id:'NEW.id',snapshot_id:"json_extract(NEW.record,'$.acked_snapshot_id')",assignment_epoch:"json_extract(NEW.record,'$.assignment_epoch')"}},
 {table:'execution_progress',projects:executionProject('NEW.execution_id'),type:'progress',id:'NEW.id',insert:'execution.progress_reported',payload:{ticket_id:executionTicket('NEW.execution_id'),execution_id:'NEW.execution_id'}},
 {table:'execution_ack_reports',projects:executionProject('NEW.execution_id'),type:'execution_ack',id:'NEW.id',insert:'execution.context_acknowledged',payload:{ticket_id:executionTicket('NEW.execution_id'),execution_id:'NEW.execution_id',snapshot_id:'NEW.snapshot_id'}},
 {table:'completions',projects:ticketProject('NEW.ticket_id'),type:'completion',id:'NEW.id',insert:'execution.completed',payload:{ticket_id:'NEW.ticket_id',execution_id:'NEW.execution_id',completion_id:'NEW.id'}},
 {table:'parent_closures',projects:ticketProject('NEW.ticket_id'),type:'closure',id:'NEW.id',insert:'parent.closed',payload:{ticket_id:'NEW.ticket_id',closure_id:'NEW.id'}},
 {table:'confirmations',projects:ticketProject('NEW.ticket_id'),type:'confirmation',id:'NEW.id',insert:'delivery.owner_confirmed',payload:{ticket_id:'NEW.ticket_id',execution_id:'NEW.execution_id',completion_id:'NEW.completion_id',dimension:"json_extract(NEW.record,'$.dimension')",state:"json_extract(NEW.record,'$.state')"}},
 {table:'delivery_reports',projects:executionProject('NEW.execution_id'),type:'delivery_report',id:'NEW.id',insert:'delivery.reported',payload:{ticket_id:executionTicket('NEW.execution_id'),execution_id:'NEW.execution_id',dimension:"json_extract(NEW.record,'$.dimension')",state:"json_extract(NEW.record,'$.state')",report_source:"json_extract(NEW.record,'$.source')"}},
];
const context=(key:string)=>`json_extract(acb_audit_context(),'$.${key}')`;
function trigger(d:Descriptor,mode:'INSERT'|'UPDATE',kind:string){const version=d.version??'1',before=mode==='INSERT'?'NULL':version.replaceAll('NEW.','OLD.'),payload={reason:context('reason'),session_id:context('session_id'),...d.payload},json=`json_object(${Object.entries(payload).flatMap(([k,v])=>["'"+k+"'",v]).join(',')})`;return `
CREATE TRIGGER activity_${d.table}_${mode.toLowerCase()} AFTER ${mode} ON ${d.table} ${mode==='UPDATE'&&d.when?'WHEN '+d.when:''} BEGIN
 INSERT INTO project_activity_state(project_id,sequence,started_at) SELECT project_id,1,acb_audit_time() FROM (${d.projects}) WHERE project_id IS NOT NULL ON CONFLICT(project_id) DO UPDATE SET sequence=sequence+1;
 INSERT INTO project_activity(project_id,sequence,id,object_type,object_id,kind,before_version,after_version,created_at,actor_id,request_id,source,operation,payload)
 SELECT p.project_id,s.sequence,acb_audit_uuid(),'${d.type}',${d.id},'${kind}',${before},${version},acb_audit_time(),${context('actor_id')},${context('request_id')},coalesce(${context('source')},'local_database'),${context('operation')},${json}
 FROM (${d.projects}) p JOIN project_activity_state s ON s.project_id=p.project_id;
END;`;}
export const activityMigration=`
CREATE TABLE project_activity_state(project_id TEXT PRIMARY KEY REFERENCES projects(id),sequence INTEGER NOT NULL CHECK(sequence BETWEEN 1 AND 9007199254740991),started_at TEXT NOT NULL) STRICT;
CREATE TABLE project_activity(project_id TEXT NOT NULL REFERENCES projects(id),sequence INTEGER NOT NULL,id TEXT NOT NULL UNIQUE,object_type TEXT NOT NULL,object_id TEXT NOT NULL,kind TEXT NOT NULL,before_version INTEGER,after_version INTEGER,created_at TEXT NOT NULL,actor_id TEXT,request_id TEXT,source TEXT NOT NULL,operation TEXT,payload TEXT NOT NULL CHECK(json_valid(payload)),PRIMARY KEY(project_id,sequence)) STRICT;
CREATE INDEX activity_object_sequence ON project_activity(project_id,object_id,sequence);
CREATE TABLE activity_cursors(token TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),principal TEXT NOT NULL,object_id TEXT NOT NULL,last_sequence INTEGER NOT NULL,upper_sequence INTEGER NOT NULL,kind TEXT NOT NULL CHECK(kind IN ('page','checkpoint')),expires_at INTEGER NOT NULL) STRICT;
CREATE INDEX activity_cursor_reuse ON activity_cursors(project_id,principal,object_id,last_sequence,upper_sequence,kind,expires_at);
CREATE TRIGGER activity_immutable_update BEFORE UPDATE ON project_activity BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ACTIVITY'); END;
CREATE TRIGGER activity_immutable_delete BEFORE DELETE ON project_activity BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ACTIVITY'); END;
`+descriptors.map(d=>(d.insert?trigger(d,'INSERT',d.insert):'')+(d.update?trigger(d,'UPDATE',d.update):'')).join('\n');

// Forward migration22 only: do not append these descriptors to migration20.
const referenceDescriptors:Descriptor[]=[
 {table:'project_references',projects:one('NEW.project_id'),type:'reference',id:'NEW.id',version:'NEW.row_version',insert:'reference.created',update:'reference.updated',when:'NEW.record<>OLD.record'},
 {table:'attachments',projects:one('NEW.project_id'),type:'attachment',id:'NEW.id',insert:'attachment.created'},
];
export const referenceActivityMigration=referenceDescriptors.map(d=>(d.insert?trigger(d,'INSERT',d.insert):'')+(d.update?trigger(d,'UPDATE',d.update):'')).join('\n');

// Forward migration23 only: historical migration SQL remains frozen.
export const decisionActivityMigration=trigger({table:'decisions',projects:ticketProject('NEW.ticket_id'),type:'decision',id:'NEW.id',version:'NEW.version',insert:'decision.saved',payload:{ticket_id:'NEW.ticket_id',decision_id:'NEW.id',session_id:'NEW.session_id'}},'INSERT','decision.saved');

// Appended only to forward migration25; earlier generated SQL stays byte-identical.
const retrospectiveDescriptor:Descriptor={table:'retrospectives',projects:one('NEW.project_id'),type:'retrospective',id:'NEW.id',version:'NEW.row_version',payload:{ticket_id:'NEW.ticket_id',state:'NEW.state'}};
export const retrospectiveActivityMigration=trigger(retrospectiveDescriptor,'INSERT','retrospective.created')+trigger(retrospectiveDescriptor,'UPDATE','retrospective.updated');

const candidateDescriptor:Descriptor={table:'knowledge_candidates',projects:one('NEW.project_id'),type:'knowledge_candidate',id:'NEW.id',version:'NEW.row_version',payload:{retro_id:'NEW.retro_id',state:'NEW.state'}};
export const candidateActivityMigration=trigger(candidateDescriptor,'INSERT','candidate.proposed')+trigger(candidateDescriptor,'UPDATE','candidate.updated')+
 trigger({table:'retrospective_action_links',projects:one('NEW.project_id'),type:'retrospective_action',id:'NEW.id',payload:{retro_id:'NEW.retro_id',candidate_id:'NEW.candidate_id',ticket_id:'NEW.ticket_id'}},'INSERT','retrospective.action_created');
