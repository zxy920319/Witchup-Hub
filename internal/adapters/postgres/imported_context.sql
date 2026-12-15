-- Build from published revisions and immutable definitions. Never use a
-- historical session, workspace binding, or claim as current authority.
WITH RECURSIVE edits AS (/*board_edits*/), board_links AS (/*board_links*/), lineage(id,depth,path) AS (
 SELECT $3::uuid,0,ARRAY[$3::uuid]
 UNION ALL
 SELECT l.parent_ticket_id,a.depth+1,path||l.parent_ticket_id
 FROM lineage a JOIN board_links l ON l.ticket_id=a.id
 WHERE l.workspace_id=$1 AND l.project_id=$2 AND NOT l.parent_ticket_id=ANY(path)
), cards AS (
 SELECT a.depth,coalesce(e.ticket,r.record,json_build_object('id',a.id,'title',cap.title,'type',cap.task_type,'completion_gate','work_completed')) t,e.ticket edited,
 r.record original,cap.id IS NOT NULL native FROM lineage a LEFT JOIN legacy_records r
 ON r.workspace_id=$1 AND r.collection='tickets' AND r.source_id=a.id::text AND r.record->>'project_id'=$2::uuid::text
 LEFT JOIN owner_captures cap ON cap.workspace_id=$1 AND cap.project_id=$2 AND cap.id=a.id
 LEFT JOIN edits e ON e.ticket_id=a.id
 WHERE r.source_id IS NOT NULL OR (cap.id IS NOT NULL AND (a.depth>0 OR e.ticket IS NOT NULL OR EXISTS(SELECT FROM board_links WHERE parent_ticket_id=a.id)))
), specs AS (
 SELECT DISTINCT json_array_elements_text(nullif((t->'definition'->'spec_ids')::text,'null')::json)::uuid id FROM cards
), published AS (
 SELECT d.kind,d.id,dr.revision,dr.body,dr.body_sha256 AS sha256
 FROM documents d JOIN document_revisions dr ON dr.workspace_id=d.workspace_id
 AND dr.project_id=d.project_id AND dr.document_id=d.id AND dr.revision=d.published
 WHERE d.workspace_id=$1 AND d.project_id=$2 AND NOT d.archived
), deps AS (
 SELECT v.id AS ticket_id, w.state, CASE WHEN NOT EXISTS(SELECT FROM outstanding_defects d WHERE d.workspace_id=$1 AND d.project_id=$2 AND d.ticket_id=w.id) THEN
 CASE WHEN grp.is_group THEN CASE WHEN w.state='done' THEN coalesce(g.id::text,pa.id::text,cl.source_id) END
 ELSE coalesce(f.id::text,c.source_id) END END AS completion_id,
 CASE WHEN grp.is_group THEN g.summary ELSE coalesce(f.payload->>'summary',c.record->>'summary') END AS summary,
 CASE WHEN grp.is_group THEN g.git->>'Result' ELSE coalesce(f.payload->>'result_commit',c.record->'result'->>'result_commit') END AS result_commit
 FROM cards a CROSS JOIN LATERAL json_array_elements_text(nullif((a.t->'definition'->'depends_on_ids')::text,'null')::json) v(id)
 LEFT JOIN ticket_work w ON w.workspace_id=$1 AND w.project_id=$2 AND w.id=v.id::uuid
 LEFT JOIN legacy_records dt ON dt.workspace_id=$1 AND dt.collection='tickets'
 AND dt.source_id=v.id AND dt.record->>'project_id'=$2::uuid::text
 -- A reopened group must never inherit an earlier leaf result or closure.
 CROSS JOIN LATERAL (SELECT EXISTS(SELECT FROM board_links l WHERE l.workspace_id=$1
 AND l.project_id=$2 AND l.parent_ticket_id=w.id) AS is_group) grp
 LEFT JOIN group_decisions g ON g.workspace_id=$1 AND g.project_id=$2 AND g.ticket_id=w.id AND g.version=w.row_version
 LEFT JOIN imported_parent_acceptances pa ON pa.workspace_id=$1 AND pa.project_id=$2 AND pa.ticket_id=w.id AND pa.previous_version=w.row_version-1
 LEFT JOIN legacy_records cl ON cl.workspace_id=$1 AND cl.collection='closures'
 AND cl.source_id=dt.record->>'current_closure_id' AND cl.record->>'ticket_id'=v.id
 AND cl.record->>'valid'='true' AND dt.record->>'closure_valid'='true'
 AND dt.record->>'row_version'=w.row_version::text
 LEFT JOIN legacy_records c ON c.workspace_id=$1 AND c.collection='completions'
 AND c.source_id=dt.record->>'current_completion_id' AND c.record->>'ticket_id'=v.id
 AND c.record->>'task_version'=dt.record->>'task_version'
 AND dt.record->'attention'->>'kind'='none'
 LEFT JOIN LATERAL (
 SELECT r.id,r.payload FROM execution_results r JOIN executions e
 ON e.workspace_id=r.workspace_id AND e.project_id=r.project_id AND e.id=r.execution_id
 WHERE e.workspace_id=$1 AND e.project_id=$2 AND e.ticket_id=w.id AND e.state='completed'
 ORDER BY r.recorded_at DESC,r.id LIMIT 1
 ) f ON true
 WHERE a.depth=0
)
SELECT w.state,w.row_version,
 json_build_object(
 'inherited_target',(SELECT coalesce(nullif(t->>'work_branch',''),nullif(t->>'target_branch','')) FROM cards WHERE depth>0 AND coalesce(nullif(t->>'work_branch',''),nullif(t->>'target_branch','')) IS NOT NULL ORDER BY depth LIMIT 1),
 'ticket',(SELECT CASE WHEN change.target IS NULL THEN original ELSE jsonb_set(original::jsonb,'{target_branch}',to_jsonb(change.target))::json END FROM (SELECT coalesce(a.edited,json_build_object('id',w.id,'project_id',w.project_id,'key',a.t->>'key',
 'title',a.t->>'title','type',a.t->>'type','task_version',a.t->'task_version',
 'completion_gate',a.t->>'completion_gate','definition',a.t->'definition','target_branch',a.t->'target_branch','work_branch',a.t->'work_branch')) original) source LEFT JOIN LATERAL (SELECT target FROM run_events WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND target IS NOT NULL ORDER BY version DESC LIMIT 1) change ON true),
 'ancestors',coalesce((SELECT json_agg(json_build_object('ticket_id',t->>'id','definition',t->'definition',
 'task_version',t->'task_version') ORDER BY depth DESC) FROM cards WHERE depth>0),'[]'::json),
 'instruction',(SELECT row_to_json(i) FROM published i WHERE kind='instruction'),
 'specs',coalesce((SELECT json_agg(s ORDER BY s.id) FROM published s JOIN specs USING(id) WHERE s.kind='spec'),'[]'::json),
 'dependencies',coalesce((SELECT json_agg(d ORDER BY d.ticket_id) FROM deps d),'[]'::json),
 'repository',(SELECT CASE WHEN e.version>0 THEN json_build_object('canonical_url',e.canonical_url,'integration_branch',e.integration_branch,'version',e.version,'aliases',COALESCE((SELECT aliases FROM project_repository_settings m WHERE (m.workspace_id,m.project_id,m.version)=(e.workspace_id,e.project_id,e.version)),''),'merge_method',COALESCE((SELECT strategy FROM project_repository_settings m WHERE (m.workspace_id,m.project_id,m.version)=(e.workspace_id,e.project_id,e.version)),(SELECT merge_method FROM repository_bindings b WHERE (b.workspace_id,b.project_id,b.revision)=(e.workspace_id,e.project_id,e.binding_revision)),'merge')) ELSE l.record->'repository' END FROM effective_repositories e LEFT JOIN legacy_records l ON l.workspace_id=e.workspace_id AND l.collection='projects' AND l.source_id=e.project_id::text WHERE e.workspace_id=$1 AND e.project_id=$2),
 'tool_manifest',(SELECT record FROM legacy_records WHERE workspace_id=$1 AND collection='tool_manifests' AND record->>'project_id'=$2::uuid::text),
 'leaf',NOT EXISTS(SELECT FROM board_links l WHERE l.workspace_id=$1 AND l.project_id=$2 AND l.parent_ticket_id=w.id),
 'ready',NOT EXISTS(SELECT FROM cards ca WHERE ca.edited->>'board_archive'='true') AND NOT coalesce((a.original->>'archived')::boolean,false)
 AND (NOT a.native OR EXISTS(SELECT FROM board_links WHERE parent_ticket_id=w.id) OR (coalesce((a.t->>'prepared')::boolean,false) AND (a.t->>'type'='general' OR (a.t->>'type'='code' AND EXISTS(SELECT FROM active_repository_bindings b WHERE b.workspace_id=$1 AND b.project_id=$2)))))
 AND NOT EXISTS(SELECT FROM cards ca JOIN ticket_work tw ON tw.workspace_id=$1 AND tw.project_id=$2 AND tw.id=(ca.t->>'id')::uuid WHERE ca.depth>0 AND (tw.state IN ('done','cancelled') OR coalesce((ca.original->>'archived')::boolean,false))) AND NOT p.archived AND
 EXISTS(SELECT FROM published WHERE kind='instruction') AND
 NOT EXISTS(SELECT FROM specs x WHERE NOT EXISTS(SELECT FROM published y WHERE y.id=x.id AND y.kind='spec')) AND
 NOT EXISTS(SELECT FROM deps WHERE state IS DISTINCT FROM 'done' OR completion_id IS NULL)
 )::text,
 CASE WHEN EXISTS(SELECT FROM board_links WHERE parent_ticket_id=w.id) THEN (
   SELECT encode(sha256(convert_to(json_agg(json_build_array(c.child_id,c.outcome,t.row_version) ORDER BY c.child_id)::text,'UTF8')),'hex')
   FROM (/*child_results*/) c JOIN ticket_work t ON t.workspace_id=$1 AND t.project_id=$2 AND t.id=c.child_id::uuid
 ) END
FROM cards a JOIN ticket_work w ON w.workspace_id=$1 AND w.project_id=$2 AND w.id=$3
JOIN projects p ON p.workspace_id=w.workspace_id AND p.id=w.project_id WHERE a.depth=0
