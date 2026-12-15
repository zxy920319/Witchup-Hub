package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"time"
)

// MessengerOwner excludes disabled owners and archived queue partitions.
func (s Owners) MessengerOwner(ctx context.Context, p uuid.UUID) (uuid.UUID, error) {
	var owner uuid.UUID
	err := s.Pool.QueryRow(ctx, `SELECT a.id FROM actors a JOIN projects p ON p.workspace_id=a.workspace_id WHERE a.workspace_id=$1 AND a.role='owner' AND NOT a.disabled AND p.id=$2 AND NOT p.archived`, s.Workspace, p).Scan(&owner)
	return owner, err
}

// Keep local previews entirely outside both lease selection and recovery.
const eligibleMessenger = `calendar_reminders r JOIN actors a ON a.workspace_id=r.workspace_id AND a.id=r.owner_id AND NOT a.disabled AND a.role='owner'
 JOIN projects p ON p.workspace_id=r.workspace_id AND p.id=$2 AND NOT p.archived
 WHERE r.workspace_id=$1 AND r.channel='messenger' AND j.workspace_id=$1 AND j.project_id=$2
 AND j.topic='calendar.reminder' AND j.delivery_key=r.id::text AND j.provider_idempotent`

func (s Owners) DispatchMessenger(ctx context.Context, p uuid.UUID, send ReminderSender) error {
	_, err := s.Pool.Exec(ctx, `UPDATE outbox_jobs j SET lease_token=NULL,lease_until=NULL,version=version+1,
 state=CASE WHEN j.deadline<=now() THEN 'missed' WHEN j.attempts>=j.max_attempts THEN 'unknown' ELSE 'pending' END FROM `+eligibleMessenger+`
 AND ((j.state='leased' AND j.lease_until<=now()) OR (j.state='pending' AND j.deadline<=now()))`, s.Workspace, p)
	if err != nil {
		return err
	}
	var job OutboxJob
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		var key string
		err := tx.QueryRow(ctx, `WITH pick AS (SELECT j.id FROM outbox_jobs j,`+eligibleMessenger+`
 AND j.state='pending' AND j.available_at<=now() AND j.deadline>now()
 ORDER BY j.available_at,j.id LIMIT 1 FOR UPDATE OF j SKIP LOCKED)
 UPDATE outbox_jobs j SET state='leased',attempts=attempts+1,version=version+1,lease_token=gen_random_uuid(),lease_until=clock_timestamp()+interval '30 seconds',dispatch_started=false FROM pick WHERE j.id=pick.id RETURNING j.delivery_key`, s.Workspace, p).Scan(&key)
		if err != nil {
			return err
		}
		job, err = New(tx).GetJob(ctx, GetJobParams{WorkspaceID: s.Workspace, ProjectID: p, Topic: reminderTopic, DeliveryKey: key})
		return err
	})
	if err != nil {
		return err
	}
	_, err = deliverLeased(ctx, s.Pool, job, time.Minute, send)
	return err
}

// A committed calendar edit invalidates an already handed-off reminder too.
// Keep retrying a cancellation until acknowledged, including lost responses.
func (s Owners) RetractMessenger(ctx context.Context, p uuid.UUID, retract func(key, rule string) error) error {
	var id, owner uuid.UUID
	var rule string
	err := s.Pool.QueryRow(ctx, `SELECT r.id,r.owner_id,r.rule FROM outbox_jobs j,calendar_reminders r
 JOIN calendar_items i ON (i.workspace_id,i.owner_id,i.id)=(r.workspace_id,r.owner_id,r.item_id)
 LEFT JOIN calendar_occurrences o ON (o.workspace_id,o.owner_id,o.series_id,o.id)=(r.workspace_id,r.owner_id,r.item_id,r.occurrence_id)
 WHERE r.workspace_id=$1 AND j.workspace_id=$1 AND j.project_id=$2 AND r.channel='messenger'
 AND j.topic='calendar.reminder' AND j.delivery_key=r.id::text AND r.row_version=1 AND j.deadline>now()
 AND (i.archived OR i.completed_at IS NOT NULL OR (r.occurrence_id IS NOT NULL AND (o.status<>'pending' OR o.withdrawn))
 OR COALESCE(o.row_version,i.row_version)<>(j.payload->>'TargetVersion')::bigint)
 ORDER BY r.scheduled_at LIMIT 1`, s.Workspace, p).Scan(&id, &owner, &rule)
	if err != nil {
		return err
	}
	if err = retract(id.String(), rule); err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `UPDATE calendar_reminders SET row_version=row_version+1 WHERE workspace_id=$1 AND owner_id=$2 AND id=$3 AND row_version=1`, s.Workspace, owner, id)
	return err
}
