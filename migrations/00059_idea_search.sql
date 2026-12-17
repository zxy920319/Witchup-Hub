-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION idea_text(doc jsonb) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
 SELECT lower(concat_ws(E'\n',doc->>'title',doc->>'original',doc->>'summary',
 (SELECT string_agg(n->>'text',E'\n' ORDER BY ord) FROM jsonb_array_elements(nullif(doc->'context','null')) WITH ORDINALITY AS notes(n,ord))))
$$;
-- +goose StatementEnd
-- Two-character substrings support short queries without a server extension.
-- +goose StatementBegin
CREATE FUNCTION idea_pairs(body text) RETURNS text[] LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
 SELECT ARRAY(SELECT DISTINCT pair FROM (
  SELECT ch || lead(ch) OVER (ORDER BY pos) pair
  FROM string_to_table(body,NULL) WITH ORDINALITY AS chars(ch,pos)
 ) pairs WHERE pair IS NOT NULL)
$$;
-- +goose StatementEnd
CREATE INDEX idea_keywords ON ideas USING gin (idea_pairs(idea_text(data)));
CREATE INDEX idea_listing ON ideas(workspace_id,((data->>'pinned')::boolean) DESC, updated_at DESC,id);
-- +goose Down
DROP INDEX idea_listing,idea_keywords;
DROP FUNCTION idea_pairs(text),idea_text(jsonb);
