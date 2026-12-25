-- +goose Up
-- A development dispatch names the local tool that executes it. The computer
-- still decides whether that pinned tool is installed and ready.
ALTER TABLE assistant_dispatches DROP CONSTRAINT assistant_dispatches_agent_check;
ALTER TABLE assistant_dispatches ADD CONSTRAINT assistant_dispatches_agent_check CHECK(agent IN ('codex','dsh','agy','grok','codebuddy'));
-- +goose Down
-- Rewriting a recorded tool would invent history; keep this migration while
-- CodeBuddy dispatches exist.
-- +goose StatementBegin
DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM assistant_dispatches WHERE agent='codebuddy') THEN
  RAISE EXCEPTION 'CodeBuddy dispatches exist; keep migration 81 applied';
 END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE assistant_dispatches DROP CONSTRAINT assistant_dispatches_agent_check;
ALTER TABLE assistant_dispatches ADD CONSTRAINT assistant_dispatches_agent_check CHECK(agent IN ('codex','dsh','agy','grok'));
