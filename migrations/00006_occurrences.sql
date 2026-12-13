-- +goose Up
-- One slot per civil date in the supported CAL-03 subset. The key stays
-- fixed even when an individual occurrence moves to a different date.
ALTER TABLE calendar_occurrences
    ALTER COLUMN scheduled_at DROP NOT NULL,
    ADD COLUMN moved boolean NOT NULL DEFAULT false,
    ADD COLUMN withdrawn boolean NOT NULL DEFAULT false,
    ADD CHECK (NOT withdrawn OR (status = 'pending' AND NOT moved));

CREATE INDEX occurrence_agenda ON calendar_occurrences
    (workspace_id,owner_id,series_id,scheduled_local) WHERE NOT withdrawn;

CREATE TABLE calendar_segments (
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    series_id uuid NOT NULL,
    effective_date date NOT NULL CHECK (isfinite(effective_date)),
    local_start timestamp NOT NULL CHECK (local_start::date = effective_date),
    recurrence text NOT NULL CHECK (btrim(recurrence) <> ''),
    PRIMARY KEY (workspace_id,owner_id,series_id,effective_date),
    FOREIGN KEY (workspace_id,owner_id,series_id) REFERENCES calendar_items
);

-- +goose Down
DROP TABLE calendar_segments;
DROP INDEX occurrence_agenda;
-- Preserve the civil fields for old readers that require a non-null instant.
UPDATE calendar_occurrences SET scheduled_at=scheduled_local AT TIME ZONE 'UTC'
WHERE scheduled_at IS NULL;
ALTER TABLE calendar_occurrences
    DROP COLUMN withdrawn, DROP COLUMN moved, ALTER COLUMN scheduled_at SET NOT NULL;
