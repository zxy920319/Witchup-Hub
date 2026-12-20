-- +goose Up
CREATE TABLE waza_combos (
 workspace_id uuid NOT NULL REFERENCES workspaces,
 id uuid NOT NULL,
 title text NOT NULL,
 version bigint NOT NULL CHECK(version > 0),
 updated_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(workspace_id,id)
);
CREATE TABLE waza_steps (
 workspace_id uuid NOT NULL,
 combo_id uuid NOT NULL,
 position integer NOT NULL,
 prompt_id uuid NOT NULL,
 PRIMARY KEY(workspace_id,combo_id,position),
 FOREIGN KEY(workspace_id,combo_id) REFERENCES waza_combos ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,prompt_id) REFERENCES waza_prompts ON DELETE RESTRICT
);
CREATE INDEX waza_step_prompt ON waza_steps(workspace_id,prompt_id);

-- +goose Down
DROP TABLE waza_steps, waza_combos;
