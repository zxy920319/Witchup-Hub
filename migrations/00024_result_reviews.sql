-- +goose Up
CREATE TABLE result_reviews (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, ticket_id uuid NOT NULL,
 seq bigint NOT NULL, request_id uuid NOT NULL, actor_id uuid NOT NULL,
 ticket_version bigint NOT NULL, kind text NOT NULL CHECK(kind IN ('addition','defect','verified')),
 note text NOT NULL, recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(workspace_id,project_id,ticket_id,seq), UNIQUE(workspace_id,request_id),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
CREATE TRIGGER immutable_review BEFORE UPDATE OR DELETE ON result_reviews FOR EACH ROW EXECUTE FUNCTION protect_revision();
CREATE VIEW outstanding_defects AS
 SELECT * FROM (SELECT DISTINCT ON(workspace_id,project_id,ticket_id) * FROM result_reviews
 WHERE kind!='addition' ORDER BY workspace_id,project_id,ticket_id,seq DESC) latest WHERE kind='defect';
-- +goose Down
DROP VIEW outstanding_defects;
DROP TABLE result_reviews;
