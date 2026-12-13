const login = document.querySelector('#login');
const password = document.querySelector('#password');
const account = document.querySelector('#account');
const sessions = document.querySelector('#sessions');
const message = document.querySelector('#message');

const zh = navigator.language.startsWith('zh');
const t = (en, cn) => zh ? cn : en;
if (zh) {
  document.documentElement.lang = 'zh-CN';
  document.title = 'Witchup · 所有者';
  login.querySelector('h1').textContent = '所有者登录';
  login.querySelector('span').textContent = '所有者口令';
  login.querySelector('button').textContent = '登录';
  account.querySelector('h1').textContent = '浏览器会话';
  account.querySelector('p').textContent = '撤销某个浏览器的访问权限，不会影响其他浏览器。';
  document.querySelector('#refresh').textContent = '刷新会话';
  message.textContent = '正在检查会话…';
}

function signedOut() {
  dismiss();
  devices.replaceChildren();
  sessions.replaceChildren();
  account.hidden = true;
  login.hidden = false;
  password.value = '';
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
  if (response.status === 401) return signedOut();
  if (!response.ok) throw Error();
  const data = await response.json();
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
      const result = await request('revoke', {id: session.id}, data.csrf);
      if (result.status === 401) return signedOut();
      if (!result.ok && result.status !== 404) throw Error();
      await load();
    });
    info.append(time);
    row.append(info, button);
    sessions.append(row);
  }
  const settings = await request('devices');
  if (settings.status === 401) return signedOut();
  if (!settings.ok) throw Error();
  renderDevices(await settings.json(),data.csrf);
  login.hidden = true;
  account.hidden = false;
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

login.onsubmit = event => {
  event.preventDefault();
  run(async () => {
    const response = request('login', {password: password.value});
    password.value = '';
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
const secret = document.querySelector('#issued');
const reveal = document.querySelector('#reveal');
const cancel = document.querySelector('#cancel');
const add = document.querySelector('#add');
const permissions = document.querySelector('#permissions');
const enroll = document.querySelector('#enroll');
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
  'review:write': t('Write reviews','提交评审'),
  'project:create': t('Create projects across workspace','在工作区创建项目')
};
for (const [scope, label] of Object.entries(scopeLabels)) {
  const row = element('label', '', 'choice');
  const box = element('input');
  box.type = 'checkbox';
  box.name = 'scope';
  box.value = scope;
  box.defaultChecked = box.disabled = scope === 'read';
  row.append(box, element('span',label), element('small',scope));
  document.querySelector('#scope-options').append(row);
}

function clearSecret() {
  secret.value = '';
  secret.type = 'password';
  reveal.textContent = t('Show token','显示令牌');
  document.querySelector('#secret').hidden = true;
}
reveal.onclick = () => {
  const show = secret.type === 'password';
  secret.type = show ? 'text' : 'password';
  reveal.textContent = show ? t('Hide token','隐藏令牌') : t('Show token','显示令牌');
  if (show) secret.select();
};
let saving = false;
function dismiss() {
  clearSecret();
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
document.addEventListener('visibilitychange', () => {
  if (document.hidden && secret.value) dismiss();
});

function openSettings(action, heading, description, button, csrf, target) {
  if (busy || saving) return;
  clearSecret();
  form.reset();
  for (const [group, active] of [[enroll,action==='devices'],[permissions,action==='grants']]) {
    group.hidden = group.disabled = !active;
  }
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
    const values = new FormData(form);
    let body;
    if (action === 'devices') {
      body = Object.fromEntries(values);
      body.worktree = values.has('worktree');
    } else if (action === 'grants') {
      body = {project_id:target.project_id, session_id:target.session_id,
        scopes:['read',...values.getAll('scope')],
        expires_at:new Date(Date.now()+Number(values.get('hours'))*3600000).toISOString()};
    } else body = {id:target.id};
    saving = submit.disabled = cancel.disabled = true;
    try {
      const result = await request(action,body,csrf);
      if (result.status === 401) return signedOut();
      if (result.status === 400) {
        problem.textContent = t('Check the session ID and required fields.','请检查会话 ID 和必填项。');
        return;
      }
      if (!result.ok) throw Error();
      const issued = action==='grants' ? await result.json() : null;
      await load();
      if (!issued || !modal.open || document.hidden) return dismiss();
      permissions.disabled = permissions.hidden = submit.hidden = true;
      cancel.textContent = t('Done','完成');
      title.textContent = t('Access granted','授权成功');
      detail.textContent = t('Pass this token to witchup login through protected input. Closing or leaving this tab hides it permanently.','请通过安全输入将令牌交给 witchup login。关闭或切换标签页后无法再次查看。');
      secret.value = issued.token;
      document.querySelector('#secret').hidden = false;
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
  form.elements.project_id.replaceChildren(...Array.from(projects,([id,name])=>new Option(name,id)));
  add.hidden = !projects.size;
  add.onclick = () => openSettings('devices', t('Add a Codex device','添加 Codex 设备'),
    t('Register a separate device for this project. Grant access after registration.','为项目登记独立设备。登记后再授予权限。'),t('Register','登记'),csrf);
  devices.replaceChildren();
  if (!projects.size) devices.append(element('p',t('Create a project before registering devices.','请先创建项目，再登记设备。')));
  else if (!data.devices.length) devices.append(element('small',t('No active devices.','暂无有效设备。')));
  if (!data.can_issue) devices.append(element('small',t('Token issuance is disabled on this server.','此服务器尚未启用令牌签发。')));
  for (const d of data.devices) {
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
      name + t(' · All tokens for this device will stop working.',' · 此设备的所有令牌都将失效。'),d));
    const details = element('details');
    details.append(element('summary',d.provider+' / '+d.profile+' · '+project),
      element('small',d.local_path+' · '+d.branch),element('small',t('Session · ','会话 · ')+d.native_id),
      element('small',t('Project · ','项目 · ')+d.project_id));
    card.append(head,details);
    for (const g of data.grants.filter(g=>g.session_id===d.session_id)) {
      const row = element('div','','grant');
      const info = element('div',g.scopes.map(s=>scopeLabels[s]||s).join(' · '));
      info.append(element('small',g.id.slice(0,8)+t(' · Expires ',' · 到期时间 ')+new Date(g.expires_at).toLocaleString()));
      row.append(info,revoke('grants/revoke',t('Revoke token','撤销令牌'),name+' / '+g.id.slice(0,8),g));
      card.append(row);
    }
    if (data.can_issue && projects.has(d.project_id)) {
      const issue = element('button',t('Grant access','授予权限'));
      issue.onclick = () => openSettings('grants',t('Grant access','授予权限'),name+' · '+project,t('Issue token','签发令牌'),csrf,d);
      card.append(issue);
    }
    devices.append(card);
  }
}
run(load);
