import {decisionActivityMigration} from './activity-schema.ts';
export const decisionsMigration=`
CREATE TABLE decisions(id TEXT PRIMARY KEY,ticket_id TEXT NOT NULL REFERENCES tickets(id),session_id TEXT REFERENCES collaboration_sessions(id),version INTEGER NOT NULL,record TEXT NOT NULL CHECK(json_valid(record)),sha256 TEXT NOT NULL,UNIQUE(ticket_id,version)) STRICT;
CREATE INDEX decisions_ticket ON decisions(ticket_id,version DESC);
CREATE TRIGGER decisions_no_update BEFORE UPDATE ON decisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_DECISION'); END;
CREATE TRIGGER decisions_no_delete BEFORE DELETE ON decisions BEGIN SELECT RAISE(ABORT,'IMMUTABLE_DECISION'); END;
`+decisionActivityMigration;
