package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
)

// Agent catalog edits cannot replace the owner's field definitions or values.
func (q *Queries) LabelCatalog(ctx context.Context, w, p uuid.UUID) (json.RawMessage, int64, error) {
	var labels json.RawMessage
	var version int64
	err := q.db.QueryRow(ctx, `SELECT coalesce(b.data->'Labels','[]'::jsonb),coalesce(b.version,0)
 FROM projects p LEFT JOIN board_properties b ON b.project_id=p.id AND b.workspace_id=p.workspace_id
 WHERE p.workspace_id=$1 AND p.id=$2 AND NOT p.archived`, w, p).Scan(&labels, &version)
	return labels, version, err
}

func (q *Queries) SetLabelCatalog(ctx context.Context, cmd Command, version int64, labels json.RawMessage) (Reply, []Message, error) {
	var next int64
	err := q.db.QueryRow(ctx, `INSERT INTO board_properties AS b(workspace_id,project_id,version,data)
 SELECT workspace_id,id,1,jsonb_build_object('Labels',$3::jsonb,'Fields','[]'::jsonb,'Values','{}'::jsonb)
 FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived
 AND ($4::bigint=0 OR EXISTS(SELECT FROM board_properties WHERE workspace_id=$1 AND project_id=$2 AND version=$4))
 ON CONFLICT(workspace_id,project_id) DO UPDATE SET data=jsonb_set(b.data,'{Labels}',$3::jsonb),version=b.version+1
 WHERE b.version=$4 RETURNING version`, cmd.WorkspaceID, cmd.ProjectID, labels, version).Scan(&next)
	if err != nil {
		return Reply{}, nil, err
	}
	body, _ := json.Marshal(remote.Response{Session: *cmd.SessionID, Version: next})
	return Reply{Status: 200, Body: body}, nil, nil
}
