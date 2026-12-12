import {createSettingsUI} from './settings.js';
import {prepareNativeClient} from './native-client.js';
import {publicationDiff,captureDocumentFields} from './document-model.js';
import {t,formatDate,getLocale,onBeforeLocaleChange,onLocaleChange} from './locale.js';
import {installValidationFeedback,installDialogFocus,captureInterfaceState,restoreInterfaceState,authorityExpired} from './accessibility.js';
import {createLocaleController} from './locale-controller.js';
import {createLocaleUI} from './locale-ui.js';
import {attentionReasonText} from './attention.js';
import {createActivityUI,activityPanel} from './activity.js';
import {startPolling} from './polling.js';
import {createApi} from './api.js';
import {createRecoveryUI} from './recovery.js';
import {createBackupUI} from './backup.js';
import {createDrafts} from './drafts.js';
import {createBoardUI} from './hierarchy.js';
import {createBackgroundUI,paintBackground,coverImage} from './backgrounds.js';

const api=createApi();
const main=document.querySelector('#main');
const settings=createSettingsUI({api,root:main,message,onUnauthorized:lock});
const dialog=document.querySelector('#project-dialog');
const formContent=document.querySelector('#form-content');
const prefix='acb:draft:v1:';
let projects=[];
let workspace=null;
function leaveWorkspace(){
  workspace?.unmount();
  workspace=null;
}
let archived=false;
let current=null;
let navigation=0;
let loading=0;
let formState=null;
let toastTimer;
let connectionKey='';
function setConnection(key){connectionKey=key;document.querySelector('#connection').textContent=t(key);}
const drafts=createDrafts(async(key,value)=>{
  if(!window.__acbPersistDraft)throw new Error('DRAFT_STORE_UNAVAILABLE');
  await window.__acbPersistDraft(key,value);
},failure=>{if(authorityExpired(failure)){lock();return;}const error=document.querySelector('#form-error');if(error)error.textContent=t(String(failure?.message??'').includes('PENDING_DRAFT_IN_USE')?'draft.pendingInUse':'draft.storeFailed');setConnection('draft.connectionFailed');});
const boards=createBoardUI({api,drafts,dialog,formContent,onSaved:()=>load(),announce,message,onUnauthorized:lock});
const backgrounds=createBackgroundUI({api,drafts,onSaved:()=>load(),announce,message,onUnauthorized:lock});
const recovery=createRecoveryUI({api,drafts,onSaved:()=>load(),message,onUnauthorized:lock});
createBackupUI();
let localeUI,localeView=null;
const localeController=createLocaleController({api,flushDrafts:()=>drafts.flush(),onState:()=>localeUI?.refresh()});
localeUI=createLocaleUI({controller:localeController,onChanged:repaintLocale,onError:error=>{if(authorityExpired(error))lock();}});
function paintChrome(){
 if(connectionKey)setConnection(connectionKey);
 const text=(selector,value)=>{const node=document.querySelector(selector);if(node)node.textContent=value;};
 text('.brand-name',t('app.brand'));document.querySelector('.brand')?.setAttribute('aria-label',t('app.returnHome'));document.querySelector('.sidebar')?.setAttribute('aria-label',t('app.workspace'));document.querySelector('.sidebar nav')?.setAttribute('aria-label',t('app.navigation'));text('.workspace-switch strong',t('app.personal'));text('.space-label',t('app.personalSpace'));text('.live-nav span',t('project.all'));text('.owner-profile strong',t('app.owner'));text('.owner-profile small',t('app.private'));text('.live-home',t('project.title'));text('#logout',t('app.logout'));text('[data-global-settings]',t('settings.title'));text('.app-footer>span:first-child',t('app.footer'));text('a.skip',t('app.skip'));const badge=document.querySelector('.environment-badge');if(badge){const dot=badge.querySelector('.demo-dot');badge.replaceChildren();if(dot)badge.append(dot);badge.append(document.createTextNode(t('app.environment')));}
}
function repaintLocale(){paintChrome();if(workspace){
    if(workspace.section&&workspace.section!=='references'){
      const saved=localeView;
      if(!loading)void load(false).finally(()=>{if(localeView===saved)restoreInterfaceState(saved);});
      return;
    }
    workspace.render();
    if(workspace.section==='references')boards.repaintLocale();
    return;
  }
  if(dialog.open&&formState&&!formState.busy)renderForm();if(!loading){if(current){if(boards.repaintLocale()){mountProjectChrome(current);activity.activate(current.id);void activity.refresh().catch(()=>{});}else {const saved=localeView;void load(false,{preserveBackground:backgrounds.interacting()}).finally(()=>{if(localeView===saved)restoreInterfaceState(saved);});}}else home();}}
paintChrome();

async function updateBackground(){const id=current?.id,version=navigation;if(!id)return;const project=(await api.read('/projects/'+id)).data;if(current?.id!==id||navigation!==version)return;current=project;paintBackground(main,project.background,id,{credit:true});}
const activity=createActivityUI({api,onDelta:async events=>{await boards.applyActivity(events);if(events.some(e=>e.object_type==='project'))await updateBackground();},onReset:async()=>{await boards.resetSnapshot();await updateBackground();},onUnauthorized:lock});
api.setBeforeMutation(()=>activity.beforeMutation());
const esc=value=>String(value??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const statusMessages={"MERGE_CONFIRMATION_REQUIRED":"error.MERGE_CONFIRMATION_REQUIRED","ANCESTOR_CLOSURE_STALE":"error.ANCESTOR_CLOSURE_STALE","EXECUTION_ENDED":"error.EXECUTION_ENDED","TOOLS_NOT_READY":"error.TOOLS_NOT_READY","WORKSPACE_BUSY":"error.WORKSPACE_BUSY","ASSIGNMENT_CHANGED":"error.ASSIGNMENT_CHANGED","ACTIVE_EXECUTION":"error.ACTIVE_EXECUTION","PARENT_NOT_EXECUTABLE":"error.PARENT_NOT_EXECUTABLE","VALIDATION_FAILED":"error.VALIDATION_FAILED","VERSION_MISMATCH":"error.VERSION_MISMATCH","ARCHIVED":"error.ARCHIVED","IDEMPOTENCY_KEY_REUSED":"error.IDEMPOTENCY_KEY_REUSED","DELIVERY_UNKNOWN":"error.DELIVERY_UNKNOWN","UNAUTHENTICATED":"error.UNAUTHENTICATED","SERVICE_UNAVAILABLE":"error.SERVICE_UNAVAILABLE","CAPABILITY_UNAVAILABLE":"error.CAPABILITY_UNAVAILABLE","CONTEXT_TOO_LARGE":"error.CONTEXT_TOO_LARGE","DEPENDENCY_NOT_DONE":"error.DEPENDENCY_NOT_DONE","CONTEXT_STALE":"error.CONTEXT_STALE","CONNECTION_STALE":"error.CONNECTION_STALE","SYNC_CATCHING_UP":"error.SYNC_CATCHING_UP","CURSOR_EXPIRED":"error.CURSOR_EXPIRED","RATE_LIMITED":"error.RATE_LIMITED","PAYLOAD_TOO_LARGE":"error.PAYLOAD_TOO_LARGE"};
for(const code of ['TOOL_SYNC_UNKNOWN','TOOL_SYNC_IN_PROGRESS','TOOL_SOURCE_DENIED','TOOL_FORMAT_UNSUPPORTED','TOOL_CHECKSUM_MISMATCH','TOOL_SOURCE_LIMIT','TOOL_SOURCE_TIMEOUT','TOOL_SOURCE_REDIRECT','TOOL_SOURCE_UNAVAILABLE','TOOL_AUTHORIZATION_REQUIRED','TOOL_SYNC_ATTEMPT_CHANGED','TOOL_SYNC_FAILED','TOOL_CACHE_MISSING','TOOL_CACHE_DENIED','TOOL_NAME_CONFLICT','TOOL_CONTEXT_CHANGED','TOOL_RUNTIME_CHANGED','TOOL_THREAD_REBIND_REQUIRED','TOOL_REFRESH_IN_PROGRESS','TOOL_REFRESH_PENDING'])statusMessages[code]='error.'+code;
function message(error){if(error.details?.field==='instruction')return t('error.instruction');const fields={"acceptance_results":"field.acceptance_results","result":"field.result","result.body":"field.result.body","definition.description":"field.definition.description","definition.acceptance":"field.definition.acceptance","repository":"field.repository","reason":"field.reason","unblock_condition":"field.unblock_condition","depends_on_ids":"field.depends_on_ids"};if(error.code==='VALIDATION_FAILED'&&Array.isArray(error.details?.related_ids)&&error.details.related_ids.every(id=>fields[id]))return error.details.related_ids.map(id=>t('error.required',{field:t(fields[id])})).join(' ');if(error.code==='VALIDATION_FAILED'&&fields[error.details?.field])return t('error.required',{field:t(fields[error.details.field])});return t(statusMessages[error.code]??'error.generic');}
function draftKey(id){return prefix+(id??'new-project');}
function readDraft(id){try{return JSON.parse(drafts.get(draftKey(id))??'null');}catch{return null;}}
function storeDraft(){
  if(!formState)return;
  try {
    const key=draftKey(formState.id);const value=JSON.stringify({values:formState.values,etag:formState.etag,pending:formState.pending,uncertain:formState.uncertain});
    void drafts.set(key,value);
  }
  catch {document.querySelector('#form-error').textContent=t('draft.browserFailed');}
}
function announce(text){const toast=document.querySelector('#toast');clearTimeout(toastTimer);toast.textContent=text;toast.hidden=false;toastTimer=setTimeout(()=>{toast.hidden=true;},5000);}
function lock(){
  leaveWorkspace();
  navigation++;main.inert=false;main.removeAttribute('aria-busy');
  paintBackground(main,null,null);
  current=null;activity.activate(null);projects=[];document.querySelector('#logout').hidden=true;
  if(dialog.open)dialog.close();formContent.replaceChildren();document.dispatchEvent(new Event('workspace-locked'));formState=null;
  main.innerHTML=`<section class="live-empty"><div class="live-empty-art" aria-hidden="true">⌂</div><h1>${t('workspace.open')}</h1><p>${t('workspace.openHelp')}</p><button type="button" data-action="reload">${t('action.reconnect')}</button></section>`;
  setConnection('connection.locked');
}
function failure(error){
  leaveWorkspace();
  if(error.status===401){lock();return;}
  paintBackground(main,null,null);
  main.innerHTML=`<section class="live-empty"><h1>${t('workspace.unavailable')}</h1><p>${esc(message(error))}</p><button type="button" data-action="reload">${t('action.reconnect')}</button></section>`;
}
function paintColors(){
  for(const node of main.querySelectorAll('[data-project-color]')) {
    const color=node.dataset.projectColor;if(/^#[0-9a-f]{6}$/i.test(color))node.style.backgroundColor=color;
  }
}
function home(){
  current=null;activity.activate(null);document.title=t('project.title')+' · '+t('app.brand');document.body.classList.remove('has-board','chat-only');
  paintBackground(main,null,null);if(new URL(location.href).searchParams.get('settings')==='1'){main.innerHTML='<p role="status">'+t('conversation.loading')+'</p>';void settings.show().catch(failure);return;}const visible=projects.filter(project=>project.archived===archived);
  main.innerHTML=`<header class="page-head"><div><h1>${t(archived?'project.archivedTitle':'project.title')}</h1><p>${t('project.subtitle')}</p></div><div class="row"><button type="button" data-action="backup">${t('project.backup')}</button><button type="button" data-action="recovery">${t('project.recovery')}</button><button type="button" data-action="archive-list">${t(archived?'project.return':'project.archived')}</button><button type="button" class="primary" data-action="create">${t('project.createShortcut')}</button></div></header>${visible.length?`<div class="section-title"><h2>${t(archived?'project.recoverable':'project.all')}</h2><span class="meta">${t('project.count',{count:visible.length})}</span></div><div class="project-grid">${visible.map(project=>`<article class="live-project"><a class="project-card" href="/projects/${project.id}" data-project="${project.id}"><div class="project-cover live-cover" data-project-color="${esc(project.background.color)}"><span aria-hidden="true">▦</span><span class="cover-corner">${t(project.archived?'project.archived':'project.private')}</span></div><div class="project-meta"><span class="project-key">${esc(project.key)}</span><h2>${esc(project.name)}</h2><p>${project.description?esc(project.description):t('project.noDescription')}</p><small>${esc(t('project.latest',{time:project.work_summary?.last_report_at?formatDate(project.work_summary.last_report_at):t('project.noProgress')}))}</small><div class="project-card-foot"><span>${t('project.progress',{done:project.work_summary?.done_leaves??project.counts.done,total:project.work_summary?.effective_leaves??(project.counts.todo+project.counts.in_progress+project.counts.done),blocked:project.work_summary?.blocked_leaves??0})}</span><span aria-hidden="true">↗</span></div></div></a><button type="button" class="project-settings" data-action="edit" data-id="${project.id}" aria-label="${esc(t('project.settingsFor',{name:project.name}))}">···</button></article>`).join('')}</div>`:`<section class="live-empty"><div class="live-empty-art" aria-hidden="true">＋</div><h2>${t(archived?'project.emptyArchived':'project.first')}</h2><p>${t(archived?'project.archiveHelp':'project.firstHelp')}</p>${archived?'':`<button type="button" class="primary" data-action="create">${t('project.createShortcut')}</button>`}</section>`}`;
  paintColors();for(const project of visible){const cover=main.querySelector('[data-project="'+project.id+'"] .project-cover');if(cover)cover.insertAdjacentHTML('afterbegin',coverImage(project.background,project.id));}
}

async function refreshHomeCovers(){
 const version=navigation,next=[];let cursor;
 do{
  const response=await api.read('/projects?limit=100'+(cursor?'&cursor='+encodeURIComponent(cursor):''));
  if(version!==navigation||current)return;
  next.push(...response.data);cursor=response.page.next_cursor;
 }while(cursor);
 const previous=new Map(projects.map(project=>[project.id,project.background]));
 projects=next;setConnection('connection.connected');
 for(const project of next){
  if(JSON.stringify(previous.get(project.id))===JSON.stringify(project.background))continue;
  const cover=main.querySelector('[data-project="'+project.id+'"] .project-cover');
  if(!cover)continue;
  cover.dataset.projectColor=project.background.color??'';
  cover.style.backgroundColor=project.background.color??'';
  cover.querySelector('.background-cover-image')?.remove();
  cover.insertAdjacentHTML('afterbegin',coverImage(project.background,project.id));
 }
}

function mountProjectChrome(project,ticketId){
  const navigation=ticketId?main.querySelector('#ticket-advanced'):main.querySelector('.project-navigation');if(navigation)navigation.insertAdjacentHTML(ticketId?'beforeend':'afterend',activityPanel(ticketId));else main.insertAdjacentHTML('afterbegin',activityPanel(ticketId));
  paintBackground(main,project.background,project.id,{credit:true});
  const head=ticketId?null:main.querySelector('.page-head .row');if(head)head.insertAdjacentHTML('afterbegin',`<button type="button" data-action="recovery" data-project-id="${project.id}">${t('project.recovery')}</button>`);if(head&&!project.archived)head.insertAdjacentHTML('afterbegin',`<button type="button" data-action="background">${t('project.changeBackground')}</button>`);
}
function board(project,view,boundary){
  current=project;document.title=project.name+' · '+t('app.brand');document.body.classList.add('has-board');
  polling.setFast(false);main.innerHTML=view.html;mountProjectChrome(project,view.parent?.id);boards.activate(view);activity.activate(project.id,boundary);void activity.refresh().catch(()=>{});
}

async function load(focus=false,{preserveBackground=false}={}){
  loading++;
  const version=++navigation;
  if(!preserveBackground)backgrounds.invalidate();
  main.inert=true;main.setAttribute('aria-busy','true');
  try {
    await localeController.load();
    document.querySelector('#logout').hidden=false;
    setConnection('connection.connected');
    const match=location.pathname.match(/^\/projects\/([0-9a-f-]{36})(?:\/tickets\/([0-9a-f-]{36}))?$/);
    if(version!==navigation)return;
    leaveWorkspace();
    const params=new URLSearchParams(location.search);
    if(params.get('workspace')==='react'&&params.get('section')==='settings'&&
       (location.pathname==='/'||match&&!match[2])){
      const {mountSettings,fetchWorkspace}=await import('./assets/workspace.js');
      const project=match?await fetchWorkspace(api,match[1]):null;
      if(version!==navigation)return;
      activity.activate(null);
      current=null;
      document.body.classList.remove('has-board','chat-only');
      const host=document.createElement('div');
      main.replaceChildren(host);
      document.title=t('settings.title')+' · '+t('app.brand');
      workspace=mountSettings(host,{project,t,backup:!!window.__acbBackup,
        restore:!!window.__acbClaimRecoveryDraft&&!!window.__acbReadDrafts});
      if(!project)await settings.show();
      if(version!==navigation)return;
      main.inert=false;
      main.querySelector('#workspace-title')?.focus({preventScroll:true});
      return;
    }
    if(match&&!match[2]&&params.get('workspace')==='react'){
      const {fetchWorkspace,mountWorkspace,mountContext,readBoard}=await import('./assets/workspace.js');
      const section=new URLSearchParams(location.search).get('section');
      const context=['instructions','specs','references','tools','retrospectives','experience'].includes(section);
      const project=await fetchWorkspace(api,match[1]);
      if(version!==navigation)return;
      const initial=context?await boards.readContext(project,section):await readBoard(api,match[1]);
      if(version!==navigation)return;
      activity.activate(null);
      current=null;
      document.body.classList.remove('has-board','chat-only');
      document.title=project.name+' · '+t('app.brand');
      const host=document.createElement('div');
      main.replaceChildren(host);
      paintBackground(main,project.background,project.id,{credit:true});
      if(context){
        workspace=mountContext(host,{project,view:initial,t,formatDate,publicationDiff});
        boards.activate(initial);
      }else workspace=mountWorkspace(host,{project,initial,api,t,lock,mountDecision:boards.mountDecision,attentionReasonText});
      main.inert=false;
      main.querySelector('#workspace-title')?.focus({preventScroll:true});
      return;
    }
    const all=[];let cursor;
    do {const response=await api.read('/projects?limit=100'+(cursor?'&cursor='+encodeURIComponent(cursor):''));all.push(...response.data);cursor=response.page.next_cursor;}while(cursor);
    if(version!==navigation)return;
    projects=all;main.style.removeProperty('background-color');
    if(match){const boundary=await api.read('/projects/'+match[1]+'/activity?limit=100');const project=(await api.read('/projects/'+match[1])).data;const view=await boards.render(project,match[2]??null,new URL(location.href).searchParams.get('node'));if(version!==navigation)return;board(project,view,boundary);}else home();
    main.inert=false;main.removeAttribute('aria-busy');if(focus)main.focus({preventScroll:true});
  }catch(error){if(version===navigation)failure(error);}
  finally{loading--;if(version===navigation){main.inert=false;main.removeAttribute('aria-busy');}}
}
function valuesFromForm(form){return Object.fromEntries(new FormData(form).entries());}
function renderForm(){
  const state=formState;const values=state.values;const edit=!!state.id;const unknown=!!state.pending;
  formContent.innerHTML=`<div class="dialog-top"><h2 id="form-title">${t(edit?'project.settings':'project.create')}</h2><button type="button" data-action="close-form" aria-label="${t('action.close')}">×</button></div><form id="project-form" action="/api/v1/projects${edit?'/'+state.id:''}" method="post" aria-labelledby="form-title"><fieldset ${unknown?'disabled':''}><legend class="sr-only">${t('project.content')}</legend><div class="live-field"><label for="project-name">${t('project.name')}</label><input id="project-name" name="name" value="${esc(values.name)}" maxlength="200" required autocomplete="off"></div><div class="live-field"><label for="project-key">${t(edit?'project.key':'project.keyRequired')}</label><input id="project-key" name="key" value="${esc(values.key)}" required minlength="2" maxlength="16" pattern="[A-Z][A-Z0-9]{1,15}" ${edit?'readonly':''} autocorrect="off" autocapitalize="characters" spellcheck="false" aria-describedby="key-help"><small id="key-help">${t('project.keyHelp')}</small></div><div class="live-field"><label for="project-description">${t('project.description')}</label><textarea id="project-description" name="description">
${esc(values.description)}</textarea></div>${edit?`<div class="live-field"><label for="project-repository">${t('project.repository')}</label><input id="project-repository" name="repository_url" value="${esc(values.repository_url)}" maxlength="2000"><label for="project-branch">${t('project.branch')}</label><input id="project-branch" name="repository_branch" value="${esc(values.repository_branch??'main')}" maxlength="200">${state.project.background.kind==='solid'?`<label for="project-color">${t('project.color')}</label><input type="color" id="project-color" name="color" value="${esc(values.color)}">`:`<p>${t('project.photoHelp')}</p>`}</div>`:`<fieldset><legend>${t('project.defaultType')}</legend><div class="live-types"><div class="live-type"><input type="radio" name="default_ticket_type" id="type-general" value="general" ${values.default_ticket_type!=='code'?'checked':''}><label for="type-general">${t('project.general')}</label></div><div class="live-type"><input type="radio" name="default_ticket_type" id="type-code" value="code" ${values.default_ticket_type==='code'?'checked':''}><label for="type-code">${t('project.code')}</label></div></div></fieldset>`}</fieldset><p id="form-error" class="form-error" role="alert" tabindex="-1">${esc(state.errorContext?message(state.errorContext):state.errorKey?t(state.errorKey):state.error??'')}</p>${unknown?`<p class="form-note">${t('project.unknown')}</p>`:''}${state.conflict?`<section class="conflict"><p>${esc(t('project.currentName',{value:state.conflict.name}))}</p><p>${esc(t('project.currentDescription',{value:state.conflict.description}))}</p><p>${esc(t('project.currentColor',{value:state.conflict.background.color}))}</p><p>${esc(t('project.yourDraft',{value:values.name}))}</p><p>${esc(t('project.draftDescription',{value:values.description}))}</p><p>${esc(t('project.draftColor',{value:values.color}))}</p><p>${t('project.draftPreserved')}</p><button type="button" data-action="review-latest">${t('project.reviewLatest')}</button></section>`:''}<div class="live-actions">${edit&&!unknown?`<button type="button" data-action="archive-project">${t(state.project.archived?'project.restore':'project.archive')}</button>`:''}<button type="button" data-action="close-form">${t(unknown?'project.closeForNow':'action.cancel')}</button><button type="submit" class="primary" ${state.conflict?'disabled':''}>${t(unknown?'project.retryOriginal':edit?'project.saveChanges':'project.create')}</button></div></form>`;
  state.renderedValues=valuesFromForm(formContent.querySelector('#project-form'));
}
async function openForm(id){
  let project;
  if(id){try{project=(await api.read('/projects/'+id)).data;}catch(error){announce(message(error));return;}}
  const saved=readDraft(id);
  const defaults=project?{name:project.name,key:project.key,description:project.description,color:project.background.color??'#f5f2eb',repository_url:project.repository?.canonical_url??'',repository_branch:project.repository?.integration_branch??'main'}:{name:'',key:'',description:'',default_ticket_type:'general'};
  formState={id,project,values:saved?.values??defaults,etag:saved?.etag??project?.etag,pending:saved?.pending??null,uncertain:saved?.uncertain??false};
  if(project&&saved?.etag&&saved.etag!==project.etag&&!saved.pending)formState.conflict=project;
  renderForm();dialog.showModal();document.querySelector('#project-name').focus();
}
function captureDraft(){const form=document.querySelector('#project-form');if(!formState||!form||formState.pending||formState.busy)return;if(captureDocumentFields(formState,valuesFromForm(form)))storeDraft();}
async function closeForm(){captureDraft();try{await drafts.flush(draftKey(formState.id));}catch{document.querySelector('#form-error').textContent=t('draft.notSavedClose');return;}dialog.close();formState=null;}
async function submitProject(event){
  event.preventDefault();const state=formState;if(!state||state.busy||state.conflict)return;
  const form=event.target;
  if(!state.pending){
    if(!form.reportValidity())return;
    captureDocumentFields(state,valuesFromForm(form));
    if(!state.values.name.trim()){document.querySelector('#project-name').setCustomValidity(t('project.nameRequired'));form.reportValidity();return;}
    const body=state.id?{name:state.values.name,description:state.values.description}:{name:state.values.name,key:state.values.key,description:state.values.description,default_ticket_type:state.values.default_ticket_type};
    if(state.id&&state.project.background.kind==='solid'&&state.values.color!==state.project.background.color)body.background={kind:'solid',asset_id:null,color:state.values.color,shade_percent:0,photographer:null,source_url:null};
    if(state.id&&state.values.repository_url?.trim())body.repository={...(state.project.repository??{}),canonical_url:state.values.repository_url.trim(),integration_branch:state.values.repository_branch?.trim()||'main'};
    state.pending=api.operation(state.id?'PATCH':'POST',state.id?'/projects/'+state.id:'/projects',body,state.etag);storeDraft();
  }
  await sendPending(state);
}
async function sendPending(state){
  if(state.busy)return;storeDraft();state.busy=true;let accepted=false;
  formContent.querySelectorAll('button,input,textarea').forEach(element=>{element.disabled=true;});
  const errorNode=document.querySelector('#form-error');errorNode.textContent=t('status.saving');
  try {
    // The exact body/key must be durable before any server-side effect starts.
    await drafts.flush(draftKey(state.id));
    const result=await api.send(state.pending);
    accepted=true;
    const created=state.pending.method==='POST';
    const pendingBody=JSON.parse(state.pending.body);
    const archiveAction=state.id&&Object.keys(pendingBody).length===1&&Object.hasOwn(pendingBody,'archived');
    if(archiveAction){state.etag=result.data.etag;state.pending=null;state.uncertain=false;storeDraft();await drafts.flush(draftKey(state.id));}
    else {
      await drafts.set(draftKey(state.id),null);
    }
    dialog.close();formState=null;
    announce(created?t('project.created'):archiveAction?(result.data.archived?t('project.archivedNotice'):t('project.restoredNotice')):t('project.savedNotice'));
    await load();
    if(created) main.querySelector(`[data-project="${CSS.escape(result.data.id)}"]`)?.focus();
  }catch(error){
    state.errorContext=error.code?{code:error.code,details:error.details}:null;state.errorKey=error.code?null:accepted?'draft.savedCleanupFailed':'draft.notSent';state.error=state.errorContext?message(state.errorContext):t(state.errorKey);
    if(error.code==='DELIVERY_UNKNOWN')state.uncertain=true;
    if(error.code&&error.code!=='DELIVERY_UNKNOWN'&&error.status!==401&&!state.uncertain)state.pending=null;
    if(error.status===412&&state.id){try{state.conflict=(await api.read('/projects/'+state.id)).data;}catch{}}
    state.busy=false;storeDraft();
    if(authorityExpired(error)){lock();return;}
    if(formState!==state)return;renderForm();document.querySelector('#form-error').focus();
  }
}
async function archiveProject(){
  const state=formState;if(!state||state.pending||state.busy)return;
  captureDraft();state.pending=api.operation('PATCH','/projects/'+state.id,{archived:!state.project.archived},state.etag);storeDraft();await sendPending(state);
}
document.addEventListener('click',async event=>{
  const link=event.target.closest('a[href]');
  if(link&&!link.target&&!link.download&&(/^\/$/.test(link.pathname)||/^\/projects\/[a-f0-9-]{36}(?:\/tickets\/[a-f0-9-]{36})?$/.test(link.pathname))&&link.origin===location.origin&&!event.ctrlKey&&!event.metaKey&&!event.shiftKey&&event.button===0){event.preventDefault();try{await drafts.flush();}catch{announce(t('draft.stay'));return;}history.replaceState({...history.state,acbScroll:{x:scrollX,y:scrollY}},'',location.pathname+location.search+location.hash);history.pushState(null,'',link.pathname+link.search+link.hash);await load(true);return;}
  const button=event.target.closest('button[data-action]');if(!button)return;
  if(button.dataset.action==='create')await openForm();
  if(button.dataset.action==='edit')await openForm(button.dataset.id);
  if(button.dataset.action==='background'&&current)await backgrounds.open(current.id);
  if(button.dataset.action==='close-form'&&!formState?.busy)await closeForm();
  if(button.dataset.action==='reload')await load(true);
  if(button.dataset.action==='archive-list'){archived=!archived;history.pushState(null,'','/');home();}
  if(button.dataset.action==='archive-project')await archiveProject();
  if(button.dataset.action==='review-latest'){formState.etag=formState.conflict.etag;formState.project=formState.conflict;formState.conflict=null;formState.pending=null;formState.uncertain=false;formState.error='';storeDraft();renderForm();}
});
formContent.addEventListener('submit',event=>{if(event.target.id==='project-form')void submitProject(event);});
formContent.addEventListener('input',event=>{event.target.setCustomValidity?.('');captureDraft();});
formContent.addEventListener('change',()=>captureDraft());
dialog.addEventListener('cancel',event=>{if(!formState)return;event.preventDefault();if(!formState.busy)void closeForm();});
document.querySelector('#logout').addEventListener('click',async()=>{
  try {await drafts.flush();await api.logout();try{await window.__acbClearDrafts?.();drafts.clearMemory();}catch{announce(t('draft.signoutCleanup'));}lock();}
  catch(error){announce(message(error));}
});
window.addEventListener('popstate',()=>void load(true));
window.addEventListener('online',()=>{setConnection('connection.restored');});
window.addEventListener('offline',()=>{activity.offline();setConnection('connection.offline');});
async function start(){
  if(window.__acbReadDrafts){
    try {const saved=await window.__acbReadDrafts();drafts.hydrate(saved.drafts);}
    catch(error){failure({code:'SERVICE_UNAVAILABLE'});return;}
  }
  await load();
}
const polling=startPolling({enabled:()=>!!current&&!dialog.open&&!backgrounds.interacting()&&!main.inert&&!boards.interacting()&&navigator.onLine!==false&&document.visibilityState==='visible',refresh:()=>activity.refresh(),onError:error=>{activity.offline();if(error.status===401)lock();}});
const localePolling=startPolling({enabled:()=>!loading&&!localeController.busy()&&!formState?.busy&&navigator.onLine!==false&&document.visibilityState==='visible',refresh:()=>localeController.load(),onError:error=>{if(authorityExpired(error))lock();}});
const homePolling=startPolling({enabled:()=>!workspace&&!current&&!loading&&!dialog.open&&!backgrounds.interacting()&&!main.inert&&navigator.onLine!==false&&document.visibilityState==='visible',refresh:refreshHomeCovers,onError:error=>{if(authorityExpired(error))lock();else setConnection('connection.offline');}});
window.addEventListener('pagehide',()=>{localePolling();homePolling();});

document.addEventListener('click',event=>{if(event.target.closest('[data-sync-now]'))void polling.refresh();});
document.addEventListener('change',event=>{if(event.target.matches('[data-sync-fast]'))polling.setFast(event.target.checked);});
const disposeBeforeLocale=onBeforeLocaleChange(()=>{localeView=captureInterfaceState();}),disposeAfterLocale=onLocaleChange(()=>restoreInterfaceState(localeView));
const disposeValidation=installValidationFeedback(),disposeDialogFocus=installDialogFocus();window.addEventListener('pagehide',()=>{disposeValidation();disposeDialogFocus();disposeBeforeLocale();disposeAfterLocale();},{once:true});
void prepareNativeClient().then(start).catch(()=>failure({code:'SERVICE_UNAVAILABLE'}));
