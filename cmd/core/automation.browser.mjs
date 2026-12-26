import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {chromium} from "playwright-core";

const {origin,password,project,ticket,completed,waiting}=JSON.parse(readFileSync(0,"utf8"));
const browser=await chromium.launch({channel:process.platform==="win32"?"msedge":"chrome",headless:true});
try {
  const page=await browser.newPage({locale:"en-GB",ignoreHTTPSErrors:true,viewport:{width:1440,height:840}});
  page.setDefaultTimeout(9000);
  await page.goto(origin+"/owner/");
  await page.getByLabel("Owner password").fill(password);
  await page.getByRole("button",{name:"Sign in"}).click();
  await page.getByText("This browser",{exact:false}).first().waitFor();
  await page.goto(origin+"/app/#board?project="+project+"&ticket="+ticket);
  const toggle=page.getByRole("button",{name:"Activity & execution"});
  await toggle.waitFor();
  if (await toggle.getAttribute("aria-expanded")==="false") await toggle.click();
  const panel=page.locator(".automation-runs");
  await panel.locator("summary").click();
  await panel.locator('[data-run="'+completed+'"]').click();
  await panel.getByText("Run · "+completed,{exact:false}).first().waitFor();
  await panel.getByRole("link",{name:/Reviewed/}).waitFor();
  await panel.locator('[data-run="'+waiting+'"]').click();
  await panel.getByRole("button",{name:"Stop remaining steps"}).click();
  await panel.getByRole("heading",{name:"Cancelled"}).waitFor();
  await page.setViewportSize({width:390,height:844});
  await panel.waitFor();
  await panel.locator('[data-run="'+completed+'"]').click();
  await panel.getByRole("link",{name:/Reviewed/}).waitFor();
  assert.ok(await panel.evaluate(el=>el.scrollWidth<=el.clientWidth+1));
}finally{await browser.close()}
