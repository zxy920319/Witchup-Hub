-- +goose Up
ALTER TABLE delivery_inbox ADD COLUMN next_attempt_at timestamptz;
CREATE INDEX delivery_inbox_due ON delivery_inbox
 (workspace_id,github_id,coalesce(next_attempt_at,received_at),delivery_id)
 WHERE completed_at IS NULL;

-- +goose Down
-- Downgrade loses scheduling hints only. Pending events remain eligible.
DROP INDEX delivery_inbox_due;
ALTER TABLE delivery_inbox DROP COLUMN next_attempt_at;
