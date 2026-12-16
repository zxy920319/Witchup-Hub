-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION hub_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM pg_notify('witchup_live', (CASE WHEN TG_OP='DELETE' THEN OLD.workspace_id ELSE NEW.workspace_id END)::text || ':' || TG_ARGV[0]);
 RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON ticket_work FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON executions FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON execution_results FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON remote_progress FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON board_positions FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON delivery_history FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON run_events FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON result_reviews FOR EACH ROW EXECUTE FUNCTION hub_changed('board');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON projects FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON documents FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON document_revisions FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON project_records FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON project_charters FOR EACH ROW EXECUTE FUNCTION hub_changed('projects');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON calendar_items FOR EACH ROW EXECUTE FUNCTION hub_changed('calendar');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON calendar_reminders FOR EACH ROW EXECUTE FUNCTION hub_changed('calendar');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON calendar_occurrences FOR EACH ROW EXECUTE FUNCTION hub_changed('calendar');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON vault_pairs FOR EACH ROW EXECUTE FUNCTION hub_changed('vault');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON vault_events FOR EACH ROW EXECUTE FUNCTION hub_changed('vault');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON vault_runs FOR EACH ROW EXECUTE FUNCTION hub_changed('vault');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON vault_proposals FOR EACH ROW EXECUTE FUNCTION hub_changed('vault');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON assistant_devices FOR EACH ROW EXECUTE FUNCTION hub_changed('assistant');
CREATE TRIGGER hub_change AFTER INSERT OR UPDATE OR DELETE ON assistant_reviews FOR EACH ROW EXECUTE FUNCTION hub_changed('assistant');

-- +goose Down
DROP TRIGGER hub_change ON ticket_work;
DROP TRIGGER hub_change ON executions;
DROP TRIGGER hub_change ON execution_results;
DROP TRIGGER hub_change ON remote_progress;
DROP TRIGGER hub_change ON board_positions;
DROP TRIGGER hub_change ON delivery_history;
DROP TRIGGER hub_change ON run_events;
DROP TRIGGER hub_change ON result_reviews;
DROP TRIGGER hub_change ON projects;
DROP TRIGGER hub_change ON documents;
DROP TRIGGER hub_change ON document_revisions;
DROP TRIGGER hub_change ON project_records;
DROP TRIGGER hub_change ON project_charters;
DROP TRIGGER hub_change ON calendar_items;
DROP TRIGGER hub_change ON calendar_reminders;
DROP TRIGGER hub_change ON calendar_occurrences;
DROP TRIGGER hub_change ON vault_pairs;
DROP TRIGGER hub_change ON vault_events;
DROP TRIGGER hub_change ON vault_runs;
DROP TRIGGER hub_change ON vault_proposals;
DROP TRIGGER hub_change ON assistant_devices;
DROP TRIGGER hub_change ON assistant_reviews;
DROP FUNCTION hub_changed();
