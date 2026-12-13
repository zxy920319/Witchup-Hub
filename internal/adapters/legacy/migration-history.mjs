export const offlineLimit = 64 * 1024 * 1024;

// The old owner close path could leave an active pointer. Only tolerate
// that exact history during offline validation. Never rewrite a source row.
export function cancelledRuns(payload) {
  const owners = new Set(payload.principals.filter(p => p.kind === 'owner').map(p => p.id));
  const sessions = new Map(payload.sessions.map(s => [s.id, s]));
  const tickets = new Map(payload.tickets.map(t => [t.id, t]));
  const latest = new Map();
  for (const event of payload.hierarchy_events) {
    if (event.action === 'context.invalidated') continue;
    const prev = latest.get(event.object_id);
    if (!prev || prev.sequence < event.sequence) latest.set(event.object_id, event);
  }
  const allowed = new Set();
  for (const run of payload.executions) {
    const t = tickets.get(run.ticket_id);
    if (run.state !== 'active' || run.ended_at != null || t?.state !== 'cancelled' ||
        t.active_execution_id !== run.id || t.assignment_epoch !== run.assignment_epoch ||
        t.assignee?.kind !== 'agent' || t.assignee.id !== run.actor_id) continue;
    const s = sessions.get(t.session_id);
    const event = latest.get(t.id);
    if (!s || s.project_id !== t.project_id || s.agent_id !== run.actor_id ||
        event?.action !== 'assessment.user_closed' || event.project_id !== t.project_id ||
        !owners.has(event.actor_id)) continue;
    const d = event.payload;
    if (d.source === 'owner' && d.verification_source === 'owner_confirmed' &&
        d.task_version === t.task_version && d.actor_id === event.actor_id &&
        d.created_at === event.created_at && Date.parse(event.created_at) >= Date.parse(run.started_at) &&
        typeof d.reason === 'string' && d.reason.trim()) allowed.add(run.id);
  }
  return allowed;
}

// Only the offline migration supplies this projection. Leave the source
// event untouched. An explicit but unknown session must still fail closed.
export function historicalClaims(payload) {
  const tickets = new Map(payload.tickets.map(t => [t.id, t]));
  const sessions = new Map(payload.sessions.map(s => [s.id, s]));
  // Export builds principals after assignment history. The import pass
  // has the complete principal inventory and also verifies actor kind.
  const principals = new Map(payload.principals.map(p => [p.id, p.kind]));
  const executions = new Map();
  for (const e of payload.executions) {
    const key = e.ticket_id + '/' + e.assignment_epoch;
    // Multiple runs in this epoch cannot establish a unique claim.
    executions.set(key, executions.has(key) ? null : e);
  }
  // A later claim can link an additional participant without reassigning
  // the ticket. Compare the initial binding by sequence, not array order.
  const first = new Map();
  for (const event of payload.hierarchy_events) {
    if (!['ticket.claimed','execution.handed_off','execution.started'].includes(event.action)) continue;
    const key = event.object_id + '/' + event.payload.assignment_epoch;
    first.set(key,Math.min(first.get(key) ?? Infinity,event.sequence));
  }
  return event => {
    const detail = event.payload;
    const owner = detail.source === 'owner';
    if (event.action !== 'ticket.claimed' || (!owner && detail.source !== 'session') ||
        event.actor_id !== detail.actor_id ||
        (principals.size > 0 && principals.get(event.actor_id) !== (owner ? 'owner' : 'agent')) ||
        !Number.isSafeInteger(detail.assignment_epoch)) return;
    const t = tickets.get(event.object_id);
    if (!t || t.project_id !== event.project_id || detail.assignment_epoch > t.assignment_epoch) return;
    const key = event.object_id + '/' + detail.assignment_epoch;
    const explicit = detail.target_session_id ?? detail.session_id;
    if (explicit != null) {
      const session = sessions.get(explicit);
      if (!session || session.project_id !== t.project_id ||
          (detail.session_id != null && detail.session_id !== explicit) ||
          (!owner && event.actor_id !== session.agent_id)) return;
      if (first.get(key) === event.sequence && t.assignment_epoch === detail.assignment_epoch &&
          (t.session_id !== explicit || t.assignee?.kind !== 'agent' || t.assignee.id !== session.agent_id)) return;
      return explicit;
    }
    if (!owner || first.get(key) !== event.sequence) return;
    const e = executions.get(key);
    const s = sessions.get(e?.session_id);
    if (!e || !s || s.project_id !== t.project_id ||
        t.assignment_epoch !== detail.assignment_epoch || t.session_id !== s.id ||
        t.assignee?.kind !== 'agent' || t.assignee.id !== s.agent_id || e.actor_id !== s.agent_id ||
        !(Date.parse(e.started_at) >= Date.parse(event.created_at))) return;
    return s.id;
  };
}

// Extend only the historical action that actually emitted each field.
// Retain the closed payload schema for every other event and the live API.
export function migrationSchemas(base) {
  const schemas = structuredClone(base);
  const uuid = {type:'string',format:'uuid'};
  const hierarchy = schemas.ExportHierarchyEvent;
  const identity = schemas.ExportIdentityEvent;
  function extend(schema, variants) {
    const original = schema.properties.payload;
    let fallback = {properties:{payload:original}};
    for (const [action, fields] of Object.entries(variants)) {
      const properties = {...original.properties,...fields};
      fallback = {
        if:{properties:{action:{const:action}}},
        then:{properties:{payload:{...original,properties}}},
        else:fallback
      };
    }
    schema.properties.payload = {type:'object'};
    schema.allOf = [...(schema.allOf ?? []),fallback];
  }
  extend(hierarchy,{
    'tickets.reordered':{
      board_column:schemas.ExportTicket.properties.board_column,
      ordered_ids:{type:'array',maxItems:5000,items:uuid,uniqueItems:true}
    },
    'maintenance.stale_execution_pointer_repaired':{
      request_id:uuid, before:uuid, after:{type:'null'},
      stopped_execution_state:{const:'stopped'}, backup_file:{type:'string',maxLength:1024},
      source:{const:'user_authorized_maintenance'}
    }
  });
  extend(identity,{
    'codex.permissions_updated':{
      scopes:{type:'array',uniqueItems:true,items:{enum:['read','plan:write','claim','execution:start',
        'execution:report','execution:complete','project:create','instruction:publish','review:write']}}
    }
  });
  return schemas;
}
