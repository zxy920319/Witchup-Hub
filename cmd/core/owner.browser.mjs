import { chromium } from 'playwright-core';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';

const password = readFileSync(0,'utf8');
const url = process.env.OWNER_TEST_ORIGIN + '/owner/';
const browsers = [];
try {
  for (const width of [1440,390]) {
    const browser = await chromium.launch({channel:process.platform==='win32'?'msedge':'chrome',headless:true,args:['--ignore-certificate-errors-spki-list='+process.env.OWNER_TEST_SPKI]});
    browsers.push(browser);
    const page = await browser.newPage({locale:width===390?"zh-CN":"en-GB",ignoreHTTPSErrors:true,viewport:{width,height:820},hasTouch:width<600});
    page.setDefaultTimeout(6000);
    await page.goto(url);
    await page.getByLabel(width===390?'所有者口令':'Owner password').fill(password);
    await page.getByRole('button',{name:width===390?'登录':'Sign in'}).click();
    await page.getByText(width===390?'当前浏览器':'This browser',{exact:false}).waitFor();
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
  }
  const [a,b]=browsers.map(browser=>browser.contexts()[0].pages()[0]);
  await a.goto(url+'#connect='+'b'.repeat(64));
  await a.reload();
  await a.getByPlaceholder('Device name',{exact:true}).fill('P13 test device');
  const consent = a.locator('[data-consent]');
  const projects = consent.getByLabel('Select all projects');
  const permissions = consent.getByLabel('Select all permissions');
  await projects.check();
  await permissions.check();
  const create=consent.getByLabel('Create projects across workspace');
  assert.equal(await create.isChecked(),false);
  assert.equal(await consent.locator('input[type=checkbox]:not(:checked)').count(),1);
  await create.check();
  await create.uncheck();
  await consent.getByLabel('Memory · read').uncheck();
  assert.ok(await permissions.evaluate(box => box.indeterminate));
  await permissions.check();
  await permissions.uncheck();
  await projects.uncheck();
  assert.equal(await consent.locator('input:checked').count(),1);
  await a.locator('#devices label').filter({hasText:'HOME · Home'}).locator('input').check();
  await a.getByRole('button',{name:'Allow selected access'}).click();
  await a.getByText('Approved. Return to the initiating app to verify connection.').waitFor();
  await a.reload();
  await a.getByText('This browser',{exact:false}).waitFor();
  for(const page of [a,b]) {
    await page.locator('#trace-project').selectOption({label:'HOME · Home'});
    await page.locator('#trace-ticket').selectOption({label:'Trace fixture'});
    await page.locator('.trace-panel').waitFor();
    assert.equal(await page.locator('#trace-ticket option:checked').textContent(),'Trace fixture');
    assert.equal(await page.locator('.trace-missing').count(),5);
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
  }
  // Exercise mixed outcomes and untrusted labels independently of the
  // empty ledger loaded through the real authenticated endpoint above.
  for(const page of [a,b]) {
    const Subject={SnapshotID:'snapshot-01',ExecutionID:'execution-01',Commit:'c'.repeat(40),Ref:'refs/heads/main'};
    const entries=['integration','checks','acceptance'].map((Dimension,i)=>({
      ID:'entry-'+i,ActorID:i===2?'owner':'github',Source:i===2?'owner_confirmation':'provider_verified',
      ExternalID:i===0?'https://github.com/example/project/pull/42':'',
      Observation:{Dimension,Subject,ObservedAt:'2026-01-01T10:00:00Z',Outcome:i===1?'unknown':'pass',Digest:'a'.repeat(64)}
    }));
    await page.route('**/owner/evidence',route=>route.fulfill({json:{
      Ticket:'ticket-01',Steps:[{Snapshot:Subject.SnapshotID,Execution:Subject.ExecutionID}],
      Observations:entries,Legacy:[{Collection:'results',Ordinal:7,Digest:'b'.repeat(64)}]
    }}));
    await page.locator('#trace-refresh').click();
    await page.locator('.trace-old').waitFor();
    assert.equal(await page.locator('.trace-missing').count(),2);
    assert.equal(await page.locator('.trace-unknown').count(),1);
    assert.match(await page.locator('.trace-old').innerText(),/Unverified|未验证/);
    await page.locator('.trace-pass').first().click();
    assert.equal(await page.locator('#trace-rows a').getAttribute('href'),'https://github.com/example/project/pull/42');
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
    await page.unroute('**/owner/evidence');
  }
  const originalCount = await a.locator('.device').count();
  const device = page => page.locator('.device').filter({hasText:'Studio PC'});
  await a.locator('#manual-device summary').click();
  await a.locator('#add').click();
  await a.locator('[name=label]').fill('Studio PC');
  await a.locator('[name=native_id]').fill('b121d1a7-6c77-4ab8-a617-360a6f34ba55');
  await a.locator('[name=local_path]').fill('C:\\Work Space\\Project');
  await a.locator('#confirm').click();
  await device(a).getByRole('button',{name:'Grant access'}).click();
  assert.equal(await a.locator('input[name=scope]:checked').count(),1);
  const allScopes = a.getByRole('dialog').getByLabel('Select all permissions');
  await allScopes.check();
  assert.equal(await a.locator('input[name=scope]:not(:checked)').count(),0);
  assert.equal(await a.locator('[name=codex_device]').isChecked(),false);
  await allScopes.uncheck();
  assert.equal(await a.locator('input[name=scope]:checked').count(),1);
  await a.locator('[name=codex_device]').check();
  assert.equal(await a.locator('[name=hours]').isDisabled(),true);
  await a.locator('[value=claim]').check();
  await a.locator('#confirm').click();
  await a.locator('#reveal').waitFor();
  assert.equal(await a.locator('#issued').evaluate(el=>el.type==='password' && el.value.startsWith('wu2_')),true);
  await a.locator('#cancel').click();
  assert.equal(await a.locator('#issued').evaluate(el=>el.value.length),0);
  await b.locator('#refresh').click();
  await device(b).getByText(/领取任务/).waitFor();
  await device(b).getByText(/全部 Codex 对话.*直到撤销/).waitFor();
  assert.equal(await b.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
  const shots = process.env.WITCHUP_TEST_SETTINGS_SHOTS;
  if (shots) {
    await a.screenshot({path:shots+'/desktop.png',fullPage:true});
    await b.screenshot({path:shots+'/mobile.png',fullPage:true});
  }
  await device(b).getByRole('button',{name:'撤销令牌'}).click();
  await b.locator('#confirm').click();
  await device(b).locator('.grant').waitFor({state:'hidden'});
  await device(b).getByRole('button',{name:'撤销设备'}).click();
  await b.locator('#confirm').click();
  await device(b).waitFor({state:'hidden'});
  await a.locator('#refresh').click();
  await device(a).waitFor({state:'hidden'});
  assert.equal(await a.locator('.device').count(),originalCount);
  await b.locator('#sessions').getByRole('button',{name:'撤销'}).click();
  await b.locator('#sessions').getByRole('button',{name:'撤销'}).waitFor({state:'hidden'});
  await a.reload();
  await a.getByLabel('Owner password').waitFor();
  await b.reload();
  await b.getByRole('button',{name:'退出登录'}).click();
  await b.getByLabel('所有者口令').waitFor();
  if (process.env.WITCHUP_TEST_CALENDAR_BROWSER === '1') {
    const {testApp} = await import('./pwa.browser.mjs');
    await testApp(browsers[0], process.env.OWNER_TEST_ORIGIN, password);
  }
} finally {
  await Promise.all(browsers.map(browser=>browser.close()));
}
