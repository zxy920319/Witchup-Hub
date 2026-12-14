import test from 'node:test';
import assert from 'node:assert/strict';
import { DatabaseSync } from 'node:sqlite';
import { preview, parseBody } from './main.mjs';

const link = 'https://github.com/a/b/pull/1';
const pr = {number:1, html_url:link, merged:true, merged_at:'2026-07-01T23:10:00Z',
  merge_commit_sha:'a'.repeat(40), title:'Example', head:{ref:'work'},
  base:{ref:'main',repo:{id:5,full_name:'a/b'}}, body:'## 后续想法\nNext'};
function fixture(t) {
  const db = new DatabaseSync(':memory:');
  t.after(() => db.close());
  return (links, changes={}, id=5) => preview(db, links, path =>
    path === 'repos/a/b' ? {id} : {...pr,...changes});
}
test('London day, replay and offline readback without tickets', t => {
  const run = fixture(t);
  const output = run([link,link]);
  assert.match(output,/2026-07-02/);
  assert.match(output,/Next/);
  assert.equal(output.match(/### \[PR/g).length,1);
  assert.equal(run([link]),output);
  assert.equal(run([]),output);
});
test('refuse wrong repository, unmerged and conflicting evidence without overwriting', t => {
  const run = fixture(t);
  const first = run([link]);
  assert.throws(() => run([link],{},6),/mismatch/);
  for (const changes of [{merged:false},{number:2},{merge_commit_sha:'b'.repeat(40)},{merged_at:null}])
    assert.throws(() => run([link],changes));
  assert.equal(run([]),first);
});
test('reject non-GitHub links before provider access', () => {
  let calls = 0;
  assert.throws(() => preview(null,['https://example.org/a/b/pull/1'],()=>calls++),/Invalid/);
  assert.equal(calls,0);
});
test('ignore scaffold and preserve fenced headings and unstructured notes', () => {
  const fields = parseBody('Notes\r\n## 后续想法\n<!-- optional -->\n~~~\n## 关键取舍\n~~~');
  assert.equal(fields.原文补充,'Notes');
  assert.equal(fields.后续想法,'~~~\n## 关键取舍\n~~~');
});
