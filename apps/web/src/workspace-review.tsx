import {useEffect,useRef,useState} from 'react';
import {unfinishedParents} from './board-model';
import {flushSync} from 'react-dom';
import {readBoard,type Board,type Card,type Operation,type Transport} from './workspace-data';
import type {components} from '../dist/contracts';

type Assessment=components['schemas']['TicketAssessment'];
type Ticket=components['schemas']['Ticket'];
type Match=components['schemas']['AttentionMatch'];
export type RecoveryBridge={
  mountDecision:(host:HTMLElement,ticket:Ticket)=>()=>boolean;
  attentionReasonText:(reason:Match['reasons'][number])=>string;
};
type Props=RecoveryBridge&{board:Board;api:Transport;t:(key:string)=>string;disabled:boolean;refresh:()=>Promise<void>;lock:()=>void};
export type QueueEntry={card:Card}&(
  {destination:'review';reason:'parent'|'human'}|
  {destination:'recovery';reason:string;match:Match}
);
type Review=Extract<QueueEntry,{destination:'review'}>;
type Completion=components['schemas']['AcceptedCompletion'];
type Evidence={ticket:Ticket;assessment:Assessment;snapshot:string;children:{card:Card;assessment:Assessment;completion?:Completion}[]};

export function startedParents(cards:Card[]){
  const started=new Set<string>();
  for(const card of cards){
    if(['in_progress','blocked','done'].includes(card.state)){
      for(const ancestor of card.ancestor_path)started.add(ancestor.id);
    }
  }
  return started;
}

// The index carries no assessment gates. Limit concurrent reads and avoid inspecting
// parents with unfinished children. Stopped leaves may still need human review.
async function bounded<T,U>(items:T[],read:(item:T)=>Promise<U>,cancelled=()=>false){
  const values:U[]=[];
  let next=0;
  await Promise.all(Array.from({length:Math.min(4,items.length)},async()=>{
    while(!cancelled()&&next<items.length){
      const index=next++;
      values[index]=await read(items[index]!);
    }
  }));
  return values;
}
async function assessment(api:Transport,card:Card){
  const a=(await api.read('/tickets/'+card.id+'/assessment')).data as Assessment;
  if(a.ticket_id!==card.id||a.task_version!==card.task_version)throw Error('STALE');
  return a;
}
function reason(card:Card,a:Assessment){
  if(a.disposition!=='active')return;
  if(card.has_children){
    if(a.remaining_gates.includes('PARENT_USER_ACCEPTANCE_REQUIRED')&&!a.child_blockers?.length)return 'parent';
  }else if(a.criteria.some(c=>c.status==='awaiting_human'))return 'human';
}
async function queue(api:Transport,board:Board,cancelled:()=>boolean){
  const unfinished=unfinishedParents(board.cards, c=>c.state, c=>c.parent_ticket_id);
  const candidates=board.cards.filter(c=>!c.archived&&['todo','in_progress'].includes(c.state)&&
    (!c.has_children||!unfinished.has(c.id)));
  let incomplete=false;
  const rows=await bounded(candidates,async card=>{
    try{
      const why=reason(card,await assessment(api,card));
      return why?{card,reason:why,destination:'review' as const}:null;
    }catch(error){
      if((error as {status?:number}).status===401)throw error;
      incomplete=true;
      return null;
    }
  },cancelled);
  return {entries:rows.filter((entry):entry is Review=>entry!==null),incomplete};
}
async function recoveries(api:Transport,board:Board,cancelled:()=>boolean){
  const cards=new Map(board.cards.map(c=>[c.id,c]));
  const project=board.cards[0]?.project_id;
  const rows:QueueEntry[]=[];
  if(!project)return rows;
  let cursor:string|null|undefined;
  do{
    const response=await api.read('/projects/'+project+'/attention?limit=30'+(cursor?'&cursor='+encodeURIComponent(cursor):''));
    for(const match of response.data as Match[]){
      const card=cards.get(match.id);
      if(card&&!card.archived&&match.reasons.length)rows.push({card,match,destination:'recovery',reason:match.reasons[0]!.kind});
    }
    cursor=response.page?.next_cursor;
  }while(cursor&&!cancelled());
  return rows;
}
async function currentCompletion(api:Transport,card:Card){
  if(card.has_children)return;
  let cursor:string|null|undefined;
  do{
    const response=await api.read('/tickets/'+card.id+'/completions?limit=50'+(cursor?'&cursor='+encodeURIComponent(cursor):''));
    const result=(response.data as Completion[]).find(c=>c.is_current);
    if(result){
      if(result.ticket_id!==card.id||result.task_version!==card.task_version)throw Error('STALE');
      return result;
    }
    cursor=response.page?.next_cursor;
  }while(cursor);
}
async function evidence(api:Transport,entry:Review){
  const {card}=entry,path='/tickets/'+card.id;
  const first=await assessment(api,card);
  if(reason(card,first)!==entry.reason||!first.evidence_signature)throw Error('STALE');
  const ticket=(await api.read(path)).data as Ticket;
  if(ticket.project_id!==card.project_id||ticket.id!==card.id||ticket.task_version!==card.task_version||
    ticket.etag!==card.ticket_etag||ticket.archived)throw Error('STALE');
  const context=(await api.read(path+'/context')).data as {snapshot_id:string};
  const descendants=card.has_children?(await readBoard(api,card.project_id)).cards.filter(c=>
    c.state==='done'&&c.ancestor_path.some(a=>a.id===card.id)):[];
  const children=await bounded(descendants,async child=>({
    card:child,assessment:await assessment(api,child),completion:await currentCompletion(api,child)
  }));
  const latest=await assessment(api,card);
  if(!context.snapshot_id||first.etag!==latest.etag||first.evidence_signature!==latest.evidence_signature||
     reason(card,latest)!==entry.reason)throw Error('STALE');
  return {ticket,assessment:latest,snapshot:context.snapshot_id,children};
}

export function NeedsYou({api,board,t,disabled,refresh,lock,mountDecision,attentionReasonText}:Props){
  const label=(key:string)=>t('reviewQueue.'+key);
  const [entries,setEntries]=useState<QueueEntry[]>([]);
  const [recovery,setRecovery]=useState<Extract<QueueEntry,{destination:'recovery'}>|null>(null);
  const [seen,setSeen]=useState(new Set<string>());
  const [status,setStatus]=useState('loading');
  const [item,setItem]=useState<Review|null>(null);
  const [view,setView]=useState<Evidence|null>(null);
  const [note,setNote]=useState('');
  const [busy,setBusy]=useState(false);
  const [error,setError]=useState('');
  const [saved,setSaved]=useState('');
  const retries=useRef(new Map<string,{op:Operation;note:string;signature:string}>());
  const pending=useRef<Operation|null>(null);
  const dialog=useRef<HTMLDialogElement>(null);
  const opener=useRef<HTMLButtonElement>(null);
  const generation=useRef(0);
  const scroll=useRef(0);

  useEffect(()=>{
    let cancelled=false;
    setStatus('loading');
    const expired=(error:unknown)=>{
      if((error as {status?:number}).status===401&&!cancelled){cancelled=true;lock();}
      throw error;
    };
    void Promise.allSettled([
      queue(api,board,()=>cancelled).catch(expired),
      recoveries(api,board,()=>cancelled).catch(expired)
    ]).then(([reviews,alerts])=>{
      if(cancelled)return;
      const rows:QueueEntry[]=[];
      if(reviews.status==='fulfilled')rows.push(...reviews.value.entries);
      if(alerts.status==='fulfilled')rows.push(...alerts.value);
      const partial=reviews.status==='rejected'||reviews.value.incomplete||alerts.status==='rejected';
      setEntries(rows);
      setStatus(partial?'partial':rows.length?'':'empty');
    });
    return ()=>{cancelled=true;};
  },[api,board,lock]);
  useEffect(()=>()=>{generation.current++;},[]);

  function failure(e:unknown){
    const err=e as {status?:number;message?:string};
    if(err.status===401)lock();
    else if(err.status===403)setError('denied');
    else if(err.message==='STALE'||[404,409,412].includes(err.status??0))setError('stale');
    else setError('failed');
  }
  async function open(entry:Review,button:HTMLButtonElement){
    const token=++generation.current;
    scroll.current=window.scrollY;
    opener.current=button;
    const retry=retries.current.get(entry.card.id);
    pending.current=retry?.op??null;
    setNote(retry?.note??'');setError(retry?'unknown':'');setSaved('');setView(null);
    flushSync(()=>setItem(entry));
    dialog.current?.showModal();
    try{
      const data=await evidence(api,entry);
      if(token===generation.current){
        if(retry&&(retry.op.etag!==data.ticket.etag||retry.signature!==data.assessment.evidence_signature)){retries.current.delete(entry.card.id);pending.current=null;setError('stale');}
        setView(data);
      }
    }catch(e){if(token===generation.current)failure(e);}
  }
  function close(){
    generation.current++;
    setItem(null);setView(null);
    const target=opener.current?.isConnected?opener.current:document.querySelector<HTMLElement>('.wr-queue summary');
    target?.focus({preventScroll:true});
    window.scrollTo(0,scroll.current);
  }
  function criteria(a:Assessment,completion?:Completion){
    const output=completion??a.completion_candidate;
    return <>
      <p>v{a.task_version} · {a.passed}/{a.required} {label('pass')}</p>
      {a.criteria.map(c=><article key={c.id}>
        <strong>{c.text}</strong> · {label(c.status)}
        <p>{c.evidence||c.waiver?.reason||label('none')}</p>
      </article>)}
      {output&&<><h4>{output.summary}</h4>
        <p>{output.result.body}</p>
        {output.result.result_commit&&<code>{output.result.result_commit}</code>}
        {output.result.unverified.length>0&&<p>{label('unverified')} · {output.result.unverified.join(' · ')}</p>}
      </>}
    </>;
  }
  const required=view?.assessment.criteria.filter(c=>item?.reason==='parent'?c.required:c.status==='awaiting_human')??[];
  async function accept(){
    if(!view||busy||!note.trim()||!required.length)return;
    const {ticket,assessment:a,snapshot}=view;
    const op=pending.current??api.operation('POST','/tickets/'+ticket.id+'/assessment-reports',{
      session_id:null,task_version:ticket.task_version,snapshot_id:snapshot,
      expected_evidence_signature:a.evidence_signature!,
      criteria:required.map(c=>({criterion_id:c.id,status:'pass' as const,evidence:note.trim()}))
    },ticket.etag);
    pending.current=op;
    retries.current.set(ticket.id,{op,note,signature:a.evidence_signature!});
    setBusy(true);setError('');
    try{
      const result=await api.send<Assessment>(op);
      retries.current.delete(ticket.id);pending.current=null;
      setSaved(['completed','completed_with_waivers'].includes(result.data.disposition)?'completed':'recorded');
      await refresh();
    }catch(e){
      const err=e as {mutationResponse?:boolean;status?:number};
      if(err.status===401){lock();return;}
      if(err.mutationResponse&&err.status&&err.status>=400&&err.status<500){
        retries.current.delete(ticket.id);pending.current=null;failure(e);
      }else setError('unknown');
    }finally{setBusy(false);}
  }
  return <>
    <details className="wr-queue">
      <summary>{label('title')} · {status?label(status):entries.length}</summary>
      {status==='partial'&&<button onClick={refresh}>{label('refresh')}</button>}
      {entries.map(entry=><button key={entry.card.id+entry.destination} disabled={disabled||status==='loading'}
        onClick={event=>entry.destination==='review'?void open(entry,event.currentTarget):setRecovery(entry)}>
        <strong>{entry.card.key} · {entry.card.title}</strong>
        {entry.destination==='review'?<span>{label(entry.reason)} · {label('review')} →</span>:
          <span>{seen.has(entry.match.etag)&&label('seen')+' · '}{attentionReasonText(entry.match.reasons[0]!)} · {label('resolve')} →</span>}
      </button>)}
    </details>
    {recovery&&<Recovery {...{api,t,lock,mountDecision,attentionReasonText}} entry={recovery}
      mark={()=>setSeen(prev=>new Set(prev).add(recovery.match.etag))} seen={seen.has(recovery.match.etag)}
      close={()=>{setRecovery(null);void refresh();}}/>}
    <dialog className="wb-dialog wr-review" ref={dialog} onClose={close}
      onCancel={e=>{if(busy)e.preventDefault();}} aria-labelledby="wr-title">
      <div className="row spread"><h2 id="wr-title">{item?.card.title}</h2>
        <button disabled={busy} onClick={()=>dialog.current?.close()}>{t('workboard.close')}</button></div>
      {!view&&!error&&<p role="status">{label('loading')}</p>}
      {view&&item&&<>
        <p>{view.ticket.key} · {label(item.reason)}</p>
        <details><summary>{label('server')}</summary>{t('state.'+view.ticket.state)}</details>
        <p>{view.ticket.definition.description}</p>
        {criteria(view.assessment)}
        {view.children.map(child=><details key={child.card.id}>
          <summary>{child.card.key} · {child.card.title} · v{child.card.task_version}</summary>
          {criteria(child.assessment,child.completion)}
        </details>)}
        {!saved&&required.length>0&&<form onSubmit={e=>{e.preventDefault();void accept();}}>
          <label>{label('note')}<textarea required maxLength={4000} value={note}
            readOnly={busy||!!pending.current} onChange={e=>setNote(e.target.value)}/></label>
          <button className="workspace-primary" disabled={busy||!note.trim()||!!error&&!pending.current}>
            {label(busy?'saving':pending.current?'retry':item.reason==='parent'?'accept':'confirm')}</button>
        </form>}
        {!required.length&&<p>{label('noCriteria')}</p>}
      </>}
      {error&&<p role="alert">{label(error)}</p>}
      {error&&(!pending.current||!view)&&<button onClick={()=>{dialog.current?.close();void refresh();}}>{label('refresh')}</button>}
      {saved&&<p role="status">{label(saved)}</p>}
    </dialog>
  </>;
}

function Recovery({api,t,entry,mountDecision,attentionReasonText,seen,mark,close,lock}:RecoveryBridge&
  Pick<Props,'api'|'t'|'lock'>&{entry:Extract<QueueEntry,{destination:'recovery'}>;seen:boolean;mark:()=>void;close:()=>void}){
  const dialog=useRef<HTMLDialogElement>(null);
  const panel=useRef<HTMLDivElement>(null);
  const busy=useRef<()=>boolean>(()=>false);
  const [detail,setDetail]=useState<{ticket:Ticket;runtime:string}|null>(null);
  const [error,setError]=useState('');
  const label=(key:string)=>t('reviewQueue.'+key);
  const {card,match}=entry;
  useEffect(()=>{
    let active=true;
    dialog.current?.showModal();
    async function load(){
      const ticket=(await api.read('/tickets/'+card.id)).data as Ticket;
      if(ticket.project_id!==card.project_id||ticket.id!==card.id||ticket.etag!==card.ticket_etag)throw Error('STALE');
      const session=ticket.session_id?(await api.read('/sessions/'+ticket.session_id)).data as components['schemas']['TicketSession']:null;
      if(!active)return;
      setDetail({ticket,runtime:session?.runtime??'unknown'});
      if(panel.current)busy.current=mountDecision(panel.current,ticket);
    }
    void load().catch(e=>{
      if(!active)return;
      if(e.status===401)lock();
      else setError(e.status===403?'denied':e.message==='STALE'?'stale':'failed');
    });
    return ()=>{active=false;};
  },[api,card,mountDecision,lock]);
  function canClose(){
    if(!busy.current())return true;
    setError('saving');return false;
  }
  const task='/projects/'+card.project_id+'/tickets/'+card.id;
  return <dialog className="wb-dialog wr-review wr-recovery" ref={dialog} aria-labelledby="wr-recovery-title"
    onClose={close} onCancel={e=>{if(!canClose())e.preventDefault();}}>
    <div className="row spread"><h2 id="wr-recovery-title">{card.title}</h2>
      <button onClick={()=>{if(canClose())dialog.current?.close();}}>{t('workboard.close')}</button></div>
    {match.reasons.map((r,i)=><p key={i}>{attentionReasonText(r)}</p>)}
    {detail&&<>
      {detail.ticket.blockage&&<article><strong>{detail.ticket.blockage.reason}</strong>
        <p>{detail.ticket.blockage.unblock_condition}</p><p>{detail.ticket.blockage.next_step}</p></article>}
      <dl>
        <dt>{label('task')}</dt><dd>{t('state.'+detail.ticket.state)}</dd>
        <dt>{label('assignee')}</dt><dd>{detail.ticket.assignee?.id??label('unassigned')}</dd>
        <dt>{label('runtime')}</dt><dd>{detail.runtime}</dd>
      </dl>
      <div className="row">
        <button disabled={seen} onClick={mark}>{label(seen?'seen':'ack')}</button>
        <a href={task+'?pane=chat'}>{label('chat')}</a>
        <a href={task}>{t('workboard.open')}</a>
      </div>
    </>}
    {error&&<p role="alert">{label(error)}</p>}
    <div ref={panel}/>
  </dialog>;
}
