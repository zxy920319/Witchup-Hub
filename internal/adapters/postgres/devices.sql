-- name: RegisterDevice :one
INSERT INTO execution_devices(workspace_id,id,label,public_id)
VALUES ($1,$2,$3,$4) RETURNING *;

-- name: RegisterAgentInstance :one
INSERT INTO agent_instances(workspace_id,device_id,id,actor_id,provider,profile_label)
VALUES ($1,$2,$3,$4,$5,$6) RETURNING *;

-- name: BindWorkspace :one
INSERT INTO workspace_bindings(workspace_id,project_id,device_id,id,local_path,branch,worktree)
VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING *;

-- name: ResolveNativeSession :one
SELECT s.id AS session_id, s.actor_id, s.binding_id, i.provider, i.profile_label,
       b.local_path, b.branch, b.worktree
FROM live_device_sessions s
JOIN agent_instances i ON i.workspace_id=s.workspace_id AND i.device_id=s.device_id
    AND i.id=s.profile_id AND i.actor_id=s.actor_id
JOIN workspace_bindings b ON b.workspace_id=s.workspace_id AND b.project_id=s.project_id
    AND b.device_id=s.device_id AND b.id=s.binding_id
WHERE s.workspace_id=$1 AND s.project_id=$2 AND s.device_id=$3 AND s.profile_id=$4
    AND s.native_id=$5 AND s.actor_id=$6;

-- name: ObserveDevice :one
UPDATE execution_devices SET last_seen_at=clock_timestamp()
WHERE workspace_id=$1 AND id=$2 AND revoked_at IS NULL
RETURNING *;
