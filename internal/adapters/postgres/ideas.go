package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/idea"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"strings"
	"time"
)

type IdeaConflict struct {
	Version int64 `json:"version"`
}

func (e IdeaConflict) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"version": e.Version, "content_version": e.Version, "write_outcome": "conflict"})
}
func (e IdeaConflict) Error() string { return "idea version conflict" }

type IdeaView struct {
	idea.Record
	Context  idea.Context `json:"context"`
	LastNote *idea.Note   `json:"last_note,omitempty"`
	ID       uuid.UUID    `json:"id"`
	Version  int64        `json:"version"`
	Summary  string       `json:"summary"`
	Tags     []string     `json:"tags"`
	Pinned   bool         `json:"pinned"`
}

func (q *Queries) ReadIdea(ctx context.Context, w, id uuid.UUID) (IdeaView, error) {
	var v IdeaView
	err := q.db.QueryRow(ctx, "SELECT data FROM ideas WHERE workspace_id=$1 AND id=$2", w, id).Scan(&v)
	return v, err
}

type IdeaPatch struct {
	Link           *IdeaLink
	Note           *idea.Note
	Original       *string
	Title, Summary *string
	Status         *idea.Status
	Tags           *[]string
	Pinned         *bool
}

func (q *Queries) WriteIdea(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	fail := func(err error) (Reply, []Message, error) { return Reply{}, nil, err }
	var patch IdeaPatch
	decoder := json.NewDecoder(strings.NewReader(string(in.Task)))
	decoder.DisallowUnknownFields()
	if in.Object == uuid.Nil || decoder.Decode(&patch) != nil || in.Version < 0 || patch == (IdeaPatch{}) {
		return fail(ErrInvalidCommand)
	}
	w, id := c.WorkspaceID, in.Object
	if patch.Link != nil {
		// Serialize graph validation across projects before taking any Idea row lock.
		if _, err := q.db.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 58))", w.String()); err != nil {
			return fail(err)
		}
	}
	var v IdeaView
	event := "MetadataUpdated"
	if in.Version == 0 {
		if patch.Original == nil || patch.Status != nil {
			return fail(ErrInvalidCommand)
		}
		record, err := idea.Capture(*patch.Original, "")
		if err != nil {
			return fail(ErrInvalidCommand)
		}
		v = IdeaView{Record: record, ID: id, Tags: []string{}}
		event = "Created"
	} else {
		if patch.Original != nil {
			return fail(ErrInvalidCommand)
		}
		err := q.db.QueryRow(ctx, "SELECT data FROM ideas WHERE workspace_id=$1 AND id=$2 FOR UPDATE", w, id).Scan(&v)
		if err != nil {
			return fail(err)
		}
		if v.Version != in.Version {
			return fail(IdeaConflict{v.Version})
		}
	}
	if patch.Title != nil {
		v.Title = strings.TrimSpace(*patch.Title)
		if v.Title == "" {
			return fail(ErrInvalidCommand)
		}
	}
	if patch.Tags != nil {
		v.Tags = *patch.Tags
	}
	if patch.Pinned != nil {
		v.Pinned = *patch.Pinned
	}
	if patch.Summary != nil {
		v.Summary = *patch.Summary
	}
	if patch.Status != nil {
		if v.SetStatus(*patch.Status) != nil {
			return fail(ErrInvalidCommand)
		}
		event = "StatusChanged"
	}
	v.Version++
	v.LastNote = nil
	if patch.Note != nil {
		note := *patch.Note
		note.Version = v.Version
		if note.Occurred.IsZero() {
			note.Occurred = time.Now().UTC()
		}
		updated, e := v.Context.Apply(note, v.Version)
		if e != nil {
			return fail(ErrInvalidCommand)
		}
		v.Context = updated
		if note.Kind != "withdraw" {
			note = updated[len(updated)-1]
		}
		v.LastNote = &note
		event = note.Kind
	}
	if patch.Link != nil {
		event = "Linked"
		if patch.Link.Remove {
			event = "Unlinked"
		} else if patch.Link.Kind == "outcome" {
			event = "Outcome"
		}
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fail(err)
	}
	if in.Version == 0 {
		tag, e := q.db.Exec(ctx, "INSERT INTO ideas(workspace_id,id,version,data) VALUES($1,$2,1,$3) ON CONFLICT DO NOTHING", w, id, data)
		if e != nil {
			return fail(e)
		}
		if tag.RowsAffected() == 0 {
			current, e := q.ReadIdea(ctx, w, id)
			if e != nil {
				return fail(e)
			}
			return fail(IdeaConflict{current.Version})
		}
	} else {
		_, err = q.db.Exec(ctx, "UPDATE ideas SET data=$3,version=$4,updated_at=clock_timestamp() WHERE workspace_id=$1 AND id=$2", w, id, data, v.Version)
		if err != nil {
			return fail(err)
		}
	}
	if patch.Link != nil {
		if err = q.changeLink(ctx, c, v, *patch.Link); err != nil {
			return fail(err)
		}
	}
	_, err = q.db.Exec(ctx, "INSERT INTO idea_events(workspace_id,idea_id,version,id,actor_id,session_id,kind,snapshot) VALUES($1,$2,$3,$4,$5,$6,$7,$8)", w, id, v.Version, c.Key, c.ActorID, c.SessionID, event, data)
	if err != nil {
		return fail(err)
	}
	var session uuid.UUID
	if c.SessionID != nil {
		session = *c.SessionID
	}
	body, err := json.Marshal(remote.Response{ContentVersion: v.Version, WriteOutcome: "effective", Session: session, State: in.Kind, Version: v.Version, Context: data})
	return Reply{Status: 200, Body: body}, nil, err
}

func (q *Queries) ActiveIdeaProject(ctx context.Context, w, p uuid.UUID) error {
	var id uuid.UUID
	return q.db.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR SHARE", w, p).Scan(&id)
}
