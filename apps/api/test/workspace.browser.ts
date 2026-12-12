import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtemp,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {chromium} from 'playwright-core';
import {definition} from './participant-fixture.ts';
import {localFixture} from './local-fixture.ts';
import {openStore} from '../src/local/store.ts';
import {registerWeb} from '../src/local/web.ts';

test('React workspace opens a persisted project and returns to the original board',async t=>{
  const directory=await mkdtemp(join(tmpdir(),'wu023-'));
  const store=openStore(join(directory,'board.sqlite'));
  const fixture=await localFixture(t,Date.now,app=>registerWeb(app,join(import.meta.dirname,'../../web/dist'),3210),{store});
  t.after(async()=>{await rm(directory,{recursive:true,force:true});});
  const response=await fixture.write('POST','/projects',{key:'ORBIT',name:'Orbit Studio',description:'Weekly planning and release notes',default_ticket_type:'general'});
  assert.equal(response.statusCode,201);
  const project=response.json().data;
  const card=await fixture.write('POST','/projects/'+project.id+'/tickets',{
    title:'Prepare release',type:'general',definition,completion_gate:'work_completed',priority:'P2'
  });
  assert.equal(card.statusCode,201);
  const origin=await fixture.app.listen({host:'127.0.0.1',port:0});
  const browser=await chromium.launch({channel:'msedge',headless:true});
  t.after(()=>browser.close());
  const path='/projects/'+project.id;
  for(const width of [1440,390,320,768]){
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
      assert.equal(await page.locator('[data-stage=todo] dd').innerText(),'1');
      await page.keyboard.press('Tab');
      const board=page.locator('.workspace-primary');
      assert.equal(await board.evaluate(el=>document.activeElement===el),true);
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
      const locale=page.locator('.topbar [data-locale-select]');
      await locale.selectOption('zh-CN');
      await page.getByRole('link',{name:'看板',exact:true}).waitFor();
      await checkNavigation(['项目路径','项目快捷入口']);
      await page.reload();
      await heading.waitFor();
      await page.getByRole('link',{name:'看板',exact:true}).waitFor();
      if(process.env.WU023_CAPTURE)await page.screenshot({path:join(process.env.WU023_CAPTURE,width+'.png')});
      await locale.selectOption('en');
      await page.getByRole('link',{name:'Board',exact:true}).waitFor();
      assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
      await board.click();
      await page.waitForURL(origin+path);
      await page.locator('.board-head').waitFor();
      assert.deepEqual(failures,[]);
    }catch(error){console.log(width,failures,(await page.locator('main').innerText()).slice(0,170));throw error;}
    await page.close();
  }
});
