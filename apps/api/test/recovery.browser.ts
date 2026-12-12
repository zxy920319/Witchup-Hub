import {test} from 'node:test';
import assert from 'node:assert/strict';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import {nativeWriteFixture} from './native-write-fixture.ts';
import {definition} from './participant-fixture.ts';
import {registerWeb} from '../src/local/web.ts';

test('Needs You separates local acknowledgement, saved decision and provider acceptance',async t=>{
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const drafts:Record<string,string>={};
  const f=await nativeWriteFixture(t,true,app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210),
    async({name,args})=>{
      if(name==='__acbReadDrafts')return {drafts};
      if(name==='__acbClaimDecisionDraft')return {key:args[0],raw:drafts[String(args[0])],alternatives:[]};
      if(name==='__acbPersistDraft')drafts[String(args[0])]=String(args[1]);
      return {};
    });
  const project='/projects/'+f.p.id;
  const read=async(route:string)=>(await f.read(route)).json().data;
  const g=(await f.write('POST','/local/directories/pick',{purpose:'project',access:'read_write'})).json().data;
  const bound=await f.write('PATCH','/sessions/'+f.s.id+'/binding',{
    thread_id:null,directory_grant_id:g.id,mode:'managed',single_writer_confirmed:true},f.s.etag);
  assert.equal(bound.statusCode,200,bound.body);
  const inst=await read(project+'/instruction');
  const draft=(await f.write('PATCH',project+'/instruction',{body:'Current requirements'},inst.etag)).json().data;
  await f.write('POST',project+'/instruction/publish',{change_note:'v1'},draft.etag);
  async function prepare(title:string){
    const c=(await f.write('POST',project+'/tickets',{title,type:'general',definition,completion_gate:'work_completed',priority:'P2'})).json().data;
    return (await f.write('POST','/tickets/'+c.id+'/transition',{action:'prepare'},c.etag)).json().data;
  }
  const blocked=await prepare('Missing input');
  const blockedPath='/tickets/'+blocked.id;
  await f.write('POST',blockedPath+'/transition',{action:'block_before_start',reason:'Waiting for a date',unblock_condition:'Set date'},blocked.etag);
  const ticket=await prepare('Release decision');
  const path='/tickets/'+ticket.id;
  const claim=(await f.write('POST',path+'/claim',{session_id:f.s.id,expected_assignment_epoch:ticket.assignment_epoch,
    snapshot_id:(await read(path+'/context')).snapshot_id},ticket.etag)).json().data;
  const binding=await read(path+'/decision-context?session_id='+f.s.id);
  const saved=await f.write('POST',path+'/decisions',{body:'Original choice',session_id:f.s.id,
    expected_assignment_epoch:claim.assignment_epoch,snapshot_id:binding.snapshot_id,binding_sha256:binding.binding_sha256},claim.etag);
  assert.equal(saved.statusCode,201,saved.body);
  const origin=await f.app.listen({host:'127.0.0.1',port:0});
  const page=await browser.newPage({viewport:{width:390,height:844}});
  const [name,...parts]=f.headers.cookie.split('=');
  await page.context().addCookies([{url:origin,name:name!,value:parts.join('='),httpOnly:true}]);
  page.setDefaultTimeout(7500);
  const errors:string[]=[];
  page.on('pageerror',e=>errors.push(e.message));
  const queue=page.locator('.wr-queue');
  const dialog=page.locator('.wr-recovery');
  try{
    await page.goto(origin+project+'?workspace=react');
    await queue.locator('summary').click();
    await queue.getByRole('button',{name:/Missing input/}).press('Enter');
    await dialog.getByText('Set date',{exact:true}).waitFor();
    await dialog.getByText('Mark seen on this page').click();
    assert.equal((await read(blockedPath)).state,'blocked');
    await page.keyboard.press('Escape');
    await queue.getByRole('button',{name:/Release decision/}).click();
    await dialog.getByText('Original choice',{exact:true}).waitFor();
    assert.match(await dialog.innerText(),/Observed runtime/);
    const text=dialog.locator('#decision-text');
    await text.fill('Use the second option');
    await dialog.locator('button[value=save]').click();
    await dialog.getByText('Use the second option',{exact:true}).first().waitFor();
    const latest=async()=> (await read(path+'/decisions')).find((d:any)=>d.body==='Use the second option');
    assert.equal((await latest()).delivery_status,'saved');
    const send=dialog.locator('[data-decision=send]').first();
    await page.route('**/sessions/*/send',route=>route.continue({
      headers:{...route.request().headers(),'x-csrf-token':'invalid'}
    }),{times:1});
    const denied=page.waitForResponse(r=>r.url().endsWith('/send')&&r.status()===403);
    await send.click();
    await denied;
    assert.equal((await latest()).delivery_status,'saved');
    await send.click();
    await dialog.getByText(/Codex accepted/).first().waitFor();
    assert.equal((await latest()).delivery_status,'accepted');
    assert.equal((await read(path)).state,claim.state);
    assert.equal(f.calls.filter((c:any)=>c.method==='turn/start').length,1);
    assert.deepEqual(errors,[]);
  }catch(e){
    console.error(errors,(await page.locator('body').innerText()).slice(-720));
    throw e;
  }
});
