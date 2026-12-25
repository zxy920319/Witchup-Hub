package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zxy920319/WuMode-Hub/internal/core/calendar"
)

// CalendarWrite is scoped by the authorized owner, even for project-linked entries.
type CalendarWrite struct {
	WorkspaceID, OwnerID, ID uuid.UUID
	ProjectID                pgtype.UUID
	Entry                    calendar.Entry
}

func (q *Queries) AddEntry(ctx context.Context, w CalendarWrite) (CalendarItem, error) {
	e := w.Entry
	if err := e.Validate(); err != nil {
		return CalendarItem{}, err
	}
	return q.CreateCalendarItem(ctx, CreateCalendarItemParams{
		WorkspaceID: w.WorkspaceID, OwnerID: w.OwnerID, ID: w.ID, ProjectID: w.ProjectID,
		Kind: string(e.Kind), Title: e.Title, TimeZone: e.Zone, AllDay: e.AllDay,
		LocalStart: pgtype.Timestamp{Time: e.Start, Valid: true}, LocalEnd: pgtype.Timestamp{Time: e.End, Valid: !e.End.IsZero()},
		Recurrence: pgtype.Text{String: e.Recurrence, Valid: e.Kind == calendar.RecurringTask},
	})
}

func (q *Queries) ChangeEntry(ctx context.Context, w CalendarWrite, version int64) (CalendarItem, error) {
	e := w.Entry
	if err := e.Validate(); err != nil {
		return CalendarItem{}, err
	}
	return q.EditCalendarItem(ctx, EditCalendarItemParams{
		WorkspaceID: w.WorkspaceID, OwnerID: w.OwnerID, ID: w.ID, ProjectID: w.ProjectID, RowVersion: version,
		Kind: string(e.Kind), Title: e.Title, TimeZone: e.Zone, AllDay: e.AllDay,
		LocalStart: pgtype.Timestamp{Time: e.Start, Valid: true}, LocalEnd: pgtype.Timestamp{Time: e.End, Valid: !e.End.IsZero()},
		Recurrence: pgtype.Text{String: e.Recurrence, Valid: e.Kind == calendar.RecurringTask},
	})
}

// Expand returns slots for this stored revision without writing occurrences.
func (item CalendarItem) Expand(from time.Time, days int) ([]calendar.Slot, error) {
	e := calendar.Entry{Kind: calendar.Kind(item.Kind), Title: item.Title, Zone: item.TimeZone,
		Start: item.LocalStart.Time, AllDay: item.AllDay, Recurrence: item.Recurrence.String}
	return e.Expand(from, days)
}
