-- +goose Up
ALTER TABLE ticket_work ADD COLUMN due_date date CHECK (isfinite(due_date));
CREATE INDEX ticket_due_range ON ticket_work(workspace_id, project_id, due_date)
    WHERE due_date IS NOT NULL;

-- Only independent entries live here. A recurring task is its own series root.
CREATE TABLE calendar_items (
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    id uuid NOT NULL,
    project_id uuid,
    kind text NOT NULL CHECK (kind IN ('event','personal_task','recurring_task')),
    title text NOT NULL CHECK (btrim(title) <> ''),
    time_zone text NOT NULL CHECK (btrim(time_zone) <> ''),
    local_start timestamp NOT NULL CHECK (isfinite(local_start)),
    local_end timestamp CHECK (isfinite(local_end) AND local_end > local_start),
    all_day boolean NOT NULL,
    recurrence text,
    completed_at timestamptz CHECK (isfinite(completed_at)),
    row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
    PRIMARY KEY (workspace_id, owner_id, id),
    FOREIGN KEY (workspace_id, owner_id) REFERENCES actors(workspace_id, id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects(workspace_id, id),
    CHECK (NOT all_day OR (local_start::time = time '00:00' AND local_end::time = time '00:00')),
    CHECK (kind = 'event' OR local_end IS NULL),
    CHECK (kind = 'personal_task' OR completed_at IS NULL),
    CHECK ((kind = 'recurring_task') = (recurrence IS NOT NULL)),
    CHECK (btrim(recurrence) <> ''),
    UNIQUE (workspace_id, owner_id, id, kind)
);

CREATE TABLE calendar_occurrences (
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    series_id uuid NOT NULL,
    series_kind text NOT NULL DEFAULT 'recurring_task' CHECK (series_kind = 'recurring_task'),
    id uuid NOT NULL,
    recurrence_key text NOT NULL CHECK (btrim(recurrence_key) <> ''),
    scheduled_local timestamp NOT NULL CHECK (isfinite(scheduled_local)),
    scheduled_at timestamptz NOT NULL CHECK (isfinite(scheduled_at)),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','completed','skipped')),
    completed_at timestamptz CHECK (isfinite(completed_at)),
    row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
    PRIMARY KEY (workspace_id, owner_id, series_id, id),
    UNIQUE (workspace_id, owner_id, series_id, recurrence_key),
    FOREIGN KEY (workspace_id, owner_id, series_id, series_kind)
        REFERENCES calendar_items(workspace_id, owner_id, id, kind),
    CHECK ((status = 'completed') = (completed_at IS NOT NULL))
);

CREATE TABLE calendar_reminders (
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    id uuid NOT NULL,
    item_id uuid NOT NULL,
    occurrence_id uuid,
    rule text NOT NULL CHECK (btrim(rule) <> ''),
    channel text NOT NULL CHECK (btrim(channel) <> ''),
    scheduled_at timestamptz NOT NULL CHECK (isfinite(scheduled_at)),
    row_version bigint NOT NULL DEFAULT 1 CHECK (row_version > 0),
    PRIMARY KEY (workspace_id, owner_id, id),
    FOREIGN KEY (workspace_id, owner_id, item_id) REFERENCES calendar_items,
    FOREIGN KEY (workspace_id, owner_id, item_id, occurrence_id) REFERENCES calendar_occurrences
);

-- +goose Down
DROP TABLE calendar_reminders, calendar_occurrences, calendar_items;
ALTER TABLE ticket_work DROP COLUMN due_date;
