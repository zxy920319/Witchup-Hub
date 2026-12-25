package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/calendar"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"time"
)

// ReminderDeliverySQL projects the latest attempt, never the message payload.
// Both calendar queries bind $4 to this Core process's consumer state.
const ReminderDeliverySQL = `json_build_object(
 'channel',r.channel,'consumer',CASE WHEN r.channel='local-preview' THEN 'none'
 WHEN $4::boolean THEN 'messenger_running' ELSE 'not_running_here' END,
 'device_visibility','unknown','deadline',j.deadline,
 'last_attempt',(SELECT json_build_object('number',a.attempt,'started_at',a.started_at,'finished_at',a.finished_at,
 'outcome',CASE WHEN a.outcome='sending' AND j.lease_until<=now() THEN 'unknown' ELSE a.outcome END,
 'receipt',nullif(a.receipt,'')) FROM calendar_delivery_attempts a WHERE a.job_id=j.id AND a.attempt=j.attempts))`

// Queue partitions include personal reminders. Scope by both owner and item.
func (q *Queries) ProjectCalendar(ctx context.Context, w, p, item uuid.UUID, running bool) (json.RawMessage, error) {
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `SELECT coalesce(json_agg(entries),'[]') FROM (
 SELECT i.id,i.kind,i.title,i.time_zone,i.local_start,i.local_end,i.all_day,i.recurrence,i.archived,i.row_version,
 (SELECT json_agg(json_build_object('id',r.id,'due',r.scheduled_at,'state',j.state,'attempts',j.attempts,'version',j.version,'occurrence',r.occurrence_id,'delivery',`+ReminderDeliverySQL+`) ORDER BY r.id)
 FROM calendar_reminders r JOIN outbox_jobs j ON j.workspace_id=r.workspace_id AND j.project_id=$2 AND j.topic='calendar.reminder' AND j.delivery_key=r.id::text
 WHERE r.workspace_id=i.workspace_id AND r.owner_id=i.owner_id AND r.item_id=i.id AND r.channel IN ('local-preview','messenger')) AS reminders
 FROM calendar_items i JOIN projects p ON p.workspace_id=i.workspace_id AND p.id=i.project_id AND NOT p.archived
 JOIN actors a ON a.workspace_id=p.workspace_id AND a.id=i.owner_id AND a.role='owner' AND NOT a.disabled
 WHERE i.workspace_id=$1 AND i.project_id=$2 AND ($3::uuid='00000000-0000-0000-0000-000000000000' OR i.id=$3)
 ORDER BY i.local_start,i.id) entries`, w, p, item, running).Scan(&result)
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
		Due                     time.Time
		Reminder, Occurrence    uuid.UUID
		JobVersion, SlotVersion int64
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
	case "move_occurrence", "complete_occurrence", "skip_occurrence":
		if data.Occurrence == uuid.Nil || data.SlotVersion < 1 {
			return Reply{}, nil, ErrInvalidCommand
		}
		item, e := q.LockSeries(ctx, LockSeriesParams{WorkspaceID: w, OwnerID: owner, ID: id})
		if e != nil {
			return Reply{}, nil, e
		}
		var row CalendarOccurrence
		if in.Kind == "move_occurrence" {
			if data.Start.IsZero() || data.Start.Location() != time.UTC {
				return Reply{}, nil, ErrInvalidCommand
			}
			scope := SeriesScope{WorkspaceID: w, OwnerID: owner, SeriesID: id}
			row, err = scope.reschedule(ctx, q, item, ScheduleChange{OccurrenceID: data.Occurrence, OccurrenceVersion: data.SlotVersion, SeriesVersion: in.Version, Local: data.Start})
		} else {
			status := "skipped"
			if in.Kind == "complete_occurrence" {
				status = "completed"
			}
			row, err = q.SetOccurrenceStatus(ctx, SetOccurrenceStatusParams{WorkspaceID: w, OwnerID: owner, SeriesID: id, ID: data.Occurrence, RowVersion: data.SlotVersion, Status: status, CompletedAt: pgtype.Timestamptz{Time: time.Now(), Valid: status == "completed"}})
		}
		if err == nil {
			out.Context, err = json.Marshal(map[string]any{"occurrence": projectSlot(row), "previous_reminders_invalidated": true, "reminders_created": 0})
		}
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
		if data.SlotVersion != 0 && data.SlotVersion != version {
			return Reply{}, nil, pgx.ErrNoRows
		}
		key := uuid.New()
		_, err = q.CreateCalendarReminder(ctx, CreateCalendarReminderParams{WorkspaceID: w, OwnerID: owner, ItemID: id, ID: key, OccurrenceID: pgtype.UUID{Valid: data.Occurrence != uuid.Nil, Bytes: data.Occurrence}, Rule: r.Rule, Channel: r.Channel, ScheduledAt: optionalTime(r.Due)})
		payload, e := json.Marshal(scheduledReminder{r, key, version})
		if e != nil {
			return Reply{}, nil, e
		}
		messages = []Message{{Topic: reminderTopic, DeliveryKey: key.String(), Due: r.Due, Deadline: r.Due.Add(24 * time.Hour), MaxAttempts: 3, Payload: payload}}
		out.Context, _ = json.Marshal(map[string]any{"reminder": key, "channel": "local-preview", "consumer": "none", "state": "pending", "device_visibility": "unknown", "last_attempt": nil})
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

func projectSlot(row CalendarOccurrence) map[string]any {
	return map[string]any{"id": row.ID, "original_date": row.RecurrenceKey, "start": row.ScheduledLocal.Time.UTC(), "scheduled_at": row.ScheduledAt, "status": row.Status, "slot_version": row.RowVersion, "moved": row.Moved}
}

// Check project visibility under the same series lock used to generate slots.
func ProjectOccurrences(ctx context.Context, pool *pgxpool.Pool, w uuid.UUID, in remote.Request) (json.RawMessage, error) {
	var window struct {
		From string
		Days int
	}
	if in.Object == uuid.Nil || json.Unmarshal(in.Task, &window) != nil {
		return nil, ErrInvalidCommand
	}
	from, err := time.Parse(time.DateOnly, window.From)
	if err != nil || window.Days < 1 || window.Days > calendar.MaxHorizonDays || from.Year() < 1 || from.AddDate(0, 0, window.Days-1).Year() > 9999 {
		return nil, ErrInvalidCommand
	}
	var result json.RawMessage
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		scope := SeriesScope{WorkspaceID: w, SeriesID: in.Object}
		err := tx.QueryRow(ctx, `SELECT i.owner_id FROM calendar_items i JOIN projects p ON p.workspace_id=i.workspace_id AND p.id=i.project_id AND NOT p.archived
 JOIN actors a ON a.workspace_id=i.workspace_id AND a.id=i.owner_id AND a.role='owner' AND NOT a.disabled
 WHERE i.workspace_id=$1 AND i.project_id=$2 AND i.id=$3 AND NOT i.archived AND i.kind='recurring_task' FOR UPDATE OF i FOR SHARE OF p,a`, w, in.Project, in.Object).Scan(&scope.OwnerID)
		if err != nil {
			return err
		}
		q := New(tx)
		item, err := q.LockSeries(ctx, LockSeriesParams{WorkspaceID: w, OwnerID: scope.OwnerID, ID: in.Object})
		if err != nil {
			return err
		}
		rows, err := scope.agenda(ctx, q, item, from, window.Days)
		if err != nil {
			return err
		}
		slots := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			slots = append(slots, projectSlot(r))
		}
		result, err = json.Marshal(map[string]any{"series": item.ID, "row_version": item.RowVersion, "zone": item.TimeZone, "all_day": item.AllDay, "occurrences": slots})
		return err
	})
	return result, err
}
