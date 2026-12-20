import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

test("push with no Hub window displays count only and click opens the inbox",async()=>{
 const code=readFileSync(new URL("../src/app-sw.js",import.meta.url),"utf8");
 const listeners={};let popup,opened,finished;
 const self={navigator:{language:"zh"},addEventListener:(name,fn)=>listeners[name]=fn,
 registration:{showNotification:async(name,options)=>popup={name,...options}},
 clients:{matchAll:async()=>[],openWindow:async url=>opened=url}};
 vm.runInNewContext(code.slice(code.indexOf("// Only a count"),code.indexOf("const cacheName")),{self,URL});
 const waitUntil=p=>finished=p;
 listeners.push({data:{json:()=>({count:2,title:"private text"})},waitUntil});
 await finished;
 assert.equal(popup.name,"WuMode Hub");
 assert.equal(popup.tag,"witchup-inbox");
 assert.equal(popup.body,"有 2 条新通知");
 listeners.notificationclick({notification:{close(){}},waitUntil});
 await finished;assert.equal(opened,"/app/#notifications");
});
