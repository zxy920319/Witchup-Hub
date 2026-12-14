import { execFileSync } from 'node:child_process';
import { DatabaseSync } from 'node:sqlite';
import { createHash } from 'node:crypto';

const headings = ['用户想解决什么', '这次改变了什么', '关键取舍', '关联工作（可空，可多行）', '验证与交付', '后续想法'];
const london = new Intl.DateTimeFormat('sv-SE', { timeZone: 'Europe/London' });
const code = value => String(value).split(/\r\n?|\n/).map(line => '    ' + line).join('\n');

export function parseBody(body) {
  const fields = new Map();
  let section = '原文补充', fence;
  for (const line of (body ?? '').split(/\r\n?|\n/)) {
    const marker = line.match(/^ {0,3}(`{3,}|~{3,})/);
    if (fence) {
      if (line.trim().startsWith(fence) && /^(`+|~+)$/.test(line.trim())) fence = null;
    } else if (marker) fence = marker[1];
    else if (/^##\s/.test(line) && headings.includes(line.slice(3).trim())) {
      section = line.slice(3).trim();
      continue;
    }
    const lines = fields.get(section) ?? [];
    lines.push(line);
    fields.set(section, lines);
  }
  return Object.fromEntries([...fields].map(([key, lines]) =>
    [key, lines.join('\n').replace(/^<!-- .* -->$/gm, '').trim()]));
}

export function preview(db, links, read = endpoint =>
  JSON.parse(execFileSync('gh', ['api', '--hostname', 'github.com', endpoint], {encoding:'utf8'}))) {
  const inputs = links.map(link => {
    const match = /^https:\/\/github\.com\/([\w.-]+\/[\w.-]+)\/pull\/([1-9]\d*)\/?$/.exec(link);
    if (!match || match[1].split('/').some(part => /^\.+$/.test(part))) throw Error('Invalid GitHub PR URL');
    return {repo: match[1], number: Number(match[2])};
  });
  const repo = inputs[0]?.repo;
  if (inputs.some(input => input.repo !== repo)) throw Error('Use one repository');
  const id = repo && read('repos/' + repo).id;
  if (repo && (!Number.isSafeInteger(id) || id <= 0)) throw Error('Unknown repository');
  db.exec('CREATE TABLE IF NOT EXISTS preview (number INTEGER PRIMARY KEY, repo INTEGER, merged TEXT, sha TEXT, record TEXT)');
  const previous = db.prepare('SELECT repo FROM preview LIMIT 1').get();
  if (previous && repo && previous.repo !== id) throw Error('Repository mismatch');
  for (const number of new Set(inputs.map(input => input.number))) {
    const pr = read('repos/' + repo + '/pulls/' + number);
    if (pr.base?.repo?.id !== id || pr.number !== number || pr.merged !== true ||
        !Number.isFinite(Date.parse(pr.merged_at)) || !/^[0-9a-f]{40}$/.test(pr.merge_commit_sha) ||
        pr.html_url !== 'https://github.com/' + pr.base.repo.full_name + '/pull/' + number ||
        !/^[\w.-]+\/[\w.-]+$/.test(pr.base.repo.full_name)) throw Error('Unverified PR #' + number);
    const record = JSON.stringify({url:pr.html_url, title:pr.title, head:pr.head.ref, base:pr.base.ref, body:pr.body});
    const result = db.prepare(`INSERT INTO preview SELECT ?,?,?,?,?
      WHERE NOT EXISTS (SELECT 1 FROM preview WHERE repo <> ?)
      ON CONFLICT(number) DO UPDATE SET record=excluded.record
      WHERE sha=excluded.sha AND merged=excluded.merged AND repo=excluded.repo`)
      .run(number,id,pr.merged_at,pr.merge_commit_sha,record,id);
    if (!result.changes) throw Error('Conflicting merge evidence');
  }
  const lines = ['# Change Log'];
  let day;
  for (const row of db.prepare('SELECT * FROM preview ORDER BY merged DESC, number DESC').all()) {
    const date = london.format(new Date(row.merged));
    if (day !== date) lines.push('## ' + (day = date));
    const pr = JSON.parse(row.record);
    lines.push('### [PR #' + row.number + '](' + pr.url + ')', code(pr.title),
      code(pr.head + ' → ' + pr.base), '合并于 ' + row.merged + ' · ' + row.sha,
      '发布与部署未核实。以下为 PR 作者记录，未独立核验。');
    const fields = parseBody(pr.body);
    for (const key of headings) lines.push('#### ' + key, code(fields[key] || '未记录'));
    if (fields.原文补充) lines.push('#### 原文补充', code(fields.原文补充));
  }
  return lines.join('\n\n') + '\n';
}

if (import.meta.main) {
  const [file, ...links] = process.argv.slice(2);
  if (!file?.endsWith('.sqlite')) throw Error('Usage: node cmd/change-preview/main.mjs PROJECT.sqlite [PR_URL ...]');
  const db = new DatabaseSync(file);
  try {
    const output = preview(db, links);
    process.stderr.write('SHA256 ' + createHash('sha256').update(output).digest('hex') + '\n');
    process.stdout.write(output);
  } finally { db.close(); }
}
