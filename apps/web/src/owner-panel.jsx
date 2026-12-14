import {resolveDecision} from './owner-recovery.js';
import React,{useState} from 'react';
import {createRoot} from 'react-dom/client';

function Panel({api,initial,dialog,t,onSaved,message}){
 const [view,setView]=useState(initial);
 const [busy,setBusy]=useState(false);
 const [error,setError]=useState('');
 const [pending,setPending]=useState(null);
 const [reason,setReason]=useState('');
 const [delegate,setDelegate]=useState('');
 const [checked,setChecked]=useState(false);
 const path='/tickets/'+view.id+'/';
 const evidence=view.evidence;
 const grants=view.history.filter((item,index,all)=>item.action==='owner.granted'&&!all.slice(index+1).some(later=>later.decision.grant_id===item.decision.grant_id));
 async function submit(action,body){
  if(busy)return;
  const operation=pending??api.operation('POST',path+action,body,view.etag);
  setPending(operation);setBusy(true);setError('');dialog.dataset.busy='true';
  try{
   const latest=await resolveDecision(api,operation,!!pending);
   setView(latest);setChecked(false);setReason('');setDelegate('');setPending(null);
   await onSaved();
  }catch(e){
   if(e.mutationResponse&&e.status>=400&&e.status<500)setPending(null);
   setError(message(e));
  }finally{setBusy(false);dialog.dataset.busy='false';}
 }
 return <>
  <header><h2 id="decision-title">{view.key} · {t('owner.title')}</h2>
   <button type="button" disabled={busy} onClick={()=>dialog.close()}>{t('owner.close')}</button></header>
  <p>{view.state} · v{view.assessment.task_version} · {view.assessment.passed}/{view.assessment.required} {t('owner.passed')}</p>
  <p>{t('owner.risk')}</p>
  {evidence&&<>
   <p>{evidence.target_branch} {evidence.result_commit}</p>
   <ul>{evidence.gates.map(g=><li key={g}>{g}</li>)}</ul>
   {evidence.blockers.map(b=><article key={b.ticket_id}><strong>{b.key} · {b.state}</strong><p>{b.explanation}</p><p>{b.action}</p></article>)}
   <ul>{view.assessment.criteria.map(c=><li key={c.id}>{c.text} · {c.status} {c.evidence} {c.waiver?.reason}</li>)}</ul>
   <fieldset disabled={busy||!!pending}>
    <legend>{t('owner.title')}</legend>
    <label>{t('owner.reason')}<textarea maxLength={4000} value={reason} onChange={e=>setReason(e.target.value)}/></label>
    <label>{t('owner.executor')}<select value={delegate} onChange={e=>{setDelegate(e.target.value);setChecked(false);}}>
     <option value="">{t('owner.direct')}</option>
     {view.sessions.map(s=><option key={s.id} value={s.id}>{s.name} · {s.id}</option>)}
    </select></label>
    <label><input type="checkbox" checked={checked} onChange={e=>setChecked(e.target.checked)}/> {t('owner.confirm')}</label>
    <button type="button" disabled={!checked||!reason.trim()} onClick={()=>submit('owner-decision',{reason,signature:view.signature,delegate_session_id:delegate||null})}>{t(delegate?'owner.delegate':'owner.direct')}</button>
   </fieldset>
   {grants.map(({decision:d})=><p key={d.grant_id}>{d.delegate_session_id} · {d.expires_at} <button type="button" disabled={busy||!!pending} onClick={()=>submit('owner-revoke',{grant_id:d.grant_id})}>{t('owner.revoke')}</button></p>)}
  </>}
  <p role="alert">{error}</p>
  {pending&&!busy&&<button type="button" onClick={()=>submit()}>{t('owner.retry')}</button>}
  {view.history.map((item,i)=><details key={i}><summary>{item.action} · {item.created_at}</summary>
   <p>{item.decision.reason}</p><pre>{JSON.stringify(item,null,2)}</pre></details>)}
 </>;
}

export function openPanel(props){
 const dialog=document.createElement('dialog');
 dialog.className='owner-panel';dialog.setAttribute('aria-labelledby','decision-title');
 document.body.append(dialog);
 const root=createRoot(dialog);
 dialog.addEventListener('cancel',e=>{if(dialog.dataset.busy==='true')e.preventDefault();});
 dialog.addEventListener('close',()=>{root.unmount();dialog.remove();},{once:true});
 root.render(<Panel {...props} dialog={dialog}/>);
 dialog.showModal();
}
