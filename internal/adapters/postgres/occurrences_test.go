package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/calendar"
)

func testOccurrences(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, owner uuid.UUID) {
	q := New(pool)
	start := time.Date(2026, 3, 28, 0, 0, 0, 0, time.UTC)
	day := func(n int) time.Time { return start.AddDate(0, 0, n) }
	scope := SeriesScope{WorkspaceID: w, OwnerID: owner, SeriesID: uuid.New()}
	write := CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: scope.SeriesID, Entry: calendar.Entry{Title: "Walk", Zone: "Europe/Dublin", Kind: calendar.RecurringTask, Start: start.Add(90 * time.Minute), Recurrence: "FREQ=DAILY"}}
	_, err := q.AddEntry(ctx, write)
	check(t, err)
	agenda := func(offset, days int) []CalendarOccurrence {
		t.Helper()
		rows, err := scope.Agenda(ctx, pool, day(offset), days)
		check(t, err)
		return rows
	}
	// Race two generators on an empty window.
	type read struct {
		rows []CalendarOccurrence
		err  error
	}
	results := make(chan read, 2)
	for range 2 {
		go func() { rows, err := scope.Agenda(ctx, pool, start, 7); results <- read{rows, err} }()
	}
	a, b := <-results, <-results
	check(t, a.err)
	check(t, b.err)
	original := a.rows
	if len(original) != 7 || len(b.rows) != 7 {
		t.Fatal("duplicate or missing rows")
	}
	for i, row := range original {
		if row.ID != b.rows[i].ID || row.RowVersion != 1 {
			t.Fatal("unstable generation")
		}
	}
	if !original[1].ScheduledAt.Time.Equal(day(1).Add(90 * time.Minute)) {
		t.Fatal("DST gap")
	}
	finish := SetOccurrenceStatusParams{WorkspaceID: w, OwnerID: owner, SeriesID: scope.SeriesID, ID: original[0].ID, RowVersion: 1, Status: "completed", CompletedAt: pgtype.Timestamptz{Time: start, Valid: true}}
	done, err := q.SetOccurrenceStatus(ctx, finish)
	check(t, err)
	if rows := agenda(0, 2); rows[0].Status != "completed" || rows[1].Status != "pending" {
		t.Fatal(rows)
	}
	finish.Status = "skipped"
	finish.CompletedAt = pgtype.Timestamptz{}
	finish.RowVersion = done.RowVersion
	_, err = q.SetOccurrenceStatus(ctx, finish)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("completed history editable", err)
	}
	finish.ID = original[1].ID
	finish.RowVersion = 1
	_, err = q.SetOccurrenceStatus(ctx, finish)
	check(t, err)
	move := ScheduleChange{OccurrenceID: original[2].ID, OccurrenceVersion: 1, SeriesVersion: 1, Local: day(9).Add(time.Hour)}
	moved, err := scope.Reschedule(ctx, pool, move)
	check(t, err)
	if moved.ID != original[2].ID || len(agenda(2, 1)) != 0 || len(agenda(9, 1)) != 2 {
		t.Fatal("exception lost or duplicated")
	}
	_, err = scope.Reschedule(ctx, pool, move)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("stale edit", err)
	}
	future := ScheduleChange{OccurrenceID: original[3].ID, OccurrenceVersion: 1, SeriesVersion: 1, Local: day(3).Add(9 * time.Hour), FutureRule: "FREQ=DAILY;INTERVAL=2;COUNT=3"}
	changed, err := scope.Reschedule(ctx, pool, future)
	check(t, err)
	if changed.ID != original[3].ID {
		t.Fatal("anchor replaced")
	}
	rows := agenda(0, 10)
	if len(rows) != 6 || rows[0].ID != done.ID || rows[0].RowVersion != done.RowVersion || rows[1].Status != "skipped" || rows[3].ID != original[5].ID || rows[5].ID != moved.ID {
		t.Fatal(rows)
	}
	if len(agenda(4, 1)) != 0 || len(agenda(7, 1)) != 1 || len(agenda(8, 1)) != 0 {
		t.Fatal("future rule phase or end")
	}
	future.OccurrenceVersion = changed.RowVersion
	_, err = scope.Reschedule(ctx, pool, future)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("stale series", err)
	}
	future.SeriesVersion = 2
	future.FutureRule = "FREQ=YEARLY"
	if _, err = scope.Reschedule(ctx, pool, future); err == nil || len(agenda(0, 10)) != 6 {
		t.Fatal("invalid rule changed series")
	}
	// An earlier replacement supersedes later boundaries without reviving
	// terminal slots or losing a pre-existing single-date exception.
	later := ScheduleChange{OccurrenceID: rows[3].ID, OccurrenceVersion: rows[3].RowVersion, SeriesVersion: 2, Local: day(5).Add(15 * time.Hour), FutureRule: "FREQ=WEEKLY"}
	_, err = scope.Reschedule(ctx, pool, later)
	check(t, err)
	if got := agenda(4, 5); len(got) != 1 || got[0].ID != original[5].ID {
		t.Fatal(got)
	}
	future.SeriesVersion = 3
	future.FutureRule = "FREQ=DAILY;COUNT=4"
	_, err = scope.Reschedule(ctx, pool, future)
	check(t, err)
	restored := agenda(3, 7)
	if len(restored) != 5 || restored[1].ID != original[4].ID || restored[2].ScheduledLocal.Time != day(5).Add(9*time.Hour) || restored[4].ID != moved.ID {
		t.Fatal(restored)
	}
	write.Entry.Recurrence = "FREQ=WEEKLY"
	_, err = q.ChangeEntry(ctx, write, 4)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("unscoped schedule edit", err)
	}
	foreign := scope
	foreign.OwnerID = uuid.New()
	if _, err = foreign.Agenda(ctx, pool, start, 1); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("scope leak")
	}
	scope.SeriesID = uuid.New()
	write.ID = scope.SeriesID
	write.Entry.AllDay = true
	write.Entry.Start = start
	_, err = q.AddEntry(ctx, write)
	check(t, err)
	if rows := agenda(0, 1); len(rows) != 1 || rows[0].ScheduledAt.Valid {
		t.Fatal("invented all-day instant")
	}
}
