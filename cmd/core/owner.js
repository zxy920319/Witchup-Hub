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
run(load);
