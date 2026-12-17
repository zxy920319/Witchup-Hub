package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"net/url"
	"strings"
)

type IdeaLink struct {
	Kind    string    `json:"kind"`
	Target  uuid.UUID `json:"target"`
	Label   string    `json:"label,omitempty"`
	Address string    `json:"address,omitempty"`
	Remove  bool      `json:"remove,omitempty"`
}

func (q *Queries) changeLink(ctx context.Context, c Command, v IdeaView, l IdeaLink) error {
	w, p, id, t := c.WorkspaceID, c.ProjectID, v.ID, l.Target
	if t == uuid.Nil || id == t {
		return ErrInvalidCommand
	}
	if l.Remove {
		tag, err := q.db.Exec(ctx, `UPDATE idea_links SET until_version=$5 WHERE workspace_id=$1 AND src=$2 AND kind=$3 AND target=$4 AND until_version IS NULL AND (project_id=$6 OR kind IN ('related','derived','part'))`, w, id, l.Kind, t, v.Version, p)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidCommand
		}
		return nil
	}
	var valid bool
	var err error
	switch l.Kind {
	case "project":
		valid = t == p
	case "related", "derived", "part":
		err = q.db.QueryRow(ctx, `SELECT EXISTS(SELECT FROM ideas WHERE workspace_id=$1 AND id=$2)
 AND NOT EXISTS(SELECT FROM idea_links WHERE workspace_id=$1 AND src=$2 AND kind='related' AND target=$3 AND $4::text='related' AND until_version IS NULL)`, w, t, id, l.Kind).Scan(&valid)
		if err == nil && valid && l.Kind != "related" {
			err = q.db.QueryRow(ctx, `WITH RECURSIVE reach(x) AS (SELECT $2::uuid UNION SELECT target FROM idea_links JOIN reach ON src=x WHERE workspace_id=$1 AND kind IN ('derived','part') AND until_version IS NULL)
 SELECT NOT EXISTS(SELECT FROM reach WHERE x=$3)`, w, t, id).Scan(&valid)
		}
	case "spec", "ticket", "conversation":
		query := map[string]string{"spec": "documents WHERE kind='spec' AND NOT archived AND ", "ticket": "ticket_work WHERE ", "conversation": "collaboration_sessions WHERE "}[l.Kind]
		err = q.db.QueryRow(ctx, "SELECT EXISTS(SELECT FROM "+query+"workspace_id=$1 AND project_id=$2 AND id=$3)", w, p, t).Scan(&valid)
	case "outcome", "source":
		valid = strings.TrimSpace(l.Label) != ""
	default:
		return ErrInvalidCommand
	}
	if err != nil {
		return err
	}
	if !valid {
		return ErrInvalidCommand
	}
	if l.Address != "" {
		u, e := url.Parse(l.Address)
		if e != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return ErrInvalidCommand
		}
	}
	tag, err := q.db.Exec(ctx, `INSERT INTO idea_links(workspace_id,src,kind,target,project_id,label,address,since_version) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT DO NOTHING`, w, id, l.Kind, t, p, l.Label, l.Address, v.Version)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return ErrInvalidCommand
	}
	return nil
}

// References stay outside shared snapshots. A session must select their project.
func (q *Queries) IdeaLinks(ctx context.Context, w, p, id uuid.UUID) (json.RawMessage, error) {
	var data json.RawMessage
	err := q.db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(x ORDER BY kind,target),'[]') FROM (
 SELECT kind,src,target,label,address,since_version FROM idea_links
 WHERE workspace_id=$1 AND until_version IS NULL AND
 ((src=$2 AND (project_id=$3 OR kind IN ('project','related','derived','part'))) OR
 (target=$2 AND kind IN ('related','derived','part')))
 ) x`, w, id, p).Scan(&data)
	return data, err
}
