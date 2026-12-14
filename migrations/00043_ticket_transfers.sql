-- +goose Up
CREATE TABLE ticket_offers (
 workspace_id uuid NOT NULL, id uuid NOT NULL, source uuid NOT NULL, destination uuid NOT NULL,
 session_id uuid NOT NULL, grant_id uuid NOT NULL, versions jsonb NOT NULL,
 expires_at timestamptz NOT NULL DEFAULT now()+interval '30 minutes',
 PRIMARY KEY(workspace_id,id), CHECK(source<>destination),
 FOREIGN KEY(workspace_id,source,session_id) REFERENCES collaboration_sessions,
 FOREIGN KEY(workspace_id,destination) REFERENCES projects(workspace_id,id)
);
CREATE TABLE ticket_transfers (
 workspace_id uuid NOT NULL, offer uuid NOT NULL, ticket_id uuid NOT NULL,
 destination uuid NOT NULL, accepted_by uuid NOT NULL, ticket json NOT NULL,
 accepted_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,offer,ticket_id),
 FOREIGN KEY(workspace_id,offer) REFERENCES ticket_offers,
 FOREIGN KEY(workspace_id,destination,accepted_by) REFERENCES collaboration_sessions
);
CREATE TRIGGER immutable_offer BEFORE UPDATE OR DELETE ON ticket_offers FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE TRIGGER immutable_transfer BEFORE UPDATE OR DELETE ON ticket_transfers FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
ALTER TABLE ticket_transfers ADD CONSTRAINT no_moved_tickets CHECK(false);
DROP TABLE ticket_transfers;
DROP TABLE ticket_offers;
