package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/zxy920319/witchup/internal/core/knowledge"
)

const MemoryMode = "lexical"

// SearchMemory receives IDs already filtered for this request, not from the
// client. Both retrieval channels apply that set before computing their top 50.
func (q *Queries) SearchMemory(ctx context.Context, w, snapshot uuid.UUID, allowed []string, query string, limit int) ([]knowledge.Chunk, error) {
	query = strings.TrimSpace(query)
	if limit < 1 || limit > 50 || query == "" || len(allowed) == 0 {
		return []knowledge.Chunk{}, nil
	}
	rows, err := q.db.Query(ctx, `WITH terms AS (
 SELECT plainto_tsquery('simple',$4) AS ts,lower($5::text) AS exact
 ), matches AS (
 SELECT c.chunk_id,c.document_id,c.start_line,
 coalesce(lower(c.document_id)=t.exact OR
  (d.kind='project' AND lower(p.registry->>'Key')=t.exact) OR
  (d.kind='change' AND ('#'||(d.metadata->>'pr')=t.exact OR d.metadata->>'pr'=t.exact)),false) AS direct
 FROM memory_chunks c JOIN memory_documents d USING(workspace_id,snapshot_id,document_id)
 LEFT JOIN memory_projects p ON (p.workspace_id,p.snapshot_id,p.project_id)=(d.workspace_id,d.snapshot_id,d.project_id)
 CROSS JOIN terms t
 WHERE c.workspace_id=$1 AND c.snapshot_id=$2 AND c.document_id=ANY($3::text[])

 ), exact_hits AS (
 SELECT *,0::real AS score FROM matches WHERE direct ORDER BY document_id COLLATE "C",start_line,chunk_id LIMIT 50
 ), lexical_hits AS (
 SELECT c.chunk_id,c.document_id,c.start_line,false AS direct,ts_rank_cd(c.search_vector,t.ts) AS score
 FROM memory_chunks c CROSS JOIN terms t
 WHERE c.workspace_id=$1 AND c.snapshot_id=$2 AND c.document_id=ANY($3::text[]) AND c.search_vector @@ t.ts
 ORDER BY score DESC,c.document_id COLLATE "C",c.start_line,c.chunk_id LIMIT 50
 ), candidates AS (
 SELECT chunk_id,document_id,start_line,bool_or(direct) AS direct,max(score) AS score FROM (SELECT * FROM exact_hits UNION ALL SELECT * FROM lexical_hits) combined GROUP BY chunk_id,document_id,start_line
 ), ranked AS (
 SELECT *,row_number() OVER(PARTITION BY document_id ORDER BY direct DESC,score DESC,start_line,chunk_id) AS n FROM candidates
 )
 SELECT c.chunk_id,c.document_id,c.heading_path,c.section_ordinal,c.start_line,c.end_line,c.body,c.content_hash,c.token_count
 FROM ranked r JOIN memory_chunks c ON c.workspace_id=$1 AND c.snapshot_id=$2 AND c.chunk_id=r.chunk_id
 WHERE n<=2 ORDER BY r.direct DESC,r.score DESC,r.document_id COLLATE "C",r.start_line,r.chunk_id LIMIT $6`,
		w, snapshot, allowed, knowledge.Lexemes(query), query, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (knowledge.Chunk, error) {
		var c knowledge.Chunk
		err := row.Scan(&c.ID, &c.DocumentID, &c.HeadingPath, &c.Ordinal, &c.StartLine, &c.EndLine, &c.Text, &c.Hash, &c.Tokens)
		return c, err
	})
}
