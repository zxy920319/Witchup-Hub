import { chromium } from 'playwright-core';
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';

const password = readFileSync(0,'utf8');
const url = process.env.OWNER_TEST_ORIGIN + '/owner/';
const browsers = [];
try {
  for (const width of [1440,390]) {
    const browser = await chromium.launch({channel:'msedge',headless:true});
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
  const originalCount = await a.locator('.device').count();
  const device = page => page.locator('.device').filter({hasText:'Studio PC'});
  await a.locator('#add').click();
  await a.locator('[name=label]').fill('Studio PC');
  await a.locator('[name=native_id]').fill('b121d1a7-6c77-4ab8-a617-360a6f34ba55');
  await a.locator('[name=local_path]').fill('C:\\Work Space\\Project');
  await a.locator('#confirm').click();
  await device(a).getByRole('button',{name:'Grant access'}).click();
  assert.equal(await a.locator('input[name=scope]:checked').count(),1);
  await a.locator('[value=claim]').check();
  await a.locator('#confirm').click();
  await a.locator('#reveal').waitFor();
  assert.equal(await a.locator('#issued').evaluate(el=>el.type==='password' && el.value.startsWith('wu2_')),true);
  await a.locator('#cancel').click();
  assert.equal(await a.locator('#issued').evaluate(el=>el.value.length),0);
  await b.locator('#refresh').click();
  await device(b).getByText(/领取任务/).waitFor();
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
} finally {
  await Promise.all(browsers.map(browser=>browser.close()));
}
