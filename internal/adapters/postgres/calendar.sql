-- name: SetTicketDue :one
UPDATE ticket_work SET due_date=$4, row_version=row_version+1
WHERE workspace_id=$1 AND project_id=$2 AND id=$3 AND row_version=$5
RETURNING id, due_date, row_version;

-- name: ListTicketDue :many
SELECT id, due_date, row_version FROM ticket_work
WHERE workspace_id=$1 AND project_id=$2
  AND due_date >= sqlc.arg(from_date) AND due_date < sqlc.arg(until_date)
ORDER BY due_date, id;

-- name: CreateCalendarItem :one
INSERT INTO calendar_items (workspace_id,owner_id,id,project_id,kind,title,time_zone,local_start,local_end,all_day,recurrence)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING *;

-- name: GetCalendarItem :one
SELECT * FROM calendar_items WHERE workspace_id=$1 AND owner_id=$2 AND id=$3;

-- name: EditCalendarItem :one
UPDATE calendar_items SET title=$4,time_zone=$5,local_start=$6,local_end=$7,all_day=$8,
    recurrence=$9,project_id=$10,row_version=row_version+1
WHERE workspace_id=$1 AND owner_id=$2 AND id=$3 AND row_version=$11 AND kind=$12
RETURNING *;

-- name: SetPersonalTaskCompletion :one
UPDATE calendar_items SET completed_at=$4,row_version=row_version+1
WHERE workspace_id=$1 AND owner_id=$2 AND id=$3 AND row_version=$5 AND kind='personal_task'
RETURNING *;

-- name: CreateCalendarOccurrence :one
INSERT INTO calendar_occurrences (workspace_id,owner_id,series_id,id,recurrence_key,scheduled_local,scheduled_at)
VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING *;

-- name: SetOccurrenceStatus :one
UPDATE calendar_occurrences SET status=$5,completed_at=$6,row_version=row_version+1
WHERE workspace_id=$1 AND owner_id=$2 AND series_id=$3 AND id=$4 AND row_version=$7
RETURNING *;

-- name: CreateCalendarReminder :one
INSERT INTO calendar_reminders (workspace_id,owner_id,id,item_id,occurrence_id,rule,channel,scheduled_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING *;

-- name: EditCalendarReminder :one
UPDATE calendar_reminders SET rule=$4,channel=$5,scheduled_at=$6,row_version=row_version+1
WHERE workspace_id=$1 AND owner_id=$2 AND id=$3 AND row_version=$7
RETURNING *;
