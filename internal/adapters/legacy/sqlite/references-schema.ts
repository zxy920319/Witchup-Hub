import {referenceActivityMigration} from './activity-schema.ts';
export const referencesMigration=`
CREATE TABLE attachments(id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),record TEXT NOT NULL CHECK(json_valid(record)),content BLOB NOT NULL CHECK(length(content) BETWEEN 1 AND 10485760)) STRICT;
CREATE TRIGGER attachment_immutable_update BEFORE UPDATE ON attachments BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ATTACHMENT'); END;
CREATE TRIGGER attachment_immutable_delete BEFORE DELETE ON attachments BEGIN SELECT RAISE(ABORT,'IMMUTABLE_ATTACHMENT'); END;
CREATE TABLE project_references(id TEXT PRIMARY KEY,project_id TEXT NOT NULL REFERENCES projects(id),attachment_id TEXT REFERENCES attachments(id),row_version INTEGER NOT NULL DEFAULT 1,archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1)),record TEXT NOT NULL CHECK(json_valid(record))) STRICT;
CREATE INDEX reference_project ON project_references(project_id,id);
CREATE TABLE reference_links(reference_id TEXT NOT NULL REFERENCES project_references(id),project_id TEXT NOT NULL REFERENCES projects(id),kind TEXT NOT NULL CHECK(kind IN ('ticket','spec')),object_id TEXT NOT NULL,PRIMARY KEY(reference_id,kind,object_id)) STRICT;
CREATE INDEX reference_scope ON reference_links(project_id,kind,object_id,reference_id);
`+referenceActivityMigration;
