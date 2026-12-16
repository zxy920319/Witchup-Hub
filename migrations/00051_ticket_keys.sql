-- +goose Up
LOCK TABLE ticket_work IN ACCESS EXCLUSIVE MODE;

-- Keep reservations after a hard delete. Only ticket_work determines visibility.
CREATE TABLE ticket_numbers (
 workspace_id uuid NOT NULL,
 project_id uuid NOT NULL,
 ticket_id uuid NOT NULL,
 ticket_key text NOT NULL CHECK (ticket_key ~ '^[A-Z][A-Z0-9]{1,15}-([0-9]{3}|[1-9][0-9]{3,})$' AND right(ticket_key,4)<>'-000'),
 PRIMARY KEY(workspace_id,project_id,ticket_id),
 UNIQUE(workspace_id,project_id,ticket_key),
 FOREIGN KEY(workspace_id,project_id) REFERENCES projects(workspace_id,id)
);
CREATE TABLE ticket_counters (
 project_id uuid PRIMARY KEY REFERENCES projects(id),
 last_number numeric NOT NULL CHECK(last_number>=0 AND last_number=trunc(last_number))
);

-- Preview begin
CREATE VIEW ticket_number_plan AS
WITH source AS (
 SELECT w.workspace_id,w.project_id,w.id FROM ticket_work w
 UNION
 SELECT workspace_id,(record->>'project_id')::uuid,source_id::uuid
 FROM legacy_records WHERE collection='tickets' AND source_id IS NOT NULL AND record->>'project_id' IS NOT NULL
), candidates AS (
 SELECT s.*,p.project_key,r.record->>'key' old_key,
 coalesce(c.created_at,CASE WHEN pg_input_is_valid(r.record->>'created_at','timestamptz')
 THEN (r.record->>'created_at')::timestamptz END,
 (SELECT min(recorded_at) FROM audit_events WHERE action='ticket.registered'
 AND (workspace_id,project_id,subject_id)=(s.workspace_id,s.project_id,s.id)),
 (SELECT min(created_at) FROM context_snapshots WHERE (workspace_id,project_id,ticket_id)=(s.workspace_id,s.project_id,s.id))) born
 FROM source s JOIN projects p ON p.workspace_id=s.workspace_id AND p.id=s.project_id
 LEFT JOIN owner_captures c ON (c.workspace_id,c.project_id,c.id)=(s.workspace_id,s.project_id,s.id)
 LEFT JOIN LATERAL (SELECT record FROM legacy_records WHERE workspace_id=s.workspace_id AND collection='tickets'
 AND source_id=s.id::text AND record->>'project_id'=s.project_id::text ORDER BY ordinal LIMIT 1) r ON true
), ranked AS (
 SELECT *,row_number() OVER(PARTITION BY project_id,old_key ORDER BY born,id) occurrence,
 old_key ~ '^[A-Z][A-Z0-9]{1,15}-([0-9]{3}|[1-9][0-9]{3,})$' AND right(old_key,4)<>'-000' valid
 FROM candidates
), numbered AS (
 SELECT *,coalesce(max(CASE WHEN valid AND split_part(old_key,'-',1)=project_key
 THEN split_part(old_key,'-',2)::numeric END) OVER(PARTITION BY project_id),0)
 + count(*) FILTER(WHERE valid IS NOT TRUE OR occurrence>1) OVER(PARTITION BY project_id ORDER BY born,id) seq
 FROM ranked
)
SELECT workspace_id,project_id,id,project_key,old_key,born,valid,occurrence,
 CASE WHEN valid AND occurrence=1 THEN old_key ELSE project_key||'-'||lpad(seq::text,greatest(3,length(seq::text)),'0') END ticket_key
FROM numbered;
-- Preview end

-- +goose StatementBegin
CREATE FUNCTION seed_ticket_numbers() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO ticket_numbers SELECT workspace_id,project_id,id,ticket_key FROM ticket_number_plan
 ON CONFLICT(workspace_id,project_id,ticket_id) DO NOTHING;
 INSERT INTO ticket_counters
 SELECT n.project_id,max(split_part(n.ticket_key,'-',2)::numeric)
 FROM ticket_numbers n JOIN projects p ON p.id=n.project_id
 WHERE split_part(n.ticket_key,'-',1)=p.project_key GROUP BY n.project_id
 ON CONFLICT(project_id) DO UPDATE SET last_number=greatest(ticket_counters.last_number,excluded.last_number);
END $$;
-- +goose StatementEnd
SELECT seed_ticket_numbers();

-- +goose StatementBegin
CREATE FUNCTION assign_ticket_number() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE seq text;
BEGIN
 IF EXISTS(SELECT FROM ticket_numbers WHERE (workspace_id,project_id,ticket_id)=(NEW.workspace_id,NEW.project_id,NEW.id)) THEN
  RETURN NEW;
 END IF;
 INSERT INTO ticket_counters VALUES(NEW.project_id,1)
 ON CONFLICT(project_id) DO UPDATE SET last_number=ticket_counters.last_number+1
 RETURNING last_number::text INTO seq;
 INSERT INTO ticket_numbers SELECT NEW.workspace_id,NEW.project_id,NEW.id,
 project_key||'-'||lpad(seq,greatest(3,length(seq)),'0') FROM projects WHERE id=NEW.project_id;
 RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER ticket_number_allocated AFTER INSERT ON ticket_work FOR EACH ROW EXECUTE FUNCTION assign_ticket_number();
-- +goose StatementBegin
CREATE FUNCTION immutable_ticket_number() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'Immutable ticket identity'; END $$;
-- +goose StatementEnd
CREATE TRIGGER protect_ticket_number BEFORE UPDATE OR DELETE ON ticket_numbers FOR EACH ROW EXECUTE FUNCTION immutable_ticket_number();
CREATE TRIGGER protect_ticket_identity BEFORE UPDATE OF workspace_id,id ON ticket_work FOR EACH ROW
 WHEN ((OLD.workspace_id,OLD.id) IS DISTINCT FROM (NEW.workspace_id,NEW.id)) EXECUTE FUNCTION immutable_ticket_number();

-- Keep both reservations on authorized project transfer. Visibility follows ticket_work.
-- +goose StatementBegin
CREATE FUNCTION carry_ticket_number() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE original text;
BEGIN
 SELECT ticket_key INTO STRICT original FROM ticket_numbers
 WHERE (workspace_id,project_id,ticket_id)=(OLD.workspace_id,OLD.project_id,OLD.id);
 INSERT INTO ticket_numbers VALUES(NEW.workspace_id,NEW.project_id,NEW.id,original)
 ON CONFLICT(workspace_id,project_id,ticket_id) DO NOTHING;
 IF NOT EXISTS(SELECT FROM ticket_numbers WHERE (workspace_id,project_id,ticket_id,ticket_key)
   =(NEW.workspace_id,NEW.project_id,NEW.id,original)) THEN RAISE EXCEPTION 'Ticket reservation mismatch'; END IF;
 INSERT INTO ticket_counters SELECT id,split_part(original,'-',2)::numeric FROM projects
 WHERE id=NEW.project_id AND project_key=split_part(original,'-',1)
 ON CONFLICT(project_id) DO UPDATE SET last_number=greatest(ticket_counters.last_number,excluded.last_number);
 RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER transfer_ticket_number AFTER UPDATE OF project_id ON ticket_work FOR EACH ROW
 WHEN (OLD.project_id<>NEW.project_id) EXECUTE FUNCTION carry_ticket_number();

-- +goose Down
ALTER TABLE ticket_numbers ADD CONSTRAINT empty_before_downgrade CHECK(false);
DROP TRIGGER transfer_ticket_number ON ticket_work;
DROP FUNCTION carry_ticket_number();
DROP TRIGGER protect_ticket_identity ON ticket_work;
DROP TRIGGER ticket_number_allocated ON ticket_work;
DROP FUNCTION assign_ticket_number();
DROP FUNCTION seed_ticket_numbers();
DROP VIEW ticket_number_plan;
DROP TABLE ticket_numbers,ticket_counters;
DROP FUNCTION immutable_ticket_number();
