import {activityMigration,referenceActivityMigration,decisionActivityMigration,retrospectiveActivityMigration,candidateActivityMigration} from './activity-schema.ts';

/** Forward-only replacement of activity writers. Immutable-history guards stay intact. */
const source=[activityMigration,referenceActivityMigration,decisionActivityMigration,retrospectiveActivityMigration,candidateActivityMigration].join('\n');
const writers=[...source.matchAll(/CREATE TRIGGER (activity_\w+) AFTER (INSERT|UPDATE) ON (\w+)\s*(?:WHEN ([\s\S]*?))? BEGIN([\s\S]*?)END;/g)];
if(!writers.length||new Set(writers.map(m=>m[1])).size!==writers.length)throw Error('Invalid static activity migration inventory');
export const recoveryHistoryCollections=['binding_history','provider_effects','deliveries','history_observations','tool_sync_authorizations','idempotency_history'] as const;
export const recoveryMigration=`
CREATE TABLE historical_principals(id TEXT PRIMARY KEY,record TEXT NOT NULL CHECK(json_valid(record))) STRICT;
CREATE TABLE historical_workspaces(id TEXT PRIMARY KEY,record TEXT NOT NULL CHECK(json_valid(record))) STRICT;
CREATE TABLE recovery_history(collection TEXT NOT NULL CHECK(collection IN (${recoveryHistoryCollections.map(name=>"'"+name+"'").join(',')})),item_key TEXT NOT NULL,record TEXT NOT NULL CHECK(json_valid(record)),PRIMARY KEY(collection,item_key)) STRICT;
CREATE TRIGGER historical_principals_immutable_update BEFORE UPDATE ON historical_principals BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER historical_principals_immutable_delete BEFORE DELETE ON historical_principals BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER historical_workspaces_immutable_update BEFORE UPDATE ON historical_workspaces BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER historical_workspaces_immutable_delete BEFORE DELETE ON historical_workspaces BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER recovery_history_immutable_update BEFORE UPDATE ON recovery_history BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
CREATE TRIGGER recovery_history_immutable_delete BEFORE DELETE ON recovery_history BEGIN SELECT RAISE(ABORT,'IMMUTABLE_HISTORY'); END;
`+writers.map(([,name,mode,table,when,body])=>`DROP TRIGGER ${name};\nCREATE TRIGGER ${name} AFTER ${mode} ON ${table} WHEN acb_restore_mode()=0${when?' AND ('+when+')':''} BEGIN${body}END;`).join('\n');
