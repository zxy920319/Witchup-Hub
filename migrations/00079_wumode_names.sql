-- +goose Up
-- Display and binding names move to WuMode. Project UUIDs, device bindings,
-- signatures and GitHub numeric repository IDs stay unchanged.

UPDATE projects SET name = 'WuMode Hub', row_version = row_version + 1
 WHERE name = 'Witchup Hub';
UPDATE projects SET name = 'WuMode Vault', row_version = row_version + 1
 WHERE name = 'Witchup Vault';
UPDATE projects SET name = 'WuMode Memory', row_version = row_version + 1
 WHERE name = 'Witchup Memory';
UPDATE projects SET name = 'WuMode', row_version = row_version + 1
 WHERE name = 'Witchup';

UPDATE memory_projects SET slug = 'wumode-hub' WHERE slug = 'witchup-hub';
UPDATE memory_projects SET slug = 'wumode' WHERE slug = 'witchup';
UPDATE memory_projects SET slug = 'wumode-vault' WHERE slug = 'witchup-vault';
UPDATE memory_projects SET slug = 'wumode-memory' WHERE slug = 'witchup-memory';

INSERT INTO memory_spaces(workspace_id, snapshot_id, space_id, name, description)
SELECT workspace_id, snapshot_id, 'wumode',
       CASE WHEN name IN ('Witchup', 'witchup') THEN 'WuMode' ELSE name END,
       description
  FROM memory_spaces WHERE space_id = 'witchup'
    ON CONFLICT DO NOTHING;
UPDATE memory_memberships SET space_id = 'wumode' WHERE space_id = 'witchup';
UPDATE memory_documents SET space_id = 'wumode' WHERE space_id = 'witchup';
DELETE FROM memory_spaces WHERE space_id = 'witchup';

-- +goose StatementBegin
DO $$
DECLARE c text;
BEGIN
  SELECT conname INTO c FROM pg_constraint
   WHERE conrelid = 'execution_charters'::regclass AND contype = 'f'
     AND pg_get_constraintdef(oid) LIKE '%space_charters%';
  IF c IS NOT NULL THEN
    EXECUTE format('ALTER TABLE execution_charters DROP CONSTRAINT %I', c);
  END IF;
END $$;
-- +goose StatementEnd
UPDATE space_charters SET space_id = 'wumode' WHERE space_id = 'witchup';
UPDATE execution_charters SET space_id = 'wumode' WHERE space_id = 'witchup';
ALTER TABLE execution_charters
  ADD FOREIGN KEY (workspace_id, source_id, space_id, version) REFERENCES space_charters;

-- repository_bindings rows are immutable. A rename keeps github_id and inserts
-- the next revision with the WuMode full name.
INSERT INTO repository_bindings (
    workspace_id, project_id, binding_id, revision, github_id, full_name, canonical_branch, merge_method
)
SELECT b.workspace_id, b.project_id, b.binding_id, b.revision + 1, b.github_id,
       CASE b.full_name
         WHEN 'zxy920319/Witchup-Hub' THEN 'zxy920319/WuMode-Hub'
         WHEN 'zxy920319/Witchup-Memory' THEN 'zxy920319/WuMode-Memory'
         WHEN 'zxy920319/Witchup-Client' THEN 'zxy920319/WuMode-Cli'
         WHEN 'zxy920319/Witchup-Cli' THEN 'zxy920319/WuMode-Cli'
         WHEN 'zxy920319/witchup' THEN 'zxy920319/WuMode-Deck'
         WHEN 'zxy920319/Witchup' THEN 'zxy920319/WuMode-Deck'
         ELSE b.full_name
       END,
       b.canonical_branch, b.merge_method
  FROM repository_bindings b
  JOIN (
        SELECT workspace_id, project_id, MAX(revision) AS revision
          FROM repository_bindings
         GROUP BY workspace_id, project_id
       ) latest
    ON (b.workspace_id, b.project_id, b.revision) = (latest.workspace_id, latest.project_id, latest.revision)
 WHERE b.full_name IN (
        'zxy920319/Witchup-Hub',
        'zxy920319/Witchup-Memory',
        'zxy920319/Witchup-Client',
        'zxy920319/Witchup-Cli',
        'zxy920319/witchup',
        'zxy920319/Witchup'
       );

INSERT INTO project_repository_settings (
    workspace_id, project_id, version, canonical_url, integration_branch, binding_revision, actor_id
)
SELECT s.workspace_id, s.project_id, s.version + 1,
       CASE
         WHEN s.canonical_url LIKE '%/Witchup-Hub.git' THEN replace(s.canonical_url, '/Witchup-Hub.git', '/WuMode-Hub.git')
         WHEN s.canonical_url LIKE '%/Witchup-Memory.git' THEN replace(s.canonical_url, '/Witchup-Memory.git', '/WuMode-Memory.git')
         WHEN s.canonical_url LIKE '%/Witchup-Client.git' THEN replace(s.canonical_url, '/Witchup-Client.git', '/WuMode-Cli.git')
         WHEN s.canonical_url LIKE '%/Witchup-Cli.git' THEN replace(s.canonical_url, '/Witchup-Cli.git', '/WuMode-Cli.git')
         ELSE s.canonical_url
       END,
       s.integration_branch,
       CASE
         WHEN b.full_name IN ('zxy920319/WuMode-Hub', 'zxy920319/WuMode-Memory', 'zxy920319/WuMode-Cli', 'zxy920319/WuMode-Deck')
           THEN b.revision
         ELSE s.binding_revision
       END,
       s.actor_id
  FROM project_repository_settings s
  JOIN (
        SELECT workspace_id, project_id, MAX(version) AS version
          FROM project_repository_settings
         GROUP BY workspace_id, project_id
       ) latest
    ON (s.workspace_id, s.project_id, s.version) = (latest.workspace_id, latest.project_id, latest.version)
  LEFT JOIN LATERAL (
        SELECT revision, full_name
          FROM repository_bindings
         WHERE workspace_id = s.workspace_id AND project_id = s.project_id
         ORDER BY revision DESC LIMIT 1
       ) b ON true
 WHERE s.canonical_url LIKE '%/Witchup-Hub.git'
    OR s.canonical_url LIKE '%/Witchup-Memory.git'
    OR s.canonical_url LIKE '%/Witchup-Client.git'
    OR s.canonical_url LIKE '%/Witchup-Cli.git'
    OR (s.binding_revision IS NOT NULL AND b.full_name LIKE 'zxy920319/WuMode-%');

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hub_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM pg_notify('wumode_live', (CASE WHEN TG_OP='DELETE' THEN OLD.workspace_id ELSE NEW.workspace_id END)::text || ':' || TG_ARGV[0]);
 RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hub_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 PERFORM pg_notify('witchup_live', (CASE WHEN TG_OP='DELETE' THEN OLD.workspace_id ELSE NEW.workspace_id END)::text || ':' || TG_ARGV[0]);
 RETURN NULL;
END;
$$;
-- +goose StatementEnd
