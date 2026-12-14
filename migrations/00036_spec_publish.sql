-- +goose Up
-- Publishing is opt-in. Existing planning grants retain draft access only.
-- Downgrade preserves revoked grants from later versions for audit.
ALTER TABLE agent_grants DROP CONSTRAINT agent_grants_scopes_check,
 ADD CONSTRAINT agent_grants_scopes_check CHECK (
   array_ndims(scopes)=1 AND array_position(scopes,NULL) IS NULL
   AND scopes @> ARRAY['read']
   AND (revoked_at IS NOT NULL OR scopes <@ ARRAY['read','plan:write','claim','execution:start','execution:report',
     'execution:complete','project:create','instruction:publish','review:write','spec:publish'])
 );
-- +goose Down
ALTER TABLE agent_grants ADD CONSTRAINT revoke_publish_before_down
 CHECK (NOT ('spec:publish'=ANY(scopes)) OR revoked_at IS NOT NULL);
ALTER TABLE agent_grants DROP CONSTRAINT revoke_publish_before_down,
 DROP CONSTRAINT agent_grants_scopes_check,
 ADD CONSTRAINT agent_grants_scopes_check CHECK (
   array_ndims(scopes)=1 AND array_position(scopes,NULL) IS NULL
   AND scopes @> ARRAY['read']
   AND scopes <@ ARRAY['read','plan:write','claim','execution:start','execution:report',
     'execution:complete','project:create','instruction:publish','review:write']
 ) NOT VALID;
