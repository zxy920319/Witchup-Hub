import {test} from 'node:test';
import assert from 'node:assert/strict';
import {renderAssessment,renderTicketProgress} from '../src/assessment.js';
import {setLocale} from '../src/locale.js';
setLocale('en');
const ticket={id:'owned',state:'in_progress'};
const assessment={required:5,passed:3,waived:1,criteria:[{id:'A',text:'Proof <script>',required:true,status:'pass',evidence:'Commit proof',session_id:'source-session'}],remaining_gates:['MERGE_CONFIRMATION_REQUIRED'],disposition:'active'};
test('native labelled progress counts only passed required criteria and keeps waivers and merge distinct',()=>{
 const html=renderAssessment(ticket,assessment);assert.match(html,/<progress[^>]+value="3"[^>]+max="5"/);assert.match(html,/label[^>]+for=/);assert.match(html,/3 \/ 5/);assert.match(html,/1 waived/);assert.match(html,/merge/i);assert.ok(!html.includes('<script>'));assert.match(html,/source-session/);
});
test('zero criteria and user-closed unfinished tickets never imply accepted success',()=>{
 const zero=renderAssessment(ticket,{...assessment,required:0,passed:0});assert.ok(!zero.includes('100%'));assert.ok(!zero.includes('<progress'));
 const closed=renderAssessment({...ticket,state:'cancelled'},{...assessment,criteria:[...assessment.criteria,{id:'B',text:'Original pending',required:true,status:'unverified'}],disposition:'user_closed',user_close:{reason:'User stopped scope'}});assert.match(closed,/Closed by user/);assert.match(closed,/3 \/ 5/);assert.match(closed,/User stopped scope/);assert.ok(closed.includes('<s>Original pending</s>'));assert.match(closed,/Completed 3 · Removed from scope 2 · To do 0/);assert.doesNotMatch(renderAssessment(ticket,assessment),/<s>/);
});

test('progress uses its recorded session provenance even when execution response omits session_id',()=>{
 const entries=[{execution_id:'e1',session_id:'s1',summary:'First writer',created_at:'2026-12-10T10:00:00Z'},{execution_id:'e2',session_id:'s2',summary:'Second writer',created_at:'2026-12-10T10:01:00Z'}];const html=renderTicketProgress(entries,[{id:'e1'},{id:'e2'}],[{id:'s1',native_session_id:'native-one'},{id:'s2',native_session_id:'native-two'}]);assert.match(html,/native-one/);assert.match(html,/native-two/);
});
