package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const snapshotBudget = 512 << 10

// Keep small snapshots byte-identical. Only immutable published documents
// with verified storage digests can be resolved outside the snapshot.
func compactPublications(raw string) (string, error) {
	if len(raw) <= snapshotBudget {
		return raw, nil
	}
	type doc map[string]json.RawMessage
	var root, instruction doc
	var specs []doc
	if json.Unmarshal([]byte(raw), &root) != nil || json.Unmarshal(root["instruction"], &instruction) != nil || json.Unmarshal(root["specs"], &specs) != nil {
		return "", ErrInvalidCommand
	}
	for _, d := range append(specs, instruction) {
		if d == nil || d["body"] == nil {
			continue
		}
		var body string
		if json.Unmarshal(d["body"], &body) != nil || d["revision"] == nil || d["sha256"] == nil || d["id"] == nil {
			return "", ErrInvalidCommand
		}
		delete(d, "body")
		d["body_bytes"], _ = json.Marshal(len(body))
	}
	root["instruction"], _ = json.Marshal(instruction)
	root["specs"], _ = json.Marshal(specs)
	b, err := json.Marshal(root)
	if err != nil || len(b) > snapshotBudget {
		return "", ErrInvalidCommand
	}
	return string(b), nil
}

// PublicationPage resolves membership from the saved snapshot, never the
// current publication pointer. Offsets count Unicode characters.
func (q *Queries) PublicationPage(ctx context.Context, a RemoteContextParams, snapshot, id uuid.UUID, offset int) (json.RawMessage, error) {
	if offset < 0 || offset > 1048576 {
		return nil, pgx.ErrNoRows
	}
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `WITH saved AS (
 SELECT canonical_json::json AS doc FROM context_snapshots
 WHERE workspace_id=$1 AND project_id=$2 AND ticket_id=$3 AND id=$4
 ), refs AS (
 SELECT doc->'instruction' AS ref FROM saved
 UNION ALL SELECT json_array_elements(doc->'specs') FROM saved
 )
 SELECT json_build_object('id',r.document_id,'revision',r.revision,'sha256',r.body_sha256,
 'offset',$6::int,'body',substr(r.body,$6::int+1,16384),
 'next',CASE WHEN length(r.body)>$6::int+16384 THEN $6::int+16384 END)
 FROM refs JOIN document_revisions r ON r.document_id::text=ref->>'id'
 AND r.revision::text=ref->>'revision' AND r.body_sha256=ref->>'sha256'
 WHERE r.workspace_id=$1 AND r.project_id=$2 AND r.document_id=$5 AND $6::int<length(r.body)`,
		a.WorkspaceID, a.ProjectID, a.ID, snapshot, id, offset).Scan(&result)
	return result, err
}
