-- name: MemoryActiveSnapshot :one
SELECT s.id, s.commit_sha, s.config_digest
FROM memory_source_state st JOIN memory_snapshots s
 ON (s.workspace_id,s.source_id,s.id)=(st.workspace_id,st.source_id,st.active_snapshot)
WHERE st.workspace_id=$1 AND st.source_id=$2 AND s.completed_at IS NOT NULL
 AND s.commit_sha=st.target_commit AND s.config_digest=st.target_config;
