import test from 'node:test';
import assert from 'node:assert/strict';
import {chromium} from 'playwright-core';
import {readFile} from 'node:fs/promises';
import {participantFixture} from './participant-fixture.ts';

test('React owner decision uses the local API at mobile and desktop widths',async t=>{
 const fixture=await participantFixture(t);
 const browser=await chromium.launch({channel:'msedge',headless:true});
 t.after(()=>browser.close());
 for(const width of [375,1280]){
  const ticket=await fixture.card('Owner decision '+width);
  const page=await browser.newPage({viewport:{width,height:800}});
  const failures:string[]=[];
  page.on('pageerror',err=>failures.push(err.message));
  page.setDefaultTimeout(5000);
  await page.route('http://127.0.0.1:3210/**',async route=>{
   const url=new URL(route.request().url());
   if(url.pathname==='/')return route.fulfill({contentType:'text/html',body:'<!doctype html><link rel="stylesheet" href="/live.css"><main></main>'});
   if(!['/assets/owner-panel.js','/locale.js','/locales.js','/live.css'].includes(url.pathname))return route.abort();
   await route.fulfill({contentType:url.pathname.endsWith('.css')?'text/css':'text/javascript',body:await readFile(new URL('../../web/dist'+url.pathname,import.meta.url))});
  });
  await page.exposeFunction('readDecision',async(path:string)=>(await fixture.ownerRead(path)).json());
  await page.exposeFunction('saveDecision',async(op:any)=>{
   const response=await fixture.write('POST',op.path,op.body,op.etag);
   assert.equal(response.statusCode,200,response.body);
  });
  await page.goto('http://127.0.0.1:3210/');
  await page.evaluate(async({id,width})=>{
   const load=(path:string)=>import(path);
   const {openPanel}=await load('/assets/owner-panel.js');
   const {t,setLocale}=await load('/locale.js');
   setLocale(width===375?'zh-CN':'en');
   const api={read:(window as any).readDecision,send:(window as any).saveDecision,
    operation:(method:string,path:string,body:object,etag:string)=>({method,path,body,etag})};
   const initial=(await api.read('/tickets/'+id+'/owner-decision')).data;
   openPanel({initial,api,t,message:String,onSaved:()=>{}});
  },{id:ticket.id,width});
  const dialog=page.locator('dialog');
  await dialog.locator('textarea').fill('Business decision');
  assert.equal(await dialog.locator('fieldset button').isDisabled(),true);
  assert.equal(await dialog.evaluate(el=>el.scrollWidth<=el.clientWidth),true);
  await dialog.locator('input').check();
  await dialog.locator('fieldset button').click();
  await dialog.locator('summary').filter({hasText:'owner.completed'}).waitFor();
  assert.equal((await fixture.ownerRead('/tickets/'+ticket.id)).json().data.state,'done');
  assert.deepEqual(failures,[]);
  await page.close();
 }
});
