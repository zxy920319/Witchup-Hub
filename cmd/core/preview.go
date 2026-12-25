package main

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net/http"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core"
	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
)

const previewID = "00000000-0000-4000-8000-000000000001"

type previewAccess struct {
	token   string
	expires time.Time
}

func (a previewAccess) Resolve(_ context.Context, token string) (authority.Identity, error) {
	if subtle.ConstantTimeCompare([]byte(token), []byte(a.token)) != 1 {
		return authority.Identity{}, authority.ErrUnknownCredential
	}
	return authority.Identity{WorkspaceID: "00000000-0000-4000-8000-000000000002", ActorID: "preview-agent", SessionID: "preview-session", Role: authority.Agent, ExpiresAt: a.expires, BoundProjectID: previewID, ProjectScopes: map[string]map[authority.Scope]bool{previewID: {authority.Read: true, authority.PlanWrite: true}}}, nil
}

func (previewAccess) Record(ctx context.Context, e authority.AuditEvent) error {
	slog.InfoContext(ctx, "Preview permission check", "project", e.ProjectID, "actor", e.ActorID, "decision", e.Decision, "scope", e.Scope)
	return nil
}

func previewHandler(storage core.Storage, token string) (http.Handler, error) {
	if token == "" {
		return core.Handler(storage), nil
	}
	access := previewAccess{token, time.Now().Add(time.Hour)}
	project, err := core.NewProjectPreview("00000000-0000-4000-8000-000000000002", previewID, "PARITY", "Original", access, access)
	if err != nil {
		return nil, err
	}
	return core.HandlerWithProjects(storage, project), nil
}
