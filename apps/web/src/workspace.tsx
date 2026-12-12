import {useEffect,useMemo,useRef,useState,type FormEvent} from 'react';
import {categoryPath,stages,visibleCards,readBoard,type Transport,type Operation,type Stage,type Board,type Card} from './workspace-data';
import {createRoot} from 'react-dom/client';
import {flushSync} from 'react-dom';
import type {paths} from '../dist/contracts';
import {NeedsYou,startedParents,type RecoveryBridge} from './workspace-review';
export {readBoard};
export {mountContext} from './workspace-context';

type ProjectRoute = paths['/projects/{project_id}']['get'];
type ResponseBody = ProjectRoute['responses'][200]['content']['application/json'];
type Project = ResponseBody['data'];
type Translate = (key: string) => string;




export async function fetchWorkspace(api: Transport, id: ProjectRoute['parameters']['path']['project_id']): Promise<Project> {
  const {data} = await api.read('/projects/'+encodeURIComponent(id));
  const project = data as Partial<Project> | null;
  if (project?.id !== id || typeof project.name !== 'string' || typeof project.key !== 'string' ||
      typeof project.description !== 'string' || !project.background ||
      !stages.every(stage => Number.isSafeInteger(project.counts?.[stage]) && project.counts![stage] >= 0)) {
    throw new Error('INVALID_PROJECT');
  }
  return project as Project;
}

function Workspace({project,t,api,initial,lock,mountDecision,attentionReasonText}: Props) {
  const path='/projects/'+project.id;
  const label=(key:string)=>t('workboard.'+key);
  const [board,setBoard]=useState(initial);
  const [stage,setStage]=useState<Stage>('todo');
  const [route]=useState(()=>new URLSearchParams(location.search));
  const [node,setNode]=useState(()=>route.get('node')??'');
  const [parent,setParent]=useState(()=>route.get('parent')??'');
  const [history,setHistory]=useState(()=>route.get('history')==='true');
  useEffect(()=>{
    const url=new URL(location.href);
    for(const [key,value] of Object.entries({node,parent,history:history?'true':''})){
      if(value)url.searchParams.set(key,value);
      else url.searchParams.delete(key);
    }
    window.history.replaceState(window.history.state,'',url);
  },[node,parent,history]);
  const [search,setSearch]=useState('');
  const [priority,setPriority]=useState('');
  const [drafts,setDrafts]=useState<Record<string,string>>({});
  const scopeId=parent||node||project.id;
  const title=drafts[scopeId]??'';
  const setTitle=(value:string)=>setDrafts(previous=>({...previous,[scopeId]:value}));
  const [notice,setNotice]=useState('');
  const [error,setError]=useState('');
  const [busy,setBusy]=useState(false);
  const [selected,setSelected]=useState<Card|null>(null);
  const [limit,setLimit]=useState(40);
  const retry=useRef<Operation|null>(null);
  const input=useRef<HTMLInputElement>(null);
  const heading=useRef<HTMLHeadingElement>(null);
  const dialog=useRef<HTMLDialogElement>(null);
  const mounted=useRef(true);
  useEffect(()=>()=>{mounted.current=false;},[]);
  const categories=useMemo(()=>new Map(board.nodes.map(n=>[n.id,categoryPath(n,board.nodes)])),[board]);
  const byId=useMemo(()=>new Map(board.cards.map(c=>[c.id,c])),[board]);
  const current=byId.get(parent);
  const hidden=(c:Card)=>c.archived||c.state==='cancelled'||categories.get(c.node_id??'')?.archived||
    c.ancestor_path.some(a=>{const p=byId.get(a.id);return p?.archived||p?.state==='cancelled';});
  const missingScope=(!!node&&!categories.has(node))||!!(parent&&!current)||
    !!(node&&current&&current.node_id!==node);
  const readOnly=missingScope||project.archived||history||!!(node&&categories.get(node)?.archived)||
    !!(parent&&(!current||hidden(current)||current.state==='done'));
  const scope=useMemo(()=>visibleCards(board,parent||null,node||null,history),[board,parent,node,history]);
  const query=search.trim().toLowerCase();
  const matches=scope.filter(c=>(!priority||c.priority===priority)&&
    (!query||[c.title,c.key,...(c.tags??[])].some(v=>v.toLowerCase().includes(query))));
  const counts=useMemo(()=>{
    const map=new Map<string,number>();
    for(const c of board.cards)if(c.parent_ticket_id)map.set(c.parent_ticket_id,(map.get(c.parent_ticket_id)??0)+1);
    return map;
  },[board]);
  const pending=!!retry.current;
  const disabled=busy||pending;

  function reset(){
    setSearch('');setPriority('');setLimit(40);
  }
  function navigate(id:string,archived=false){
    dialog.current?.close();
    setParent(id);setHistory(archived);setStage('todo');reset();
    setNotice('');setError('');
    heading.current?.focus();
  }
  async function refresh(){
    try{
      const data=await readBoard(api,project.id);
      if(mounted.current)setBoard(data);
    }catch(e){
      if(!mounted.current)return;
      if((e as {status:number}).status===401)lock();
      else setError('unavailable');
    }
  }
  async function execute(op:Operation){
    if(busy)return;
    const creating=op.method==='POST';
    setBusy(true);setError('');setNotice('');
    try{
      const {data}=await api.send(op);
      if(!mounted.current)return;
      if(data.project_id!==project.id||!data.id)throw Error('INVALID_RESPONSE');
      retry.current=null;
      if(creating){
        setTitle('');setStage('todo');reset();setNotice('saved');
      }else{
        dialog.current?.close();setNotice('changed');heading.current?.focus();
      }
      await refresh();
    }catch(e){
      if(!mounted.current)return;
      const failure=e as {status?:number;mutationResponse?:boolean;code?:string};
      if(failure.status===401){lock();return;}
      if(failure.mutationResponse&&failure.status&&failure.status>=400&&failure.status<500&&
        failure.code!=='DELIVERY_UNKNOWN'&&![408,429].includes(failure.status)){
        retry.current=null;
        setError(failure.status===412?'stale':failure.code==='ACTIVE_EXECUTION'?'executing':'error');
      }else{
        retry.current=op;setError('unknown');
      }
    }finally{
      if(mounted.current){
        setBusy(false);
        if(creating)input.current?.focus();
      }
    }
  }
  function capture(event:FormEvent){
    event.preventDefault();
    if(readOnly||busy||retry.current?.method==='PATCH')return;
    if(!title.trim()){setError('invalid');input.current?.focus();return;}
    const body={title:title.trim(),...(parent?{parent_ticket_id:parent}:node?{node_id:node}:{})};
    void execute(retry.current??api.operation('POST',path+'/tickets',body));
  }
  function open(card:Card){
    setError('');
    flushSync(()=>setSelected(card));
    dialog.current?.showModal();
  }
  function cards(rows:Card[]){
    return <>
      {rows.slice(0,limit).map(card=><button type="button" className="wb-card" key={card.id}
        aria-label={card.title} disabled={disabled} onClick={()=>open(card)}>
        <span className="wb-meta"><span>{card.key}</span><span className="wb-priority" data-priority={card.priority}>{card.priority}</span></span>
        <strong dir="auto">{card.title}</strong>
        <span className="wb-info">
          {card.node_id&&<span>{categories.get(card.node_id)?.label}</span>}
          {card.state==='blocked'&&<span className="wb-alert">{label('blocked')}</span>}
          {card.state==='backlog'&&<span>{label('backlog')}</span>}
          {history&&<span>{label(card.state==='cancelled'?'cancelled':'archived')}</span>}
          {counts.has(card.id)&&<span>{label('children')} · {counts.get(card.id)}</span>}
          {card.tags?.map(tag=><span key={tag}>#{tag}</span>)}
        </span>
      </button>)}
      {!rows.length&&<p className="wb-empty">{label(query||priority?'nomatch':'empty')}</p>}
      {rows.length>limit&&<button type="button" onClick={()=>setLimit(limit+40)}>{label('more')}</button>}
    </>;
  }
  const alert=error&&<p className="wb-alert" role="alert">{label(error)}</p>;
  const started=useMemo(()=>startedParents(board.cards),[board]);
  const columns=stages.map(id=>({id,rows:matches.filter(c=>
    (started.has(c.id)&&c.state==='todo'?'in_progress':c.board_column)===id)}));
  return <section className="react-workspace" aria-labelledby="workspace-title">
    <header className="wb-head">
      <nav aria-label={t('a11y.projectBreadcrumb')}>
        <a href="/">{t('project.all')}</a><span aria-hidden="true">/</span>
        <span>{project.key}</span>
        {current&&<><span aria-hidden="true">/</span><span>{current.key}</span></>}
        {current&&<button disabled={disabled} onClick={()=>navigate(current.parent_ticket_id??'')}>← {label('back')}</button>}
      </nav>
      <div className="wb-line">
        <h1 ref={heading} id="workspace-title" tabIndex={-1}>{current?.title??project.name}</h1>
        <nav aria-label={t('a11y.projectLinks')}>
          <a className="workspace-primary" href={path+(parent?'/tickets/'+parent:'')}>{label('classic')}</a>
          <a href={path+'?workspace=react&section=instructions'}>{t('documents.instructions')}</a>
          <a href={path+'?workspace=react&section=specs'}>{t('documents.specs')}</a>
          <a href={path+'?workspace=react&section=retrospectives'+(parent?'&scope_ticket='+parent:node?'&scope_node='+node:'')}>{t('documents.retrospectives')}</a>
          <a href={path+'?workspace=react&section=settings'}>{t('project.settings')}</a>
        </nav>
      </div>
      {!project.archived&&!history&&!missingScope&&<NeedsYou board={board} api={api} t={t}
        disabled={disabled} refresh={refresh} lock={lock} mountDecision={mountDecision} attentionReasonText={attentionReasonText}/>}
      {project.description&&!parent&&<details><summary>{label('summary')}</summary><p dir="auto">{project.description}</p></details>}
      <div className="wb-controls">
        <input type="search" maxLength={200} aria-label={label('search')} placeholder={label('search')} value={search}
          onChange={e=>{setSearch(e.target.value);setLimit(40);}}/>
        <select aria-label={label('categories')} disabled={disabled||!!parent} value={current?.node_id??node}
          onChange={e=>{setNode(e.target.value);navigate('',history);}}>
          <option value="">{label('categories')}</option>
          {[...categories].filter(([,n])=>history||!n.archived).map(([id,n])=><option key={id} value={id}>{n.label}{n.archived?' · '+label('archived'):''}</option>)}
        </select>
        <select aria-label={label('priority')} value={priority} onChange={e=>setPriority(e.target.value)}>
          <option value="">{label('priority')}</option>
          {['P0','P1','P2','P3'].map(p=><option key={p}>{p}</option>)}
        </select>
        <button disabled={disabled} aria-pressed={history} onClick={()=>{
          if(history&&categories.get(node)?.archived)setNode('');
          navigate(parent,!history);
        }}>{label(history?'active':'history')}</button>
        <button className="wb-refresh" disabled={disabled} aria-label={label('reload')} onClick={async()=>{
          setBusy(true);setNotice('');setError('');await refresh();setBusy(false);
        }}>↻</button>
        {(priority||search)&&<button onClick={reset}>{label('filter')}</button>}
      </div>
    </header>
    {!history&&<div className="wb-switch" role="group" aria-label={label('columns')}>
      {columns.map(({id,rows})=><button key={id} aria-pressed={stage===id} onClick={()=>setStage(id)}>
        {t('state.'+id)} <span>{rows.length}</span></button>)}
    </div>}
    {missingScope&&<p role="alert" className="wb-alert">{label('missing')} <a href={path+'?workspace=react'}>{project.name}</a></p>}
    {!readOnly&&<form className="wb-capture" onSubmit={capture}>
      <input ref={input} aria-label={label('new')} placeholder={label('new')} maxLength={200} value={title}
        readOnly={disabled} onChange={e=>{setTitle(e.target.value);setError('');setNotice('');}}/>
      <button disabled={busy||retry.current?.method==='PATCH'} type="submit">{busy?label('saving'):pending?label('retry'):'+ '+label('add')}</button>
    </form>}
    {!selected&&alert}
    {!selected&&retry.current?.method==='PATCH'&&<button disabled={busy} onClick={()=>void execute(retry.current!)}>{label('retry')}</button>}
    <div role="status" className="wb-status">{notice?label(notice):readOnly&&!history?label('readOnly'):null}</div>
    {!missingScope&&(history?<section className="wb-lane wb-history"><h2>{label('history')} · {matches.length}</h2>{cards(matches)}</section>:
      <div className="wb-grid">
        {columns.map(({id,rows})=><section key={id} data-stage={id} className="wb-lane" data-current={stage===id}>
          <h2><i aria-hidden="true"/>{t('state.'+id)} <span>{rows.length}</span></h2>
          {cards(rows)}
        </section>)}
      </div>)}
    <dialog className="wb-dialog" ref={dialog} aria-labelledby="wb-detail" onCancel={e=>{if(busy)e.preventDefault();}}
      onClose={()=>{setSelected(null);}}>
      {selected&&<>
        <div className="wb-line"><strong>{selected.key} · {selected.priority}</strong>
          <button type="button" disabled={busy} onClick={()=>dialog.current?.close()}>{label('close')}</button></div>
        <h2 id="wb-detail" dir="auto">{selected.title}</h2>
        <p dir="auto">{selected.description_excerpt}</p>
        <div className="wb-actions">
          <button disabled={disabled} onClick={()=>navigate(selected.id,history)}>{label('subboard')} · {counts.get(selected.id)??0}</button>
          {!disabled&&<a href={path+'?workspace=react&section=retrospectives&scope_ticket='+selected.id}>{t('documents.retrospectives')}</a>}
          {!disabled&&<a href={path+'/tickets/'+selected.id}>{label('open')}</a>}
          {!project.archived&&(!history||selected.archived)&&<button disabled={busy} onClick={()=>void execute(retry.current??
            api.operation('PATCH','/tickets/'+selected.id,{archived:!selected.archived},selected.ticket_etag))}>
            {label(pending?'retry':selected.archived?'restore':'archive')}</button>}
        </div>
        {alert}
      </>}
    </dialog>
  </section>;
}

type Props=RecoveryBridge&{project:Project;t:Translate;initial:Board;api:Transport;lock:()=>void};
export function mountWorkspace(host:HTMLElement,props:Props) {
  const root=createRoot(host);
  const render=()=>root.render(<Workspace {...props}/>);
  flushSync(render);
  return {render,unmount:()=>root.unmount()};
}

type SettingsProps={project:Project|null;t:Translate;backup:boolean;restore:boolean};
function Settings({project,t,backup,restore}:SettingsProps){
  const path=project?'/projects/'+project.id:'/';
  return <section className="react-workspace wc" aria-labelledby="workspace-title">
    <header className="wb-head">
      <nav aria-label={t('a11y.projectBreadcrumb')}>
        <a href={project?path+'?workspace=react':'/'}>← {project?.name??t('project.all')}</a>
      </nav>
      <h1 id="workspace-title" tabIndex={-1}>{t(project?'settings.project':'scope.workspace')}</h1>
    </header>
    {project?<section className="wc-source">
      <h2>{project.name}</h2>
      <p>{project.description}</p>
      <div className="row">
        <button data-action="edit" data-id={project.id}>{t('settings.project')}</button>
        <a href={path+'?workspace=react&section=tools'}>{t('tools.title')}</a>
        <a href={path+'?section=settings'}>{t('settings.advanced')}</a>
      </div>
      <h2>{t('recovery.exports')}</h2>
      <button data-action="recovery" data-project-id={project.id} data-export-only="true">{t('scope.export')}</button>
      <p><a href="/?workspace=react&section=settings">{t('scope.workspace')} →</a></p>
    </section>:<>
      <section className="wc-source">
        <h2>{t('project.recovery')}</h2>
        <p>{t('scope.target')}</p>
        <div className="row">
          <button data-action="recovery">{t('project.recovery')}</button>
          <button data-action="backup" disabled={!backup}>{t('project.backup')}</button>
        </div>
        {(!backup||!restore)&&<p>{t('scope.native')}</p>}
      </section>
      <div data-workspace-settings=""/>
    </>}
  </section>;
}
export function mountSettings(host:HTMLElement,props:SettingsProps){
  const root=createRoot(host);
  const render=()=>root.render(<Settings {...props}/>);
  flushSync(render);
  return {section:'settings',render,unmount:()=>root.unmount()};
}
