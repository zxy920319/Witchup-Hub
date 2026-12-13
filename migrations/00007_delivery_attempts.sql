-- +goose Up
CREATE TABLE calendar_delivery_attempts (
    job_id uuid NOT NULL REFERENCES outbox_jobs(id),
    attempt integer NOT NULL,
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    finished_at timestamptz,
    outcome text NOT NULL DEFAULT 'sending' CHECK (outcome IN
        ('sending','delivered','unknown','retryable','permanent','obsolete')),
    receipt text NOT NULL DEFAULT '',
    PRIMARY KEY (job_id,attempt)
);

-- Keep a record even when the process dies between lease and provider reply.
-- +goose StatementBegin
CREATE FUNCTION record_calendar_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.state='leased' AND OLD.state='pending' THEN
        INSERT INTO calendar_delivery_attempts(job_id,attempt) VALUES (NEW.id,NEW.attempts);
    ELSIF OLD.state='leased' AND NEW.state<>'leased' THEN
        UPDATE calendar_delivery_attempts SET finished_at=clock_timestamp(),outcome='unknown'
        WHERE job_id=OLD.id AND attempt=OLD.attempts AND outcome='sending';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER calendar_attempt AFTER UPDATE OF state ON outbox_jobs
    FOR EACH ROW WHEN (NEW.topic='calendar.reminder') EXECUTE FUNCTION record_calendar_attempt();

-- +goose Down
DROP TRIGGER calendar_attempt ON outbox_jobs;
DROP FUNCTION record_calendar_attempt();
DROP TABLE calendar_delivery_attempts;
