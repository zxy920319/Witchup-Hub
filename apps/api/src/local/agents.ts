import {registerAuthorityCheck} from './authority-check.ts';
import {registerAgentBinding} from './agent-binding.ts';
import {stablePage,pageQuery} from './page.ts';
import {createHmac,randomBytes,randomUUID} from 'node:crypto';
import type {FastifyInstance,FastifyRequest} from 'fastify';
import type {Store} from './store.ts';
import {command,CommandError,digest,match,reject} from './commands.ts';

type AgentActor={id:string;tokenId:string;projects:string[];sessionId?:string;planningReason?:string;sourceEtag?:string;identity?:object;scopes?:string[]};
const actors=new WeakMap<FastifyRequest,AgentActor>();
export const agentActor=(request:FastifyRequest)=>actors.get(request);
const params={type:'object',additionalProperties:false,required:['id'],properties:{id:{type:'string',format:'uuid'}}};
const DAY=86400000;

export function agentAuthority(store:Store,pepper:string,clock:()=>number){
  if(!/^[a-f0-9]{64}$/.test(pepper))throw new Error('INVALID_TOKEN_PEPPER');
  const {db,identity}=store;
  const verifier=(secret:string)=>createHmac('sha256',pepper).update(secret).digest('hex');
  const rates=new Map<string,{window:number;reads:number;writes:number}>();
  function authorizeRead(request:FastifyRequest,path:string,charge=true){
    const header=request.headers.authorization;
    if(typeof header!=='string'||!/^Bearer ac[bs]_[a-f0-9]{64}$/i.test(header))throw new CommandError(401,'UNAUTHENTICATED');
    const credential=header.slice(7),session=credential.startsWith('acs_');
    const row=session?db.prepare(`SELECT t.*,a.disabled,a.workspace_id,c.revoked AS credential_revoked,c.expires_at AS credential_expires,s.id AS session_id,s.project_id AS session_project,s.active AS session_active
      FROM session_credentials c JOIN agent_tokens t ON t.id=c.token_id JOIN agents a ON a.id=t.agent_id JOIN collaboration_sessions s ON s.id=c.session_id AND s.agent_id=a.id WHERE c.verifier=?`).get(verifier(credential)):
      db.prepare('SELECT agent_tokens.*,agents.disabled,agents.workspace_id FROM agent_tokens JOIN agents ON agents.id=agent_tokens.agent_id WHERE verifier=?').get(verifier(credential));
    if(!row||row.workspace_id!==identity.workspace_id)throw new CommandError(401,'UNAUTHENTICATED');
    if(row.revoked||Number(row.expires_at)<=clock()||session&&(row.credential_revoked||Number(row.credential_expires)<=clock()||!row.session_active))throw new CommandError(401,'TOKEN_REVOKED');
    if(row.disabled)throw new CommandError(403,'AGENT_DISABLED');
    const write=!['GET','HEAD'].includes(request.method);
    const binding=path==='/local/agent/bind'&&request.method==='POST';const resolving=path==='/local/agent/resolve-target'&&request.method==='GET';
    if(binding&&session||write&&!session&&!binding)throw new CommandError(403,'FORBIDDEN');
    const window=Math.floor(clock()/60000),id=String(row.agent_id);let rate=rates.get(id);
    if(!rate||rate.window!==window){rate={window,reads:0,writes:0};rates.set(id,rate);}
    if(charge&&(write&&!binding?++rate.writes>30:++rate.reads>120))throw new CommandError(429,'RATE_LIMITED');
    let grants=db.prepare('SELECT project_id,scopes FROM token_grants WHERE token_id=?').all(String(row.id)).filter(g=>!session||g.project_id===row.session_project).map(g=>({id:String(g.project_id),scopes:JSON.parse(String(g.scopes)) as string[]}));
    const global=db.prepare('SELECT scopes FROM local_agent_connections WHERE token_id=? AND enabled=1').get(String(row.id));if(global){grants=db.prepare('SELECT id FROM projects WHERE workspace_id=?').all(identity.workspace_id).filter(p=>!session||p.id===row.session_project||request.method==='GET'&&JSON.parse(String(global.scopes)).includes('project:create')&&/^\/projects(?:\/[a-f0-9-]{36})?$/.test(path)).map(p=>({id:String(p.id),scopes:JSON.parse(String(global.scopes)) as string[]}));}
    const projects=grants.filter(g=>g.scopes.includes('read')).map(g=>g.id);
    const actor:AgentActor={id,tokenId:String(row.id),projects,...(session?{sessionId:String(row.session_id)}:{})};
    if(resolving&&!session||binding){actors.set(request,actor);registerAuthorityCheck(request,()=>authorizeRead(request,path,false));return;}
    if(path==='/local/agent/whoami'&&!write){
      if(!session)throw new CommandError(409,'SESSION_CREDENTIAL_REQUIRED');
      const grant=grants.find(g=>g.id===row.session_project&&g.scopes.includes('read'));
      if(!grant)throw new CommandError(403,'FORBIDDEN');
      const s=db.prepare('SELECT record FROM collaboration_sessions WHERE id=?').get(String(row.session_id))!;
      const record=JSON.parse(String(s.record));
      const project=db.prepare('SELECT id,key,name FROM projects WHERE id=?').get(String(row.session_project))!;
      const agent=db.prepare('SELECT id,name FROM agents WHERE id=?').get(id)!;
      actor.identity={contract_version:'0.14',agent,project,session:{id:record.id,binding_mode:record.binding_mode,capabilities:record.capabilities},scopes:grant.scopes,workspace_scopes:global?JSON.parse(String(global.scopes)):[],credential:{expires_at:new Date(Math.min(Number(row.expires_at),Number(row.credential_expires))).toISOString()}};
      actors.set(request,actor);registerAuthorityCheck(request,()=>authorizeRead(request,path,false));return;
    }
    if(path==='/projects'&&request.method==='POST'){
      const workspaceGrant = global ? JSON.parse(String(global.scopes)) as string[] : [];
      if(!session || !workspaceGrant.includes('project:create'))throw new CommandError(403,'FORBIDDEN');
      actor.scopes=workspaceGrant;
      actors.set(request,actor);
      registerAuthorityCheck(request,()=>{authorizeRead(request,path,false);checkFields(request);});
      return;
    }
    if(path==='/projects'&&!write){actors.set(request,actor);registerAuthorityCheck(request,()=>{authorizeRead(request,path,false);checkFields(request);});return;}
    if(!write&&(/^\/projects\/[a-f0-9-]{36}\/sessions$/.test(path)||path.startsWith('/sessions/')&&!/^\/sessions\/[a-f0-9-]{36}\/(?:tool-reports|capabilities)$/.test(path)))throw new CommandError(403,'FORBIDDEN');
    let projectId:string|undefined;
    const executionPath=/^\/executions\/([a-f0-9-]{36})\/(?:progress|ack|block|resume|stop|handoff|acknowledgements|complete|delivery-reports)$/.exec(path);
    const projectPath=/^\/projects\/([a-f0-9-]{36})(?:\/(?:background-options|knowledge-candidates|retrospectives|references|nodes|tickets|ticket-index|ticket-outline|ticket-order|activity|progress|specs|sessions|instruction|tools)(?:\/(?:publish|import|acks|readiness|revisions\/[0-9]+))?)?$/.exec(path);
    if(executionPath){const row=db.prepare('SELECT t.project_id FROM executions e JOIN tickets t ON t.id=e.ticket_id WHERE e.id=?').get(executionPath[1]!);projectId=row?String(row.project_id):undefined;}else if(projectPath)projectId=projectPath[1];
    else{
      const object=/^\/(knowledge-candidates|retrospectives|references|nodes|tickets|specs|sessions)\/([a-f0-9-]{36})(?:\/(?:action-result|review|implementation|actions|source|check-source|revisions|integration(?:\/(?:prepare|verify|revoke))?|pull-requests?|children|sessions|owner-decision|owner-complete|retry-acceptance|assessment|assessment-reports|acceptance-waivers|user-close|claim|start|split|executions|completions|closures|closure-preview|closure|confirmations|tool-reports|capabilities|context(?:\/changes)?|publish|transition|revisions\/[1-9][0-9]*))?$/.exec(path);
      if(!object)throw new CommandError(403,'FORBIDDEN');
      const table=object[1]==='knowledge-candidates'?'knowledge_candidates':object[1]==='retrospectives'?'retrospectives':object[1]==='references'?'project_references':object[1]==='nodes'?'nodes':object[1]==='tickets'?'tickets':object[1]==='specs'?'specs':'collaboration_sessions';
      const found=db.prepare(`SELECT project_id FROM ${table} WHERE id=?`).get(object[2]!);projectId=found?String(found.project_id):undefined;
    }
    const ownReport=/^\/sessions\/([a-f0-9-]{36})\/tool-reports$/.exec(path);if(ownReport&&actor.sessionId!==ownReport[1])throw new CommandError(403,'FORBIDDEN');
    if(path.endsWith('/tools/readiness')&&!write&&actor.sessionId!==new URLSearchParams(request.url.split('?')[1]??'').get('session_id'))throw new CommandError(403,'FORBIDDEN');
    const grant=grants.find(g=>g.id===projectId);
    if(!projectId||!grant)throw new CommandError(404,'NOT_FOUND');
    const historyWrite=write&&(/^\/projects\/[a-f0-9-]{36}\/(?:knowledge-candidates|retrospectives)$/.test(path)||/^\/retrospectives\/[a-f0-9-]{36}$/.test(path));
    if(historyWrite&&!grant.scopes.includes('read'))throw new CommandError(403,'FORBIDDEN');
    let scope='read';
    if(write){
      const plan=request.method==='POST'&&(/^\/projects\/[a-f0-9-]{36}\/(?:knowledge-candidates|retrospectives|tickets|specs(?:\/import)?)$/.test(path)||/^\/(?:specs\/[a-f0-9-]{36}\/publish|tickets\/[a-f0-9-]{36}\/transition)$/.test(path))||request.method==='PATCH'&&/^\/(?:retrospectives|tickets|specs)\/[a-f0-9-]{36}$/.test(path);
      const managementPlan = request.method==='PATCH' && (
        /^\/projects\/[a-f0-9-]{36}(?:\/(?:instruction|tools))?$/.test(path) ||
        /^\/(?:nodes|references)\/[a-f0-9-]{36}$/.test(path)
      ) || request.method==='POST' && (
        /^\/projects\/[a-f0-9-]{36}\/(?:nodes|references|ticket-order)$/.test(path) ||
        /^\/references\/[a-f0-9-]{36}\/check-source$/.test(path) ||
        /^\/retrospectives\/[a-f0-9-]{36}\/actions$/.test(path)
      );
      const instructionPublish = request.method==='POST' && /^\/projects\/[a-f0-9-]{36}\/instruction\/publish$/.test(path);
      const reviewWrite = request.method==='POST' && /^\/knowledge-candidates\/[a-f0-9-]{36}\/(?:review|implementation)$/.test(path);
      const ack=request.method==='POST'&&/^\/projects\/[a-f0-9-]{36}\/instruction\/acks$/.test(path);
      const report=request.method==='POST'&&!!ownReport;
      const sessionLink=request.method==='POST'&&/^\/tickets\/[a-f0-9-]{36}\/sessions$/.test(path);
      const assessmentReport=request.method==='POST'&&/^\/tickets\/[a-f0-9-]{36}\/assessment-reports$/.test(path);
      const integration=request.method==='POST'&&/^\/tickets\/[a-f0-9-]{36}\/(?:integration\/(?:prepare|verify|revoke)|pull-request)$/.test(path);
      const execution=request.method==='POST'&&/^\/tickets\/[a-f0-9-]{36}\/(?:claim|start|split)$/.test(path);
      const parentClosure=request.method==='POST'&&/^\/tickets\/[a-f0-9-]{36}\/(?:closure|owner-complete|retry-acceptance)$/.test(path);if(!managementPlan&&!instructionPublish&&!reviewWrite&&!plan&&!ack&&!report&&!execution&&!executionPath&&!parentClosure&&!integration&&!assessmentReport&&!sessionLink)throw new CommandError(403,'FORBIDDEN');scope=instructionPublish?'instruction:publish':reviewWrite?'review:write':managementPlan?'plan:write':sessionLink?'read':assessmentReport?'execution:report':integration?'execution:report':parentClosure?'execution:complete':executionPath?(path.endsWith('/complete')?'execution:complete':'execution:report'):execution?(path.endsWith('/claim')?'claim':path.endsWith('/start')?'execution:start':'execution:report'):plan?'plan:write':'read';if(path.endsWith('/split')&&!grant.scopes.includes('plan:write'))throw new CommandError(403,'FORBIDDEN');
    }
    if(!grant.scopes.includes('read'))throw new CommandError(403,'FORBIDDEN');
    if(!grant.scopes.includes(scope))throw new CommandError(403,'FORBIDDEN');actor.scopes=grant.scopes;
    actors.set(request,actor);registerAuthorityCheck(request,()=>{authorizeRead(request,path,false);checkFields(request);});
  }
  function checkFields(request:FastifyRequest){
    const actor=actors.get(request);if(!actor||['GET','HEAD'].includes(request.method))return;
    const path=request.url.split('?')[0]!.slice('/api/v1'.length),body=(request.body??{}) as Record<string,unknown>;
    if(path==='/projects'&&body.directory_grant_id)throw new CommandError(403,'DIRECTORY_DENIED');
    if(path==='/local/agent/bind')return;if(path.endsWith('/assessment-reports')&&body.completion_candidate&&!actor.scopes?.includes('execution:complete'))throw new CommandError(403,'FORBIDDEN');
    if(!path.endsWith('/instruction/acks')&&!path.endsWith('/tool-reports')&&!/^\/(?:tickets\/[a-f0-9-]{36}\/(?:claim|start|split)|executions\/[a-f0-9-]{36}\/(?:progress|ack|block|resume|stop|handoff|complete|delivery-reports)|tickets\/[a-f0-9-]{36}\/(?:closure|owner-complete|retry-acceptance))$/.test(path)){
      const encoded=request.headers['x-planning-reason'];let rationale:unknown;
      if(encoded!==undefined){try{if(typeof encoded!=='string'||encoded.length>6000)throw new Error();rationale=decodeURIComponent(encoded);}catch{throw new CommandError(422,'VALIDATION_FAILED',{field:'planning_reason'});}}
      else if(path.endsWith('/publish'))rationale=body.change_note;
      else if(path.endsWith('/transition'))rationale=body.reason;
      if(typeof rationale!=='string'||!rationale.trim()||Buffer.byteLength(rationale)>2000)throw new CommandError(422,'VALIDATION_FAILED',{field:'planning_reason'});
      actor.planningReason=rationale.trim();if(typeof request.headers['if-match']==='string')actor.sourceEtag=request.headers['if-match'];
    }
    if(request.method==='PATCH'){
      const allowed = path.startsWith('/retrospectives/') ? ['title','body','source_ids','unknowns','state','receipt']
        : path.startsWith('/tickets/') ? ['title','definition','completion_gate','priority','tags','work_branch','parent_ticket_id','node_id','position','archived']
        : path.startsWith('/nodes/') ? ['title','parent_id','position','archived']
        : path.startsWith('/references/') ? ['title','kind','locator','attachment_id','access_condition','provenance','language','archived','ticket_ids','spec_ids','local_source']
        : path.endsWith('/instruction') ? ['body']
        : path.endsWith('/tools') ? ['entries']
        : path.startsWith('/projects/') ? ['name','description','archived','background']
        : ['title','body','archived'];
      if(Object.keys(body).some(key=>!allowed.includes(key)))throw new CommandError(403,'FORBIDDEN');
    }

    if(path.endsWith('/instruction/acks')&&body.session_id!==actor.sessionId)throw new CommandError(403,'FORBIDDEN');
  }
  function agent(id:string){const row=db.prepare('SELECT * FROM agents WHERE id=? AND workspace_id=?').get(id,identity.workspace_id);if(!row)throw new CommandError(404,'NOT_FOUND');return {id:String(row.id),etag:`"agent-${id}-v${row.row_version}"`,name:String(row.name),disabled:!!row.disabled,historical_only:!!row.historical_only};}
  function token(id:string){const row=db.prepare('SELECT agent_tokens.* FROM agent_tokens JOIN agents ON agents.id=agent_tokens.agent_id WHERE agent_tokens.id=? AND agents.workspace_id=?').get(id,identity.workspace_id);if(!row)throw new CommandError(404,'NOT_FOUND');return {id:String(row.id),etag:`"token-${id}-v${row.row_version}"`,agent_id:String(row.agent_id),prefix:String(row.prefix),token_secret:null as string|null,secret_reissue_required:false,project_grants:db.prepare('SELECT project_id,scopes FROM token_grants WHERE token_id=? ORDER BY project_id').all(id).map(g=>({project_id:String(g.project_id),scopes:JSON.parse(String(g.scopes))})),expires_at:new Date(Number(row.expires_at)).toISOString(),revoked:!!row.revoked};}
  function audit(id:string,action:string,payload:object){db.prepare('INSERT INTO identity_events(object_id,actor_id,action,created_at,payload) VALUES (?,?,?,?,?)').run(id,identity.owner_id,action,new Date(clock()).toISOString(),JSON.stringify(payload));}
  function name(value:string){if(!value.trim()||value.length>200)throw new CommandError(422,'VALIDATION_FAILED',{field:'name'});}
  function register(app:FastifyInstance){
    registerAgentBinding(app,store,clock,verifier,id=>'acs_'+createHmac('sha256',pepper).update('automatic-session:'+id).digest('hex'));
    app.get('/local/agent/whoami',{schema:{response:{200:{$ref:'AgentIdentityResponse#'}}}},async(request,reply)=>{
      const actor=agentActor(request);
      if(!actor?.identity)return reject(reply,403,'FORBIDDEN');
      return {data:actor.identity,meta:{request_id:request.id}};
    });
    app.post<{Body:{name:string}}>('/agents',{schema:{body:{$ref:'AgentCreate#'},response:{201:{$ref:'AgentResponse#'}}}},async(request,reply)=>command(store,request,reply,201,()=>{
      name(request.body.name);const id=randomUUID();db.prepare('INSERT INTO agents(id,workspace_id,name) VALUES (?,?,?)').run(id,identity.workspace_id,request.body.name);audit(id,'agent.created',{});return agent(id);
    }));
    app.get<{Querystring:{limit?:string;cursor?:string}}>('/agents',{schema:{querystring:{type:'object',additionalProperties:false,properties:{limit:{type:'string',pattern:'^(?:[1-9]|[1-9][0-9]|100)$'},cursor:{type:'string',maxLength:128}}},response:{200:{$ref:'AgentListResponse#'}}}},async(request,reply)=>{
      try{
        const rows=db.prepare('SELECT id,row_version FROM agents WHERE workspace_id=? ORDER BY id').all(identity.workspace_id),limit=Number(request.query.limit??50),scope=digest(identity.workspace_id+':owner:agents'),signature=digest(JSON.stringify(rows));let offset=0;
        if(request.query.cursor){const row=db.prepare('SELECT * FROM hierarchy_cursors WHERE token=?').get(request.query.cursor);if(!row||row.scope!==scope||row.signature!==signature||Number(row.page_limit)!==limit||Number(row.expires_at)<=clock())throw new CommandError(409,'CURSOR_EXPIRED');offset=Number(row.page_offset);}
        let next:string|null=null;
        if(offset+limit<rows.length){db.prepare('DELETE FROM hierarchy_cursors WHERE expires_at<=?').run(clock());const saved=db.prepare('SELECT token FROM hierarchy_cursors WHERE scope=? AND signature=? AND page_offset=? AND page_limit=?').get(scope,signature,offset+limit,limit);if(saved)next=String(saved.token);else{next=randomBytes(32).toString('hex');db.prepare('INSERT INTO hierarchy_cursors VALUES (?,?,?,?,?,?)').run(next,scope,signature,offset+limit,limit,clock()+15*60*1000);}}
        return {data:rows.slice(offset,offset+limit).map(row=>agent(String(row.id))),meta:{request_id:request.id},page:{has_more:next!==null,next_cursor:next}};
      }catch(error){if(error instanceof CommandError)return reject(reply,error.status,error.message);throw error;}
    });
    app.get<{Params:{id:string}}>('/agents/:id',{schema:{params,response:{200:{$ref:'AgentResponse#'}}}},async(request,reply)=>{try{const data=agent(request.params.id);reply.header('ETag',data.etag);return {data,meta:{request_id:request.id}};}catch(error){if(error instanceof CommandError)return reject(reply,error.status,error.message);throw error;}});
    app.patch<{Params:{id:string};Body:{name?:string;disabled?:boolean}}>('/agents/:id',{schema:{params,body:{$ref:'AgentPatch#'},response:{200:{$ref:'AgentResponse#'}}}},async(request,reply)=>command(store,request,reply,200,()=>{
      const old=agent(request.params.id);match(request,old.etag);if(old.historical_only&&request.body.disabled===false)throw new CommandError(403,'HISTORICAL_PRINCIPAL');if(request.body.name!==undefined)name(request.body.name);
      db.prepare('UPDATE agents SET name=?,disabled=?,row_version=row_version+1 WHERE id=?').run(request.body.name??old.name,Number(request.body.disabled??old.disabled),old.id);audit(old.id,'agent.updated',{disabled:request.body.disabled??old.disabled});return agent(old.id);
    }));
    app.get<{Params:{id:string}}>('/agents/:id/tokens',{schema:{params,querystring:pageQuery,response:{200:{$ref:'TokenListResponse#'}}}},async(request,reply)=>{
      try{agent(request.params.id);const items=db.prepare('SELECT id FROM agent_tokens WHERE agent_id=? ORDER BY id').all(request.params.id).map(row=>token(String(row.id)));return stablePage(store,clock,request,'owner:agent-tokens:'+request.params.id,items);}catch(error){if(error instanceof CommandError)return reject(reply,error.status,error.message);throw error;}
    });
    app.post<{Params:{id:string};Body:{project_grants:{project_id:string;scopes:string[]}[];expires_at?:string;rotate_token_id?:string}}>('/agents/:id/tokens',{schema:{params,body:{$ref:'TokenCreate#'},response:{201:{$ref:'TokenResponse#'}}}},async(request,reply)=>command(store,request,reply,201,()=>{
      const a=agent(request.params.id);if(a.historical_only)throw new CommandError(403,'HISTORICAL_PRINCIPAL');if(a.disabled)throw new CommandError(403,'AGENT_DISABLED');
      const input=request.body,expires=input.expires_at?Date.parse(input.expires_at):Date.parse('9999-12-31T23:59:59.999Z');
      if(!Number.isFinite(expires)||expires<=clock()||input.expires_at&&expires>clock()+90*DAY)throw new CommandError(422,'VALIDATION_FAILED',{field:'expires_at'});
      if(!input.project_grants.length||new Set(input.project_grants.map(grant=>grant.project_id)).size!==input.project_grants.length)throw new CommandError(422,'VALIDATION_FAILED');
      for(const grant of input.project_grants){if(!db.prepare('SELECT id FROM projects WHERE id=? AND workspace_id=?').get(grant.project_id,identity.workspace_id))throw new CommandError(404,'NOT_FOUND');if(!grant.scopes.length||new Set(grant.scopes).size!==grant.scopes.length)throw new CommandError(422,'VALIDATION_FAILED');}
      if(input.rotate_token_id){const old=token(input.rotate_token_id);if(old.agent_id!==a.id)throw new CommandError(404,'NOT_FOUND');if(old.revoked)throw new CommandError(409,'TOKEN_REVOKED');db.prepare('UPDATE agent_tokens SET revoked=1,row_version=row_version+1 WHERE id=?').run(old.id);audit(old.id,'token.rotated',{});}
      const id=randomUUID(),secret='acb_'+randomBytes(32).toString('hex');
      db.prepare('INSERT INTO agent_tokens(id,agent_id,verifier,prefix,expires_at) VALUES (?,?,?,?,?)').run(id,a.id,verifier(secret),secret.slice(0,12),expires);
      for(const grant of input.project_grants)db.prepare('INSERT INTO token_grants VALUES (?,?,?)').run(id,grant.project_id,JSON.stringify(grant.scopes));
      audit(id,'token.created',{agent_id:a.id,project_ids:input.project_grants.map(grant=>grant.project_id)});return {...token(id),token_secret:secret as string|null};
    },data=>({...data,token_secret:null,secret_reissue_required:true})));
    app.post<{Params:{id:string};Body:{reason:string}}>('/tokens/:id/revoke',{schema:{params,body:{$ref:'ReasonRequest#'},response:{200:{$ref:'TokenResponse#'}}}},async(request,reply)=>command(store,request,reply,200,()=>{
      const old=token(request.params.id);match(request,old.etag);if(!request.body.reason.trim())throw new CommandError(422,'VALIDATION_FAILED',{field:'reason'});
      db.prepare('UPDATE agent_tokens SET revoked=1,row_version=row_version+1 WHERE id=?').run(old.id);audit(old.id,'token.revoked',{reason:request.body.reason});return token(old.id);
    }));
  }
  return {authorizeRead,checkFields,register,verifier};
}
