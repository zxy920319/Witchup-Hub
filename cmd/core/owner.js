const login = document.querySelector('#login');
const password = document.querySelector('#password');
const account = document.querySelector('#account');
const sessions = document.querySelector('#sessions');
const message = document.querySelector('#message');

let locale = navigator.language;
try { locale = localStorage.getItem('witchup-language') || locale; } catch {}
const zh = locale.startsWith('zh');
const t = (en, cn) => zh ? cn : en;
if (zh) {
  document.documentElement.lang = 'zh-CN';
  document.title = 'Witchup · 所有者';
  if (login) login.querySelector('h1').textContent = '所有者登录';
  if (login) login.querySelector('span').textContent = '所有者口令';
  if (login) login.querySelector('button').textContent = '登录';
  account.querySelector('h1').textContent = '浏览器会话';
  account.querySelector('p').textContent = '撤销某个浏览器的访问权限，不会影响其他浏览器。';
  document.querySelector('#refresh').textContent = '刷新会话';
  message.textContent = '正在检查会话…';
}

if (!login) account.querySelector('p').textContent = t('Tailscale verifies your account. Ending a session clears it. Reopening the app signs you in automatically.','当前由 Tailscale 验证身份。结束会话后，重新打开应用会自动登录。');

const drafts = window.witchupDrafts;
async function expired() {
  drafts.clear();
  signedOut();
  try { await caches.delete('witchup-shell-v1'); } catch {}
}
function signedOut() {
  resetTrace();
  dismiss();
  devices.replaceChildren();
  sessions.replaceChildren();
  account.hidden = true;
  account.parentElement.prepend(document.querySelector('#hub-wordmark'));
  account.querySelector('.hub-rail')?.remove();
  account.querySelector('.account-content > a[href="/app/#install"]')?.remove();
  account.classList.remove('hub-shell');
  if (login) login.hidden = false;
  if (password) password.value = '';
}

async function request(action, body, csrf) {
  const headers = {};
  if (body) headers['Content-Type'] = 'application/json';
  if (csrf) headers['X-CSRF-Token'] = csrf;
  return fetch('/owner/' + action, {
    method: body ? 'POST' : 'GET', headers, body: JSON.stringify(body),
    cache: 'no-store', redirect: 'error', credentials: 'same-origin'
  });
}

async function load() {
  const response = await request('sessions');
  if (response.status === 401) return expired();
  if (!response.ok) throw Error();
  const data = await response.json();
  drafts.track(data.current, signedOut);
  sessions.replaceChildren();
  for (const session of data.sessions) {
    const current = session.id === data.current;
    const row = document.createElement('article');
    const info = document.createElement('div');
    info.textContent = current ? t('This browser','当前浏览器') : t('Browser · ','浏览器 · ') + session.id.slice(0, 8);
    const time = document.createElement('small');
    time.textContent = t('Signed in ','登录时间 ') + new Date(session.created).toLocaleString();
    const button = document.createElement('button');
    button.textContent = current ? t('Sign out','退出登录') : t('Revoke','撤销');
    button.onclick = () => run(async () => {
      if (current && await drafts.hasDraft(session.id) &&
          !confirm(t('Signing out deletes unsaved drafts and pending retries in this session. Sign out?', '退出将清除此会话的未提交草稿和待重试内容。确定退出？'))) return;
      const result = await request('revoke', {id: session.id}, data.csrf);
      if (result.status === 401) return expired();
      if (!result.ok && result.status !== 404) throw Error();
      drafts.clear(session.id);
      if (current) {
        try { await caches.delete('witchup-shell-v1'); } catch {}
      }
      if (current && !login) {
        signedOut();
        message.textContent = t('Session ended. Reload to sign in via Tailscale.', '会话已结束，刷新即可通过 Tailscale 登录。');
        return;
      }
      await load();
    });
    info.append(time);
    row.append(info, button);
    sessions.append(row);
  }
  const settings = await request('devices');
  if (settings.status === 401) return expired();
  if (!settings.ok) throw Error();
  renderDevices(await settings.json(),data.csrf);
  if (login) login.hidden = true;
  account.hidden = false;
  devices.querySelector('[data-consent]')?.scrollIntoView();
  if (data.calendar && !account.querySelector('a[href="/app/#calendar"]')) {
    const link = document.createElement('a');
    link.href = '/app/#calendar';
    link.textContent = t('Open calendar', '日历');
    const board = document.createElement('a');
    board.href = '/app/#board';
    board.textContent = t('Open board', '看板');
    const install = document.createElement('a');
    install.href = '/app/#install';
    install.textContent = t('Install Witchup', '安装 Witchup');
    const links = document.createElement('nav');
    const home = document.createElement('a');
    home.href = '/app/#home';
    home.textContent = t('Home','首页');
    const brand = document.querySelector('#hub-wordmark');
    const current = document.createElement('a');
    current.className = 'hub-account';
    current.href = '/owner/';
    current.setAttribute('aria-current','page');
    current.textContent = t('Account','账户');
    links.className = 'hub-rail';
    const icons = document.querySelector('#rail-icons').content.children;
    [home, board, link, current].forEach((a, i) => a.prepend(icons[i].cloneNode(true)));
    links.append(brand, home, board, link);
    account.classList.add('hub-shell');
    if (!matchMedia('(display-mode: standalone)').matches && !navigator.standalone) account.querySelector('.account-content').append(install);
    links.append(current);
    account.prepend(links);
  }
}

let busy = false;
async function run(action) {
  if (busy) return;
  busy = true;
  message.textContent = '';
  document.querySelectorAll('button').forEach(button => button.disabled = true);
  try { await action(); }
  catch {
    signedOut();
    message.textContent = t('Could not confirm the session. Reload to try again.','无法确认会话，请刷新重试。');
  } finally {
    busy = false;
    document.querySelectorAll('button').forEach(button => button.disabled = false);
  }
}

if (login) login.onsubmit = event => {
  event.preventDefault();
  run(async () => {
    const response = request('login', {password: password.value});
    if (password) password.value = '';
    const result = await response;
    if (result.status === 429) message.textContent = t('Try again in one minute.','请在一分钟后重试。');
    else if (result.status === 401) message.textContent = t('Sign-in failed.','登录失败。');
    else if (!result.ok) throw Error();
    else await load();
  });
};
document.querySelector('#refresh').onclick = () => run(load);
const devices = document.querySelector('#devices');
const modal = document.querySelector('#settings-modal');
const form = document.querySelector('#settings-form');
const submit = document.querySelector('#confirm');
const cancel = document.querySelector('#cancel');
const problem = document.querySelector('#settings-error');
const title = document.querySelector('#dialog-title');
const detail = document.querySelector('#detail');
if (zh) document.querySelectorAll('[data-zh]').forEach(node => node.textContent = node.dataset.zh);

function element(tag, text, cls) {
  const node = document.createElement(tag);
  if (text) node.textContent = text;
  if (cls) node.className = cls;
  return node;
}
const scopeLabels = {
  read: t('Read project','读取项目'),
  claim: t('Claim tickets','领取任务'),
  'execution:start': t('Start work','启动任务'),
  'execution:report': t('Report progress','汇报进度'),
  'execution:complete': t('Complete work','完成任务'),
  'plan:write': t('Edit plans','编辑计划'),
  'instruction:publish': t('Publish instructions','发布指令'),
  'spec:publish': t('Publish specifications','发布规格'),
  'vault:manage': t('Manage project Vault requests','管理项目 Vault 请求'),
  'calendar:read': t('Read project calendar','读取项目日历'),
  'calendar:write': t('Edit project calendar','编辑项目日历'),
  'project:manage': t('Edit and archive this project','编辑与归档本项目'),
  'review:write': t('Write reviews','提交评审'),
  'project:create': t('Create projects across workspace','在工作区创建项目')
};
function selectAll(boxes, text) {
  const options = boxes.filter(box => !box.disabled);
  const row = element('label', '', 'choice bulk');
  const all = element('input');
  all.type = 'checkbox';
  all.disabled = !options.length;
  const sync = () => {
    const count = options.filter(box => box.checked).length;
    all.checked = count > 0 && count === options.length;
    all.indeterminate = count > 0 && !all.checked;
  };
  all.onchange = () => {
    for (const box of options) box.checked = all.checked;
    sync();
  };
  for (const box of options) box.addEventListener('change', sync);
  row.append(all, element('span', text));
  sync();
  return row;
}
const allPermissions = t('Select all permissions', '全选权限');
let saving = false;
function dismiss() {
  modal.close();
  form.reset();
}
cancel.onclick = dismiss;
modal.oncancel = event => {
  event.preventDefault();
  if (!saving) dismiss();
};
window.addEventListener('pagehide', dismiss);
window.addEventListener('pageshow', event => { if (event.persisted) run(load); });
function openSettings(action, heading, description, button, csrf, target) {
  if (busy || saving) return;
  title.textContent = heading;
  detail.textContent = description;
  problem.textContent = '';
  cancel.textContent = t('Cancel','取消');
  submit.textContent = button;
  submit.hidden = false;
  submit.classList.toggle('danger', action.endsWith('revoke'));
  form.onsubmit = async event => {
    event.preventDefault();
    if (saving || submit.hidden) return;
    problem.textContent = '';
    const body = {id:target.id};
    saving = submit.disabled = cancel.disabled = true;
    try {
      const result = await request(action,body,csrf);
      if (result.status === 401) return expired();
      if (!result.ok) throw Error();
      await load();
      dismiss();
    } catch {
      submit.hidden = true;
      problem.textContent = t('Could not confirm the change. Refresh and check access before retrying.','无法确认更改。请刷新并检查授权后再试。');
    } finally {
      saving = submit.disabled = cancel.disabled = false;
    }
  };
  modal.showModal();
}

function renderDevices(data,csrf) {
  const projects = new Map(data.projects.map(p => [p.id,p.key + ' · ' + p.name]));
  bindTrace(projects,csrf);
  devices.replaceChildren();
  if (!data.devices.length) devices.append(element('small',t('No active devices.','暂无有效设备。')));
  const shown=new Set();
  for (const d of data.devices) {
    if(shown.has(d.id)) continue;
    shown.add(d.id);
    const threads=data.devices.filter(x=>x.id===d.id);
    const card = element('article','','device');
    const head = element('header');
    const name = d.label + ' · ' + d.id.slice(0,8);
    const project = projects.get(d.project_id) || d.project_id;
    head.append(element('strong',name));
    const revoke = (action, label, description, target) => {
      const btn = element('button',label,'danger');
      btn.onclick = () => openSettings(action,label,description,t('Confirm revocation','确认撤销'),csrf,target);
      return btn;
    };
    head.append(revoke('devices/revoke',t('Revoke device','撤销设备'),
      name + t(' · All grants for this device will stop working.',' · 此设备的所有授权都将失效。'),d));
    const details = element('details');
    details.append(element('summary',d.provider+' / '+d.profile+' · '+project),
      element('small',d.local_path+' · '+d.branch),element('small',t('Session · ','会话 · ')+d.native_id),
      element('small',t('Project · ','项目 · ')+d.project_id));
    for(const thread of threads.slice(1)) details.append(element('small',t('Session · ','会话 · ')+thread.native_id));
    card.append(head,details);
    const grants=data.grants.filter(g=>threads.some(x=>x.session_id===g.session_id));
    const unified=grants.some(g=>g.unified_device);
    if(unified) card.append(element('small',t('Unified device · reuse approved access across chats.','统一设备 · 已批准的权限可跨对话复用。')));
    for (const g of grants) {
      const row = element('div','','grant');
      const gid=threads.find(x=>x.session_id===g.session_id).project_id;
      const info = element('div',[projects.get(gid)||gid,...g.scopes.map(s=>scopeLabels[s]||s),...(g.memory_read?['Memory · read']:[])].join(' · '));
      const expiry=new Date(g.expires_at);
      const audience=g.codex_device?t('All Codex chats','全部 Codex 对话'):t('Session','会话')+' '+threads.find(x=>x.session_id===g.session_id).native_id;
      info.append(element('small',audience+' · '+g.id.slice(0,8)+(expiry.getUTCFullYear()===9999?t(' · Until revoked',' · 直到撤销'):t(' · Expires ',' · 到期时间 ')+expiry.toLocaleString())));
      row.append(info,revoke('grants/revoke',t('Revoke grant','撤销授权'),name+' / '+g.id.slice(0,8),g));
      card.append(row);
    }
    devices.append(card);
  }
  const challenge=/^#connect=([a-f0-9]{64})$/.exec(location.hash)?.[1];
  if(challenge&&data.can_issue) showConsent(challenge,projects,csrf);
  if(challenge&&!data.can_issue) devices.prepend(element('p',t('Device authorization unavailable.','设备授权暂不可用。')));
}
function showConsent(challenge,projects,csrf){
  const panel=element('article','','device');
  panel.dataset.consent='true';
  panel.append(element('h2',t('Connect Codex on this device','在此设备连接 Codex')),
    element('p',t('Only continue if you started this locally and the fingerprint matches. All Codex chats on this device share the selected permissions.','请确认由你在本机发起，且指纹一致。此设备上所有 Codex 对话共享所选权限。')),
    element('strong',challenge.slice(0,12)));
  const label=element('input');label.placeholder=t('Device name','设备名称');label.maxLength=80;
  panel.append(label,element('h3',t('Projects','项目')));
  const choice=(name,checked=false)=>{
    const row=element('label','','choice'),box=element('input');
    box.type='checkbox';box.checked=checked;row.append(box,element('span',name));panel.append(row);return box;
  };
  const projectHeading = panel.lastElementChild;
  const targets=Array.from(projects,([id,name])=>[id,choice(name)]);
  projectHeading.after(selectAll(targets.map(([,box]) => box), t('Select all projects','全选项目')));
  panel.append(element('h3',t('Permissions for every selected project','为每个选中项目授予以下权限')));
  const permissionHeading = panel.lastElementChild;
  const scopes=Object.entries(scopeLabels).filter(([id])=>id!=='project:create').map(([id,name])=>{
    const box=choice(name,id==='read');
    box.disabled=id==='read';return [id,box];
  });
  const memory=choice(t('Memory · read','Memory · 读取'));
  permissionHeading.after(selectAll([...scopes.map(([,box]) => box), memory], allPermissions));
  panel.append(element('h3',t('Workspace permissions','工作区权限')));
  const create=choice(scopeLabels['project:create']);
  panel.append(element('small',t('Each selected grant can create projects. Access to new projects is separate.','每份选中的授权都能创建项目。访问新项目需另有权限。')));
  const duration=element('select');
  duration.add(new Option(t('Until revoked','直到撤销'),'0'));
  duration.add(new Option(t('15 minutes','15 分钟'),'15'));
  const approve=element('button',t('Allow selected access','允许所选权限'));
  const cancel=element('button',t('Cancel','取消'));
  const feedback=element('p');
  const selected=items=>items.filter(([,box])=>box.checked).map(([id])=>id);
  cancel.onclick=()=>{history.replaceState(null,'',location.pathname);panel.remove()};
  approve.onclick=()=>run(async()=>{
    const Projects=selected(targets);
    if(!Projects.length||!label.value.trim()){feedback.textContent=t('Name this device and select projects.','请填写设备名称并选择项目。');return}
    approve.disabled=true;
    const result=await request('consent',{Challenge:challenge,Label:label.value.trim(),Projects,Scopes:selected(scopes),CreateProjects:create.checked,MemoryRead:memory.checked,
      Expires:duration.value==='0'?undefined:new Date(Date.now()+900000).toISOString()},csrf);
    if(!result.ok){feedback.textContent=t('Approval failed or already recorded.','授权失败或已处理。');return}
    history.replaceState(null,'',location.pathname);
    panel.replaceChildren(element('p',t('Approved. Return to the initiating app to verify connection.','已批准，请返回发起应用核对连接。')));
  });
  panel.append(duration,approve,cancel,feedback);devices.prepend(panel);
}
run(load);

let traceVersion = 0;
function resetTrace() {
  traceVersion++;
  for (const id of ['trace-project','trace-ticket','trace-rows']) document.getElementById(id).replaceChildren();
}
function bindTrace(projects,csrf) {
  resetTrace();
  const project = document.getElementById('trace-project');
  const ticket = document.getElementById('trace-ticket');
  const rows = document.getElementById('trace-rows');
  project.replaceChildren(...Array.from(projects,([id,label]) => new Option(label,id)));
  const refresh = document.getElementById('trace-refresh');
  const [pid,tid]=location.hash.slice(1).split('/');
  let linked=tid && projects.has(pid) ? tid : '';
  if(linked) project.value=pid;
  async function show(list) {
    const version = ++traceVersion;
    if (list) ticket.replaceChildren();
    rows.textContent = t('Loading evidence…','正在读取证据…');
    if (!project.value) { rows.textContent = t('No project available','暂无项目'); return; }
    const read = async body => {
      const result = await request('evidence',body,csrf);
      if (result.status===401 && version===traceVersion) expired();
      if (!result.ok) throw Error();
      return result.json();
    };
    try {
      if (list) {
        const items = await read({Project:project.value});
        if (version!==traceVersion) return;
        ticket.replaceChildren(...items.map(item => new Option(item.Label,item.ID)));
      }
      if(linked) {
        ticket.value=linked; linked='';
        rows.closest('section').scrollIntoView();
        if(!ticket.value){rows.textContent=t('Ticket unavailable','任务不可用');return}
      }
      if (!ticket.value) { rows.textContent=t('No tickets yet','暂无任务'); return; }
      const data = await read({Project:project.value,Ticket:ticket.value});
      if (version===traceVersion) renderTrace(rows,data);
    } catch {
      if (version===traceVersion) rows.textContent=t('Evidence unavailable. Refresh to retry.','证据暂不可用，请刷新重试。');
    }
  }
  if(linked) void show(true);
  project.onchange=()=>show(true);
  ticket.onchange=()=>show(false);
  refresh.onclick=()=>show(!ticket.value);
}

function renderTrace(rows,data) {
  const missing=t('Missing','缺少记录');
  rows.replaceChildren(element('small',t('Ticket ','任务 ')+data.Ticket));
  const observations=data.Observations||[];
  const current=new Set(data.CurrentObservationIDs||[]);
  for (const delivery of data.Deliveries||[]) {
    const panel=element('section',null,'trace-panel');
    const git=delivery.Git;
    panel.append(element('strong',delivery.Current?t('Current merge','当前合并'):t('Historical merge','历史合并')),
      element('code',delivery.Completion),element('code',git.Target+' · '+git.Result),
      element('code',git.Snapshot||missing),element('code',delivery.Execution||t('Group decision','分组决议')));
    for (const pr of git.Merges||[]) panel.append(element('small','#'+pr.pr+' · '+pr.result+' · '+(pr.contribution||'')));
    rows.append(panel);
  }
  for (const [key,label] of [['checks','CI'],['deployment',t('Deployment','部署')]]) {
    const matches=observations.filter(e=>current.has(e.ID)&&e.Observation.Dimension===key);
    rows.append(element('small',t('Current ','当前 ')+label+' · '+(matches.map(e=>e.Observation.Outcome).join(', ')||t('Not collected','未采集'))));
  }
  rows.append(element('strong',t('Observation ledger (all executions)','观察记录（含历史执行）')));
  const steps=[...(data.Steps||[])];
  for (const entry of observations) {
    const s=entry.Observation.Subject;
    if (!steps.some(x=>x.Snapshot===s.SnapshotID && x.Execution===s.ExecutionID))
      steps.push({Snapshot:s.SnapshotID,Execution:s.ExecutionID,Digest:s.SnapshotSHA256});
  }
  if (!steps.length) steps.push({});
  for (const step of steps) {
    const panel=element('section',null,'trace-panel');
    panel.append(element('strong',t('Snapshot','快照')),element('code',step.Snapshot||missing));
    if (step.Digest) panel.append(element('small','SHA256 · '+step.Digest));
    panel.append(element('strong',t('Execution','执行记录')),element('code',step.Execution||missing));
    const entries=observations.filter(({Observation:{Subject:s}})=>s.SnapshotID===step.Snapshot && s.ExecutionID===step.Execution);
    const commits=new Set(entries.map(e=>e.Observation.Subject.Commit));
    if (!commits.size) commits.add('');
    for (const sha of commits) {
      const group=entries.filter(e=>e.Observation.Subject.Commit===sha);
      if (sha) panel.append(element('code',group[0].Observation.Subject.Ref+' · '+sha,'trace-sha'));
      for (const [dimension,name] of [['integration',t('Pull request','合并请求')],['checks','CI'],['acceptance',t('Acceptance','验收')],['deployment',t('Deployment','部署')],['runtime',t('Runtime','运行')]]) {
        const line=element('div',null,'trace-line');
        line.append(element('b',name));
        const values=element('div');
        const records=group.filter(e=>e.Observation.Dimension===dimension).reverse();
        if (!records.length) values.append(element('span',missing,'trace-missing'));
        for (const entry of records) {
          const o=entry.Observation;
          const detail=element('details');
          const labels={unknown:t('Unknown','未知'),pass:t('Passed','通过'),fail:t('Failed','失败')};
          detail.append(element('summary',(current.has(entry.ID)?t('Current','当前'):t('Historical or unmatched','历史或未匹配'))+' · '+(labels[o.Outcome]||labels.unknown)+' · '+entry.Source,'trace-'+o.Outcome));
          detail.append(element('small',entry.ActorID+' · '+new Date(o.ObservedAt).toLocaleString()),
            element('code',entry.ID+' · '+o.Digest));
          if (o.PolicyRevision) detail.append(element('small',t('Policy revision ','规则版本 ')+o.PolicyRevision));
          if (entry.Source==='provider_verified' && /^https:\/\/github\.com\/[\w.-]+\/[\w.-]+\/(pull|commit)\//.test(entry.ExternalID)) {
            const link=element('a',entry.ExternalID.split('#')[0]);
            link.href=link.textContent;
            link.target='_blank';
            link.rel='noopener noreferrer';
            detail.append(link);
          }
          values.append(detail);
        }
        line.append(values);
        panel.append(line);
      }
    }
    rows.append(panel);
  }
  for(const old of data.Legacy||[]) rows.append(element('div',t('Legacy · Unverified','历史记录 · 未验证')+' · '+old.Collection+' #'+old.Ordinal+' · '+old.Digest,'trace-old'));
}
