import {candidateActivityMigration} from './activity-schema.ts';

export const candidatesMigration=`
CREATE TABLE knowledge_candidates (
 id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), retro_id TEXT NOT NULL REFERENCES retrospectives(id),
 proposal_key TEXT NOT NULL, input_hash TEXT NOT NULL, fingerprint TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('proposed','approved','rejected','implemented','retired')),
 row_version INTEGER NOT NULL DEFAULT 1, record TEXT NOT NULL CHECK(json_valid(record)), UNIQUE(retro_id,proposal_key)
) STRICT;
CREATE UNIQUE INDEX candidate_active_fingerprint ON knowledge_candidates(project_id,fingerprint) WHERE state IN ('proposed','approved','implemented');
CREATE INDEX candidate_project ON knowledge_candidates(project_id,id);
CREATE TABLE knowledge_candidate_revisions (
 id TEXT PRIMARY KEY, candidate_id TEXT NOT NULL REFERENCES knowledge_candidates(id), revision INTEGER NOT NULL,
 record TEXT NOT NULL CHECK(json_valid(record)), provenance TEXT NOT NULL CHECK(json_valid(provenance)), created_at TEXT NOT NULL,
 UNIQUE(candidate_id,revision)
) STRICT;
CREATE TRIGGER candidate_revisions_no_update BEFORE UPDATE ON knowledge_candidate_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER candidate_revisions_no_delete BEFORE DELETE ON knowledge_candidate_revisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TABLE retrospective_action_links (
 id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), retro_id TEXT NOT NULL REFERENCES retrospectives(id),
 candidate_id TEXT NOT NULL UNIQUE REFERENCES knowledge_candidates(id), action_key TEXT NOT NULL,
 input_hash TEXT NOT NULL, ticket_id TEXT NOT NULL UNIQUE REFERENCES tickets(id), record TEXT NOT NULL CHECK(json_valid(record)),
 UNIQUE(retro_id,action_key)
) STRICT;
CREATE TRIGGER retrospective_actions_no_update BEFORE UPDATE ON retrospective_action_links BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER retrospective_actions_no_delete BEFORE DELETE ON retrospective_action_links BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
`+candidateActivityMigration;

const text=(maxLength:number,minLength=0)=>({type:'string',minLength,maxLength});
const uuid={type:'string',format:'uuid'},nullableUUID={type:['string','null'],format:'uuid'};
const nullableText=(maxLength:number)=>({type:['string','null'],maxLength});
const object=(properties:Record<string,unknown>,required=Object.keys(properties))=>({type:'object',additionalProperties:false,properties,required});
const nullable=(schema:object)=>({anyOf:[schema,{type:'null'}]});
const classification={enum:['project_fact','recommendation','execution_rule','improvement']};
const strings=(maximum:number)=>({type:'array',maxItems:maximum,items:text(2000,1)});
const provenance=object({actor_id:uuid,session_id:nullableUUID,source:{enum:['owner_confirmed','session_reported']}});
const target=object({kind:{enum:['instruction','spec','repository']},document_id:uuid});
const source=object({retro_id:uuid,revision:{type:'integer',minimum:1},sha256:{type:'string',pattern:'^[a-f0-9]{64}$'}});
const replaces={type:'array',maxItems:10,items:object({id:uuid,etag:text(200,1)})};
const applicability=object({module:text(500,1),change_type:text(500,1),version:text(500,1)});
const input={retro_id:uuid,retro_revision:{type:'integer',minimum:1},proposal_key:{type:'string',pattern:'^[a-zA-Z0-9._-]{1,128}$'},title:text(200,1),body:text(50000,1),future_use:text(4000,1),applicability,
 evidence:{...strings(30),minItems:1},assumptions:strings(30),suggested_classification:classification,change_type:{enum:['add','revise','merge','simplify','retire']},replaces};
const implementationStatus={enum:['not_approved','pending','applied_to_revision','retired_original','pending_external_verification','ticket_created','applied_to_completion']};
const implementation=object({status:implementationStatus,target:nullable(target),baseline_revision:{type:['integer','null'],minimum:0},baseline_sha256:nullableText(64),
 revision:{type:['integer','null'],minimum:1},sha256:nullableText(64),excerpt:nullableText(50000),receipt:text(4000),actor_id:nullableUUID,recorded_at:{type:['string','null'],format:'date-time'},
 ticket_id:nullableUUID,completion_id:nullableUUID,closure_id:nullableUUID,
 repository_report:nullable(object({commit:{type:'string',pattern:'^[a-f0-9]{40,64}$'},path:text(2000,1),evidence:text(4000,1)}))});
const approval=nullable(object({classification:nullable(classification),decision:{enum:['approve','reject']},target:nullable(target),receipt:text(4000,1),actor_id:uuid,created_at:{type:'string',format:'date-time'}}));
const candidate=object({id:uuid,etag:text(200,1),project_id:uuid,proposal_key:input.proposal_key,title:input.title,body:input.body,future_use:input.future_use,applicability,evidence:input.evidence,assumptions:input.assumptions,superseded_by:nullableUUID,
 suggested_classification:classification,change_type:input.change_type,replaces,source,provenance,state:{enum:['proposed','approved','rejected','implemented','retired']},approval,implementation,
 revision:{type:'integer',minimum:1},created_at:{type:'string',format:'date-time'},updated_at:{type:'string',format:'date-time'}});
candidate.required=candidate.required.filter(field=>field!=='superseded_by');
export const candidateSchemas:Record<string,object>={
 CandidateActionCreate:object({candidate_id:uuid,action_key:{type:'string',pattern:'^[a-zA-Z0-9._-]{1,128}$'},parent_ticket_id:nullableUUID,node_id:nullableUUID,title:text(200,1),type:{enum:['code','general']},definition:{$ref:'TicketDefinition#'},priority:{enum:['P0','P1','P2','P3']},completion_gate:{enum:['work_completed','merged']},tags:{type:'array',maxItems:20,uniqueItems:true,items:text(50,1)}},['candidate_id','action_key','parent_ticket_id','node_id','title','type','definition','priority','completion_gate']),
 CandidateCreate:object(input),KnowledgeCandidate:candidate,
 CandidateReview:object({decision:{enum:['approve','reject']},classification:nullable(classification),target:nullable(target),receipt:text(4000,1)}),
 CandidateImplementation:object({kind:{enum:['publication','repository_report','completion']},revision:{type:'integer',minimum:1},sha256:{type:'string',pattern:'^[a-f0-9]{64}$'},excerpt:nullableText(50000),receipt:text(4000,1),commit:{type:'string',pattern:'^[a-f0-9]{40,64}$'},path:text(2000,1),evidence:text(4000,1),ticket_id:uuid,completion_id:nullableUUID,closure_id:nullableUUID},['kind','receipt']),
 CandidateResponse:object({data:{$ref:'KnowledgeCandidate#'},meta:{$ref:'Meta#'}}),
 CandidateActionResult:object({ticket_id:uuid,id:uuid,etag:text(200,1),kind:{enum:['completion','closure']},summary:text(200000),snapshot_id:uuid}),
 CandidateActionResultResponse:object({data:{$ref:'CandidateActionResult#'},meta:{$ref:'Meta#'}}),
 CandidateSummary:object({...Object.fromEntries(['id','etag','project_id','title','suggested_classification','change_type','source','state','revision','created_at','updated_at'].map(key=>[key,candidate.properties[key]])),classification:nullable(classification),implementation_status:implementationStatus}),
 CandidateListResponse:object({data:{type:'array',items:{$ref:'CandidateSummary#'}},meta:{$ref:'Meta#'},page:{$ref:'Page#'}}),
 CandidateRevision:object({id:uuid,etag:text(200,1),candidate_id:uuid,revision:{type:'integer',minimum:1},record:{$ref:'KnowledgeCandidate#'},provenance,created_at:{type:'string',format:'date-time'}}),
 CandidateRevisionListResponse:object({data:{type:'array',items:{$ref:'CandidateRevision#'}},meta:{$ref:'Meta#'},page:{$ref:'Page#'}}),
};
