package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zxy920319/WuMode-Hub/internal/core/calendar"
)

func testCalendar(t *testing.T, ctx context.Context, q *Queries, w, p, owner, other uuid.UUID) {
	day := time.Date(2026, 3, 29, 0, 0, 0, 0, time.UTC)
	due := pgtype.Date{Time: day, Valid: true}
	stamp := pgtype.Timestamptz{Time: day, Valid: true}
	conflict := func(err error) {
		t.Helper()
		if !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("expected no writable row, got %v", err)
		}
	}

	t.Run("canonical ticket and concurrent writers", func(t *testing.T) {
		id := uuid.New()
		check(t, q.RegisterTicket(ctx, RegisterTicketParams{WorkspaceID: w, ProjectID: p, ID: id}))
		args := SetTicketDueParams{WorkspaceID: w, ProjectID: p, ID: id, DueDate: due, RowVersion: 1}
		results := make(chan error, 2)
		for range 2 {
			go func() { _, err := q.SetTicketDue(ctx, args); results <- err }()
		}
		a, b := <-results, <-results
		if a != nil {
			a, b = b, a
		}
		check(t, a)
		conflict(b)
		actual, err := q.GetWork(ctx, GetWorkParams{WorkspaceID: w, ProjectID: p, ID: id})
		check(t, err)
		if actual.RowVersion != 2 || !actual.DueDate.Valid || !actual.DueDate.Time.Equal(day) || actual.State != "todo" {
			t.Fatal(actual)
		}
		window := ListTicketDueParams{WorkspaceID: w, ProjectID: p, FromDate: due, UntilDate: pgtype.Date{Time: day.AddDate(0, 0, 1), Valid: true}}
		rows, err := q.ListTicketDue(ctx, window)
		check(t, err)
		if len(rows) != 1 || rows[0].ID != id || rows[0].RowVersion != 2 {
			t.Fatal(rows)
		}
		args.RowVersion = 2
		args.DueDate = pgtype.Date{}
		_, err = q.SetTicketDue(ctx, args)
		check(t, err)
		rows, err = q.ListTicketDue(ctx, window)
		check(t, err)
		if len(rows) != 0 {
			t.Fatal(rows)
		}
	})

	write := CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: uuid.New(), Entry: calendar.Entry{Title: "Meeting", Kind: calendar.Event, Zone: "Europe/London", Start: day, AllDay: true}}
	event, err := q.AddEntry(ctx, write)
	check(t, err)
	complete := SetPersonalTaskCompletionParams{WorkspaceID: w, OwnerID: owner, ID: event.ID, RowVersion: 1, CompletedAt: stamp}
	_, err = q.SetPersonalTaskCompletion(ctx, complete)
	conflict(err)
	write.Entry.Title = "Moved"
	_, err = q.ChangeEntry(ctx, write, 1)
	check(t, err)
	_, err = q.ChangeEntry(ctx, write, 1)
	conflict(err)
	read := GetCalendarItemParams{WorkspaceID: w, OwnerID: owner, ID: event.ID}
	latest, err := q.GetCalendarItem(ctx, read)
	check(t, err)
	if latest.Title != "Moved" || latest.RowVersion != 2 || latest.CompletedAt.Valid {
		t.Fatal(latest)
	}
	read.OwnerID = uuid.New()
	_, err = q.GetCalendarItem(ctx, read)
	conflict(err)
	write.WorkspaceID = other
	_, err = q.ChangeEntry(ctx, write, 2)
	conflict(err)
	write.WorkspaceID = w
	write.ID = uuid.New()
	write.Entry.Kind = calendar.PersonalTask
	write.Entry.AllDay = false
	task, err := q.AddEntry(ctx, write)
	check(t, err)
	complete.ID = task.ID
	done, err := q.SetPersonalTaskCompletion(ctx, complete)
	check(t, err)
	if !done.CompletedAt.Valid || done.RowVersion != 2 {
		t.Fatal(done)
	}
	_, err = q.SetPersonalTaskCompletion(ctx, complete)
	conflict(err)

	write.ID = uuid.New()
	write.Entry.Kind = calendar.RecurringTask
	write.Entry.Recurrence = "FREQ=WEEKLY"
	t.Run("stored Dublin rule", func(t *testing.T) {
		input := write
		input.ID = uuid.New()
		input.Entry.Zone = "Europe/Dublin"
		input.Entry.Start = day.Add(90 * time.Minute)
		input.Entry.Recurrence = "FREQ=YEARLY"
		if _, err := q.AddEntry(ctx, input); err == nil {
			t.Fatal("stored unsupported rule")
		}
		input.Entry.Recurrence = "FREQ=DAILY;COUNT=2"
		created, err := q.AddEntry(ctx, input)
		check(t, err)
		input.Entry.Recurrence = "FREQ=DAILY;BYHOUR=10"
		if _, err := q.ChangeEntry(ctx, input, created.RowVersion); err == nil {
			t.Fatal("accepted unsupported edit")
		}
		stored, err := q.GetCalendarItem(ctx, GetCalendarItemParams{WorkspaceID: w, OwnerID: owner, ID: input.ID})
		check(t, err)
		slots, err := stored.Expand(day, calendar.DefaultHorizonDays)
		check(t, err)
		if stored.RowVersion != created.RowVersion || len(slots) != 2 || slots[0].ResolvedLocal != day.Add(150*time.Minute) || slots[1].UTC != day.Add(24*time.Hour+30*time.Minute) {
			t.Fatal(stored, slots)
		}
	})
	series, err := q.AddEntry(ctx, write)
	check(t, err)
	occ := CreateCalendarOccurrenceParams{WorkspaceID: w, OwnerID: owner, SeriesID: task.ID, ID: uuid.New(), RecurrenceKey: "2026-03-29", ScheduledLocal: series.LocalStart, ScheduledAt: stamp}
	_, err = q.CreateCalendarOccurrence(ctx, occ)
	expectState(t, err, "23503")
	occ.SeriesID = series.ID
	first, err := q.CreateCalendarOccurrence(ctx, occ)
	check(t, err)
	occ.ID = uuid.New()
	occ.ScheduledAt.Time = day.Add(time.Hour)
	_, err = q.CreateCalendarOccurrence(ctx, occ)
	expectState(t, err, "23505")
	finish := SetOccurrenceStatusParams{WorkspaceID: w, OwnerID: owner, SeriesID: series.ID, ID: first.ID, Status: "completed", RowVersion: 1}
	_, err = q.SetOccurrenceStatus(ctx, finish)
	expectState(t, err, "23514")
	finish.CompletedAt = stamp
	_, err = q.SetOccurrenceStatus(ctx, finish)
	check(t, err)
	_, err = q.SetOccurrenceStatus(ctx, finish)
	conflict(err)
	reminder := CreateCalendarReminderParams{WorkspaceID: w, OwnerID: owner, ID: uuid.New(), ItemID: event.ID, OccurrenceID: pgtype.UUID{Bytes: first.ID, Valid: true}, Rule: "at_start", Channel: "local", ScheduledAt: stamp}
	_, err = q.CreateCalendarReminder(ctx, reminder)
	expectState(t, err, "23503")
	reminder.ItemID = series.ID
	reminder.OwnerID = uuid.New()
	_, err = q.CreateCalendarReminder(ctx, reminder)
	expectState(t, err, "23503")
	reminder.OwnerID = owner
	_, err = q.CreateCalendarReminder(ctx, reminder)
	check(t, err)
	edit := EditCalendarReminderParams{WorkspaceID: w, OwnerID: owner, ID: reminder.ID, Rule: "before", Channel: "local", ScheduledAt: stamp, RowVersion: 1}
	_, err = q.EditCalendarReminder(ctx, edit)
	check(t, err)
	_, err = q.EditCalendarReminder(ctx, edit)
	conflict(err)
}
