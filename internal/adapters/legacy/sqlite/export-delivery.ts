import {contentHash} from './canonical.ts';
import {CommandError} from './commands.ts';
type Row=Record<string,any>;
const retry=(status:string)=>status==='unknown'||status==='sending'?'reconcile_first':status==='failed'?'explicit_retry':'none';
/** Whitelist the returned turn correlation; the native receipt itself never leaves its store. */
export function projectEffectDelivery(effect:Row,origin:Row|null,knownTurn:string|null){
 if(effect.kind!=='send'&&effect.kind!=='reply')return null;
 if(effect.response)return effect.kind==='send'?{...effect.response,status:effect.status,failure_code:effect.error_code??null,retry_policy:retry(effect.status),updated_at:effect.updated_at}:effect.response;
 const reply=effect.kind==='reply',input=effect.payload;if(reply&&!origin)throw new CommandError(422,'CHECKSUM_MISMATCH');
 return {id:effect.id,etag:`"delivery-${effect.id}-v1"`,session_id:effect.session_id,ticket_id:origin?.ticket_id??input.ticket_id,decision_id:input.decision_id??null,mode:reply?'provider_reply':input.mode,status:effect.status,thread_id:input.expected_thread_id,turn_id:reply?input.expected_turn_id:knownTurn,provider_request_id:reply?input.provider_request_id:null,failure_code:effect.error_code,retry_policy:retry(effect.status),created_at:effect.created_at,updated_at:effect.updated_at,text:reply?'':input.text,snapshot_id:origin?.snapshot_id??input.snapshot_id,expected_turn_id:input.expected_turn_id,expected_assignment_epoch:origin?.assignment_epoch??input.expected_assignment_epoch,command_sha256:effect.input_sha256,idempotency_key:effect.idempotency_key,provider_reply:reply?input:null};
}
export function validateEffectDelivery(effect:Row,delivery:Row,origin:Row|null){
 const bad=()=>{throw new CommandError(422,'VALIDATION_FAILED',{field:'deliveries.effect_correlation'});};
 const expected=projectEffectDelivery(effect,origin,delivery.turn_id);if(!expected||contentHash(expected)!==contentHash(delivery))bad();
 const reply=effect.kind==='reply',input=effect.payload,wrapped=reply?{ticket_id:origin?.ticket_id,expected_assignment_epoch:origin?.assignment_epoch,snapshot_id:origin?.snapshot_id,expected_thread_id:input.expected_thread_id,expected_turn_id:input.expected_turn_id,reply:input}:input;
 const facts={id:effect.id,session_id:effect.session_id,ticket_id:reply?origin?.ticket_id:input.ticket_id,decision_id:input.decision_id??null,mode:reply?'provider_reply':input.mode,thread_id:input.expected_thread_id,provider_request_id:reply?input.provider_request_id:null,text:reply?'':input.text,snapshot_id:reply?origin?.snapshot_id:input.snapshot_id,expected_turn_id:input.expected_turn_id,expected_assignment_epoch:reply?origin?.assignment_epoch:input.expected_assignment_epoch,idempotency_key:effect.idempotency_key,command_sha256:reply&&effect.response?contentHash(wrapped):effect.input_sha256,provider_reply:reply?input:null,created_at:effect.created_at};
 for(const [key,value]of Object.entries(facts))if(contentHash(delivery[key])!==contentHash(value))bad();
 if(reply&&delivery.turn_id!==input.expected_turn_id||effect.status==='accepted'&&!effect.response)bad();
}
