import assert from "node:assert/strict";
import test from "node:test";
import {resolveDecision} from "../src/owner-recovery.js";
const op={path:"/tickets/m6/owner-decision",body:JSON.stringify({signature:"review",reason:"accepted",delegate_session_id:null}),key:"fixed"};
const data={id:"m6",state:"done",closure_valid:true,assessment:{disposition:"owner_completed"},history:[{action:"owner.completed",decision:JSON.parse(op.body)}]};
test("lost response is reconciled from the exact owner decision",async()=>{
 let sends=0;
 const api={send:async()=>{sends++;throw Error("lost")},read:async()=>({data})};
 assert.equal(await resolveDecision(api,op,false),data);
 assert.equal(await resolveDecision(api,op,true),data);
 assert.equal(sends,1);
});
test("different evidence cannot confirm a write; retry retains the same key",async()=>{
 const sent=[];
 const api={send:async x=>{sent.push(x);throw Error("lost")},read:async()=>({data:{...data,history:[]}})};
 await assert.rejects(resolveDecision(api,op,false));
 await assert.rejects(resolveDecision(api,op,true));
 assert.deepEqual(sent,[op,op]);
 api.read=async()=>{throw Error("offline")};
 await assert.rejects(resolveDecision(api,op,true));
 assert.equal(sent.length,2);
});
