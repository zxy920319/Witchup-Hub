package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zxy920319/witchup/internal/core/calendar"
	"github.com/zxy920319/witchup/internal/remote"
	"time"
)

// Queue partitions include personal reminders. Scope by both owner and item.
func (q *Queries) ProjectCalendar(ctx context.Context, w, p, item uuid.UUID) (json.RawMessage, error) {
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `SELECT coalesce(json_agg(entries),'[]') FROM (
 SELECT i.id,i.kind,i.title,i.time_zone,i.local_start,i.local_end,i.all_day,i.recurrence,i.archived,i.row_version,
 (SELECT json_agg(json_build_object('id',r.id,'due',r.scheduled_at,'state',j.state,'attempts',j.attempts,'version',j.version,'occurrence',r.occurrence_id) ORDER BY r.id)
 FROM calendar_reminders r JOIN outbox_jobs j ON j.workspace_id=r.workspace_id AND j.project_id=$2 AND j.topic='calendar.reminder' AND j.delivery_key=r.id::text
 WHERE r.workspace_id=i.workspace_id AND r.owner_id=i.owner_id AND r.item_id=i.id AND r.channel IN ('local-preview','messenger')) AS reminders
 FROM calendar_items i JOIN projects p ON p.workspace_id=i.workspace_id AND p.id=i.project_id AND NOT p.archived
 JOIN actors a ON a.workspace_id=p.workspace_id AND a.id=i.owner_id AND a.role='owner' AND NOT a.disabled
 WHERE i.workspace_id=$1 AND i.project_id=$2 AND ($3::uuid='00000000-0000-0000-0000-000000000000' OR i.id=$3)
 ORDER BY i.local_start,i.id) entries`, w, p, item).Scan(&result)
	return result, err
}

func (q *Queries) ManageCalendar(ctx context.Context, c Command, in remote.Request) (Reply, []Message, error) {
	var owner uuid.UUID
	w, p, id := c.WorkspaceID, c.ProjectID, in.Object
	if id == uuid.Nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	err := q.db.QueryRow(ctx, `SELECT a.id FROM projects p JOIN actors a ON a.workspace_id=p.workspace_id WHERE p.workspace_id=$1 AND p.id=$2 AND NOT p.archived AND a.role='owner' AND NOT a.disabled FOR SHARE`, w, p).Scan(&owner)
	if err != nil {
		return Reply{}, nil, err
	}
	var data struct {
		calendar.Entry
		Due                  time.Time
		Reminder, Occurrence uuid.UUID
		JobVersion           int64
	}
	if len(in.Task) > 0 && json.Unmarshal(in.Task, &data) != nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	out := remote.Response{Session: *c.SessionID, State: in.Kind, Version: in.Version}
	if in.Kind != "create_entry" {
		var v int64
		err = q.db.QueryRow(ctx, `SELECT row_version FROM calendar_items WHERE workspace_id=$1 AND project_id=$2 AND owner_id=$3 AND id=$4 AND NOT archived FOR UPDATE`, w, p, owner, id).Scan(&v)
		if err != nil {
			return Reply{}, nil, err
		}
		if v != in.Version {
			return Reply{}, nil, pgx.ErrNoRows
		}
	}
	var messages []Message
	switch in.Kind {
	case "create_entry", "edit_entry":
		if data.Entry.Validate() != nil {
			return Reply{}, nil, ErrInvalidCommand
		}
		change := CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: id, ProjectID: pgtype.UUID{Valid: true, Bytes: p}, Entry: data.Entry}
		var row CalendarItem
		if in.Kind == "create_entry" {
			row, err = q.AddEntry(ctx, change)
		} else {
			row, err = q.ChangeEntry(ctx, change, in.Version)
		}
		out.Version = row.RowVersion
	case "cancel_entry":
		_, err = q.ArchiveCalendarItem(ctx, ArchiveCalendarItemParams{WorkspaceID: w, OwnerID: owner, ID: id, RowVersion: in.Version})
		out.Version++
	case "edit_reminder", "cancel_reminder", "create_reminder":
		if in.Kind != "create_reminder" {
			var old uuid.UUID
			err = q.db.QueryRow(ctx, `UPDATE outbox_jobs j SET state='dead',version=version+1 FROM calendar_reminders r
 WHERE j.workspace_id=$1 AND j.project_id=$2 AND r.workspace_id=$1 AND r.owner_id=$3 AND r.item_id=$4 AND r.id=$5 AND r.channel='local-preview'
 AND j.topic='calendar.reminder' AND j.delivery_key=r.id::text AND j.version=$6 AND j.state='pending' RETURNING r.id`, w, p, owner, id, data.Reminder, data.JobVersion).Scan(&old)
			if err != nil {
				return Reply{}, nil, err
			}
		}
		if in.Kind == "cancel_reminder" {
			break
		}
		if data.Due.IsZero() {
			return Reply{}, nil, ErrInvalidCommand
		}
		r := Reminder{WorkspaceID: w, ProjectID: p, OwnerID: owner, ItemID: id, OccurrenceID: data.Occurrence, Channel: "local-preview", Rule: "absolute", Due: data.Due.UTC().Truncate(time.Microsecond)}
		version, e := r.target(ctx, q.db)
		if e != nil {
			return Reply{}, nil, e
		}
		key := uuid.New()
		_, err = q.CreateCalendarReminder(ctx, CreateCalendarReminderParams{WorkspaceID: w, OwnerID: owner, ItemID: id, ID: key, OccurrenceID: pgtype.UUID{Valid: data.Occurrence != uuid.Nil, Bytes: data.Occurrence}, Rule: r.Rule, Channel: r.Channel, ScheduledAt: optionalTime(r.Due)})
		payload, e := json.Marshal(scheduledReminder{r, key, version})
		if e != nil {
			return Reply{}, nil, e
		}
		messages = []Message{{Topic: reminderTopic, DeliveryKey: key.String(), Due: r.Due, Deadline: r.Due.Add(24 * time.Hour), MaxAttempts: 3, Payload: payload}}
		out.Context, _ = json.Marshal(map[string]uuid.UUID{"reminder": key})
	default:
		return Reply{}, nil, ErrInvalidCommand
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && (pe.Code == "23505" || pe.Code == "23503") {
		err = pgx.ErrNoRows
	}
	if err != nil {
		return Reply{}, nil, err
	}
	body, err := json.Marshal(out)
	return Reply{Status: 200, Body: body}, messages, err
}
