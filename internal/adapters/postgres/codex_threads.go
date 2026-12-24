package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"strings"
)

// A grant's original session pins the immutable device, agent and checkout.
// Never accept those IDs from a client or reactivate an ended conversation.
func (g Grants) resolveThread(ctx context.Context, tx pgx.Tx, grant uuid.UUID, native string) (uuid.UUID, bool, error) {
	var sid, project, actor, device, profile, binding uuid.UUID
	var shared bool
	var original, provider string
	err := tx.QueryRow(ctx, `SELECT g.codex_device,s.id,s.native_id,s.project_id,s.actor_id,s.device_id,s.profile_id,s.binding_id,i.provider
 FROM agent_grants g JOIN collaboration_sessions s ON (s.workspace_id,s.project_id,s.id)=(g.workspace_id,g.project_id,g.session_id)
 JOIN agent_instances i ON (i.workspace_id,i.device_id,i.id,i.actor_id)=(s.workspace_id,s.device_id,s.profile_id,s.actor_id)
 WHERE g.workspace_id=$1 AND g.id=$2`, g.Workspace, grant).Scan(&shared, &sid, &original, &project, &actor, &device, &profile, &binding, &provider)
	if err != nil {
		return uuid.Nil, false, err
	}
	if strings.HasPrefix(native, "dsh:") {
		id, e := uuid.Parse(strings.TrimPrefix(native, "dsh:session-"))
		if shared || provider != "dsh" || e != nil || id == uuid.Nil || native != "dsh:session-"+id.String() {
			return uuid.Nil, false, pgx.ErrNoRows
		}
	}
	if !shared {
		if native != original {
			return uuid.Nil, false, pgx.ErrNoRows
		}
		return sid, false, nil
	}
	// Shared grants still require a canonical UUID. The CLI maps non-UUID and
	// non-Codex identities onto a deterministic namespaced UUID before authorize.
	if id, e := uuid.Parse(native); e != nil || id == uuid.Nil || id.String() != native {
		return uuid.Nil, false, pgx.ErrNoRows
	}
	args := []any{g.Workspace, project, actor, device, profile, binding, native}
	if native != original {
		// Concurrent first requests converge on the unique native identity. A
		// separate SELECT sees the winning transaction under READ COMMITTED.
		_, err = tx.Exec(ctx, `INSERT INTO collaboration_sessions(workspace_id,project_id,actor_id,device_id,profile_id,binding_id,native_id,id)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT(workspace_id,project_id,actor_id,device_id,profile_id,native_id) DO NOTHING`, append(args, uuid.New())...)
		if err != nil {
			return uuid.Nil, false, err
		}
	}
	err = tx.QueryRow(ctx, `SELECT id FROM collaboration_sessions WHERE workspace_id=$1 AND project_id=$2 AND actor_id=$3 AND device_id=$4 AND profile_id=$5 AND binding_id=$6 AND native_id=$7 AND ended_at IS NULL FOR SHARE`, args...).Scan(&sid)
	return sid, true, err
}
