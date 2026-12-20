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

// ChangeCombo replaces the ordered references in the caller's command transaction.
func (q *Queries) ChangeCombo(ctx context.Context, ws, id uuid.UUID, version int64, title string, steps []uuid.UUID, remove bool) (Reply, []Message, error) {
	var tag pgconn.CommandTag
	var err error
	switch {
	case remove:
		tag, err = q.db.Exec(ctx, "DELETE FROM waza_combos WHERE workspace_id=$1 AND id=$2 AND version=$3", ws, id, version)
	case version == 0:
		tag, err = q.db.Exec(ctx, "INSERT INTO waza_combos(workspace_id,id,title,version) VALUES($1,$2,$3,1) ON CONFLICT DO NOTHING", ws, id, title)
	default:
		tag, err = q.db.Exec(ctx, "UPDATE waza_combos SET title=$4,version=version+1,updated_at=now() WHERE workspace_id=$1 AND id=$2 AND version=$3", ws, id, version, title)
	}
	if err == nil && tag.RowsAffected() != 1 {
		err = ErrPromptChanged
	}
	if err == nil && !remove && version > 0 {
		_, err = q.db.Exec(ctx, "DELETE FROM waza_steps WHERE workspace_id=$1 AND combo_id=$2", ws, id)
	}
	if err == nil && !remove {
		_, err = q.db.Exec(ctx, `INSERT INTO waza_steps(workspace_id,combo_id,position,prompt_id)
 SELECT $1,$2,ordinality,prompt FROM unnest($3::uuid[]) WITH ORDINALITY AS s(prompt,ordinality)`, ws, id, steps)
	}
	return Reply{Status: 200, Body: []byte(`{"ok":true}`)}, nil, err
}
