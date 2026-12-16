-- name: RegisterSession :one
INSERT INTO collaboration_sessions(workspace_id,project_id,id,actor_id,device_id,profile_id,native_id,binding_id)
SELECT i.workspace_id,b.project_id,sqlc.arg(id)::uuid,i.actor_id,i.device_id,i.id,sqlc.arg(native_id)::text,b.id
FROM agent_instances i
JOIN actors a ON a.workspace_id=i.workspace_id AND a.id=i.actor_id
JOIN execution_devices d ON d.workspace_id=i.workspace_id AND d.id=i.device_id
JOIN workspace_bindings b ON b.workspace_id=i.workspace_id AND b.device_id=i.device_id
WHERE i.workspace_id=sqlc.arg(workspace_id) AND b.project_id=sqlc.arg(project_id)
  AND i.actor_id=sqlc.arg(actor_id) AND i.device_id=sqlc.arg(device_id)
  AND i.id=sqlc.arg(profile_id) AND b.id=sqlc.arg(binding_id)
  AND NOT a.disabled AND d.revoked_at IS NULL
FOR SHARE OF a,d RETURNING *;

-- name: GetSession :one
SELECT * FROM collaboration_sessions WHERE workspace_id=$1 AND project_id=$2 AND id=$3;

-- name: endSession :one
UPDATE collaboration_sessions SET ended_at=clock_timestamp()
WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND ended_at IS NULL RETURNING *;

-- name: stopSessionWork :exec
WITH stopped AS (
    UPDATE executions AS e SET state='stopped',ended_at=clock_timestamp()
    WHERE e.workspace_id=$1 AND e.project_id=$2 AND e.session_id=$3 AND e.state='active'
)
UPDATE ticket_work AS t SET session_id=NULL,row_version=t.row_version+1,assignment_epoch=t.assignment_epoch+1
WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.session_id=$3 AND t.state NOT IN ('done','cancelled');

-- name: RegisterTicket :exec
INSERT INTO ticket_work(workspace_id,project_id,id) VALUES ($1,$2,$3);

-- name: GetWork :one
SELECT * FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3;

-- name: ClaimTicket :one
UPDATE ticket_work AS t SET session_id=s.id, row_version=t.row_version+1, assignment_epoch=t.assignment_epoch+1
FROM (
    SELECT cs.workspace_id,cs.project_id,cs.id FROM live_device_sessions cs
    WHERE cs.workspace_id=$1 AND cs.project_id=$2 AND cs.id=sqlc.arg(session_id)
    FOR SHARE
) s
WHERE t.workspace_id=s.workspace_id AND t.project_id=s.project_id AND t.id=sqlc.arg(ticket_id)
  AND t.row_version=sqlc.arg(expected_version) AND t.session_id IS NULL AND t.state IN ('todo','in_progress')
  AND NOT (t.state='in_progress' AND EXISTS (
      SELECT FROM owner_board_moves m
      WHERE (m.workspace_id,m.project_id,m.ticket_id,m.state)
          = (t.workspace_id,t.project_id,t.id,t.state)
        AND (m.version=t.row_version OR EXISTS (
          SELECT FROM context_snapshots snap JOIN command_receipts cr
          ON cr.workspace_id=snap.workspace_id AND cr.project_id=snap.project_id AND cr.etag=snap.id::text
          WHERE (snap.workspace_id,snap.project_id,snap.ticket_id)=(t.workspace_id,t.project_id,t.id)
          AND cr.operation IN ('POST /app/board/edit/'||t.id::text,'POST /remote/v1/manage/task/'||t.id::text)
          AND (snap.canonical_json::json->'ticket'->>'board_row_version')::bigint=t.row_version
          AND (snap.canonical_json::json->'ticket'->>'board_state_version')::bigint=m.version
        ))
  ))
RETURNING t.*;

-- name: StartExecution :one
WITH started AS (
    UPDATE ticket_work AS t SET state='in_progress',row_version=t.row_version+1
    WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=sqlc.arg(ticket_id)
      AND t.row_version=sqlc.arg(expected_version) AND t.state IN ('todo','in_progress')
      AND t.session_id=sqlc.arg(session_id)::uuid
      AND NOT EXISTS (
          SELECT 1 FROM executions e
          WHERE (e.workspace_id,e.project_id,e.ticket_id)=(t.workspace_id,t.project_id,t.id)
            AND e.session_id=t.session_id AND e.state='active'
      )
      AND EXISTS (
          SELECT 1 FROM live_device_sessions s
          WHERE s.workspace_id=t.workspace_id AND s.project_id=t.project_id
            AND s.id=t.session_id FOR SHARE
      )
    RETURNING t.*
)
INSERT INTO executions(workspace_id,project_id,id,ticket_id,session_id,assignment_epoch,snapshot_id,workspace_report)
SELECT workspace_id,project_id,sqlc.arg(execution_id),id,session_id,assignment_epoch,sqlc.arg(snapshot_id),sqlc.arg(workspace_report)
FROM started RETURNING *;

-- name: GetExecution :one
SELECT * FROM executions WHERE workspace_id=$1 AND project_id=$2 AND id=$3;

-- name: lockLiveSession :one
SELECT s.id FROM live_device_sessions s
WHERE s.workspace_id=$1 AND s.project_id=$2 AND s.id=$3
FOR SHARE;

-- name: submitResult :one
WITH finished AS (
    UPDATE executions AS e SET state='completed',ended_at=clock_timestamp()
    WHERE e.workspace_id=$1 AND e.project_id=$2 AND e.id=sqlc.arg(execution_id)
      AND e.session_id=sqlc.arg(session_id) AND e.state='active'
      AND EXISTS (
          SELECT 1 FROM ticket_work t WHERE t.workspace_id=e.workspace_id AND t.project_id=e.project_id
            AND t.id=e.ticket_id AND t.session_id=e.session_id AND t.assignment_epoch=e.assignment_epoch
            AND t.state='in_progress' FOR UPDATE
      )
    RETURNING e.*
), completed AS (
    UPDATE ticket_work AS t SET state='done',row_version=t.row_version+1
    FROM finished AS f WHERE t.workspace_id=f.workspace_id AND t.project_id=f.project_id AND t.id=f.ticket_id
)
INSERT INTO execution_results(workspace_id,project_id,id,execution_id,payload)
SELECT workspace_id,project_id,sqlc.arg(result_id),id,sqlc.arg(payload) FROM finished RETURNING *;

-- name: GetResult :one
SELECT * FROM execution_results WHERE workspace_id=$1 AND project_id=$2 AND id=$3;

-- name: RecordReceipt :one
INSERT INTO receipts(workspace_id,project_id,id,execution_id,kind,evidence)
VALUES ($1,$2,$3,$4,$5,$6) RETURNING *;

-- name: ListReceipts :many
SELECT * FROM receipts WHERE workspace_id=$1 AND project_id=$2 AND execution_id=$3 ORDER BY recorded_at,id;

-- name: RecordRetrospective :exec
INSERT INTO retrospectives(workspace_id,project_id,id,revision,actor_id,report)
VALUES ($1,$2,$3,$4,$5,$6);

-- name: GetRetrospective :one
SELECT * FROM retrospectives WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND revision=$4;

-- name: RecordAttachment :exec
INSERT INTO attachments(workspace_id,project_id,id,actor_id,filename,media_type,byte_count,sha256)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8);

-- name: GetAttachment :one
SELECT * FROM attachments WHERE workspace_id=$1 AND project_id=$2 AND id=$3;

-- name: AuditAfter :many
SELECT * FROM audit_events WHERE workspace_id=$1 AND project_id=$2 AND position>$3 ORDER BY position LIMIT $4;

-- name: RemoteContext :one
SELECT t.state,t.row_version,c.id AS snapshot_id,c.canonical_json
FROM ticket_work t JOIN context_snapshots c ON (c.workspace_id,c.project_id,c.ticket_id)=(t.workspace_id,t.project_id,t.id)
WHERE t.workspace_id=$1 AND t.project_id=$2 AND t.id=$3
ORDER BY c.created_at DESC,c.id DESC LIMIT 1;

-- name: RecordProgress :one
INSERT INTO remote_progress(workspace_id,project_id,execution_id,request_id,summary)
SELECT e.workspace_id,e.project_id,e.id,sqlc.arg(request_id)::uuid,sqlc.arg(summary)::text
FROM executions e JOIN ticket_work t ON (t.workspace_id,t.project_id,t.id)=(e.workspace_id,e.project_id,e.ticket_id)
JOIN live_device_sessions s ON (s.workspace_id,s.project_id,s.id)=(e.workspace_id,e.project_id,e.session_id)
WHERE e.workspace_id=sqlc.arg(workspace_id) AND e.project_id=sqlc.arg(project_id)
 AND e.id=sqlc.arg(execution_id) AND e.session_id=sqlc.arg(session_id)
 AND e.snapshot_id=sqlc.arg(snapshot_id) AND e.ticket_id=sqlc.arg(ticket_id) AND e.state='active' AND t.state='in_progress'
 AND t.assignment_epoch=e.assignment_epoch AND t.session_id=e.session_id
 AND t.row_version=sqlc.arg(expected_version)
FOR SHARE RETURNING execution_id;
