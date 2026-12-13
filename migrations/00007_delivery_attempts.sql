-- +goose Up
-- Keep the dispatch boundary on the same row that recovery locks.
ALTER TABLE outbox_jobs ADD COLUMN dispatch_started boolean NOT NULL DEFAULT true;
CREATE TABLE calendar_delivery_attempts (
    job_id uuid NOT NULL REFERENCES outbox_jobs(id),
    attempt integer NOT NULL,
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    outcome text NOT NULL DEFAULT 'preparing' CHECK (outcome IN
        ('preparing','sending','delivered','unknown','retryable','permanent','obsolete')),
    receipt text NOT NULL DEFAULT '',
    PRIMARY KEY (job_id,attempt)
);

-- Keep a record even when the process dies between lease and provider reply.
-- +goose StatementBegin
CREATE FUNCTION record_calendar_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.state='leased' AND OLD.state='pending' THEN
        INSERT INTO calendar_delivery_attempts(job_id,attempt) VALUES (NEW.id,NEW.attempts);
    ELSIF NEW.state='leased' AND NEW.dispatch_started AND NOT OLD.dispatch_started THEN
        UPDATE calendar_delivery_attempts SET outcome='sending'
        WHERE job_id=NEW.id AND attempt=NEW.attempts;
    ELSIF OLD.state='leased' AND NEW.state<>'leased' THEN
        UPDATE calendar_delivery_attempts SET finished_at=clock_timestamp(),
            outcome=CASE WHEN outcome='preparing' THEN 'retryable' ELSE 'unknown' END
        WHERE job_id=OLD.id AND attempt=OLD.attempts AND outcome IN ('preparing','sending');
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER calendar_attempt AFTER UPDATE OF state, dispatch_started ON outbox_jobs
    FOR EACH ROW WHEN (NEW.topic='calendar.reminder') EXECUTE FUNCTION record_calendar_attempt();

-- +goose Down
DROP TRIGGER calendar_attempt ON outbox_jobs;
DROP FUNCTION record_calendar_attempt();
DROP TABLE calendar_delivery_attempts;
ALTER TABLE outbox_jobs DROP COLUMN dispatch_started;
