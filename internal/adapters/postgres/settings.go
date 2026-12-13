package postgres

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Enrollment struct {
	Project  uuid.UUID `json:"project_id"`
	Label    string    `json:"label"`
	Profile  string    `json:"profile"`
	Native   string    `json:"native_id"`
	Path     string    `json:"local_path"`
	Branch   string    `json:"branch"`
	Worktree bool      `json:"worktree"`
}

// EnrollCodex creates an independent principal without issuing credentials.
// The server stores the checkout verbatim and never accesses it.
func (g Grants) EnrollCodex(ctx context.Context, owner uuid.UUID, in Enrollment) (uuid.UUID, error) {
	id, err := uuid.Parse(in.Native)
	if in.Project == uuid.Nil || err != nil || id == uuid.Nil || id.String() != in.Native {
		return uuid.Nil, ErrGrant
	}
	for _, v := range []string{in.Label, in.Profile, in.Path, in.Branch} {
		if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "\r\n\x00") {
			return uuid.Nil, ErrGrant
		}
	}
	if len(in.Label) > 160 || len(in.Profile) > 160 || len(in.Branch) > 512 || len(in.Path) > 2048 {
		return uuid.Nil, ErrGrant
	}
	w := g.Workspace
	actor, device, profile, binding, session := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	err = g.ownerChange(ctx, owner, func(tx pgx.Tx) error {
		var project uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT id FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived FOR SHARE", w, in.Project).Scan(&project); err != nil {
			return err
		}
		q := New(tx)
		if _, err := q.CreateActor(ctx, CreateActorParams{WorkspaceID: w, ID: actor, Role: "agent"}); err != nil {
			return err
		}
		if _, err := q.RegisterDevice(ctx, RegisterDeviceParams{WorkspaceID: w, ID: device, Label: in.Label, PublicID: uuid.New()}); err != nil {
			return err
		}
		if _, err := q.RegisterAgentInstance(ctx, RegisterAgentInstanceParams{WorkspaceID: w, DeviceID: device, ID: profile, ActorID: actor, Provider: "codex", ProfileLabel: in.Profile}); err != nil {
			return err
		}
		if _, err := q.BindWorkspace(ctx, BindWorkspaceParams{WorkspaceID: w, ProjectID: project, DeviceID: device, ID: binding, LocalPath: in.Path, Branch: in.Branch, Worktree: in.Worktree}); err != nil {
			return err
		}
		_, err := q.RegisterSession(ctx, RegisterSessionParams{WorkspaceID: w, ProjectID: project, DeviceID: device, ProfileID: profile, BindingID: binding, ID: session, ActorID: actor, NativeID: in.Native})
		return err
	})
	if err != nil {
		return uuid.Nil, err
	}
	return device, nil
}

type ProjectOption struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Key  string    `json:"key"`
}
type DeviceOption struct {
	ID       uuid.UUID `json:"id"`
	Session  uuid.UUID `json:"session_id"`
	Project  uuid.UUID `json:"project_id"`
	Label    string    `json:"label"`
	Provider string    `json:"provider"`
	Profile  string    `json:"profile"`
	Native   string    `json:"native_id"`
	Branch   string    `json:"branch"`
	Path     string    `json:"local_path"`
}
type GrantOption struct {
	ID      uuid.UUID `json:"id"`
	Session uuid.UUID `json:"session_id"`
	Scopes  []string  `json:"scopes"`
	Expires time.Time `json:"expires_at"`
}
type DeviceSettings struct {
	Projects []ProjectOption `json:"projects"`
	Devices  []DeviceOption  `json:"devices"`
	Grants   []GrantOption   `json:"grants"`
	CanIssue bool            `json:"can_issue"`
}

func (g Grants) Settings(ctx context.Context) (DeviceSettings, error) {
	var out DeviceSettings
	out.CanIssue = g.Keys != nil
	err := pgx.BeginTxFunc(ctx, g.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT id,name,project_key FROM projects WHERE workspace_id=$1 AND NOT archived ORDER BY project_key", g.Workspace)
		if err != nil {
			return err
		}
		out.Projects, err = pgx.CollectRows(rows, pgx.RowToStructByPos[ProjectOption])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT d.id,s.id,s.project_id,d.label,i.provider,i.profile_label,s.native_id,b.branch,b.local_path
 FROM live_device_sessions s JOIN execution_devices d ON (d.workspace_id,d.id)=(s.workspace_id,s.device_id)
 JOIN agent_instances i ON (i.workspace_id,i.device_id,i.id)=(s.workspace_id,s.device_id,s.profile_id)
 JOIN workspace_bindings b ON (b.workspace_id,b.project_id,b.device_id,b.id)=(s.workspace_id,s.project_id,s.device_id,s.binding_id)
 WHERE s.workspace_id=$1 ORDER BY d.label,d.id,s.id`, g.Workspace)
		if err != nil {
			return err
		}
		out.Devices, err = pgx.CollectRows(rows, pgx.RowToStructByPos[DeviceOption])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `SELECT g.id,g.session_id,g.scopes,g.expires_at FROM agent_grants g
 JOIN live_device_sessions s ON (s.workspace_id,s.project_id,s.id)=(g.workspace_id,g.project_id,g.session_id)
 WHERE g.workspace_id=$1 AND g.revoked_at IS NULL AND g.expires_at>now() ORDER BY g.issued_at DESC`, g.Workspace)
		if err != nil {
			return err
		}
		out.Grants, err = pgx.CollectRows(rows, pgx.RowToStructByPos[GrantOption])
		return err
	})
	return out, err
}
