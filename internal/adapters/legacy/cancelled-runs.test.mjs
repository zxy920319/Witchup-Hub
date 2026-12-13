import test from 'node:test';
import assert from 'node:assert/strict';
import {cancelledRuns} from './migration-history.mjs';

test('offline cancellation requires the last owner decision and unchanged assignment', () => {
  const close = {sequence:2, project_id:'p', object_id:'t', actor_id:'o',
    created_at:'2026-01-02T00:00:00Z', action:'assessment.user_closed'};
  close.payload = {source:'owner', actor_id:'o', task_version:3, created_at:close.created_at,
    reason:'duplicate', verification_source:'owner_confirmed'};
  const p = {
    tickets:[{id:'t', project_id:'p', state:'cancelled', active_execution_id:'e',
      assignment_epoch:1, task_version:3, session_id:'s', assignee:{kind:'agent',id:'a'}}],
    principals:[{id:'o',kind:'owner'}], sessions:[{id:'s',agent_id:'a',project_id:'p'}],
    hierarchy_events:[{object_id:'t',sequence:3,action:'context.invalidated'},close],
    executions:[{id:'e',ticket_id:'t',actor_id:'a',state:'active',assignment_epoch:1,
      started_at:'2026-01-01T00:00:00Z'}]
  };
  const original = structuredClone(p);
  assert.deepEqual([...cancelledRuns(p)], ['e']);
  assert.deepEqual(p,original);
  for (const change of [
    x => x.hierarchy_events.pop(),
    x => x.hierarchy_events.push({object_id:'t',sequence:4,action:'ticket.reopened'}),
    x => x.hierarchy_events[1].payload.reason = ' ',
    x => x.hierarchy_events[1].payload.verification_source = 'agent',
    x => x.hierarchy_events[1].project_id = 'other',
    x => x.principals[0].kind = 'agent',
    x => x.sessions[0].agent_id = 'other',
    x => x.tickets[0].task_version++,
    x => x.tickets[0].assignment_epoch++,
    x => x.tickets[0].active_execution_id = 'other',
    x => x.executions[0].actor_id = 'other',
    x => x.executions[0].started_at = '2026-01-03T00:00:00Z'
  ]) {
    const copy = structuredClone(p);
    change(copy);
    assert.equal(cancelledRuns(copy).size,0,String(change));
  }
});
