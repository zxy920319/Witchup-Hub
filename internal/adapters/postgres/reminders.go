package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const reminderTopic = "calendar.reminder"

// ProjectID is the authorized queue partition, including for personal entries.
type Reminder struct {
	WorkspaceID, ProjectID, OwnerID, ItemID, OccurrenceID uuid.UUID
	Rule, Channel                                         string
	Due                                                   time.Time
}
type ReminderPolicy struct {
	ExpectedVersion    int64
	Grace              time.Duration
	MaxAttempts        int32
	ProviderIdempotent bool
}
type scheduledReminder struct {
	Reminder
	ReminderID    uuid.UUID
	TargetVersion int64
}

// ScheduleReminder commits the reminder and its job together. The key does
// not depend on the caller's retry time or delivery attempt number.
func ScheduleReminder(ctx context.Context, pool *pgxpool.Pool, r Reminder, policy ReminderPolicy) (OutboxJob, error) {
	if policy.Grace == 0 {
		policy.Grace = 24 * time.Hour
	}
	if policy.MaxAttempts == 0 {
		policy.MaxAttempts = 3
	}
	if policy.Grace < time.Millisecond || policy.MaxAttempts < 1 || policy.MaxAttempts > 100 || r.Due.IsZero() || strings.TrimSpace(r.Rule) == "" || strings.TrimSpace(r.Channel) == "" {
		return OutboxJob{}, ErrInvalidCommand
	}
	r.Due = r.Due.UTC().Truncate(time.Microsecond)
	identity, err := json.Marshal([]string{r.OwnerID.String(), r.ItemID.String(), r.OccurrenceID.String(), r.Rule, r.Channel})
	if err != nil {
		return OutboxJob{}, err
	}
	key := uuid.NewSHA1(r.WorkspaceID, identity)
	body, err := json.Marshal(r)
	if err != nil {
		return OutboxJob{}, err
	}
	cmd := Command{WorkspaceID: r.WorkspaceID, ProjectID: r.ProjectID, ActorID: r.OwnerID, Key: key, Operation: reminderTopic, Payload: body}
	_, _, err = ExecuteOnce(ctx, pool, cmd, func(ctx context.Context, q *Queries) (Reply, []Message, error) {
		version, err := r.target(ctx, q.db)
		if err != nil {
			return Reply{}, nil, err
		}
		if policy.ExpectedVersion != 0 && policy.ExpectedVersion != version {
			return Reply{}, nil, pgx.ErrNoRows
		}
		_, err = q.CreateCalendarReminder(ctx, CreateCalendarReminderParams{WorkspaceID: r.WorkspaceID, OwnerID: r.OwnerID, ItemID: r.ItemID, ID: key, OccurrenceID: pgtype.UUID{Bytes: r.OccurrenceID, Valid: r.OccurrenceID != uuid.Nil}, Rule: r.Rule, Channel: r.Channel, ScheduledAt: optionalTime(r.Due)})
		if err != nil {
			return Reply{}, nil, err
		}
		payload, err := json.Marshal(scheduledReminder{r, key, version})
		if err != nil {
			return Reply{}, nil, err
		}
		return Reply{Status: 201}, []Message{{Topic: reminderTopic, DeliveryKey: key.String(), Due: r.Due, Deadline: r.Due.Add(policy.Grace), Payload: payload, ProviderIdempotent: policy.ProviderIdempotent, MaxAttempts: policy.MaxAttempts}}, nil
	})
	if err != nil {
		return OutboxJob{}, err
	}
	return New(pool).GetJob(ctx, GetJobParams{WorkspaceID: r.WorkspaceID, ProjectID: r.ProjectID, Topic: reminderTopic, DeliveryKey: key.String()})
}

func (r Reminder) target(ctx context.Context, db DBTX) (int64, error) {
	var version int64
	err := db.QueryRow(ctx, `SELECT COALESCE(o.row_version,i.row_version)
 FROM calendar_items i LEFT JOIN calendar_occurrences o
 ON (o.workspace_id,o.owner_id,o.series_id)=(i.workspace_id,i.owner_id,i.id) AND o.id=$5
 WHERE i.workspace_id=$1 AND i.owner_id=$2 AND i.id=$3 AND (i.project_id IS NULL OR i.project_id=$4)
 AND NOT i.archived AND i.completed_at IS NULL AND
 ((i.kind<>'recurring_task' AND $5='00000000-0000-0000-0000-000000000000'::uuid)
 OR (i.kind='recurring_task' AND o.status='pending' AND NOT o.withdrawn))`, r.WorkspaceID, r.OwnerID, r.ItemID, r.ProjectID, r.OccurrenceID).Scan(&version)
	return version, err
}

// A sender reports RetryableFailure only for confirmed non-delivery. Use the
// delivery key unchanged on every call. Receipt must be a non-secret reference.
type ReminderSender func(context.Context, string, Reminder) (Outcome, string)

func leaseReminder(ctx context.Context, pool *pgxpool.Pool, w, p uuid.UUID, d time.Duration) (OutboxJob, error) {
	q := New(pool)
	if _, err := q.RecoverJobs(ctx, RecoverJobsParams{WorkspaceID: w, ProjectID: p}); err != nil {
		return OutboxJob{}, err
	}
	return q.leaseJob(ctx, leaseJobParams{WorkspaceID: w, ProjectID: p, CalendarOnly: true, LeaseMs: d.Milliseconds()})
}

// DeliverReminder processes at most one due job. No network call holds a
// database transaction. A lost worker leaves a durable attempt for recovery.
func DeliverReminder(ctx context.Context, pool *pgxpool.Pool, w, p uuid.UUID, lease, retry time.Duration, send ReminderSender) (OutboxJob, error) {
	if lease < time.Millisecond || retry < 0 || send == nil {
		return OutboxJob{}, ErrInvalidCommand
	}
	leaseStart := time.Now()
	job, err := leaseReminder(ctx, pool, w, p, lease)
	if err != nil {
		return OutboxJob{}, err
	}
	var msg scheduledReminder
	if err = json.Unmarshal(job.Payload, &msg); err != nil {
		return OutboxJob{}, err
	}
	if msg.WorkspaceID != w || msg.ProjectID != p || msg.ReminderID.String() != job.DeliveryKey {
		return OutboxJob{}, ErrInvalidCommand
	}
	version, err := msg.target(ctx, pool)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return OutboxJob{}, err
	}
	var valid bool
	err = pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM calendar_reminders r JOIN outbox_jobs j ON j.id=$1
 WHERE r.workspace_id=$2 AND r.owner_id=$3 AND r.id=$4 AND r.row_version=1
 AND j.lease_token=$5 AND j.lease_until>clock_timestamp() AND j.deadline>clock_timestamp())`, job.ID, w, msg.OwnerID, msg.ReminderID, job.LeaseToken).Scan(&valid)
	if err != nil {
		return OutboxJob{}, err
	}
	outcome, receipt := PermanentFailure, ""
	result := "obsolete"
	if valid && version == msg.TargetVersion {
		// Include time already spent acquiring and validating this lease.
		call, cancel := context.WithDeadline(ctx, leaseStart.Add(lease))
		if call.Err() != nil {
			cancel()
			return OutboxJob{}, ErrLostLease
		}
		outcome, receipt = send(call, job.DeliveryKey, msg.Reminder)
		cancel()
		switch outcome {
		case Delivered, RetryableFailure, PermanentFailure, Unknown:
		default:
			outcome = Unknown
		}
		result = string(outcome)
	}
	var saved OutboxJob
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var err error
		saved, err = New(tx).finishJob(ctx, finishJobParams{ID: job.ID, WorkspaceID: w, ProjectID: p, Version: job.Version, LeaseToken: job.LeaseToken, Outcome: string(outcome), DelayMs: retry.Milliseconds()})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLostLease
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE calendar_delivery_attempts SET outcome=$3,receipt=$4 WHERE job_id=$1 AND attempt=$2`, job.ID, job.Attempts, result, receipt)
		return err
	})
	if err != nil {
		return OutboxJob{}, err
	}
	return saved, nil
}
