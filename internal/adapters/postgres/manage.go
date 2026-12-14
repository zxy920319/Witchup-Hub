package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/remote"
	"strings"
)

func (q *Queries) ProjectHistory(ctx context.Context, w, p, s, id uuid.UUID) (json.RawMessage, error) {
	var raw json.RawMessage
	err := q.db.QueryRow(ctx, BoardView+`SELECT json_build_object(
 'revisions',(SELECT coalesce(json_agg(r ORDER BY revision DESC),'[]') FROM document_revisions r
 WHERE workspace_id=$1 AND project_id=$2 AND document_id=$4),
  'contributions',(SELECT coalesce(json_agg(json_build_object('ticket_id',x.ticket_id,'repository',er.payload->'git'->'Repository','target',er.payload->'git'->'Target','merge',m)),'[]')
 FROM executions x JOIN execution_results er ON (er.workspace_id,er.project_id,er.execution_id)=(x.workspace_id,x.project_id,x.id)
 CROSS JOIN LATERAL json_array_elements((er.payload->'git'->'Merges')::json) m
 WHERE x.workspace_id=$1 AND x.project_id=$2 AND ($4='00000000-0000-0000-0000-000000000000'::uuid OR x.ticket_id=$4)),
 'records',(SELECT coalesce(json_agg(r ORDER BY created_at),'[]') FROM project_records r WHERE workspace_id=$1 AND project_id=$2 AND ($4::uuid='00000000-0000-0000-0000-000000000000'::uuid OR id=$4) AND kind<>'attachment' AND (recipient IS NULL OR recipient=$3 OR session_id=$3)),
 'documents',(SELECT coalesce(json_agg(d),'[]') FROM documents d WHERE workspace_id=$1 AND project_id=$2 AND ($4='00000000-0000-0000-0000-000000000000'::uuid OR id=$4)),
 'tasks',(SELECT coalesce(json_agg(json_build_object('id',t.id,'version',t.row_version,'state',t.state,'title',coalesce(e.ticket->>'title',l.record->>'title',c.title))),'[]') FROM ticket_work t LEFT JOIN edits e ON e.ticket_id=t.id LEFT JOIN owner_captures c USING(workspace_id,project_id,id) LEFT JOIN legacy_records l ON l.workspace_id=$1 AND l.collection='tickets' AND l.source_id=t.id::text WHERE t.workspace_id=$1 AND t.project_id=$2 AND ($4='00000000-0000-0000-0000-000000000000'::uuid OR t.id=$4)),
 'sessions',(SELECT coalesce(json_agg(json_build_object('id',id,'ended_at',ended_at)),'[]') FROM collaboration_sessions WHERE workspace_id=$1 AND project_id=$2))`, w, p, s, id).Scan(&raw)
	return raw, err
}

func (q *Queries) ManageProject(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	w, p, s, id, v := c.WorkspaceID, c.ProjectID, *c.SessionID, in.Object, in.Version
	bad := func() (Reply, []Message, error) { return Reply{}, nil, ErrInvalidCommand }
	if id == uuid.Nil || v < 0 || strings.ContainsRune(in.Title+in.Summary+in.Source, 0) || len(in.Title) > 200 {
		return bad()
	}
	var locked uuid.UUID
	if err := q.db.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR UPDATE", w, p).Scan(&locked); err != nil {
		return Reply{}, nil, err
	}
	var err error
	var reply Reply
	switch in.Kind {
	case "publish_spec", "publish_instruction":
		if v == 0 || strings.TrimSpace(in.Summary) == "" || len(in.Summary) > 2048 || in.Title != "" || len(in.Task) != 0 {
			return bad()
		}
		// Check the stored kind under lock; a grant for one kind cannot publish the other.
		err = q.db.QueryRow(ctx, `SELECT id FROM documents WHERE workspace_id=$1 AND project_id=$2 AND id=$3
 AND kind=$4 AND row_version=$5 AND NOT archived AND body ~ '[^[:space:]]' FOR UPDATE`,
			w, p, id, strings.TrimPrefix(in.Kind, "publish_"), v).Scan(&locked)
		if err != nil {
			return Reply{}, nil, err
		}
		_, err = q.Publish(ctx, PublishParams{WorkspaceID: w, ProjectID: p, ID: id, RowVersion: v, ActorID: c.ActorID, ChangeNote: in.Summary})
	case "task":
		var e BoardEdit
		if json.Unmarshal(in.Task, &e) != nil || e.Archived != nil || e.Placement != nil || e.State != "" || e.Move || e.Parent != nil {
			return bad()
		}
		e.ID, e.Project, e.Request, e.Version, e.Create = id, p, c.Key, max(1, v), v == 0
		if !e.Valid() {
			return bad()
		}
		if e.Create {
			if err = q.CaptureBoardTask(ctx, w, c.ActorID, e); err != nil {
				return Reply{}, nil, err
			}
			v = 1
		}
		reply, _, err = q.ApplyBoardEdit(ctx, w, e)
	case "spec", "instruction":
		if in.Kind == "spec" && strings.TrimSpace(in.Title) == "" || in.Kind == "instruction" && in.Title != "" {
			return bad()
		}
		err = q.db.QueryRow(ctx, `WITH changed AS (UPDATE documents SET title=$5,body=$6,row_version=row_version+1 WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND kind=$4 AND row_version=$7 AND NOT archived RETURNING id),
 added AS (INSERT INTO documents(workspace_id,project_id,id,kind,title,body) SELECT $1,$2,$3,$4,$5,$6 WHERE $7=0 ON CONFLICT DO NOTHING RETURNING id)
 SELECT id FROM added UNION ALL SELECT id FROM changed`, w, p, id, in.Kind, in.Title, in.Summary, v).Scan(&locked)
	case "reference", "message", "receipt":
		var prior string
		var version int64
		var sender, recipient *uuid.UUID
		err = q.db.QueryRow(ctx, "SELECT kind,version,session_id,recipient FROM project_records WHERE workspace_id=$1 AND project_id=$2 AND id=$3 ORDER BY version DESC LIMIT 1", w, p, id).Scan(&prior, &version, &sender, &recipient)
		if err != nil && err != pgx.ErrNoRows {
			return Reply{}, nil, err
		}
		if version != v {
			return Reply{}, nil, pgx.ErrNoRows
		}
		switch in.Kind {
		case "message":
			if v != 0 || strings.TrimSpace(in.Summary) == "" {
				return bad()
			}
			recipient = &in.Recipient
			if err = q.db.QueryRow(ctx, "SELECT id FROM collaboration_sessions WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND ended_at IS NULL FOR SHARE", w, p, *recipient).Scan(&locked); err != nil {
				return Reply{}, nil, err
			}
		case "receipt":
			if prior != "message" || recipient == nil || *recipient != s {
				return bad()
			}
			recipient = sender
		case "reference":
			if v != 0 && prior != "reference" || strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Source) == "" {
				return bad()
			}
		}
		_, err = q.db.Exec(ctx, "INSERT INTO project_records(workspace_id,project_id,id,version,kind,actor_id,session_id,recipient,title,body,source) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)", w, p, id, v+1, in.Kind, c.ActorID, s, recipient, in.Title, in.Summary, in.Source)
	default:
		return bad()
	}
	if err != nil {
		return Reply{}, nil, err
	}
	reply.Status = 200
	reply.Body, _ = json.Marshal(remote.Response{Session: s, State: in.Kind, Version: v + 1})
	return reply, nil, nil
}
