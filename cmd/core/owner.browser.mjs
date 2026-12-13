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
  await b.getByRole('button',{name:'撤销'}).click();
  await b.getByRole('button',{name:'撤销'}).waitFor({state:'hidden'});
  await a.reload();
  await a.getByLabel('Owner password').waitFor();
  await b.reload();
  await b.getByRole('button',{name:'退出登录'}).click();
  await b.getByLabel('所有者口令').waitFor();
} finally {
  await Promise.all(browsers.map(browser=>browser.close()));
}
