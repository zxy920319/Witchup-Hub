-- +goose Up
CREATE TABLE board_positions (
 workspace_id uuid NOT NULL,project_id uuid NOT NULL,ticket_id uuid NOT NULL,
 position bigint NOT NULL, PRIMARY KEY(workspace_id,project_id,ticket_id),
 FOREIGN KEY(workspace_id,project_id,ticket_id) REFERENCES ticket_work(workspace_id,project_id,id)
);
-- +goose Down
DROP TABLE board_positions;
