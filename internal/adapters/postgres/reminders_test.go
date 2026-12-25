package postgres

import (
	"bytes"
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/calendar"
	"sync/atomic"
	"testing"
	"time"
)

func testReminders(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, p, owner uuid.UUID) {
	q := New(pool)
	now := time.Now().UTC().Truncate(time.Microsecond)
	item, err := q.AddEntry(ctx, CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: uuid.New(), Entry: calendar.Entry{Title: "Walk", Zone: "UTC", Start: now, Kind: calendar.RecurringTask, Recurrence: "FREQ=DAILY"}})
	check(t, err)
	scope := SeriesScope{WorkspaceID: w, OwnerID: owner, SeriesID: item.ID}
	rows, err := scope.Agenda(ctx, pool, now.Truncate(24*time.Hour), 2)
	check(t, err)
	r := Reminder{WorkspaceID: w, ProjectID: p, OwnerID: owner, ItemID: item.ID, OccurrenceID: rows[0].ID, Rule: "start", Channel: "fake", Due: now.Add(-time.Minute)}
	schedule := func(rule string, due time.Time) OutboxJob {
		t.Helper()
		r.Rule = rule
		r.Due = due
		j, err := ScheduleReminder(ctx, pool, r, ReminderPolicy{MaxAttempts: 2})
		check(t, err)
		return j
	}
	j := schedule("start", r.Due)
	if j.ID != schedule("start", r.Due).ID {
		t.Fatal("duplicate reminder")
	}
	restarted, err := pgxpool.NewWithConfig(ctx, pool.Config())
	check(t, err)
	defer restarted.Close()
	var calls atomic.Int32
	run := func(outcome Outcome) (OutboxJob, error) {
		return DeliverReminder(ctx, restarted, w, p, time.Minute, 0, func(_ context.Context, key string, _ Reminder) (Outcome, string) {
			calls.Add(1)
			return outcome, "receipt-" + key
		})
	}
	ch := make(chan error, 2)
	for range 2 {
		go func() { _, err := run(Delivered); ch <- err }()
	}
	a, b := <-ch, <-ch
	if a != nil {
		a, b = b, a
	}
	check(t, a)
	if !errors.Is(b, pgx.ErrNoRows) || calls.Load() != 1 {
		t.Fatal("concurrent delivery", b)
	}
	var receipt string
	check(t, pool.QueryRow(ctx, "SELECT receipt FROM calendar_delivery_attempts WHERE job_id=$1", j.ID).Scan(&receipt))
	if receipt != "receipt-"+j.DeliveryKey {
		t.Fatal(receipt)
	}
	read := func(job OutboxJob, state string) {
		t.Helper()
		got, err := q.GetJob(ctx, GetJobParams{WorkspaceID: w, ProjectID: p, Topic: reminderTopic, DeliveryKey: job.DeliveryKey})
		check(t, err)
		if got.State != state {
			t.Fatal(got.State, state)
		}
	}
	read(j, "delivered")
	missed := schedule("old", now.Add(-25*time.Hour))
	future := schedule("future", now.Add(time.Hour))
	if _, err = run(Delivered); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	read(missed, "missed")
	read(future, "pending")
	_, err = pool.Exec(ctx, "UPDATE outbox_jobs SET available_at=clock_timestamp()-interval '1 minute' WHERE id=$1", future.ID)
	check(t, err)
	_, err = run(Unknown)
	check(t, err)
	read(future, "unknown")
	if _, err = run(Delivered); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("unsafe retry", err)
	}
	// Parent cancellation before dispatch must close the attempt, even
	// when the provider does not support deduplication.
	cancelled := schedule("cancelled-before-send", now)
	leased, err := leaseReminder(ctx, pool, w, p, time.Minute)
	check(t, err)
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	never := func(context.Context, string, Reminder) (Outcome, string) {
		t.Fatal("unexpected send")
		return Unknown, ""
	}
	_, err = deliverLeased(stopped, pool, leased, 0, never)
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	read(cancelled, "pending")
	assertAttempt := func(job OutboxJob, want string) {
		t.Helper()
		var got string
		check(t, pool.QueryRow(ctx, "SELECT outcome FROM calendar_delivery_attempts WHERE job_id=$1 AND attempt=1 AND finished_at IS NOT NULL", job.ID).Scan(&got))
		if got != want {
			t.Fatalf("got %s want %s", got, want)
		}
	}
	assertAttempt(cancelled, "retryable")
	// Simulate process loss before the dispatch boundary on the final attempt.
	_, err = leaseReminder(ctx, pool, w, p, time.Minute)
	check(t, err)
	expire := func(job OutboxJob) {
		t.Helper()
		_, err := pool.Exec(ctx, "UPDATE outbox_jobs SET lease_until=clock_timestamp()-interval '1 second' WHERE id=$1", job.ID)
		check(t, err)
	}
	expire(cancelled)
	_, err = q.RecoverJobs(ctx, RecoverJobsParams{WorkspaceID: w, ProjectID: p})
	check(t, err)
	read(cancelled, "dead")
	expired := schedule("expired-before-send", now)
	leased, err = leaseReminder(ctx, pool, w, p, time.Minute)
	check(t, err)
	expire(expired)
	_, err = deliverLeased(ctx, pool, leased, 0, never)
	if !errors.Is(err, ErrLostLease) {
		t.Fatal(err)
	}
	_, err = q.RecoverJobs(ctx, RecoverJobsParams{WorkspaceID: w, ProjectID: p})
	check(t, err)
	read(expired, "pending")
	assertAttempt(expired, "retryable")
	_, err = DeliverReminder(ctx, pool, w, p, time.Minute, 0, func(context.Context, string, Reminder) (Outcome, string) { return Delivered, "ok" })
	check(t, err)
	read(expired, "delivered")
	crash := schedule("crash", now)
	leased, err = leaseReminder(ctx, pool, w, p, time.Minute)
	check(t, err)
	// The clock on the worker cannot be used to interpret a database timestamp.
	// Shorten the actual lease while leaving its caller-side snapshot untouched.
	_, err = pool.Exec(ctx, "UPDATE outbox_jobs SET lease_until=clock_timestamp()+interval '10 seconds' WHERE id=$1", crash.ID)
	check(t, err)
	deadline, err := startDispatch(ctx, pool, leased)
	check(t, err)
	if left := time.Until(deadline); left <= 0 || left > 9200*time.Millisecond {
		t.Fatal("unexpected send budget", left)
	}

	_, err = pool.Exec(ctx, "UPDATE outbox_jobs SET lease_until=clock_timestamp()-interval '1 minute' WHERE id=$1", crash.ID)
	check(t, err)
	if _, err = run(Delivered); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	read(crash, "unknown")
	assertAttempt(crash, "unknown")
	retry := schedule("retry", now)
	_, err = run(RetryableFailure)
	check(t, err)
	read(retry, "pending")
	_, err = run(RetryableFailure)
	check(t, err)
	read(retry, "dead")
	rows, err = scope.Agenda(ctx, pool, now.Truncate(24*time.Hour), 2)
	check(t, err)
	if rows[0].Status != "pending" {
		t.Fatal("delivery completed occurrence")
	}
	r.Rule = "deduplicating-provider"
	safe, err := ScheduleReminder(ctx, pool, r, ReminderPolicy{ProviderIdempotent: true, MaxAttempts: 2})
	check(t, err)
	for _, outcome := range []Outcome{Unknown, Delivered} {
		_, err = DeliverReminder(ctx, pool, w, p, time.Minute, 0, func(_ context.Context, key string, _ Reminder) (Outcome, string) {
			if key != safe.DeliveryKey {
				t.Fatal("delivery key changed on retry")
			}
			return outcome, ""
		})
		check(t, err)
	}
	read(safe, "delivered")
	var attempts int
	check(t, pool.QueryRow(ctx, "SELECT count(*) FROM calendar_delivery_attempts WHERE job_id=$1 AND finished_at IS NOT NULL", safe.ID).Scan(&attempts))
	if attempts != 2 {
		t.Fatal("delivery history incomplete", attempts)
	}
	stale := schedule("skip", now)
	_, err = q.SetOccurrenceStatus(ctx, SetOccurrenceStatusParams{WorkspaceID: w, OwnerID: owner, SeriesID: item.ID, ID: rows[0].ID, RowVersion: 1, Status: "skipped"})
	check(t, err)
	_, err = run(Delivered)
	check(t, err)
	read(stale, "dead")
	s := Owners{Pool: pool, Workspace: w}
	personal, err := q.AddEntry(ctx, CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: uuid.New(), Entry: calendar.Entry{Title: "Sample", Zone: "UTC", Start: now, Kind: calendar.Event}})
	check(t, err)
	mr := Reminder{WorkspaceID: w, OwnerID: owner, ProjectID: p, ItemID: personal.ID, Rule: "start", Channel: "local-preview", Due: now.Add(-time.Hour)}
	preview, err := ScheduleReminder(ctx, pool, mr, ReminderPolicy{})
	check(t, err)
	mr.Channel = "messenger"
	live, err := ScheduleReminder(ctx, pool, mr, ReminderPolicy{ProviderIdempotent: true})
	check(t, err)
	check(t, s.DispatchMessenger(ctx, p, func(_ context.Context, key string, m Reminder) (Outcome, string) {
		if key != live.DeliveryKey || m.Channel != "messenger" {
			t.Fatal("preview dispatched")
		}
		return Delivered, "receipt"
	}))
	read(live, "delivered")
	read(preview, "pending")
	hidden, err := q.ProjectCalendar(ctx, w, p, personal.ID, true)
	check(t, err)
	if string(hidden) != "[]" {
		t.Fatal("personal receipt leaked")
	}
	projectItem, err := q.AddEntry(ctx, CalendarWrite{WorkspaceID: w, OwnerID: owner, ID: uuid.New(), ProjectID: pgtype.UUID{Bytes: p, Valid: true}, Entry: calendar.Entry{Title: "Status", Zone: "UTC", Start: now, Kind: calendar.Event}})
	check(t, err)
	projectMsg := mr
	projectMsg.ItemID = projectItem.ID
	job, err := ScheduleReminder(ctx, pool, projectMsg, ReminderPolicy{ProviderIdempotent: true, MaxAttempts: 1})
	check(t, err)
	check(t, s.DispatchMessenger(ctx, p, func(context.Context, string, Reminder) (Outcome, string) { return Unknown, "correlation-only" }))
	read(job, "unknown")
	if err := s.DispatchMessenger(ctx, p, never); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal(err)
	}
	status, err := q.ProjectCalendar(ctx, w, p, projectItem.ID, true)
	check(t, err)
	for _, v := range []string{"correlation-only", "messenger_running", "last_attempt", "device_visibility", "unknown"} {
		if !bytes.Contains(status, []byte(v)) {
			t.Fatal(v, string(status))
		}
	}

	_, err = q.ArchiveCalendarItem(ctx, ArchiveCalendarItemParams{WorkspaceID: w, OwnerID: owner, ID: personal.ID, RowVersion: personal.RowVersion})
	check(t, err)
	check(t, s.RetractMessenger(ctx, p, func(key, rule string) error {
		if key != live.DeliveryKey {
			t.Fatal("wrong cancellation")
		}
		return nil
	}))
	_, err = pool.Exec(ctx, "UPDATE outbox_jobs SET state='dead' WHERE id=$1", preview.ID)
	check(t, err)
	if calls.Load() != 4 {
		t.Fatal("unexpected external calls", calls.Load())
	}
}
