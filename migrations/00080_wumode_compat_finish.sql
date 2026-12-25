-- +goose Up
-- Finish the upgrade for rows written before 00079 covered every known name.
-- These are display/slug changes; project UUIDs, GitHub IDs and other stable
-- identities are left untouched.

WITH names(old_name, new_name) AS (VALUES
  ('Witchup', 'WuMode'),
  ('witchup', 'WuMode'),
  ('Witchup Hub', 'WuMode Hub'),
  ('Witchup Assistant', 'WuMode Assistant'),
  ('Witchup Home', 'WuMode Home'),
  ('Witchup Memory', 'WuMode Memory'),
  ('Witchup Messenger', 'WuMode Messenger'),
  ('Witchup Vault', 'WuMode Vault')
)
UPDATE projects p
   SET name = n.new_name, row_version = p.row_version + 1
  FROM names n
 WHERE p.name = n.old_name;

WITH mapping(old_slug, new_slug, new_name) AS (VALUES
  ('witchup', 'wumode', 'WuMode'),
  ('witchup-hub', 'wumode-hub', 'WuMode Hub'),
  ('witchup-assistant', 'wumode-assistant', 'WuMode Assistant'),
  ('witchup-home', 'wumode-home', 'WuMode Home'),
  ('witchup-memory', 'wumode-memory', 'WuMode Memory'),
  ('witchup-messenger', 'wumode-messenger', 'WuMode Messenger'),
  ('witchup-vault', 'wumode-vault', 'WuMode Vault')
)
UPDATE memory_projects mp
   SET slug = m.new_slug,
       registry = mp.registry || jsonb_build_object(
         'Slug', m.new_slug,
         'Name', m.new_name,
         'Spaces', COALESCE((
           SELECT jsonb_agg(to_jsonb(CASE WHEN s = 'witchup' THEN 'wumode' ELSE s END) ORDER BY s)
             FROM jsonb_array_elements_text(COALESCE(mp.registry->'Spaces', '[]'::jsonb)) s
         ), '[]'::jsonb),
         'Repositories', COALESCE((
           SELECT jsonb_agg(CASE
             WHEN r->>'Name' IN ('zxy920319/Witchup-Hub', 'zxy920319/witchup-hub')
               THEN jsonb_set(r, '{Name}', to_jsonb('zxy920319/WuMode-Hub'::text), true)
             WHEN r->>'Name' IN ('zxy920319/Witchup-Memory', 'zxy920319/witchup-memory')
               THEN jsonb_set(r, '{Name}', to_jsonb('zxy920319/WuMode-Memory'::text), true)
             WHEN r->>'Name' IN ('zxy920319/Witchup-Client', 'zxy920319/Witchup-Cli')
               THEN jsonb_set(r, '{Name}', to_jsonb('zxy920319/WuMode-Cli'::text), true)
             WHEN r->>'Name' IN ('zxy920319/Witchup', 'zxy920319/witchup')
               THEN jsonb_set(r, '{Name}', to_jsonb('zxy920319/WuMode-Deck'::text), true)
             ELSE r
           END ORDER BY r->>'ID', r->>'Name')
             FROM jsonb_array_elements(COALESCE(mp.registry->'Repositories', '[]'::jsonb)) r
         ), '[]'::jsonb),
         'Aliases', CASE
           WHEN mp.registry ? 'Aliases' THEN mp.registry->'Aliases'
           ELSE jsonb_build_array(m.old_slug)
         END
       )
  FROM mapping m
 WHERE mp.slug IN (m.old_slug, m.new_slug);

UPDATE memory_spaces
   SET name = 'WuMode'
 WHERE space_id = 'wumode' AND name = 'Witchup';

-- 00079 introduced new repository binding names but omitted the existing
-- repository URL variants in the immutability-safe copy. Replace the Deck URL
-- and carry forward alias/strategy settings that the earlier copy reset.
WITH latest AS (
  SELECT s.*, row_number() OVER (PARTITION BY workspace_id, project_id ORDER BY version DESC) AS position
    FROM project_repository_settings s
),
previous AS (
  SELECT p.workspace_id, p.project_id, p.aliases, p.strategy
    FROM project_repository_settings p
    JOIN latest l ON (l.workspace_id, l.project_id, l.version - 1) = (p.workspace_id, p.project_id, p.version)
   WHERE l.position = 1
)
INSERT INTO project_repository_settings (
    workspace_id, project_id, version, canonical_url, integration_branch,
    binding_revision, actor_id, aliases, strategy
)
SELECT l.workspace_id, l.project_id, l.version + 1,
       CASE
         WHEN l.canonical_url LIKE '%/Witchup.git' THEN replace(l.canonical_url, '/Witchup.git', '/WuMode-Deck.git')
         WHEN l.canonical_url LIKE '%/Witchup' THEN replace(l.canonical_url, '/Witchup', '/WuMode-Deck')
         ELSE l.canonical_url
       END,
       l.integration_branch, l.binding_revision, l.actor_id,
       CASE WHEN l.aliases = '' AND p.aliases IS NOT NULL THEN p.aliases ELSE l.aliases END,
       COALESCE(l.strategy, p.strategy, (SELECT b.merge_method FROM repository_bindings b
         WHERE (b.workspace_id, b.project_id, b.revision) = (l.workspace_id, l.project_id, l.binding_revision)), 'merge')
  FROM latest l
  LEFT JOIN previous p USING (workspace_id, project_id)
 WHERE l.position = 1
   AND (
     (l.canonical_url LIKE '%/Witchup.git' AND l.canonical_url <> replace(l.canonical_url, '/Witchup.git', '/WuMode-Deck.git'))
     OR (l.canonical_url LIKE '%/Witchup' AND l.canonical_url NOT LIKE '%/Witchup.git'
         AND l.canonical_url <> replace(l.canonical_url, '/Witchup', '/WuMode-Deck'))
     OR (l.aliases = '' AND COALESCE(p.aliases, '') <> '')
     OR (l.strategy IS NULL AND p.strategy IS NOT NULL)
   );

-- 00079 switched the notification channel while the previous image only
-- listens on the old one. Notify both while operators may roll back an image.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION hub_changed() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  PERFORM pg_notify('wumode_live', (CASE WHEN TG_OP='DELETE' THEN OLD.workspace_id ELSE NEW.workspace_id END)::text || ':' || TG_ARGV[0]);
  PERFORM pg_notify('witchup_live', (CASE WHEN TG_OP='DELETE' THEN OLD.workspace_id ELSE NEW.workspace_id END)::text || ':' || TG_ARGV[0]);
  RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- This forward-compatibility migration only corrects data written by 00079.
-- Reverting it would restore stale names, so no reverse data update is defined.
SELECT 1;
