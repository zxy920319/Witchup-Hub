import test from 'node:test';
import assert from 'node:assert/strict';
import {randomUUID} from 'node:crypto';
import {participantFixture,definition} from './participant-fixture.ts';
import {acceptedResult} from '../src/local/accepted.ts';

test('Owner may close without technical evidence. Delegation is exact, revocable and single use',async t=>{
 const f=await participantFixture(t);
 const card=await f.card(),path='/tickets/'+card.id+'/owner-decision';
 const read=async()=>{const r=await f.ownerRead(path);assert.equal(r.statusCode,200,r.body);return r.json().data;};
 const preview=await read();
 const input={signature:preview.signature,reason:'Accept remaining risk',delegate_session_id:f.sessions[0].id};
 assert.equal((await f.post(0,path,input,preview.etag)).statusCode,403);
 const grant=async()=>{const r=await f.write('POST',path,input,preview.etag);assert.equal(r.statusCode,200,r.body);return {grant_id:r.json().data.grant_id};};
 const consume=(i:number,body:object)=>f.post(i,path.replace('decision','complete'),body,preview.etag);
 const first=await grant();
 const revoked=await f.write('POST',path.replace('decision','revoke'),first,preview.etag);
 assert.equal(revoked.statusCode,200,revoked.body);
 assert.equal((await consume(0,first)).statusCode,403);
 const second=await grant();
 assert.equal((await consume(1,second)).statusCode,403);
 const results=await Promise.all([consume(0,second),consume(0,second)]);
 assert.equal(results.filter(r=>r.statusCode===200).length,1,results.map(r=>r.body).join());
 const done=await read();
 assert.equal(done.state,'done');assert.equal(done.closure_valid,true);
 assert.equal(done.assessment.passed,0);
 assert.equal(done.history.at(-1).decision.executor_id,f.agent.id);
 assert.equal(done.history.filter((e:any)=>e.action==='owner.completed').length,1);
 assert.equal(acceptedResult(f.store,card.id).result_commit,undefined);
});

test('direct decision uses current evidence, rejects stale input and supports idempotent retry',async t=>{
 const f=await participantFixture(t),card=await f.card(),path='/tickets/'+card.id+'/owner-decision';
 const before=(await f.ownerRead(path)).json().data;
 const input={signature:before.signature,reason:'Explicit business decision',delegate_session_id:null};
 await f.start(0,card.id);
 const current=(await f.ownerRead(path)).json().data;
 assert.equal((await f.write('POST',path,input,current.etag)).statusCode,409);
 const key=randomUUID();
 const send=()=>f.write('POST',path,{...input,signature:current.signature},current.etag,key);
 const result=await send();assert.equal(result.statusCode,200,result.body);
 assert.equal((await send()).json().meta.replayed,true);
 assert.equal((await f.ownerRead(path)).json().data.history.length,1);
 assert.equal(f.store.db.prepare('SELECT state FROM executions WHERE ticket_id=?').get(card.id)?.state,'stopped');
});

import {localFixture} from './local-fixture.ts';
import {contentHash} from '../src/local/canonical.ts';

test('ordinary retry cannot decide for owner, business closure preserves every blocker across export and restore',async t=>{
 const f=await participantFixture(t);
 const root=await f.card('Parent'),path='/tickets/'+root.id;
 for(const title of ['First','Second']){
  const created=await f.write('POST','/projects/'+f.project.id+'/tickets',{parent_ticket_id:root.id,node_id:null,title,type:'general',definition,completion_gate:'work_completed',priority:'P2'});
  assert.equal(created.statusCode,201,created.body);
 }
 const review=async()=> (await f.ownerRead(path+'/owner-decision')).json().data;
 const preview=await review();
 assert.equal(preview.evidence.blockers.length,2);
 const retry=await f.post(0,path+'/retry-acceptance',{},preview.etag);
 assert.equal(retry.statusCode,200,retry.body);
 const after=await review();
 assert.notEqual(after.state,'done');
 const decision=await f.write('POST',path+'/owner-decision',{signature:after.signature,reason:'Accept remaining children',delegate_session_id:null},after.etag);
 assert.equal(decision.statusCode,200,decision.body);
 const done=await review();
 assert.equal(done.assessment.disposition,'owner_completed');
 assert.equal(done.history.at(-1).decision.blockers.length,2);
 const exported=await f.ownerRead('/workspace/export');
 assert.equal(exported.statusCode,200,exported.body.slice(0,300));
 const bundle=exported.json().data,target=await localFixture(t);
 const applied=await target.write('POST','/workspace/import/apply',{preview_hash:contentHash(bundle),import_bundle:bundle});
 assert.equal(applied.statusCode,200,applied.body.slice(0,300));
 const restored=(await target.read(path+'/owner-decision')).json().data;
 assert.equal(restored.state,'done');
 assert.deepEqual(restored.history,done.history);
});

test('changing target preserves historical authorization but requires a fresh decision',async t=>{
 const f=await participantFixture(t);
 const repo=async(integration_branch:string)=>{
  const path='/projects/'+f.project.id;
  const p=(await f.ownerRead(path)).json().data;
  const updated=await f.write('PATCH',path,{repository:{canonical_url:'https://example.invalid/repo.git',integration_branch}},p.etag);
  assert.equal(updated.statusCode,200,updated.body);
 };
 await repo('main');
 const ticket=await f.card(),path='/tickets/'+ticket.id;
 const read=async()=> (await f.ownerRead(path+'/owner-decision')).json().data;
 const before=await read();
 const grant=await f.write('POST',path+'/owner-decision',{signature:before.signature,reason:'For main only',delegate_session_id:f.sessions[0].id},before.etag);
 assert.equal(grant.statusCode,200,grant.body);
 await repo('release');
 const updated=await read();
 assert.equal(updated.history[0].decision.target_branch,'main');
 assert.equal(updated.evidence.target_branch,'release');
 const stale=await f.post(0,path+'/owner-complete',{grant_id:grant.json().data.grant_id},updated.etag);
 assert.equal(stale.statusCode,409,stale.body);
 assert.notEqual((await read()).state,'done');
});

test('same ticket and agent cannot consume an expired grant or use it for another ticket',async t=>{
 t.mock.timers.enable({apis:['Date'],now:Date.now()});
 const f=await participantFixture(t),ticket=await f.card(),other=await f.card('Other');
 const path='/tickets/'+ticket.id;
 const review=(await f.ownerRead(path+'/owner-decision')).json().data;
 const grant=await f.write('POST',path+'/owner-decision',{signature:review.signature,reason:'One ticket',delegate_session_id:f.sessions[0].id},review.etag);
 assert.equal(grant.statusCode,200,grant.body);
 const body={grant_id:grant.json().data.grant_id};
 assert.equal((await f.post(0,'/tickets/'+other.id+'/owner-complete',body,other.etag)).statusCode,403);
 t.mock.timers.tick(3600001);
 const expired=await f.post(0,path+'/owner-complete',body,review.etag);
 assert.equal(expired.statusCode,403,expired.body);
});
