-- +goose Up
ALTER TABLE idea_provenance ADD COLUMN excerpt jsonb;
-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS(SELECT FROM idea_provenance WHERE excerpt IS NOT NULL) THEN
  RAISE EXCEPTION 'Preserve authorized excerpts before downgrade';
 END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE idea_provenance DROP COLUMN excerpt;
