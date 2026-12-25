package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"regexp"
	"strings"
	"time"
)

var sensitiveExcerpt = regexp.MustCompile(`(?i)(password|passwd|secret|bearer|token|api[_ -]?key|private key|密码|密钥|凭据|验证码|sk-|gh[pousr]_|github_pat_|[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}|[A-Za-z0-9_+/=-]{36,})`)

type excerpt struct {
	Text   string    `json:"text"`
	Before string    `json:"before,omitempty"`
	After  string    `json:"after,omitempty"`
	At     time.Time `json:"at"`
	Status string    `json:"status"`
}

func (q *Queries) ShareExcerpt(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	var d struct {
		excerpt
		ProjectReaders bool `json:"project_readers"`
	}
	dec := json.NewDecoder(strings.NewReader(string(in.Task)))
	dec.DisallowUnknownFields()
	if dec.Decode(&d) != nil || !d.ProjectReaders || d.At.IsZero() || strings.TrimSpace(d.Text) == "" || len(d.Text) > 4096 || len(d.Before)+len(d.After) > 2048 || sensitiveExcerpt.MatchString(d.Text+" "+d.Before+" "+d.After) {
		return Reply{}, nil, ErrInvalidCommand
	}
	switch d.Status {
	case "proposal", "objection", "decision", "correction", "unknown":
	default:
		return Reply{}, nil, ErrInvalidCommand
	}
	raw, _ := json.Marshal(d.excerpt)
	var id uuid.UUID
	err := q.db.QueryRow(ctx, `UPDATE idea_provenance SET excerpt=$6 WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND session_id=$4 AND idea_version=$5 AND removed_at IS NULL AND excerpt IS NULL AND availability='available' AND ticket_id IS NOT NULL AND speaker IN ('user','assistant') AND (speaker='user' OR $7 NOT IN ('decision','correction')) RETURNING id`, c.WorkspaceID, c.ProjectID, in.Object, *c.SessionID, in.Version, raw, d.Status).Scan(&id)
	if err != nil {
		return Reply{}, nil, err
	}
	body, err := json.Marshal(remote.Response{Session: *c.SessionID, State: in.Kind, Version: in.Version})
	return Reply{Status: 200, Body: body}, nil, err
}

func (q *Queries) IdeaEvidence(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var f struct {
		Question, Speaker string
		First             string `json:"first_message"`
		Last              string `json:"last_message"`
	}
	if json.Unmarshal(in.Task, &f) != nil || in.Object == uuid.Nil || in.Offset < 0 || len(f.Question) > 512 || strings.ContainsRune(f.Question+f.Speaker+f.First+f.Last, 0) {
		return nil, ErrInvalidCommand
	}
	var data json.RawMessage
	err := q.db.QueryRow(ctx, `WITH visible AS (
 SELECT id,provider,session_id,speaker,first_message,last_message,topic,idea_id,idea_version,replaces,availability,
 CASE WHEN availability='available' THEN excerpt END AS snapshot
 FROM idea_provenance WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND removed_at IS NULL
 ), matched AS (
 SELECT id FROM visible WHERE ($4='' OR speaker=$4) AND ($5='' OR first_message=$5) AND ($6='' OR last_message=$6)
 AND strpos(lower(concat_ws(' ',topic,snapshot->>'text',snapshot->>'before',snapshot->>'after')),lower($7))>0
 ), page AS (
 SELECT v.*,CASE WHEN snapshot IS NULL THEN 'unverified' WHEN EXISTS(SELECT FROM idea_provenance b WHERE b.workspace_id=$1 AND b.project_id=$2 AND b.replaces=v.id) THEN 'superseded' ELSE snapshot->>'status' END AS assessment
 FROM visible v WHERE (id IN (SELECT id FROM matched) OR replaces IN (SELECT id FROM matched)) AND ($4='' OR speaker=$4)
 ORDER BY snapshot->>'at' DESC NULLS LAST,id LIMIT 10 OFFSET $8
 ) SELECT jsonb_build_object('live_provider','unsupported','mode','authorized_snapshot','items',coalesce(jsonb_agg(page),'[]'),'snapshot_available',coalesce(bool_or(snapshot IS NOT NULL),false)) FROM page`, w, in.Project, in.Object, f.Speaker, f.First, f.Last, f.Question, in.Offset).Scan(&data)
	return data, err
}
