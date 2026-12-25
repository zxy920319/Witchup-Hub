package postgres

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
)

type IdeaSource struct {
	Idea                                             uuid.UUID  `json:"idea_id"`
	Session                                          uuid.UUID  `json:"session_id"`
	Ticket                                           *uuid.UUID `json:"ticket_id,omitempty"`
	Spec                                             *uuid.UUID `json:"spec_id,omitempty"`
	Revision                                         *int64     `json:"spec_revision,omitempty"`
	Replaces                                         *uuid.UUID `json:"replaces,omitempty"`
	First                                            string     `json:"first_message"`
	Last                                             string     `json:"last_message"`
	Topic, Speaker, Provider, Availability, Relation string
}

func (q *Queries) ChangeSource(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	fail := func(err error) (Reply, []Message, error) { return Reply{}, nil, err }
	w, p, id := c.WorkspaceID, c.ProjectID, in.Object
	if id == uuid.Nil || in.Version < 1 {
		return fail(ErrInvalidCommand)
	}
	if in.Kind == "idea_untrace" {
		tag, err := q.db.Exec(ctx, `UPDATE idea_provenance SET excerpt=NULL,removed_at=now(),removed_by=$4 WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND idea_version=$5 AND removed_at IS NULL`, w, p, id, c.ActorID, in.Version)
		if err != nil {
			return fail(err)
		}
		if tag.RowsAffected() != 1 {
			return fail(pgx.ErrNoRows)
		}
	} else {
		var s IdeaSource
		dec := json.NewDecoder(strings.NewReader(string(in.Task)))
		dec.DisallowUnknownFields()
		if dec.Decode(&s) != nil || s.Session != *c.SessionID || (s.Spec == nil) != (s.Revision == nil) || (s.Relation == "supersedes") != (s.Replaces != nil) {
			return fail(ErrInvalidCommand)
		}
		for _, value := range []string{s.First, s.Last, s.Topic, s.Provider} {
			if strings.TrimSpace(value) == "" || len(value) > 256 {
				return fail(ErrInvalidCommand)
			}
		}
		switch s.Relation {
		case "produced", "cites", "adds", "supersedes":
		default:
			return fail(ErrInvalidCommand)
		}
		switch s.Speaker {
		case "user", "assistant", "mixed", "tool":
		default:
			return fail(ErrInvalidCommand)
		}
		switch s.Availability {
		case "unknown", "available", "deleted", "unsupported", "unavailable":
		default:
			return fail(ErrInvalidCommand)
		}
		var version int64
		if err := q.db.QueryRow(ctx, "SELECT version FROM ideas WHERE workspace_id=$1 AND id=$2 FOR UPDATE", w, s.Idea).Scan(&version); err != nil {
			return fail(err)
		}
		if version != in.Version {
			return fail(IdeaConflict{version})
		}
		var ticketVersion *int64
		if s.Ticket != nil {
			if err := q.db.QueryRow(ctx, "SELECT row_version FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$3 FOR SHARE", w, p, s.Ticket).Scan(&ticketVersion); err != nil {
				return fail(err)
			}
		}
		if s.Spec != nil {
			var ok bool
			if err := q.db.QueryRow(ctx, "SELECT true FROM document_revisions WHERE workspace_id=$1 AND project_id=$2 AND document_id=$3 AND revision=$4", w, p, s.Spec, s.Revision).Scan(&ok); err != nil {
				return fail(err)
			}
		}
		if s.Replaces != nil {
			var prior uuid.UUID
			if err := q.db.QueryRow(ctx, "SELECT id FROM idea_provenance WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND idea_id=$4 AND removed_at IS NULL FOR UPDATE", w, p, s.Replaces, s.Idea).Scan(&prior); err != nil {
				return fail(err)
			}
		}
		tag, err := q.db.Exec(ctx, `INSERT INTO idea_provenance(workspace_id,project_id,id,idea_id,idea_version,topic,session_id,provider,first_message,last_message,speaker,availability,relation,ticket_id,ticket_version,spec_id,spec_revision,replaces,created_by)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19) ON CONFLICT DO NOTHING`, w, p, id, s.Idea, version, s.Topic, s.Session, s.Provider, s.First, s.Last, s.Speaker, s.Availability, s.Relation, s.Ticket, ticketVersion, s.Spec, s.Revision, s.Replaces, c.ActorID)
		if err != nil {
			return fail(err)
		}
		if tag.RowsAffected() != 1 {
			return fail(pgx.ErrNoRows)
		}
	}
	receipt, _ := json.Marshal(map[string]any{"id": id, "idea_version": in.Version})
	body, err := json.Marshal(remote.Response{Session: *c.SessionID, State: in.Kind, Version: in.Version, Context: receipt})
	return Reply{Status: 200, Body: body}, nil, err
}

func (q *Queries) IdeaSources(ctx context.Context, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var f struct {
		From    string
		History bool
	}
	if json.Unmarshal(in.Task, &f) != nil || in.Offset < 0 || in.Object == uuid.Nil {
		return nil, ErrInvalidCommand
	}
	col := map[string]string{"idea": "idea_id", "session": "session_id", "ticket": "ticket_id", "spec": "spec_id", "source": "id"}[f.From]
	if col == "" {
		return nil, ErrInvalidCommand
	}
	var data json.RawMessage
	err := q.db.QueryRow(ctx, `WITH visible AS (
 SELECT a.*,EXISTS(SELECT FROM idea_provenance b WHERE b.workspace_id=a.workspace_id AND b.project_id=a.project_id AND b.replaces=a.id AND b.removed_at IS NULL) superseded
 FROM idea_provenance a WHERE workspace_id=$1 AND project_id=$2 AND `+col+`=$3 AND (removed_at IS NULL OR $4)
 ORDER BY created_at DESC,id LIMIT 25 OFFSET $5)
 SELECT jsonb_build_object('source',CASE WHEN count(*)>0 THEN 'known' ELSE 'unknown' END,
 'items',coalesce(jsonb_agg(to_jsonb(visible)-'excerpt' ORDER BY created_at DESC,id),'[]')) FROM visible`, w, in.Project, in.Object, f.History, in.Offset).Scan(&data)
	return data, err
}

// DiscussionTask runs in the same command transaction and receipt as task creation.
func (q *Queries) DiscussionTask(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	var d struct {
		Ticket  json.RawMessage `json:"ticket"`
		Trace   uuid.UUID       `json:"trace_id"`
		Version int64           `json:"idea_version"`
		Source  json.RawMessage `json:"source"`
		Reason  string          `json:"reason"`
	}
	dec := json.NewDecoder(strings.NewReader(string(in.Task)))
	dec.DisallowUnknownFields()
	var edit BoardEdit
	if in.Version != 0 || dec.Decode(&d) != nil || strings.TrimSpace(d.Reason) == "" || len(d.Reason) > 1024 || json.Unmarshal(d.Ticket, &edit) != nil || edit.State != "" || edit.Archived != nil || len(edit.Reopen) > 0 {
		return Reply{}, nil, ErrInvalidCommand
	}
	var source IdeaSource
	dec = json.NewDecoder(strings.NewReader(string(d.Source)))
	dec.DisallowUnknownFields()
	if dec.Decode(&source) != nil || source.Ticket != nil || source.Replaces != nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	source.Ticket = &in.Object
	source.Session = *c.SessionID
	raw, _ := json.Marshal(source)
	in.Kind = "task"
	in.Task = d.Ticket
	reply, msg, err := q.ManageProject(ctx, c, in)
	if err != nil {
		return Reply{}, nil, err
	}
	_, _, err = q.ChangeSource(ctx, c, remote.Request{Kind: "idea_trace", Object: d.Trace, Version: d.Version, Task: raw})
	if err != nil {
		return Reply{}, nil, err
	}
	var res remote.Response
	if err = json.Unmarshal(reply.Body, &res); err != nil {
		return Reply{}, nil, err
	}
	res.Context, _ = json.Marshal(map[string]any{"idea_id": source.Idea, "idea_version": d.Version, "trace_id": d.Trace, "reason": d.Reason})
	reply.Body, err = json.Marshal(res)
	return reply, msg, err
}
