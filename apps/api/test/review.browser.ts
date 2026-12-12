import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import {definition,participantFixture} from './participant-fixture.ts';
import {openStore} from '../src/local/store.ts';
import {registerWeb} from '../src/local/web.ts';

test('Needs You binds explicit owner acceptance to current evidence and preserves board scope',async t=>{
  const directory=await mkdtemp(join(tmpdir(),'wu026-'));
  const store=openStore(join(directory,'board.sqlite'));
  const f=await participantFixture(t,{store},app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210));
  t.after(async()=>{await rm(directory,{recursive:true,force:true});});
  const project='/projects/'+f.project.id;
  const parent=await f.card('Release phase');
  const path='/tickets/'+parent.id;
  const read=async(route:string)=>(await f.ownerRead(route)).json().data;
  const child=(await f.write('POST',project+'/tickets',{title:'Required change',parent_ticket_id:parent.id,
    type:'general',definition,completion_gate:'work_completed',priority:'P2'})).json().data;
  const run=await f.start(0,child.id);
  const ctx=await read('/tickets/'+child.id+'/context');
  const completed=await f.post(0,'/executions/'+run.execution.id+'/complete',{
    expected_assignment_epoch:run.ticket.assignment_epoch,snapshot_id:ctx.snapshot_id,summary:'Ready',
    acceptance_results:[{id:'AC-1',status:'pass',evidence:'Regression tests passed'}],
    result:{body:'Test report',artifact_refs:[],tests:[],unverified:[],handoff_summary:'Ready'}
  },run.ticket.etag);
  assert.equal(completed.statusCode,200,completed.body);
  const origin=await f.app.listen({host:'127.0.0.1',port:0});
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const page=await browser.newPage({viewport:{width:390,height:844}});
  const [name,...parts]=f.headers.cookie.split('=');
  await page.context().addCookies([{url:origin,name:name!,value:parts.join('='),httpOnly:true}]);
  const errors:string[]=[];
  page.on('pageerror',e=>errors.push(e.message));
  page.setDefaultTimeout(9000);
  const queue=page.locator('.wr-queue');
  const entry=queue.getByRole('button',{name:/Release phase/});
  const dialog=page.locator('.wr-review');
  const submit=dialog.locator('form button');
  const note=dialog.locator('textarea');
  const open=async()=>{
    await entry.click();
    await note.waitFor();
    assert.equal(await submit.isDisabled(),true);
    assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  };
  try{
    await page.goto(origin+project+'?workspace=react');
    await queue.locator('summary').click();
    await entry.waitFor();
    assert.match(await entry.innerText(),/awaiting your acceptance/);
    assert.equal((await read(path)).state,'todo');
    assert.equal(await page.locator('[data-stage=in_progress] .wb-card').count(),1);
    const search=page.locator('.wb-controls input');
    await search.fill('Release');
    await entry.focus();
    const scroll=await page.evaluate(()=>scrollY);
    await entry.press('Enter');
    await note.waitFor();
    await dialog.locator('details summary').filter({hasText:'Required change'}).click();
    assert.match(await dialog.innerText(),/Regression tests passed/);
    assert.match(await dialog.innerText(),/Test report/);
    if(process.env.WU026_CAPTURE)await page.screenshot({path:join(process.env.WU026_CAPTURE,'mobile.png')});
    await page.keyboard.press('Escape');
    await dialog.waitFor({state:'hidden'});
    assert.equal(await entry.evaluate(el=>document.activeElement===el),true);
    assert.equal(await search.inputValue(),'Release');
    assert.equal(await page.evaluate(()=>scrollY),scroll);
    assert.equal((await read(path+'/closures')).length,0);
    await open();
    await note.fill('Check authorization');
    await page.route('**/assessment-reports',route=>route.continue({
      headers:{...route.request().headers(),'x-csrf-token':'invalid'}
    }),{times:1});
    await submit.click();
    assert.match(await dialog.getByRole('alert').innerText(),/permission/);
    assert.equal((await read(path+'/closures')).length,0);
    await page.keyboard.press('Escape');
    await open();
    const previous=await read(path);
    const changed=await f.write('PATCH',path,{priority:'P1'},previous.etag);
    assert.equal(changed.statusCode,200,changed.body);
    await note.fill('Reviewed previous version');
    await submit.click();
    assert.match(await dialog.getByRole('alert').innerText(),/changed/);
    assert.equal((await read(path+'/closures')).length,0);
    await dialog.getByText('Refresh board').click();
    await page.locator('[data-stage=in_progress] .wb-priority[data-priority=P1]').waitFor({state:'attached'});
    await page.setViewportSize({width:1440,height:900});
    await open();
    if(process.env.WU026_CAPTURE)await page.screenshot({path:join(process.env.WU026_CAPTURE,'desktop.png')});
    await note.fill('Accepted after reviewing the updated evidence');
    await submit.click();
    await dialog.getByText(/Task completed/).waitFor();
    assert.equal((await read(path)).state,'done');
    assert.equal((await read(path+'/closures')).length,1);
    await page.keyboard.press('Escape');
    await queue.getByText(/Nothing to review/).waitFor();
    assert.equal(await page.locator('[data-stage=done] .wb-card').count(),1);
    const leaf=await f.card('Manual check');
    const leafPath='/tickets/'+leaf.id;
    const updated=await f.write('PATCH',leafPath,{definition:{...definition,
      acceptance:[{id:'AC-1',required:true,text:'Inspect output',verification:'human'}]}},leaf.etag);
    assert.equal(updated.statusCode,200,updated.body);
    const started=await f.start(1,leaf.id);
    const current=await read(leafPath);
    const report=await f.post(1,leafPath+'/assessment-reports',{
      session_id:f.sessions[1].id,task_version:current.task_version,snapshot_id:(await read(leafPath+'/context')).snapshot_id,
      criteria:[{criterion_id:'AC-1',status:'pass',evidence:'Inspect sample'}],
      completion_candidate:{execution_id:started.execution.id,summary:'Sample ready',
        result:{body:'Current output',artifact_refs:[],tests:[],unverified:[],handoff_summary:'Ready'}}
    },current.etag);
    assert.equal(report.statusCode,201,report.body);
    await page.reload();
    await queue.locator('summary').click();
    await queue.getByRole('button',{name:/Manual check/}).click();
    await note.waitFor();
    assert.match(await dialog.innerText(),/Current output/);
    // A replacement result changes only the evidence signature, not the ticket ETag.
    const before=await read(leafPath);
    const revision=await f.post(1,leafPath+'/assessment-reports',{
      session_id:f.sessions[1].id,task_version:before.task_version,snapshot_id:(await read(leafPath+'/context')).snapshot_id,
      criteria:[{criterion_id:'AC-1',status:'pass',evidence:'New sample'}],
      completion_candidate:{execution_id:started.execution.id,summary:'Updated sample',
        result:{body:'Updated output',artifact_refs:[],tests:[],unverified:[],handoff_summary:'Ready'}}
    },before.etag);
    assert.equal(revision.statusCode,201,revision.body);
    assert.equal((await read(leafPath)).etag,before.etag);
    const conflict=page.waitForResponse(r=>r.url().endsWith('/assessment-reports'));
    await note.fill('Reviewed original output');
    await submit.click();
    assert.equal((await (await conflict).json()).error.code,'EVIDENCE_CHANGED');
    assert.match(await dialog.getByRole('alert').innerText(),/changed/);
    assert.equal((await read(leafPath+'/completions')).length,0);
    await page.keyboard.press('Escape');
    await queue.getByRole('button',{name:/Manual check/}).click();
    await note.waitFor();
    assert.match(await dialog.innerText(),/Updated output/);
    await note.fill('Sample approved');
    await submit.click();
    await dialog.getByText(/Task completed/).waitFor();
    assert.equal((await read(leafPath)).state,'done');
    await page.keyboard.press('Escape');
    // A changed ancestor invalidates previously accepted descendant context.
    const other=await f.card('Second phase');
    const otherPath='/tickets/'+other.id;
    const task=(await f.write('POST',project+'/tickets',{title:'Original result',parent_ticket_id:other.id,
      type:'general',definition,completion_gate:'work_completed',priority:'P2'})).json().data;
    const second=await f.start(0,task.id);
    const done=await f.post(0,'/executions/'+second.execution.id+'/complete',{
      expected_assignment_epoch:second.ticket.assignment_epoch,snapshot_id:(await read('/tickets/'+task.id+'/context')).snapshot_id,
      summary:'Ready',acceptance_results:[{id:'AC-1',status:'pass',evidence:'Verified'}],
      result:{body:'Original',artifact_refs:[],tests:[],unverified:[],handoff_summary:'Ready'}
    },second.ticket.etag);
    assert.equal(done.statusCode,200,done.body);
    await page.reload();
    await queue.locator('summary').click();
    await queue.getByRole('button',{name:/Second phase/}).click();
    await note.waitFor();
    const rename=await f.write('PATCH',otherPath,{title:'Revised phase'},(await read(otherPath)).etag);
    assert.equal(rename.statusCode,200,rename.body);
    await note.fill('Stale');
    await submit.click();
    await dialog.getByText('Refresh board').click();
    await queue.getByText(/Nothing to review/).waitFor();
    assert.equal((await read(otherPath+'/closures')).length,0);
    assert.ok((await read(otherPath+'/assessment')).child_blockers.length);
    const waiting=await f.card('Stopped manual review');
    const waitingPath='/tickets/'+waiting.id;
    const change=await f.write('PATCH',waitingPath,{definition:{...definition,
      acceptance:[{id:'AC-1',required:true,text:'Inspect draft',verification:'human'}]}},waiting.etag);
    assert.equal(change.statusCode,200);
    const active=await f.start(0,waiting.id);
    const recorded=await f.post(0,waitingPath+'/assessment-reports',{
      session_id:f.sessions[0].id,task_version:active.ticket.task_version,snapshot_id:(await read(waitingPath+'/context')).snapshot_id,
      criteria:[{criterion_id:'AC-1',status:'pass',evidence:'Inspect draft'}]
    },active.ticket.etag);
    assert.equal(recorded.statusCode,201,recorded.body);
    const stop=await f.post(0,'/executions/'+active.execution.id+'/stop',{
      reason:'Waiting for review',clear_assignee:true
    },(await read(waitingPath)).etag);
    assert.equal(stop.statusCode,200,stop.body);
    assert.equal((await read(waitingPath)).state,'todo');
    const stale=await f.card('Stale neighbor');
    const alert=await f.card('Saved response');
    const decision=await f.write('POST','/tickets/'+alert.id+'/decisions',{
      body:'Follow up',session_id:null,expected_assignment_epoch:alert.assignment_epoch
    },alert.etag);
    assert.equal(decision.statusCode,201,decision.body);
    await page.route('**/tickets/'+stale.id+'/assessment',async route=>{
      const changed=await f.write('PATCH','/tickets/'+stale.id,{title:'Changed neighbor'},stale.etag);
      assert.equal(changed.statusCode,200,changed.body);
      await route.continue();
    },{times:1});
    await page.reload();
    await queue.locator('summary').click();
    await queue.getByText('Some items could not be checked',{exact:false}).waitFor();
    await queue.getByRole('button',{name:/Saved response/}).waitFor();
    await queue.getByRole('button',{name:/Stopped manual review/}).click();
    await note.fill('Reviewed after stop');
    await page.route('**/auth/csrf',route=>route.fulfill({status:401,json:{error:{code:'UNAUTHORIZED'}}}),{times:1});
    await submit.click();
    await page.locator('[data-action=reload]').waitFor();
    assert.equal(await dialog.count(),0);
    assert.equal((await read(waitingPath)).state,'todo');
    assert.deepEqual(errors,[]);
  }catch(e){
    console.error(errors,(await page.locator('body').innerText()).slice(-650));
    throw e;
  }
});
