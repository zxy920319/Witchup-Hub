-- +goose Up
CREATE TABLE owner_board_moves (
 workspace_id uuid NOT NULL, project_id uuid NOT NULL, ticket_id uuid NOT NULL,
 version bigint NOT NULL, actor_id uuid NOT NULL, previous_state text NOT NULL,
 state text NOT NULL, note text NOT NULL, at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,project_id,ticket_id,version),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work,
 FOREIGN KEY(workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);
CREATE TRIGGER immutable_board_move BEFORE UPDATE OR DELETE ON owner_board_moves FOR EACH ROW EXECUTE FUNCTION protect_revision();
-- +goose Down
DROP TABLE owner_board_moves;
