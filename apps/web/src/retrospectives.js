import {t,formatDate} from './locale.js';
import {captureDocumentFields} from './document-model.js';
import {ApiError} from './api.js';
import {documentNavigation} from './document-pages.js';

const esc=value=>String(value??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const uuid=/^[a-f0-9]{8}-[a-f0-9]{4}-[1-8][a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/i;
export function retrospectiveEntry(project,ticketId,nodeId) {
  return '/projects/'+project.id+'?section=retrospectives'+(ticketId?'&scope_ticket='+ticketId:nodeId?'&scope_node='+nodeId:'');
}
  const indexURL=c=>'/projects/'+c.project.id+'?section=retrospectives'+(c.workspace?'&workspace=react':'');
  const detailURL=(c,id)=>indexURL(c)+'&retro='+id;
  const workURL=c=>c.workspace?'/projects/'+c.project.id+'?workspace=react'+(c.ticketId?'&parent='+c.ticketId:c.nodeId?'&node='+c.nodeId:''):'/projects/'+c.project.id+(c.ticketId?'/tickets/'+c.ticketId:c.nodeId?'?node='+c.nodeId:'');
export function retrospectivePage(c,list){const {project,id,ticketId,nodeId,key}=c;
    const index=indexURL(c),heading=id?t('retrospective.details'):ticketId?t('retrospective.taskHeading'):nodeId?t('retrospective.nodeHeading'):t('retrospective.index');
    return `<header class="page-head"><div><span class="project-key">${esc(project.key)}</span><h1>${heading}</h1></div><a href="${index}">${t('retrospective.index')}</a></header>${documentNavigation(project,'retrospectives')}
      <section class="retrospectives-page" data-key="${key}"><p>${t('retrospective.help')}</p>
      <a href="${workURL(c)}">${t('retrospective.back')}</a>
      <section class="spec-index retrospective-index" aria-label="${t('retrospective.indexLabel')}"><h2>${t('retrospective.linkedReports')}</h2>${list.data.map(r=>`<article data-retro-id="${r.id}"><a href="${detailURL(c,r.id)}">${esc(r.title)}</a> · ${r.state==='draft'?t('retrospective.open'):t('retrospective.recorded')} · ${r.scope==='ticket'?t('retrospective.task'):r.node_id?t('retrospective.node'):t('retrospective.root')}</article>`).join('')||`<p>${t('retrospective.empty')}</p>`}${list.page.has_more?`<a href="${retrospectiveEntry(project,!id?ticketId:null,!id?nodeId:null)}&cursor=${encodeURIComponent(list.page.next_cursor)}">${t('retrospective.next')}</a>`:''}</section>
      <section class="spec-index"><h2 id="retro-editor-heading">${id?t('retrospective.original'):t('retrospective.startHeading')}</h2><p data-retro-provenance></p><p data-retro-closed hidden>${t('retrospective.closed')}</p>
      <form id="retro-form" method="post" action="/api/v1${id?'/retrospectives/'+id:'/projects/'+project.id+'/retrospectives'}" aria-labelledby="retro-editor-heading">
      <fieldset id="retro-fields"><legend>${t('retrospective.materials')}</legend><div class="live-field"><label for="retro-title">${t('retrospective.title')}</label><input id="retro-title" name="title" required maxlength="200" aria-describedby="retro-error"></div>
      <div class="live-field"><label for="retro-body">${t('retrospective.body')}</label><textarea id="retro-body" name="body" maxlength="200000" rows="8" aria-describedby="retro-help retro-error"></textarea><small id="retro-help">${t('retrospective.bodyHelp')}</small></div>
      <div class="live-field"><label for="retro-unknowns">${t('retrospective.unknowns')}</label><textarea id="retro-unknowns" name="unknowns" maxlength="100000" rows="3" aria-describedby="retro-error"></textarea></div>
      <div class="live-field" data-retro-instruction-field><label for="retro-instruction">${t('retrospective.instruction')}</label><textarea id="retro-instruction" name="user_instruction" required maxlength="4000" rows="3" aria-describedby="retro-error"></textarea></div>
      <div class="live-field"><label for="retro-receipt">${t('retrospective.receipt')}</label><textarea id="retro-receipt" name="receipt" maxlength="4000" rows="2" aria-describedby="retro-error"></textarea></div></fieldset>
      <p id="retro-error" class="form-error" role="alert" tabindex="-1"></p><p data-retro-status role="status" aria-live="polite">${c.pending?t('retrospective.unknown'):''}</p>
      <div class="row"><button type="submit" data-retro-create data-retro-submit value="create">${t('retrospective.start')}</button><button type="submit" data-retro-save data-retro-submit value="save">${t('retrospective.save')}</button><button type="submit" data-retro-record data-retro-submit value="record">${t('retrospective.finish')}</button></div></form>
      <button type="button" data-retro-retry hidden>${t('retrospective.retry')}</button><section data-retro-conflict hidden><h3>${t('retrospective.latestTitle')}</h3><pre data-retro-latest></pre><p>${t('retrospective.draftKept')}</p><button type="button" data-retro-rebase>${t('retrospective.rebase')}</button></section><a data-retro-existing hidden>${t('retrospective.openExisting')}</a><p><a data-retro-propose hidden>${t('retrospective.propose')}</a></p>
      <h3>${t('retrospective.sources')}</h3><ul data-retro-sources></ul><button type="button" data-retro-history-button>${t('retrospective.history')}</button><section data-retro-history aria-label="${t('retrospective.historyLabel')}"></section></section></section>`;
}
export function retrospectiveLatest(record){return t('retrospective.latest',{title:record.title,body:record.body,unknowns:record.unknowns.join('\n')||t('retrospective.notListed'),receipt:record.receipt||t('retrospective.notProvided'),state:t(record.state==='recorded'?'retrospective.recordedReadOnly':'retrospective.open')});}
export function retrospectiveProvenance(record){return record?t('retrospective.provenance',{source:t(record.provenance.source==='owner_confirmed'?'retrospective.ownerConfirmed':'retrospective.sessionUnconfirmed'),revision:record.revision,time:formatDate(record.updated_at,{hour:'2-digit',minute:'2-digit'})}):'';}
export function createRetrospectives({api,drafts,message,onUnauthorized}) {
  let active;
  const root=()=>document.querySelector('.retrospectives-page');
  const current=c=>active===c&&root()?.dataset.key===c.key;


  const note=(c,text)=>{if(current(c))root().querySelector('[data-retro-status]').textContent=text;};
  const persist=c=>drafts.set(c.key,JSON.stringify({values:c.values,original:c.original,pending:c.pending}));
  const reportValues=record=>({title:record?.title??'',body:record?.body??'',unknowns:record?.unknowns?.join('\n')??'',receipt:record?.receipt??''});
  const draftKey=(project,id,ticket,node)=>'acb:draft:v1:'+(id?'retrospective-edit':ticket?'retrospectiveticket-new':'retrospectiveboard-new')+':'+project+':'+(id??ticket??node??'root');
  function controls(c) {
    if(!current(c))return;
    const closed=c.original?.state==='recorded';
    root().querySelector('#retro-fields').disabled=!!(c.busy||c.pending||c.conflict||closed||c.project.archived);
    root().querySelector('[data-retro-retry]').hidden=!c.pending;
    root().querySelector('[data-retro-retry]').disabled=c.busy;
    root().querySelector('[data-retro-rebase]').hidden=!c.conflict;
    for(const button of root().querySelectorAll('[data-retro-submit]'))button.disabled=!!(c.busy||c.pending||c.conflict||closed||c.project.archived);
    root().querySelector('[data-retro-create]').hidden=!!c.id;
    root().querySelector('[data-retro-propose]').hidden=!c.id;
    root().querySelector('[data-retro-propose]').href='/projects/'+c.project.id+'?section=experience&retro='+c.id+(c.workspace?'&workspace=react':'');
    root().querySelector('[data-retro-save]').hidden=!c.id;
    root().querySelector('[data-retro-record]').hidden=!c.id;
    root().querySelector('[data-retro-history-button]').hidden=!c.id;
    root().querySelector('[data-retro-instruction-field]').hidden=!!c.id;
    root().querySelector('#retro-instruction').required=!c.id;
    root().querySelector('[data-retro-closed]').hidden=!closed;
    root().querySelector('[data-retro-conflict]').hidden=!c.conflict;
    root().querySelector('[data-retro-latest]').textContent=c.conflict?retrospectiveLatest(c.latest):'';
    const scope=root().querySelector('[data-retro-provenance]');
    scope.textContent=retrospectiveProvenance(c.original);
  }
  function values(c){c.renderedValues={};for(const [field,id]of Object.entries({title:'retro-title',body:'retro-body',unknowns:'retro-unknowns',receipt:'retro-receipt',user_instruction:'retro-instruction'})){const element=root().querySelector('#'+id);element.value=c.values[field]??'';c.renderedValues[field]=element.value;}controls(c);}
  function capture(c){if(!current(c)||c.pending||c.conflict||c.original?.state==='recorded')return;const entered=Object.fromEntries(Object.entries({title:'retro-title',body:'retro-body',unknowns:'retro-unknowns',receipt:'retro-receipt',user_instruction:'retro-instruction'}).map(([field,id])=>[field,root().querySelector('#'+id).value]));captureDocumentFields(c,entered);}

  function sourceLinks(c) {
    if(!current(c))return;
    root().querySelector('[data-retro-sources]').innerHTML=c.original?.sources.map(source=>`<li>${source.kind==='ticket'?`<a href="/projects/${c.project.id}/tickets/${source.id}">${t('retrospective.readTask')}</a>`:source.kind==='reference'?`<a href="/projects/${c.project.id}?section=references&ref=${source.id}">${t('retrospective.readSource')}</a>`:`${esc({execution:t('retrospective.execution'),completion:t('retrospective.completion'),closure:t('retrospective.closure'),decision:t('retrospective.decision')}[source.kind])} · ${esc(source.id.slice(0,8))}`} · ${t('retrospective.sourceVersion')}${esc(source.version)}</li>`).join('')||`<li>${t('retrospective.noSources')}</li>`;
  }
  async function render(project) {
    const params=new URL(location.href).searchParams,id=params.get('retro'),ticket=params.get('scope_ticket'),node=params.get('scope_node'),cursor=params.get('cursor');
    if([id,ticket,node].some(value=>value&&!uuid.test(value))||ticket&&node)throw new ApiError(404,'NOT_FOUND');
    const original=id?(await api.read('/retrospectives/'+id)).data:null;
    if(original&&original.project_id!==project.id)throw new ApiError(404,'NOT_FOUND');
    const ticketId=original?.ticket_id??ticket,nodeId=original?.node_id??node;
    if(ticketId){const task=(await api.read('/tickets/'+ticketId)).data;if(task.project_id!==project.id)throw new ApiError(404,'NOT_FOUND');}
    const scoped=!id&&(ticketId||nodeId)?'&'+(ticketId?'ticket_id='+ticketId:'node_id='+nodeId):'';
    const list=await api.read('/projects/'+project.id+'/retrospectives?limit=30'+scoped+(cursor?'&cursor='+encodeURIComponent(cursor):''));
    const key=draftKey(project.id,id,ticketId,nodeId);let saved;try{saved=JSON.parse(drafts.get(key)??'null');}catch{}
    const c={project,workspace:params.get('workspace')==='react',id,ticketId,nodeId,key,original:saved?.original??original,latest:original,
      values:saved?.values??{title:original?.title??'',body:original?.body??'',unknowns:original?.unknowns?.join('\n')??'',receipt:original?.receipt??'',user_instruction:''},
      pending:saved?.pending??null,busy:false,conflict:!!(saved?.original&&original&&saved.original.etag!==original.etag&&!saved.pending)};
    const html=retrospectivePage(c,list);
    return {project,section:'retrospectives',html,retrospective:c};
  }
  function activate(view){active=null;if(view.section!=='retrospectives')return;active=view.retrospective;values(active);sourceLinks(active);}
  function error(c,text){if(!current(c))return;const el=root().querySelector('#retro-error');el.textContent=text;note(c,t('retrospective.kept'));el.focus();}
  async function submit(c,intent) {
    if(!current(c)||c.busy||c.conflict||c.original?.state==='recorded')return;
    c.busy=true;
    try{
      if(!c.pending){capture(c);const v=c.values;
        if(intent==='record'&&!v.body.trim()&&!v.receipt.trim()){root().querySelector('#retro-receipt').setCustomValidity(t('retrospective.receiptRequired'));root().querySelector('#retro-receipt').reportValidity();return;}
        const unknowns=v.unknowns.split('\n').filter(line=>line.trim());
        if(unknowns.length>50||unknowns.some(line=>line.length>2000)){error(c,t('retrospective.unknownLimit'));return;}
        const common={title:v.title,body:v.body,unknowns};
        c.pending=c.id?api.operation('PATCH','/retrospectives/'+c.id,{...common,state:intent==='record'?'recorded':'draft',receipt:v.receipt},c.original.etag):
          api.operation('POST','/projects/'+c.project.id+'/retrospectives',{...common,scope:c.ticketId?'ticket':'board',ticket_id:c.ticketId??null,node_id:c.nodeId??null,source_ids:c.ticketId?[c.ticketId]:[],user_instruction:v.user_instruction});
      }
      controls(c);note(c,t('retrospective.saving'));await persist(c);if(!current(c))return;
      const result=await api.send(c.pending);if(!current(c))return;
      const oldKey=c.key;c.original=result.data;c.latest=result.data;c.pending=null;c.id=result.data.id;
      c.key=draftKey(c.project.id,c.id,c.ticketId,c.nodeId);root().dataset.key=c.key;
      if(oldKey!==c.key)await drafts.set(oldKey,null);
      await persist(c);if(!current(c))return;
      history.replaceState(history.state,'',detailURL(c,c.id));sourceLinks(c);
      document.querySelector('.page-head h1').textContent=t('retrospective.details');
      root().querySelector('#retro-editor-heading').textContent=t('retrospective.original');
      const index=root().querySelector('.retrospective-index');let item=index.querySelector('[data-retro-id="'+c.id+'"]');
      if(!item){item=document.createElement('article');item.dataset.retroId=c.id;index.querySelector('p')?.remove();index.append(item);}
      item.innerHTML=`<a href="${detailURL(c,c.id)}">${esc(c.original.title)}</a> · ${c.original.state==='draft'?t('retrospective.open'):t('retrospective.recorded')} · ${c.ticketId?t('retrospective.task'):c.nodeId?t('retrospective.node'):t('retrospective.root')}`;
      root().querySelector('#retro-error').textContent='';note(c,result.data.state==='recorded'?t('retrospective.recordedNote'):t('retrospective.saved'));
      if(result.data.state==='recorded'){controls(c);const closed=root().querySelector('[data-retro-closed]');closed.tabIndex=-1;closed.focus({preventScroll:true});}
    }catch(e){if(!current(c))return;if(e.status===401){onUnauthorized();return;}
      if(e.status===412){c.pending=null;c.latest=(await api.read('/retrospectives/'+c.id)).data;c.conflict=true;await persist(c);error(c,t('retrospective.conflict'));}
      else if(e.code==='RETROSPECTIVE_OPEN'){c.pending=null;await persist(c);note(c,t('retrospective.existing'));const link=root().querySelector('[data-retro-existing]');link.href=detailURL(c,e.details.object_id);link.hidden=false;}
      else{if(e.status&&e.status<500&&e.code!=='DELIVERY_UNKNOWN')c.pending=null;await persist(c).catch(()=>{});error(c,e.code==='DELIVERY_UNKNOWN'?t('retrospective.unknown'):message(e));}
    }finally{c.busy=false;controls(c);}
  }
  document.addEventListener('submit',e=>{const c=active;if(!c||!current(c)||e.target.id!=='retro-form')return;e.preventDefault();if(e.target.reportValidity())void submit(c,e.submitter?.value??(c.id?'save':'create'));});
  document.addEventListener('input',e=>{const c=active;if(!c||!current(c)||!e.target.closest('#retro-form'))return;e.target.setCustomValidity('');e.target.removeAttribute('aria-invalid');capture(c);if(!c.pending)void persist(c);});
  document.addEventListener('invalid',e=>{if(e.target.closest('#retro-form'))e.target.setAttribute('aria-invalid','true');},true);
  document.addEventListener('click',e=>{const c=active;if(!c||!current(c))return;
    if(e.target.closest('[data-retro-retry]'))void submit(c,'retry');
    if(e.target.closest('[data-retro-rebase]')){const before=reportValues(c.original),latest=reportValues(c.latest);for(const field of Object.keys(before))if(c.values[field]===before[field])c.values[field]=latest[field];c.original=c.latest;c.conflict=false;void persist(c);values(c);root().querySelector('#retro-error').textContent='';note(c,t('retrospective.rebased'));}
    if(e.target.closest('[data-retro-history-button]'))void historyPage(c);
  });
  async function historyPage(c){try{const area=root().querySelector('[data-retro-history]'),cursor=c.historyCursor;
    const response=await api.read('/retrospectives/'+c.id+'/revisions?limit=10'+(cursor?'&cursor='+encodeURIComponent(cursor):''));if(!current(c))return;
    if(!cursor)area.replaceChildren();for(const revision of response.data){const article=document.createElement('article');article.innerHTML=`<h3>${t('retrospective.revision')}${revision.revision} · ${revision.provenance.source==='owner_confirmed'?t('retrospective.ownerConfirmed'):t('retrospective.sessionReported')}</h3><pre></pre><p></p>`;article.querySelector('pre').textContent=revision.record.body;article.querySelector('p').textContent=revision.record.receipt;area.append(article);}
    c.historyCursor=response.page.next_cursor;root().querySelector('[data-retro-history-button]').textContent=c.historyCursor?t('retrospective.nextRevisions'):t('retrospective.readHistoryAgain');
  }catch(e){if(current(c))error(c,message(e));}}
  return {render,activate,changed:async(events,{reset=false}={})=>{const c=active;if(c&&current(c)&&!c.busy&&(reset||events.some(event=>event.object_type==='retrospective'&&event.object_id===c.id&&event.after_version>c.original?.revision)))note(c,t('retrospective.updated'));}};
}
