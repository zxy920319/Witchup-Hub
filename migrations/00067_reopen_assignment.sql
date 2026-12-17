-- +goose Up
-- Match the completed assignment, not just any historical participation.
-- +goose StatementBegin
CREATE FUNCTION completed_assignment(t ticket_work) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT EXISTS (
   SELECT FROM executions e
   WHERE (e.workspace_id,e.project_id,e.ticket_id)=(t.workspace_id,t.project_id,t.id)
     AND e.session_id=t.session_id AND e.assignment_epoch=t.assignment_epoch
     AND e.state='completed'
 ) AND NOT EXISTS (
   SELECT FROM executions e
   WHERE (e.workspace_id,e.project_id,e.ticket_id)=(t.workspace_id,t.project_id,t.id)
     AND e.state='active'
 );
$$;
-- +goose StatementEnd

-- Repair cards already returned to Todo. Preserve the manual In progress
-- marker until the owner actually moves that card back to Todo.
UPDATE ticket_work t SET session_id=NULL, assignment_epoch=assignment_epoch+1,
 row_version=row_version+1
WHERE t.state='todo' AND t.session_id IS NOT NULL AND completed_assignment(t)
 AND EXISTS (SELECT FROM owner_board_moves m
   WHERE (m.workspace_id,m.project_id,m.ticket_id)=(t.workspace_id,t.project_id,t.id)
     AND m.previous_state='done' AND m.state IN ('todo','in_progress'));

-- +goose Down
-- Never restore stale ownership over a subsequent claim.
DROP FUNCTION completed_assignment(ticket_work);
