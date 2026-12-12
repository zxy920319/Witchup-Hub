import {managementPending,runManagement} from './management.ts';
import {enqueueReport,flushReports,readOutbox,resolveOutbox} from './outbox.ts';
import {readFileSync,writeFileSync,renameSync,existsSync,unlinkSync} from 'node:fs';
import {join} from 'node:path';
import {randomUUID,createHash} from 'node:crypto';
import {profilePrincipal,type ProfileAccess} from './profile.ts';
import {request,ProtocolError} from './protocol.ts';

type TicketState={etag:string;epoch:number;snapshot:string;taskVersion?:number;execution?:string};
type Pending={occurredAt?:string;method?:'POST'|'PATCH';reason?:string;ticketId:string;command:string;path:string;body:Record<string,unknown>;etag?:string;key:string};
type State={principal:string;tickets:Record<string,TicketState>;pending?:Pending};

export function loadState(access:ProfileAccess):State {
  const principal=profilePrincipal(access.identity);
  const file=join(access.directory,'state.dpapi');
  if(!existsSync(file))return {principal,tickets:{}};
  const state=JSON.parse(access.crypt(readFileSync(file),true).toString('utf8')) as State;
  if(state.principal===createHash('sha256').update(access.credential).digest('hex')) {state.principal=principal;saveState(access,state);}
  return state.principal===principal?state:{principal,tickets:{}};
}
export function saveState(access:ProfileAccess,state:State):void {
  const file=join(access.directory,'state.dpapi'),temporary=join(access.directory,randomUUID()+'.tmp');
  writeFileSync(temporary,access.crypt(Buffer.from(JSON.stringify(state)),false),{flag:'wx',mode:0o600});
  try {renameSync(temporary,file);} finally {if(existsSync(temporary))unlinkSync(temporary);}
}

function fileInput(args:string[]):Record<string,unknown> {
  if(args.length!==2||args[0]!=='--from-file')throw Error('INPUT_FILE_REQUIRED');
  const value=JSON.parse(readFileSync(args[1]!,'utf8')) as Record<string,unknown>;
  if(!value||typeof value!=='object'||Array.isArray(value))throw Error('INVALID_INPUT');
  return value;
}

export async function runCommand(access:ProfileAccess,argv:string[]):Promise<unknown> {
  const [command,id,...args]=argv;
  if(command==='manage'){
    const legacy=loadState(access);
    if(legacy.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');
    return runManagement(access,id!,args);
  }
  const reads=['context','ticket','integration','pull-requests','tickets','assessment','owner-decision','outbox'];
  if(!reads.includes(command!)&&managementPending(access))throw Error('PENDING_MANAGEMENT_REQUIRES_RETRY');
  if(command!=='retry'&&(!id||!/^\b[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/.test(id)))throw Error('TICKET_OR_EXECUTION_UUID_REQUIRED');
  if(!['context','claim','start','progress','complete','block','ack','resume','instruction-ack','retry','ticket','ticket-update','integration','integration-prepare','integration-verify','integration-revoke','pull-requests','pr-update','tickets','owner-decision','owner-complete','retry-acceptance','assessment','assessment-report','outbox','outbox-resolve','release'].includes(command!))throw Error('UNKNOWN_COMMAND');
  const state=loadState(access);
  if(command==='outbox'){if(args.length)throw Error('INVALID_ARGUMENTS');return {ticket_id:id,events:readOutbox(access).filter(e=>e.ticketId===id)};}
  if(command==='outbox-resolve')return resolveOutbox(access,id!,fileInput(args));
  if(command==='tickets'){if(args.length)throw Error('INVALID_ARGUMENTS');return request(access,'GET','/projects/'+id+'/tickets?limit=100');}
  if(command==='owner-decision'){
    if(args.length)throw Error('INVALID_ARGUMENTS');
    return request(access,'GET','/tickets/'+id+'/owner-decision');
  }
  if(command==='owner-complete'||command==='retry-acceptance'){
    if(state.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');
    if(command==='owner-complete'?args.length!==2||args[0]!=='--grant-id'||!/^[a-f0-9-]{36}$/.test(args[1]!):args.length)throw Error('INVALID_ARGUMENTS');
    const current=await request(access,'GET','/tickets/'+id);
    state.pending={occurredAt:new Date().toISOString(),ticketId:id!,command,path:'/tickets/'+id+'/'+command,
      body:command==='owner-complete'?{grant_id:args[1]}:{},etag:current.etag,key:randomUUID()};
    saveState(access,state);return send(state.pending);
  }
  if(command==='assessment'){if(args.length)throw Error('INVALID_ARGUMENTS');return request(access,'GET','/tickets/'+id+'/assessment');}
  if(command==='assessment-report'&&access.offline){const body=fileInput(args),ticket=state.tickets[id!];if(!ticket?.taskVersion)throw Error('CONTEXT_REQUIRED');if(Object.keys(body).some(k=>!['criteria','completion_candidate'].includes(k)))throw Error('INVALID_INPUT_FIELD');return queue({ticketId:id!,command,path:'/tickets/'+id+'/assessment-reports',body:{...body,session_id:access.identity.session.id,task_version:ticket.taskVersion,snapshot_id:ticket.snapshot},etag:ticket.etag,key:randomUUID()});}
  if(command==='assessment-report'){if(state.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');const input=fileInput(args),current=await request(access,'GET','/tickets/'+id),ctx=await request(access,'GET','/tickets/'+id+'/context');if(Object.keys(input).some(k=>!['criteria','completion_candidate'].includes(k)))throw Error('INVALID_INPUT_FIELD');state.pending={occurredAt:new Date().toISOString(),ticketId:id!,command,path:'/tickets/'+id+'/assessment-reports',body:{...input,session_id:access.identity.session.id,task_version:current.task_version,snapshot_id:ctx.snapshot_id},etag:current.etag,key:randomUUID()};saveState(access,state);return send(state.pending);}
  async function context(ticket:string) {
    const data=await request(access,'GET','/tickets/'+ticket+'/context');
    if(access.queueReports)await request(access,'POST','/tickets/'+ticket+'/sessions',{session_id:access.identity.session.id},undefined,randomUUID(),{planningReason:'Associate the current user-requested Codex chat with this ticket'});
    const previous=state.tickets[ticket];
    state.tickets[ticket]={etag:data.ticket.etag,epoch:data.content.ticket.assignment_epoch,snapshot:data.snapshot_id,taskVersion:data.content.ticket.task_version,...(previous?.execution?{execution:previous.execution}:{})};
    saveState(access,state);return data;
  }
  function queue(pending:Pending){const ticket=state.tickets[pending.ticketId];if(!ticket?.execution||!ticket.taskVersion||!['progress','block','complete','assessment-report'].includes(pending.command))throw Error('OFFLINE_REPORT_UNAVAILABLE');const queued=enqueueReport(access,{...pending,etag:pending.etag??ticket.etag,taskVersion:ticket.taskVersion,epoch:ticket.epoch,snapshot:ticket.snapshot});delete state.pending;saveState(access,state);return queued;}
  async function send(pending:Pending) {
    if(access.offline)return queue(pending);let result:Awaited<ReturnType<typeof request>>;
    try {result=await request(access,pending.method??'POST',pending.path,pending.body,pending.etag,pending.key,{planningReason:pending.reason??'Report results of user-authorized work',...(pending.occurredAt?{clientReportedAt:pending.occurredAt}:{})});}
    catch(error) {
      if(access.queueReports&&error instanceof ProtocolError&&(error.status===0||error.status>=500)&&['progress','block','complete','assessment-report'].includes(pending.command))return queue(pending);
      if(error instanceof ProtocolError&&error.status>=400&&error.status<500&&error.status!==429&&error.status!==408) {
        delete state.pending;saveState(access,state);
        if(error.status===412)await context(pending.ticketId);
      }
      throw error;
    }
    const current=result.ticket??(['claim','ticket-update','integration-revoke'].includes(pending.command)?result:null);
    const ticket=state.tickets[pending.ticketId];
    if(current&&ticket) {
      ticket.etag=current.etag;ticket.epoch=current.assignment_epoch;
      if(result.execution)ticket.execution=result.execution.id;
      if(['complete','release'].includes(pending.command))delete ticket.execution;
    }
    if(['ticket-update','integration-prepare','integration-verify','integration-revoke','pr-update'].includes(pending.command)){
      const readback=await request(access,'GET','/tickets/'+pending.ticketId+(pending.command==='ticket-update'?'':pending.command==='pr-update'?'/pull-requests':'/integration'));
      if(pending.command==='ticket-update'&&Object.entries(pending.body).some(([k,v])=>JSON.stringify(readback[k])!==JSON.stringify(v))||pending.command==='pr-update'&&!readback.some((record:any)=>record.id===result.id)||pending.command==='integration-prepare'&&readback.prepared?.id!==result.id||pending.command==='integration-verify'&&readback.receipt?.id!==result.id||pending.command==='integration-revoke'&&readback.receipt!==null)throw Error('READBACK_MISMATCH');
    }
    if(['owner-complete','retry-acceptance'].includes(pending.command)){
      const decision=await request(access,'GET','/tickets/'+pending.ticketId+'/owner-decision');
      if(ticket){ticket.etag=decision.etag;if(decision.state==='done')delete ticket.execution;}
      result={...result,decision};
    }
    delete state.pending;saveState(access,state);return result;
  }
  if(command==='retry') {
    if(id||args.length)throw Error('INVALID_ARGUMENTS');
    if(!state.pending)throw Error('NO_PENDING_OPERATION');
    return send(state.pending);
  }
  if(command==='instruction-ack') {
    if(state.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');
    if(args.length!==4||args[0]!=='--revision'||args[2]!=='--sha256'||!/^[1-9][0-9]*$/.test(args[1]!)||!/^[a-f0-9]{64}$/.test(args[3]!))throw Error('INVALID_ARGUMENTS');
    state.pending={occurredAt:new Date().toISOString(),ticketId:id!,command,path:'/projects/'+id+'/instruction/acks',body:{session_id:access.identity.session.id,revision:Number(args[1]),sha256:args[3]},key:randomUUID()};
    saveState(access,state);return send(state.pending);
  }
  if(['ticket','integration','pull-requests'].includes(command!)){
    if(args.length)throw Error('INVALID_ARGUMENTS');return request(access,'GET','/tickets/'+id+(command==='ticket'?'':'/'+command));
  }
  if(['ticket-update','integration-prepare','integration-verify','integration-revoke','pr-update'].includes(command!)){
    if(state.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');
    let reason='Report results of user-authorized work',inputArgs=args;
    if(command==='ticket-update'){if(args.length!==4||args[2]!=='--reason'||!args[3]?.trim())throw Error('PLANNING_REASON_REQUIRED');reason=args[3]!;inputArgs=args.slice(0,2);}
    const body=fileInput(inputArgs),current=await request(access,'GET','/tickets/'+id);
    if(command==='ticket-update'&&Object.keys(body).some(k=>!['title','definition','completion_gate','priority','tags','work_branch'].includes(k)))throw Error('INVALID_INPUT_FIELD');
    if(command==='ticket-update'&&body.definition)body.definition={...current.definition,...body.definition as object};
    if(command==='integration-prepare'){const snapshot=await context(id!);body.snapshot_id=snapshot.snapshot_id;}
    if(command==='pr-update'&&!Object.hasOwn(body,'expected_latest_id')){const records=await request(access,'GET','/tickets/'+id+'/pull-requests');body.expected_latest_id=records.at(-1)?.id??null;}
    const suffix=command==='ticket-update'?'':command==='pr-update'?'/pull-request':'/integration/'+command!.slice('integration-'.length);
    state.pending={occurredAt:new Date().toISOString(),ticketId:id!,command:command!,path:'/tickets/'+id+suffix,method:command==='ticket-update'?'PATCH':'POST',reason,body,key:randomUUID(),etag:current.etag};
    saveState(access,state);const result=await send(state.pending);
    const saved=await request(access,'GET','/tickets/'+id+(command==='ticket-update'?'':command==='pr-update'?'/pull-requests':'/integration'));
    if(command==='ticket-update'&&Object.entries(body).some(([k,v])=>JSON.stringify(saved[k])!==JSON.stringify(v)))throw Error('READBACK_MISMATCH');
    return {result,readback:saved};
  }
  if(command==='context') {
    if(args.length)throw Error('INVALID_ARGUMENTS');
    return context(id!);
  }
  if(state.pending)throw Error('PENDING_OPERATION_REQUIRES_RETRY');
  const executionCommand=['progress','complete','block','ack','resume','release'].includes(command!);
  const entry=executionCommand?Object.entries(state.tickets).find(([,ticket])=>ticket.execution===id):[id!,state.tickets[id!]] as const;
  if(!entry?.[1])throw Error('CONTEXT_REQUIRED');
  const ticketId=entry[0],ticket=entry[1];
  let body:Record<string,unknown>;
  if(command==='claim') {
    if(args.length)throw Error('INVALID_ARGUMENTS');
    body={session_id:access.identity.session.id,snapshot_id:ticket.snapshot,expected_assignment_epoch:ticket.epoch};
  } else if(command==='start') {
    let report:Record<string,unknown>;
    if(args[0]==='--from-file')report=fileInput(args);
    else {
      if(args.length!==6||args[0]!=='--host'||args[2]!=='--workspace'||args[4]!=='--checks')throw Error('WORKSPACE_REPORT_REQUIRED');
      report={host_label:args[1],workspace_label:args[3],checks_summary:args[5],workspace_mode:'logical'};
    }
    body={workspace_report:report,snapshot_id:ticket.snapshot,expected_assignment_epoch:ticket.epoch};
  } else if(command==='release') {
    const current=await request(access,'GET','/tickets/'+ticketId);if(!['done','cancelled'].includes(current.state))throw new ProtocolError('TICKET_NOT_CLOSED',409);const input=fileInput(args);if(Object.keys(input).some(k=>k!=='reason')||typeof input.reason!=='string'||!input.reason.trim())throw Error('INVALID_INPUT');body={reason:input.reason,clear_assignee:false};ticket.etag=current.etag;ticket.epoch=current.assignment_epoch;
  } else if(command==='resume') {
    if(args.length)throw Error('INVALID_ARGUMENTS');
    body={snapshot_id:ticket.snapshot,expected_assignment_epoch:ticket.epoch};
  } else if(command==='ack') {
    body={workspace_report:fileInput(args),snapshot_id:ticket.snapshot,expected_assignment_epoch:ticket.epoch};
  } else {
    body=fileInput(args);
    const allowed=command==='block'?['reason','unblock_condition','next_step']:command==='progress'?['summary','next_step','evidence','client_reported_at']:['summary','acceptance_results','result','review_requested'];
    if(Object.keys(body).some(key=>!allowed.includes(key)))throw Error('INVALID_INPUT_FIELD');
    if(command==='progress'&&!body.client_reported_at)body.client_reported_at=new Date().toISOString();body={...body,expected_assignment_epoch:ticket.epoch,...(command==='complete'?{snapshot_id:ticket.snapshot}:{})};
  }
  const path=executionCommand?'/executions/'+id+'/'+(command==='release'?'stop':command):'/tickets/'+id+'/'+command;
  state.pending={occurredAt:new Date().toISOString(),ticketId,command:command!,path,body,key:randomUUID(),...(command==='progress'?{}:{etag:ticket.etag})};
  saveState(access,state);
  return send(state.pending);
}
