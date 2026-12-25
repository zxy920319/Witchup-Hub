package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"io/fs"
	"strings"
)

// VaultRunStatusSQL is a read projection only. A deadline limits delivery,
// it cannot establish that a local process exited.
const VaultRunStatusSQL = `CASE WHEN r.state IN ('queued','requested') AND r.expires<=now() THEN 'expired' ELSE r.state END AS state,
 r.state AS recorded_state,r.offered,
 coalesce((SELECT disposition='ambiguous' FROM vault_events ev WHERE ev.workspace_id=r.workspace_id AND ev.execution=r.id AND disposition IN ('ambiguous','applied') ORDER BY seq DESC LIMIT 1),false) AS order_uncertain,
 CASE
 WHEN r.state IN ('queued','expired') AND NOT r.offered AND r.expires<=now() THEN 'expired_unsent'
 WHEN r.offered AND (r.state='queued' OR (r.state='expired' AND NOT EXISTS(SELECT 1 FROM vault_events ev WHERE ev.workspace_id=r.workspace_id AND ev.execution=r.id))) THEN 'unconfirmed'
 WHEN r.state='requested' AND r.expires<=now() THEN 'approval_expired'
 WHEN r.state NOT IN ('queued','finished','stopped','denied','failed','expired')
 AND (d.revoked OR d.seen IS NULL OR d.seen<=now()-interval '15 seconds') THEN 'observation_lost'
 ELSE NULL END AS observation`

// No tokens, pairing codes, prompts or file contents in agent results.
func (q *Queries) VaultStatus(ctx context.Context, w, p, s uuid.UUID) (json.RawMessage, error) {
	var result json.RawMessage
	err := q.db.QueryRow(ctx, `SELECT json_build_object(
'devices',(SELECT json_agg(json_build_object('device',device,'online',NOT revoked AND seen>now()-interval '15 seconds','revoked',revoked,'codex',codex)) FROM vault_pairs WHERE workspace_id=$1 AND project_id=$2 AND owner_id=a.id AND token_hash IS NOT NULL),
'requests',(SELECT json_agg(json_build_object('id',id,'device',device,'state',CASE WHEN state='pending' AND expires<=now() THEN 'expired' ELSE state END)) FROM vault_proposals WHERE workspace_id=$1 AND project_id=$2 AND session_id=$3),
'runs',(SELECT json_agg(log) FROM (SELECT r.id,r.device,r.task,`+VaultRunStatusSQL+`,r.control,r.expires,
(SELECT json_agg(json_build_object('state',state,'at',at,'sequence',device_sequence,'disposition',disposition) ORDER BY seq) FROM vault_events WHERE workspace_id=$1 AND execution=r.id) AS events
FROM vault_runs r JOIN vault_pairs d USING(workspace_id,device) WHERE r.workspace_id=$1 AND r.project_id=$2 AND r.agent_session=$3 ORDER BY r.created DESC LIMIT 50) log))
FROM actors a JOIN projects p ON p.workspace_id=a.workspace_id WHERE a.workspace_id=$1 AND a.role='owner' AND NOT a.disabled AND p.id=$2 AND NOT p.archived`, w, p, s).Scan(&result)
	return result, err
}

func (q *Queries) ManageVault(ctx context.Context, c Command, in remote.Request, grant uuid.UUID) (Reply, []Message, error) {
	var v struct {
		Device       uuid.UUID
		File, Prompt string
	}
	if in.Object == uuid.Nil || len(in.Task) > 0 && json.Unmarshal(in.Task, &v) != nil {
		return Reply{}, nil, ErrInvalidCommand
	}
	w, p, s, id := c.WorkspaceID, c.ProjectID, *c.SessionID, in.Object
	var owner uuid.UUID
	err := q.db.QueryRow(ctx, `SELECT a.id FROM actors a JOIN projects p ON p.workspace_id=a.workspace_id WHERE a.workspace_id=$1 AND p.id=$2 AND a.role='owner' AND NOT a.disabled AND NOT p.archived FOR SHARE`, w, p).Scan(&owner)
	if err != nil {
		return Reply{}, nil, err
	}
	var result uuid.UUID
	state := "control_requested"
	switch in.Kind {
	case "vault_pair":
		if v.Device == uuid.Nil {
			return Reply{}, nil, ErrInvalidCommand
		}
		state = "pending"
		err = q.db.QueryRow(ctx, `INSERT INTO vault_proposals(workspace_id,project_id,session_id,id,device) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING id`, w, p, s, id, v.Device).Scan(&result)
	case "vault_dispatch":
		if !fs.ValidPath(v.File) || v.File == "." || strings.ContainsAny(v.File, "\\:\x00\r\n") || len(v.File) > 240 || strings.TrimSpace(v.Prompt) == "" || len(v.Prompt) > 2000 || in.Ticket == uuid.Nil {
			return Reply{}, nil, ErrInvalidCommand
		}
		state = "queued"
		err = q.db.QueryRow(ctx, `SELECT device FROM vault_pairs WHERE workspace_id=$1 AND project_id=$2 AND owner_id=$3 AND device=$4 AND NOT revoked AND codex AND token_hash IS NOT NULL AND seen>now()-interval '15 seconds' FOR UPDATE`, w, p, owner, v.Device).Scan(&result)
		if err != nil {
			return Reply{}, nil, err
		}
		_, err = q.db.Exec(ctx, `UPDATE vault_runs SET state='expired' WHERE workspace_id=$1 AND device=$2 AND state IN ('queued','requested') AND expires<=now()`, w, v.Device)
		if err != nil {
			return Reply{}, nil, err
		}
		err = q.db.QueryRow(ctx, `INSERT INTO vault_runs(workspace_id,project_id,agent_session,id,device,task,actor,file,prompt,source_grant)
 SELECT workspace_id,project_id,$3,$4,$5,id,$7,$8,$9,$10 FROM ticket_work WHERE workspace_id=$1 AND project_id=$2 AND id=$6 AND state IN ('todo','in_progress') ON CONFLICT DO NOTHING RETURNING id`, w, p, s, id, v.Device, in.Ticket, c.ActorID, v.File, v.Prompt, grant).Scan(&result)
	case "vault_control":
		if in.Source != "stop" && in.Source != "pause" && in.Source != "resume" {
			return Reply{}, nil, ErrInvalidCommand
		}
		err = q.db.QueryRow(ctx, `UPDATE vault_runs r SET control=CASE WHEN $5='stop' AND NOT offered AND r.state='queued' THEN NULL ELSE $5 END,state=CASE WHEN $5='stop' AND NOT offered AND r.state='queued' THEN 'stopped' ELSE r.state END
 FROM vault_pairs d WHERE r.workspace_id=$1 AND r.project_id=$2 AND r.agent_session=$3 AND r.id=$4 AND d.owner_id=$6 AND (r.workspace_id,r.device,r.project_id)=(d.workspace_id,d.device,d.project_id) AND NOT d.revoked
 AND (control IS NULL OR $5='stop') AND (($5='stop' AND r.state NOT IN ('finished','stopped','denied','failed','expired')) OR ($5='pause' AND r.state='running') OR ($5='resume' AND r.state='paused')) RETURNING r.id`, w, p, s, id, in.Source, owner).Scan(&result)
	default:
		return Reply{}, nil, ErrInvalidCommand
	}
	if err != nil {
		return Reply{}, nil, err
	}
	body, err := json.Marshal(remote.Response{Session: s, State: state})
	return Reply{Status: 200, Body: body}, nil, err
}
