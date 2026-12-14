import type {Store} from './store.ts';

/** Count unique effective leaves; historical aggregate parents are never counted twice. */
function effectiveScope(store:Store,projectId:string,scope:{nodeId?:string|undefined;parentTicketId?:string|undefined}={}) {
  const rows=store.db.prepare('SELECT id,parent_ticket_id,node_id,archived,ticket_state AS state,ticket_column AS board_column FROM tickets INDEXED BY ticket_metadata WHERE project_id=?').all(projectId);
  const cards=rows.map(row=>({id:String(row.id),parent_ticket_id:row.parent_ticket_id===null?null:String(row.parent_ticket_id),node_id:row.node_id===null?null:String(row.node_id),archived:!!row.archived,state:String(row.state),board_column:String(row.board_column) as 'todo'|'in_progress'|'done'}));const leaves:typeof cards=[];
  const byId=new Map(cards.map(card=>[card.id,card]));const parents=new Set(cards.map(card=>card.parent_ticket_id));
  const nodes=new Map(store.db.prepare('SELECT id,parent_id,archived FROM nodes WHERE project_id=?').all(projectId).map(row=>[String(row.id),{parent:row.parent_id===null?null:String(row.parent_id),archived:!!row.archived}]));
  const counts={todo:0,in_progress:0,done:0};
  for(const card of cards) {
    if(parents.has(card.id)||card.state==='cancelled')continue;
    let inNode=!scope.nodeId,inTicket=!scope.parentTicketId;
    let nodeId=card.node_id;let valid=true;const seen=new Set<string>();
    while(nodeId){if(nodeId===scope.nodeId)inNode=true;if(seen.has(nodeId)){valid=false;break;}seen.add(nodeId);const node=nodes.get(nodeId);if(!node||node.archived){valid=false;break;}nodeId=node.parent;}
    let cursor:typeof card|undefined=card;seen.clear();
    while(cursor){if(cursor.id===scope.parentTicketId)inTicket=true;if(seen.has(cursor.id)||cursor.archived||cursor.state==='cancelled'){valid=false;break;}seen.add(cursor.id);cursor=cursor.parent_ticket_id?byId.get(cursor.parent_ticket_id):undefined;}
    if(valid&&inNode&&inTicket){counts[card.board_column]++;leaves.push(card);}
  }
  const total=counts.todo+counts.in_progress+counts.done;
  return {leaves,counts,total_leaves:total,done_leaves:counts.done,ratio:total?counts.done/total:null};
}

export function scopeProgress(store:Store,projectId:string,scope:{nodeId?:string|undefined;parentTicketId?:string|undefined}={}){const {leaves:_,...progress}=effectiveScope(store,projectId,scope);return progress;}
export function projectCounts(store:Store,projectId:string){return scopeProgress(store,projectId).counts;}
function workSummary(store:Store,work:ReturnType<typeof effectiveScope>){const last=work.leaves.length?store.db.prepare("SELECT json_extract(record,'$.created_at') reported_at FROM execution_progress WHERE sequence=(SELECT max(p.sequence) FROM execution_progress p JOIN executions e ON e.id=p.execution_id WHERE e.ticket_id IN (SELECT value FROM json_each(?)))").get(JSON.stringify(work.leaves.map(item=>item.id))):undefined;return {effective_leaves:work.total_leaves,done_leaves:work.done_leaves,blocked_leaves:work.leaves.filter(item=>item.state==='blocked').length,last_report_at:last?.reported_at===undefined||last.reported_at===null?null:String(last.reported_at)};}
export function projectSummary(store:Store,projectId:string){return workSummary(store,effectiveScope(store,projectId));}
/** A project response needs both views of the same effective leaves, not two scans. */
export function projectOverview(store:Store,projectId:string){const work=effectiveScope(store,projectId);return {counts:work.counts,work_summary:workSummary(store,work)};}
