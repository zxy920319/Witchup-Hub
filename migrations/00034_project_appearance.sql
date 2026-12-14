-- +goose Up
ALTER TABLE projects ADD COLUMN category text NOT NULL DEFAULT '' CHECK(length(category)<=80),
 ADD COLUMN background text NOT NULL DEFAULT '' CHECK(octet_length(background)<=1048576),
 ADD COLUMN dimming integer NOT NULL DEFAULT 0 CHECK(dimming BETWEEN 0 AND 90);
-- +goose Down
ALTER TABLE projects ADD CONSTRAINT plain_before_downgrade CHECK(category='' AND background='' AND dimming=0);
ALTER TABLE projects DROP CONSTRAINT plain_before_downgrade,DROP COLUMN category,DROP COLUMN background,DROP COLUMN dimming;
