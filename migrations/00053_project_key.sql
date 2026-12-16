-- +goose Up
-- Project edits and ticket creation serialize on the project row. A prefix
-- from an import or transfer may already have numbers above our counter.
-- +goose StatementBegin
CREATE FUNCTION advance_project_counter() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO ticket_counters(project_id,last_number)
 SELECT NEW.id,max(split_part(ticket_key,'-',2)::numeric)
 FROM ticket_numbers
 WHERE workspace_id=NEW.workspace_id AND project_id=NEW.id
   AND split_part(ticket_key,'-',1)=NEW.project_key
 HAVING count(*)>0
 ON CONFLICT(project_id) DO UPDATE
 SET last_number=greatest(ticket_counters.last_number,excluded.last_number);
 RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER project_key_changed AFTER UPDATE OF project_key ON projects
 FOR EACH ROW WHEN (OLD.project_key IS DISTINCT FROM NEW.project_key)
 EXECUTE FUNCTION advance_project_counter();

-- +goose Down
-- Keep all issued numbers and counter advances.
DROP TRIGGER project_key_changed ON projects;
DROP FUNCTION advance_project_counter();
