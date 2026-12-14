export const attentionMigration=`
ALTER TABLE provider_effects ADD COLUMN effect_ticket_id TEXT GENERATED ALWAYS AS (json_extract(record,'$.payload.ticket_id')) VIRTUAL;
ALTER TABLE provider_effects ADD COLUMN effect_decision_id TEXT GENERATED ALWAYS AS (json_extract(record,'$.payload.decision_id')) VIRTUAL;
CREATE INDEX effect_decision_status ON provider_effects(effect_decision_id,kind,status);
CREATE INDEX effect_ticket_status ON provider_effects(effect_ticket_id,kind,status);
CREATE INDEX pending_question_turn ON provider_requests(session_id,turn_id,state);
`;
