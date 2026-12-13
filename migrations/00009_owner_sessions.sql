-- +goose Up
CREATE TABLE owner_credentials (
    workspace_id uuid PRIMARY KEY REFERENCES workspaces(id),
    actor_id uuid NOT NULL,
    salt bytea NOT NULL CHECK (octet_length(salt)=32),
    password_hash bytea NOT NULL CHECK (octet_length(password_hash)=32),
    FOREIGN KEY (workspace_id,actor_id) REFERENCES actors(workspace_id,id)
);

CREATE TABLE owner_sessions (
    workspace_id uuid NOT NULL REFERENCES owner_credentials(workspace_id),
    id uuid NOT NULL,
    verifier bytea NOT NULL UNIQUE CHECK (octet_length(verifier)=32),
    created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    expires_at timestamptz NOT NULL CHECK (expires_at>created_at),
    revoked_at timestamptz,
    revoked_by uuid,
    PRIMARY KEY (workspace_id,id),
    FOREIGN KEY (workspace_id,revoked_by) REFERENCES owner_sessions(workspace_id,id),
    CHECK ((revoked_at IS NULL) = (revoked_by IS NULL))
);
CREATE INDEX active_owner_sessions ON owner_sessions(workspace_id,expires_at) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE owner_sessions;
DROP TABLE owner_credentials;
