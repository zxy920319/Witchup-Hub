import {randomUUID} from 'node:crypto';
import type {FastifyInstance,FastifyRequest} from 'fastify';
import type {Store} from './store.ts';
import type {Card,registerHierarchy} from './hierarchy.ts';
import type {registerContext} from './context.ts';
import type {registerExecutions} from './executions.ts';
import type {assessmentFor} from './ticket-assessment.ts';
import {agentActor} from './agents.ts';
import {auditIdentity,command,CommandError,match,reject} from './commands.ts';
import {contentHash} from './canonical.ts';
import {lastIntegration,verifiedIntegration} from './git-integration.ts';

const uuid={type:'string',format:'uuid'};
const params={type:'object',additionalProperties:false,required:['id'],properties:{id:uuid}};
const body=(properties:Record<string,object>)=>({type:'object',additionalProperties:false,required:Object.keys(properties),properties});
const signature={type:'string',pattern:'^[a-f0-9]{64}$'};
const reason={type:'string',minLength:1,maxLength:4000,pattern:'\\S'};
type Route={Params:{id:string}};
type Input={signature:string;reason:string;delegate_session_id:string|null};
type Grant={grant_id:string;signature:string;reason:string;delegate_session_id:string;agent_id:string;owner_id:string;expires_at:string};
type View=ReturnType<typeof assessmentFor>&{child_blockers?:{ticket_id:string;key:string;state:string;reason:string;explanation:string;action:string}[]};

export function registerOwnerDecision(app:FastifyInstance,store:Store,clock:()=>number,
 h:ReturnType<typeof registerHierarchy>,context:ReturnType<typeof registerContext>,
 execution:ReturnType<typeof registerExecutions>,assessment:(id:string)=>View,
 tryComplete:(request:FastifyRequest,c:Card)=>void){
 const {db,identity}=store;
 const now=()=>new Date(clock()).toISOString();
 function history(id:string){
  return db.prepare("SELECT action,actor_id,created_at,payload FROM hierarchy_events WHERE object_id=? AND action GLOB 'owner.*' ORDER BY sequence").all(id).map(row=>{
   const payload=JSON.parse(String(row.payload));
   return {action:String(row.action),actor_id:String(row.actor_id),created_at:String(row.created_at),session_id:payload.session_id,decision:payload.owner_decision};
  });
 }
 function inspect(c:Card){
  const view=assessment(c.id),missing:string[]=[];
  const prepared=context.current(c,missing);
  const active=db.prepare("SELECT id,record FROM executions WHERE ticket_id=? AND state='active'").get(c.id);
  const gates=[...view.remaining_gates,...missing.map(id=>'DEPENDENCY_NOT_DONE '+id)];
  const repo=prepared.value.repository;
  const integration=lastIntegration(store,c);
  if(c.type==='code'&&c.completion_gate==='merged'&&!verifiedIntegration(store,c,active?String(active.id):null,view.completion_candidate?.result.result_commit,repo))gates.push('MERGE_CONFIRMATION_REQUIRED');
  if(active)gates.push('ACTIVE_EXECUTION '+active.id);
  const evidence={project_id:c.project_id,ticket_id:c.id,task_version:c.task_version,before:c.state,
   snapshot_hash:prepared.hash,evidence_signature:view.evidence_signature,target_branch:repo?.integration_branch??null,
   result_commit:view.completion_candidate?.result.result_commit??integration?.result_commit??null,
   gates:[...new Set(gates)],blockers:view.child_blockers??[],waivers:view.criteria.filter(i=>i.waiver).map(i=>i.id)};
  const signature=contentHash({workspace:identity.workspace_id,owner:identity.owner_id,card:c,active:active??null,evidence,view,integration});
  return {signature,prepared,evidence,view,active};
 }
 function current(request:FastifyRequest,id:string){
  const c=h.cardById(id);
  match(request,c.etag);
  if(['done','cancelled'].includes(c.state))throw new CommandError(409,'TICKET_CLOSED');
  return c;
 }
 function grantFor(c:Card,id:string){
  const event=history(c.id).filter(e=>e.decision.grant_id===id).at(-1);
  if(!event||event.action!=='owner.granted'||event.actor_id!==identity.owner_id)throw new CommandError(403,'FORBIDDEN');
  const grant=event.decision as Grant;
  // Imported audit history alone never conveys live authority.
  const scope=identity.workspace_id+':'+identity.owner_id+':POST:/api/v1/tickets/'+c.id+'/owner-decision';
  if(!db.prepare("SELECT 1 FROM idempotency WHERE scope=? AND json_extract(response,'$.grant_id')=? AND json_extract(response,'$.digest')=?").get(scope,id,contentHash(grant)))throw new CommandError(403,'FORBIDDEN');
  return grant;
 }
 function close(c:Card,review:ReturnType<typeof inspect>,input:Input|Grant){
  const {view,evidence,prepared,active}=review;
  const snapshot=context.materialize(c,prepared);
  const id=randomUUID(),actor=auditIdentity(store),created_at=now();
  const data={id,etag:'"closure-'+id+'"',ticket_id:c.id,snapshot_id:snapshot.snapshot_id,
   descendant_signature:view.evidence_signature,valid:true,summary:'Owner decision · '+input.reason,
   acceptance_results:view.criteria.map(i=>({id:i.id,status:i.status==='pass'||i.status==='fail'?i.status:'not_run',evidence:i.evidence??'Not verified'})),
   source:'owner_confirmed',actor_id:identity.owner_id,session_id:null,created_at};
  if(active){
   const {record}=execution.currentExecution(c,String(active.id));
   record.state='stopped';record.ended_at=created_at;record.etag='"execution-'+record.id+'-stopped"';
   execution.saveExecution(record);
   db.prepare('DELETE FROM workspace_claims WHERE execution_id=?').run(record.id);
  }
  db.prepare('INSERT INTO parent_closures VALUES (?,?,?,?)').run(id,c.id,contentHash(data),JSON.stringify(data));
  db.prepare('UPDATE tickets SET current_closure_id=?,current_completion_id=NULL,active_execution_id=NULL WHERE id=?').run(id,c.id);
  c.state='done';c.board_column='done';c.closure_valid=true;c.attention={kind:'none',summary:''};c.row_version++;
  h.save(c);h.invalidate(c.parent_ticket_id,h.cards(c.project_id));
  h.audit(c.project_id,c.id,'owner.completed',{owner_decision:{...input,...evidence,owner_id:identity.owner_id,
   executor_id:actor.actor_id,closure_id:id,after:c.state,execution_id:active?.id??null}});
  return {etag:h.cardById(c.id).etag,ticket_id:c.id,closure_id:id,state:c.state,closure_valid:true};
 }
 app.get<Route>('/tickets/:id/owner-decision',{schema:{params}},async(request,reply)=>{
  try{
   const c=h.cardById(request.params.id),events=history(c.id);
   const review=['done','cancelled'].includes(c.state)?null:inspect(c);
   const sessions=agentActor(request)?[]:db.prepare('SELECT s.id,s.agent_id,a.name FROM collaboration_sessions s JOIN agents a ON a.id=s.agent_id WHERE s.project_id=? AND s.active=1 AND a.disabled=0 ORDER BY a.name,s.id').all(c.project_id);
   return {data:{id:c.id,key:c.key,etag:c.etag,state:c.state,closure_valid:c.closure_valid,signature:review?.signature??null,
    evidence:review?.evidence??null,assessment:review?.view??assessment(c.id),history:events,sessions},meta:{request_id:request.id}};
  }catch(e){if(e instanceof CommandError)return reject(reply,e.status,e.message);throw e;}
 });
 app.post<Route&{Body:Input}>('/tickets/:id/owner-decision',{schema:{params,body:body({signature,reason,delegate_session_id:{anyOf:[uuid,{type:'null'}]}})}},async(request,reply)=>command(store,request,reply,200,()=>{
  if(agentActor(request))throw new CommandError(403,'FORBIDDEN');
  const c=current(request,request.params.id),review=inspect(c),input=request.body;
  if(input.signature!==review.signature)throw new CommandError(409,'CONTEXT_STALE');
  if(!input.delegate_session_id)return close(c,review,input);
  const session=db.prepare('SELECT s.agent_id FROM collaboration_sessions s JOIN agents a ON a.id=s.agent_id WHERE s.id=? AND s.project_id=? AND s.active=1 AND a.disabled=0').get(input.delegate_session_id,c.project_id);
  if(!session)throw new CommandError(403,'FORBIDDEN');
  const grant={...input,...review.evidence,agent_id:session.agent_id,grant_id:randomUUID(),owner_id:identity.owner_id,expires_at:new Date(clock()+3600000).toISOString()};
  h.audit(c.project_id,c.id,'owner.granted',{owner_decision:grant});
  return {etag:c.etag,grant_id:grant.grant_id,digest:contentHash(grant),expires_at:grant.expires_at};
 }));
 for(const action of ['owner-revoke','owner-complete']){
  app.post<Route&{Body:{grant_id:string}}>('/tickets/:id/'+action,{schema:{params,body:body({grant_id:uuid})}},async(request,reply)=>command(store,request,reply,200,()=>{
   const actor=agentActor(request),c=current(request,request.params.id),grant=grantFor(c,request.body.grant_id);
   if(action==='owner-revoke'){
    if(actor)throw new CommandError(403,'FORBIDDEN');
    h.audit(c.project_id,c.id,'owner.revoked',{owner_decision:grant});
    return {etag:c.etag,grant_id:grant.grant_id,revoked:true};
   }
   if(!actor||!actor.sessionId||actor.sessionId!==grant.delegate_session_id||actor.id!==grant.agent_id||grant.expires_at<=now())throw new CommandError(403,'FORBIDDEN');
   const review=inspect(c);
   if(grant.signature!==review.signature)throw new CommandError(409,'CONTEXT_STALE');
   return close(c,review,grant);
  }));
 }
 app.post<Route>('/tickets/:id/retry-acceptance',{schema:{params,body:body({})}},async(request,reply)=>command(store,request,reply,200,()=>{
  const c=current(request,request.params.id);
  if(!db.prepare('SELECT 1 FROM tickets WHERE parent_ticket_id=?').get(c.id))throw new CommandError(409,'PARENT_NOT_EXECUTABLE');
  context.materialize(c);
  tryComplete(request,c);
  return assessment(c.id);
 }));
}
