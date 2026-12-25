package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/knowledge"
)

// PublishedInstructions reads only Hub's immutable published revision. The
// current Hub has one publication per project; no Git fallback is allowed.
func (q *Queries) PublishedInstructions(ctx context.Context, w, p uuid.UUID) ([]knowledge.Instruction, error) {
	var in knowledge.Instruction
	err := q.db.QueryRow(ctx, `SELECT 'instruction:'||d.id::text,r.revision::text,r.body
 FROM documents d JOIN document_revisions r ON
 (r.workspace_id,r.project_id,r.document_id,r.revision)=(d.workspace_id,d.project_id,d.id,d.published)
 JOIN projects p ON (p.workspace_id,p.id)=(d.workspace_id,d.project_id)
 WHERE d.workspace_id=$1 AND d.project_id=$2 AND d.kind='instruction'
 AND NOT d.archived AND NOT p.archived`, w, p).Scan(&in.ID, &in.Version, &in.Text)
	if err != nil {
		return nil, knowledge.ErrInstructionsUnavailable
	}
	in.ProjectID = p.String()
	in.Scope = "project"
	return []knowledge.Instruction{in}, nil
}
