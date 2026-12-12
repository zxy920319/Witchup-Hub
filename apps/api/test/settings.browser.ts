import {test} from 'node:test';
import assert from 'node:assert/strict';
import {join} from 'node:path';
import {readFile} from 'node:fs/promises';
import {chromium,type Page} from 'playwright-core';
import {localFixture} from './local-fixture.ts';
import {registerWeb} from '../src/local/web.ts';

test('React settings export by scope and restore a workspace only into an empty target',async t=>{
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const errors:string[]=[];
  async function instance(native:boolean){
    const drafts:Record<string,string>={};
    const f=await localFixture(t,Date.now,app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210),
      native?{nativeBridge:async({name,args})=>{
        if(name==='__acbReadDrafts')return {owner:'test-owner',drafts};
        if(name==='__acbClaimRecoveryDraft')return {key:args[0]+'draft',raw:null,alternatives:[]};
        if(name==='__acbPersistDraft')drafts[String(args[0])]=String(args[1]);
        return {};
      }}:{});
    const origin=await f.app.listen({host:'127.0.0.1',port:0});
    const page=await browser.newPage({viewport:{width:390,height:844},acceptDownloads:true});
    const [name,...parts]=f.headers.cookie.split('=');
    await page.context().addCookies([{url:origin,name:name!,value:parts.join('='),httpOnly:true}]);
    page.on('pageerror',e=>errors.push(e.message));
    page.setDefaultTimeout(8500);
    return {f,page,origin};
  }
  async function download(page:Page,scope:string){
    const pending=page.waitForEvent('download');
    await page.click('[data-recovery-export='+scope+']');
    const file=await pending;
    return readFile(await file.path());
  }
  const {f,page,origin}=await instance(false);
  const project=(await f.write('POST','/projects',{name:'Archive example',key:'ARCH',default_ticket_type:'general'})).json().data;
  const settings='?workspace=react&section=settings';
  const open='[data-action=recovery]';
  const apply='[data-recovery-apply]';
  const target=await instance(true);
  try{
    await page.goto(origin+'/projects/'+project.id+'?workspace=react');
    await page.click('.wb-head a[href$="section=settings"]');
    await page.click(open);
    assert.equal(await page.isVisible('[data-recovery-export=workspace]'),false);
    assert.equal(await page.isVisible(apply),false);
    assert.match((await download(page,'project')).toString(),/Archive example/);
    await page.click('[data-recovery-close]');
    await page.click('.wc-source a[href^="/?workspace"]');
    await page.locator('[data-startup-setting]').waitFor();
    assert.equal(await page.isDisabled('[data-action=backup]'),true);
    await page.click(open);
    const buffer=await download(page,'workspace');
    assert.match(buffer.toString(),/Archive example/);
    const file={name:'workspace.json',mimeType:'application/json',buffer};
    const dest=target.page;
    await dest.goto(target.origin+'/'+settings);
    await dest.click(open);
    const picker=dest.locator('[data-recovery-file]:enabled');
    await picker.setInputFiles(file);
    await dest.locator(apply+':enabled').waitFor();
    assert.equal((await target.f.read('/projects')).json().data.length,0);
    assert.match(await dest.innerText('[data-recovery-review]'),/workspace.json/);
    await dest.click(apply);
    await dest.locator('[data-recovery-review] .recovery-hash').waitFor();
    await dest.waitForFunction(()=>document.querySelector('[data-recovery-file]')?.matches(':disabled')&&
      !!document.querySelector('[data-recovery-review] h3'));
    await dest.locator('[data-recovery-close]:enabled').click();
    assert.equal((await target.f.read('/projects')).json().data[0].name,project.name);
    await dest.click(open);
    await picker.setInputFiles(file);
    await dest.locator('[data-recovery-review] h3').waitFor();
    assert.equal(await dest.isDisabled(apply),true);
    assert.equal((await target.f.read('/projects')).json().data.length,1);
    assert.deepEqual(errors,[]);
  }catch(e){
    for(const p of [page,target.page])console.error(errors,(await p.locator('body').innerText()).slice(-400));
    throw e;
  }
});
