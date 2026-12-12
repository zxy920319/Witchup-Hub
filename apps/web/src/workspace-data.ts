import type {components} from '../dist/contracts';
import {boardScope} from './board-scope.js';

export const stages = ['todo','in_progress','done'] as const;
export type Stage = typeof stages[number];
export type Category = components['schemas']['Node'];
type Ticket = components['schemas']['Ticket'];
export type Card = Pick<Ticket,'id'|'key'|'project_id'|'title'|'node_id'|'parent_ticket_id'|'state'|'priority'|'archived'|'board_column'|'type'|'task_version'|'has_children'> & {
  position:number;
  ticket_etag:string;
  description_excerpt:string;
  tags?:string[];
  ancestor_path:{id:string;key:string;title:string}[];
};
export type Board = {cards:Card[];nodes:Category[]};
export type Operation = {key:string;method:string;path:string;body:string;etag?:string};
export type Transport = {
  read(path:string):Promise<{data:unknown;page?:{next_cursor?:string|null}}>;
  operation(method:'POST'|'PATCH',path:string,body:components['schemas']['TicketCreate']|components['schemas']['AssessmentReportRequest']|{archived:boolean},etag?:string):Operation;
  send<T=Ticket>(op:Operation):Promise<{data:T}>;
};

async function pages<T extends {id:string;project_id:string}>(api:Transport,id:string,resource:string) {
  const values:T[]=[];
  const seen=new Set<string>();
  const cursors=new Set<string>();
  let cursor:string|null|undefined;
  do {
    const query=new URLSearchParams({limit:'100',include_archived:'true'});
    if(cursor) query.set('cursor',cursor);
    const result=await api.read('/projects/'+id+'/'+resource+'?'+query);
    if(!Array.isArray(result.data)) throw Error('INVALID_RESPONSE');
    for(const row of result.data){
      if(row?.project_id!==id||typeof row.id!=='string'||seen.has(row.id)) throw Error('INVALID_RESPONSE');
      seen.add(row.id);
      values.push(row);
    }
    cursor=result.page?.next_cursor;
    if(cursor){
      if(!result.data.length||cursors.has(cursor))throw Error('INVALID_RESPONSE');
      cursors.add(cursor);
    }
  } while(cursor);
  return values;
}

export async function readBoard(api:Transport,id:string):Promise<Board>{
  const [cards,nodes]=await Promise.all([pages<Card>(api,id,'ticket-index'),pages<Category>(api,id,'nodes')]);
  cards.sort((a,b)=>a.position-b.position||a.id.localeCompare(b.id));
  return {cards,nodes};
}

export function visibleCards(board:Board,parentId:string|null,nodeId:string|null,history:boolean){
  const {cards,nodes}=board;
  const live:Card[]=boardScope(cards,nodes,{parentId,nodeId});
  if(!history)return live;
  const current=new Set(live.map(card=>card.id));
  const all:Card[]=boardScope(cards,nodes,{parentId,nodeId,history:true});
  return all.filter(card=>!current.has(card.id));
}

export function categoryPath(node:Category,nodes:Category[]){
  const path=[node.title];
  let parent=node.parent_id;
  const seen=new Set([node.id]);
  let archived=node.archived;
  while(parent&&!seen.has(parent)){
    const row=nodes.find(item=>item.id===parent);
    if(!row)break;
    seen.add(parent);
    path.unshift(row.title);
    archived ||= row.archived;
    parent=row.parent_id;
  }
  return {label:path.join(' / '),archived};
}
