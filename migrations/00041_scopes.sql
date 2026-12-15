-- +goose Up
ALTER TABLE agent_grants DROP CONSTRAINT agent_grants_scopes_check,
 ADD CONSTRAINT agent_grants_scopes_check CHECK (
   array_ndims(scopes)=1 AND array_position(scopes,NULL) IS NULL
   AND scopes @> ARRAY['read']
   AND (revoked_at IS NOT NULL OR scopes <@ ARRAY['read','plan:write','claim','execution:start','execution:report',
     'execution:complete','project:create','instruction:publish','review:write','spec:publish','project:manage','calendar:read','calendar:write','vault:manage'])
 );
-- +goose Down
ALTER TABLE agent_grants ADD CONSTRAINT revoke_before_00041 CHECK (NOT (scopes && ARRAY['vault:manage']) OR revoked_at IS NOT NULL);
ALTER TABLE agent_grants DROP CONSTRAINT revoke_before_00041;
ALTER TABLE agent_grants DROP CONSTRAINT agent_grants_scopes_check,
 ADD CONSTRAINT agent_grants_scopes_check CHECK (
   array_ndims(scopes)=1 AND array_position(scopes,NULL) IS NULL
   AND scopes @> ARRAY['read']
   AND (revoked_at IS NOT NULL OR scopes <@ ARRAY['read','plan:write','claim','execution:start','execution:report',
     'execution:complete','project:create','instruction:publish','review:write','spec:publish','project:manage','calendar:read','calendar:write'])
 ) NOT VALID;
