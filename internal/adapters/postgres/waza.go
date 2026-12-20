package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrPromptChanged = errors.New("prompt changed")

func (q *Queries) ChangePrompt(ctx context.Context, ws, id uuid.UUID, version int64, title, body string, remove bool) (Reply, []Message, error) {
	var tag pgconn.CommandTag
	var err error
	switch {
	case remove:
		tag, err = q.db.Exec(ctx, "DELETE FROM waza_prompts WHERE workspace_id=$1 AND id=$2 AND version=$3", ws, id, version)
	case version == 0:
		tag, err = q.db.Exec(ctx, "INSERT INTO waza_prompts(workspace_id,id,title,body,version) VALUES($1,$2,$3,$4,1) ON CONFLICT DO NOTHING", ws, id, title, body)
	default:
		tag, err = q.db.Exec(ctx, "UPDATE waza_prompts SET title=$4,body=$5,version=version+1,updated_at=now() WHERE workspace_id=$1 AND id=$2 AND version=$3", ws, id, version, title, body)
	}
	if err == nil && tag.RowsAffected() != 1 {
		err = ErrPromptChanged
	}
	return Reply{Status: 200, Body: []byte(`{"ok":true}`)}, nil, err
}
