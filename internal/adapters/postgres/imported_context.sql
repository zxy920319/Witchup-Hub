-- Build from published revisions and immutable definitions. Never use a
-- historical session, workspace binding, or claim as current authority.
WITH RECURSIVE lineage(id,depth,path) AS (
 SELECT $3::uuid,0,ARRAY[$3::uuid]
 UNION ALL
 SELECT l.parent_ticket_id,a.depth+1,path||l.parent_ticket_id
 FROM lineage a JOIN legacy_ticket_links l ON l.ticket_id=a.id
 WHERE l.workspace_id=$1 AND l.project_id=$2 AND NOT l.parent_ticket_id=ANY(path)
), edits AS (/*board_edits*/), cards AS (
 SELECT a.depth,r.record t,e.ticket edited FROM lineage a JOIN legacy_records r
 ON r.workspace_id=$1 AND r.collection='tickets' AND r.source_id=a.id::text
 LEFT JOIN edits e ON e.ticket_id=a.id
 WHERE r.record->>'project_id'=$2::uuid::text
), specs AS (
 SELECT DISTINCT json_array_elements_text(t->'definition'->'spec_ids')::uuid id FROM cards
), published AS (
 SELECT d.kind,d.id,dr.revision,dr.body,dr.body_sha256 AS sha256
 FROM documents d JOIN document_revisions dr ON dr.workspace_id=d.workspace_id
 AND dr.project_id=d.project_id AND dr.document_id=d.id AND dr.revision=d.published
 WHERE d.workspace_id=$1 AND d.project_id=$2 AND NOT d.archived
), deps AS (
 SELECT v.id AS ticket_id, w.state, coalesce(f.id::text,c.source_id) AS completion_id,
 coalesce(f.payload->>'summary',c.record->>'summary') AS summary,
 c.record->'result'->>'result_commit' AS result_commit
 FROM cards a CROSS JOIN LATERAL json_array_elements_text(a.t->'definition'->'depends_on_ids') v(id)
 LEFT JOIN ticket_work w ON w.workspace_id=$1 AND w.project_id=$2 AND w.id=v.id::uuid
 LEFT JOIN legacy_records dt ON dt.workspace_id=$1 AND dt.collection='tickets'
 AND dt.source_id=v.id AND dt.record->>'project_id'=$2::uuid::text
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
 'ticket',coalesce(a.edited,json_build_object('id',w.id,'project_id',w.project_id,'key',a.t->>'key',
 'title',a.t->>'title','type',a.t->>'type','task_version',a.t->'task_version',
 'completion_gate',a.t->>'completion_gate','definition',a.t->'definition','work_branch',a.t->'work_branch')),
 'ancestors',coalesce((SELECT json_agg(json_build_object('ticket_id',t->>'id','definition',t->'definition',
 'task_version',t->'task_version') ORDER BY depth DESC) FROM cards WHERE depth>0),'[]'::json),
 'instruction',(SELECT row_to_json(i) FROM published i WHERE kind='instruction'),
 'specs',coalesce((SELECT json_agg(s ORDER BY s.id) FROM published s JOIN specs USING(id) WHERE s.kind='spec'),'[]'::json),
 'dependencies',coalesce((SELECT json_agg(d ORDER BY d.ticket_id) FROM deps d),'[]'::json),
 'repository',(SELECT record->'repository' FROM legacy_records WHERE workspace_id=$1 AND collection='projects' AND source_id=$2::uuid::text),
 'tool_manifest',(SELECT record FROM legacy_records WHERE workspace_id=$1 AND collection='tool_manifests' AND record->>'project_id'=$2::uuid::text),
 'leaf',NOT EXISTS(SELECT FROM legacy_ticket_links l WHERE l.workspace_id=$1 AND l.project_id=$2 AND l.parent_ticket_id=w.id),
 'ready',NOT (a.t->>'archived')::boolean AND NOT p.archived AND
 EXISTS(SELECT FROM published WHERE kind='instruction') AND
 NOT EXISTS(SELECT FROM specs x WHERE NOT EXISTS(SELECT FROM published y WHERE y.id=x.id AND y.kind='spec')) AND
 NOT EXISTS(SELECT FROM deps WHERE state IS DISTINCT FROM 'done' OR completion_id IS NULL)
 )::text
FROM cards a JOIN ticket_work w ON w.workspace_id=$1 AND w.project_id=$2 AND w.id=$3
JOIN projects p ON p.workspace_id=w.workspace_id AND p.id=w.project_id WHERE a.depth=0
