import {retrospectiveActivityMigration} from './activity-schema.ts';

export const retrospectivesMigration = `
CREATE TABLE retrospectives (
 id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id),
 ticket_id TEXT REFERENCES tickets(id), node_id TEXT REFERENCES nodes(id),
 scope_key TEXT NOT NULL, state TEXT NOT NULL CHECK(state IN ('draft','recorded')),
 row_version INTEGER NOT NULL DEFAULT 1, record TEXT NOT NULL CHECK(json_valid(record))
) STRICT;
CREATE UNIQUE INDEX retrospective_open_scope ON retrospectives(project_id,scope_key) WHERE state='draft';
CREATE INDEX retrospective_project ON retrospectives(project_id,id);
CREATE TABLE retrospective_revisions (
 id TEXT PRIMARY KEY, retro_id TEXT NOT NULL REFERENCES retrospectives(id),
 revision INTEGER NOT NULL, record TEXT NOT NULL CHECK(json_valid(record)),
 provenance TEXT NOT NULL CHECK(json_valid(provenance)), created_at TEXT NOT NULL,
 UNIQUE(retro_id,revision)
) STRICT;
CREATE TRIGGER retrospective_revisions_no_update BEFORE UPDATE ON retrospective_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER retrospective_revisions_no_delete BEFORE DELETE ON retrospective_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
` + retrospectiveActivityMigration;

const text=(maxLength:number,minLength=0)=>({type:'string',minLength,maxLength});
const uuid={type:'string',format:'uuid'},nullableUUID={type:['string','null'],format:'uuid'};
const object=(properties:Record<string,unknown>,required=Object.keys(properties))=>({type:'object',additionalProperties:false,properties,required});
const strings={type:'array',maxItems:50,uniqueItems:true,items:text(2000,1)};
const ids={type:'array',maxItems:100,uniqueItems:true,items:uuid};
const provenance=object({actor_id:uuid,session_id:nullableUUID,source:{enum:['owner_confirmed','session_reported']},user_instruction:text(4000,1)});
const create={scope:{enum:['ticket','board']},ticket_id:nullableUUID,node_id:nullableUUID,title:text(200,1),body:text(200000),
 source_ids:ids,unknowns:strings,user_instruction:text(4000,1),authorization_decision_id:nullableUUID};
const mutable={title:create.title,body:create.body,source_ids:ids,unknowns:strings,state:{enum:['draft','recorded']},receipt:text(4000)};
const retrospective=object({id:uuid,etag:text(200,1),project_id:uuid,ticket_id:nullableUUID,node_id:nullableUUID,scope:create.scope,
 title:create.title,body:create.body,source_ids:ids,unknowns:strings,state:mutable.state,receipt:mutable.receipt,
 sources:{type:'array',maxItems:100,items:object({id:uuid,kind:{enum:['ticket','execution','completion','closure','decision','reference']},version:text(300,1)})},
 action_ticket_ids:{type:'array',items:uuid},authorization_decision_id:nullableUUID,provenance,
 revision:{type:'integer',minimum:1},created_at:{type:'string',format:'date-time'},updated_at:{type:'string',format:'date-time'}});
export const retrospectiveSchemas:Record<string,object>={
 RetroCreate:object(create,['scope','ticket_id','title','body','source_ids','user_instruction']),
 RetroPatch:{...object(mutable,[]),minProperties:1},
 Retrospective:retrospective,
 RetrospectiveResponse:object({data:{$ref:'Retrospective#'},meta:{$ref:'Meta#'}}),
 RetrospectiveSummary:object(Object.fromEntries(['id','etag','project_id','ticket_id','node_id','scope','title','state','revision','created_at','updated_at'].map(key=>[key,retrospective.properties[key]]))),
 RetrospectiveListResponse:object({data:{type:'array',items:{$ref:'RetrospectiveSummary#'}},meta:{$ref:'Meta#'},page:{$ref:'Page#'}}),
 RetrospectiveRevision:object({id:uuid,etag:text(200,1),retro_id:uuid,revision:{type:'integer',minimum:1},record:{$ref:'Retrospective#'},provenance,created_at:{type:'string',format:'date-time'}}),
 RetrospectiveRevisionResponse:object({data:{$ref:'RetrospectiveRevision#'},meta:{$ref:'Meta#'}}),
 RetrospectiveRevisionListResponse:object({data:{type:'array',items:{$ref:'RetrospectiveRevision#'}},meta:{$ref:'Meta#'},page:{$ref:'Page#'}}),
};
