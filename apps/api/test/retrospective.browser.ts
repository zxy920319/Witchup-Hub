import {test} from 'node:test';
import assert from 'node:assert/strict';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import {participantFixture} from './participant-fixture.ts';
import {registerWeb} from '../src/local/web.ts';

test('Retrospective keeps task provenance and auditable candidate review',async t=>{
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const drafts:Record<string,string>={};
  const f=await participantFixture(t,{nativeBridge:async({name,args})=>{
    if(name==='__acbReadDrafts')return {drafts};
    if(name==='__acbPersistDraft'){
      if(args[1]===null)delete drafts[String(args[0])];
      else drafts[String(args[0])]=String(args[1]);
    }
    return {};
  }},app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210));
  const card=await f.card('Test release');
  const origin=await f.app.listen({host:'127.0.0.1',port:0});
  const page=await browser.newPage({viewport:{width:390,height:844}});
  const [name,...parts]=f.headers.cookie.split('=');
  await page.context().addCookies([{url:origin,name:name!,value:parts.join('='),httpOnly:true}]);
  page.setDefaultTimeout(7500);
  const errors:string[]=[];
  page.on('pageerror',e=>errors.push(e.message));
  const click=(selector:string)=>page.locator(selector).click();
  const read=async(route:string)=>(await f.ownerRead(route)).json().data;
  try{
    await page.goto(origin+'/projects/'+f.project.id+'?workspace=react');
    await click('.wb-card');
    await click('dialog a[href*="scope_ticket"]');
    await page.fill('#retro-title','Release notes');
    await page.fill('#retro-instruction','Review the release process');
    await page.fill('#retro-body','Regression coverage matters');
    await click('[data-retro-create]');
    await page.waitForURL(/retro=[a-f0-9-]+/);
    const retro=new URL(page.url()).searchParams.get('retro');
    assert.equal((await read('/retrospectives/'+retro)).ticket_id,card.id);
    await click('[data-retro-propose]');
    await page.locator('.wc .candidate-index').waitFor();
    assert.equal(await page.locator('[data-candidate-id]').count(),0);
    for(const action of ['review','reject']){
      if(action==='reject'){
        await click('.wc-source a');
        await click('[data-retro-propose]');
      }
      for(const [key,value] of Object.entries({title:'Proposal '+action,body:'Add regression tests',future_use:'Before release',
        module:'Board',applicability_change:'Workflow',version:'2',evidence:'Release notes'})){
        await page.fill('#candidate-'+key,value);
      }
      await click('#candidate-proposal-form button[value=create]');
      await page.waitForURL(/candidate=[a-f0-9-]+/);
      const id=new URL(page.url()).searchParams.get('candidate');
      const path='/knowledge-candidates/'+id;
      await click('[data-candidate-source]');
      await page.getByText('Regression coverage matters',{exact:true}).first().waitFor();
      assert.equal((await read(path)).source.retro_id,retro);
      await page.fill('#candidate-review_receipt','Owner decision '+action);
      const button='#candidate-review-form button[value='+action+']';
      if(action==='review'){
        await page.route('**/review',route=>route.continue({headers:{...route.request().headers(),'x-csrf-token':'invalid'}}),{times:1});
        await click(button);
        await page.locator('#candidate-error:not(:empty)').waitFor();
        assert.equal((await read(path)).state,'proposed');
      }
      await click(button);
      await page.locator('.wc-source').getByText(/Approved|Rejected/).waitFor();
      assert.equal((await read(path)).state,action==='review'?'approved':'rejected');
      await click('[data-candidate-history]');
      await page.locator('[data-candidate-history-list] article').first().waitFor();
      assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
    }
    assert.deepEqual(errors,[]);
  }catch(e){
    console.error(errors,(await page.locator('body').innerText()).slice(-660));
    throw e;
  }
});
