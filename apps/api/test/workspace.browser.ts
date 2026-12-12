import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import {definition,participantFixture} from './participant-fixture.ts';
import {openStore} from '../src/local/store.ts';
import {registerWeb} from '../src/local/web.ts';

test('React workspace opens a persisted project and returns to the original board',async t=>{
  const directory=await mkdtemp(join(tmpdir(),'wu023-'));
  const store=openStore(join(directory,'board.sqlite'));
  const fixture=await participantFixture(t,{store},app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210));
  t.after(async()=>{await rm(directory,{recursive:true,force:true});});
  const initial=(await fixture.ownerRead('/projects/'+fixture.project.id)).json().data;
  const response=await fixture.write('PATCH','/projects/'+initial.id,{name:'Orbit Studio',description:'Weekly planning and release notes'},initial.etag);
  assert.equal(response.statusCode,200);
  const project=response.json().data;
  const card=await fixture.write('POST','/projects/'+project.id+'/tickets',{
    title:'Prepare release',type:'general',definition,completion_gate:'work_completed',priority:'P2'
  });
  assert.equal(card.statusCode,201);
  const category=(await fixture.write('POST','/projects/'+project.id+'/nodes',{title:'Editorial'})).json().data;
  const editing=await fixture.card('Check the mobile layout');
  await fixture.start(0,editing.id);
  const proof=await fixture.card('Publish the style guide');
  const started=await fixture.start(1,proof.id);
  const ctx=(await fixture.read(1,'/tickets/'+proof.id+'/context')).json().data;
  const done=await fixture.post(1,'/executions/'+started.execution.id+'/complete',{
    expected_assignment_epoch:started.ticket.assignment_epoch,snapshot_id:ctx.snapshot_id,summary:'Published',
    acceptance_results:[{id:'AC-1',status:'pass',evidence:'Verified publication'}],
    result:{body:'Style guide',artifact_refs:[],tests:[],unverified:[],handoff_summary:'Ready'}
  },started.ticket.etag);
  assert.equal(done.statusCode,200,done.body);
  const origin=await fixture.app.listen({host:'127.0.0.1',port:0});
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const path='/projects/'+project.id;
  for(const width of [1440,390,768,320]){
    const page=await browser.newPage({viewport:{width,height:width>800?900:844}});
    const [name,...parts]=fixture.headers.cookie.split('=');
    await page.context().addCookies([{url:origin,name:name!,value:parts.join('='),httpOnly:true}]);
    const failures:string[]=[];
    page.on('pageerror',err=>failures.push(err.message));
    page.on('response',r=>{if(r.status()>=400)failures.push(r.status()+' '+new URL(r.url()).pathname);});
    page.setDefaultTimeout(5500);
    await page.goto(origin+path+'?workspace=react');
    const heading=page.getByRole('heading',{name:project.name,exact:true});
    try{
      await heading.waitFor();
      const checkNavigation=async (names:string[])=>{
        for(const name of names){
          assert.equal(await page.getByRole('navigation',{name,exact:true}).count(),1);
        }
        const landmarks=await page.getByRole('navigation').evaluateAll(nodes=>nodes.map(el=>el.getAttribute('aria-label')));
        assert.equal(new Set(landmarks).size,landmarks.length);
      };
      await checkNavigation(['Project breadcrumb','Project shortcuts']);
      assert.equal(await heading.evaluate(el=>document.activeElement===el),true);
      assert.equal(await page.locator('[data-stage=todo] h2 span').innerText(),'1');
      assert.deepEqual(await page.locator('.wb-lane h2 span').allTextContents(),['1','1','1']);
      await page.keyboard.press('Tab');
      const board=page.locator('.workspace-primary');
      assert.equal(await board.evaluate(el=>document.activeElement===el),true);
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
      const locale=page.locator('.topbar [data-locale-select]');
      await locale.selectOption('zh-CN');
      await page.getByRole('link',{name:'原版看板',exact:true}).waitFor();
      await checkNavigation(['项目路径','项目快捷入口']);
      await page.reload();
      await heading.waitFor();
      await page.getByRole('link',{name:'原版看板',exact:true}).waitFor();
      if(process.env.WU023_CAPTURE)await page.screenshot({path:join(process.env.WU023_CAPTURE,width+'.png')});
      await locale.selectOption('en');
      await page.getByRole('link',{name:'Classic board',exact:true}).waitFor();
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
      const task=(name:string)=>page.getByRole('button',{name,exact:true});
      const capture=page.locator('.wb-capture input');
      const original=task('Prepare release');
      for(const locator of [capture,original,page.locator(width<=850?'.wb-switch':'.wb-lane h2').first()]){
        const bounds=await locator.boundingBox();
        assert.ok(bounds&&bounds.y>=0&&bounds.y+bounds.height<=page.viewportSize()!.height);
      }
      await original.focus();
      await page.keyboard.press('Enter');
      await page.getByRole('dialog').waitFor();
      await page.keyboard.press('Escape');
      await page.getByRole('dialog').waitFor({state:'hidden'});
      assert.equal(await original.evaluate(el=>document.activeElement===el),true);
      if(width<=850){
        const switcher=page.locator('.wb-switch button');
        await switcher.nth(1).focus();await page.keyboard.press('Space');
        assert.equal(await page.locator('[data-stage=in_progress]').isVisible(),true);
        await task('Check the mobile layout').waitFor();
        await switcher.last().click();
        await task('Publish the style guide').waitFor();
        await switcher.first().click();
      }
      if(width===320){
        const search=page.getByRole('searchbox');
        const categories=page.getByRole('combobox',{name:'All categories'});
        await categories.selectOption(category.id);
        await original.waitFor({state:'hidden'});
        await capture.fill('   ');await capture.press('Enter');
        await page.getByRole('alert').waitFor();
        assert.equal(await capture.inputValue(),'   ');
        const keys:string[]=[];
        await page.route('**/api/v1/projects/'+project.id+'/tickets',async route=>{
          keys.push(route.request().headers()['idempotency-key']!);
          if(keys.length===1){
            const saved=await route.fetch();
            assert.equal(saved.status(),201);
            return route.abort('failed');
          }
          return route.continue();
        });
        await capture.fill('Review draft');await capture.press('Enter');
        await task('Retry').waitFor();
        assert.equal(await capture.inputValue(),'Review draft');
        await task('Retry').click();
        await task('Review draft').waitFor();
        assert.equal(keys.length,2);
        assert.ok(keys[0]&&keys[0]===keys[1]);
        assert.equal(await capture.evaluate(el=>document.activeElement===el),true);
        await capture.fill('Review edits');await capture.press('Enter');
        await task('Review edits').waitFor();
        assert.equal(await capture.inputValue(),'');
        assert.equal(await capture.evaluate(el=>document.activeElement===el),true);
        await search.fill('edits');assert.equal(await task('Review draft').count(),0);
        await search.clear();
        const priorities=page.getByRole('combobox',{name:'Priority'});
        await priorities.selectOption('P1');assert.equal(await task('Review edits').count(),0);
        await priorities.selectOption('');
        await task('Review edits').click();
        await page.getByRole('button',{name:/Open sub-board/}).click();
        await page.getByRole('heading',{name:'Review edits',exact:true}).waitFor();
        await capture.fill('Check spelling');await capture.press('Enter');
        await task('Check spelling').waitFor();
        await page.reload();
        await task('Check spelling').waitFor();
        assert.equal(await categories.inputValue(),category.id);
        await page.getByRole('button',{name:/Back to parent board/}).click();
        await task('Review edits').waitFor();
        assert.equal(await task('Check spelling').count(),0);
        await task('Review draft').click();
        await task('Archive task').click();
        await task('Review draft').waitFor({state:'hidden'});
        await task('Archive & history').click();
        await task('Review draft').click();
        await task('Restore task').click();
        await task('Review draft').waitFor({state:'hidden'});
        await task('Active tasks').click();
        await page.reload();
        await task('Review draft').waitFor();
        await page.goto(origin+path+'?workspace=react&parent=missing');
        await page.getByRole('alert').waitFor();
        assert.equal(await capture.count(),0);
        await page.goto(origin+path+'?workspace=react');
        await original.waitFor();
        const rows=(await fixture.ownerRead('/projects/'+project.id+'/tickets?include_descendants=true')).json().data;
        const drafts=rows.filter((c:any)=>c.title==='Review draft');
        assert.equal(drafts.length,1);assert.equal(drafts[0].state,'todo');
        assert.equal(drafts[0].node_id,category.id);
        const archived=await fixture.write('PATCH','/nodes/'+category.id,{archived:true},category.etag);
        assert.equal(archived.statusCode,200,archived.body);
        await page.goto(origin+path+'?workspace=react&node='+category.id+'&history=true');
        await task('Review draft').waitFor();
        assert.equal(await capture.count(),0);
        await task('Active tasks').click();
        await original.waitFor();
        assert.equal(await task('Review draft').count(),0);
        assert.equal(rows.find((c:any)=>c.title==='Check spelling').parent_ticket_id,rows.find((c:any)=>c.title==='Review edits').id);
      }
      await board.click();
      await page.waitForURL(origin+path);
      await page.locator('.board-head').waitFor();
      assert.deepEqual(failures,[]);
    }catch(error){console.log(width,failures,(await page.locator('main').innerText()).slice(0,170));throw error;}
    await page.close();
  }
});
