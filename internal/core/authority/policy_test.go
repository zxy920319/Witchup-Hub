package authority_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
)

type identities map[string]authority.Identity

func (source identities) Resolve(_ context.Context, token string) (authority.Identity, error) {
	identity, found := source[token]
	if !found {
		return authority.Identity{}, authority.ErrUnknownCredential
	}
	return identity, nil
}

type auditLog struct {
	events []authority.AuditEvent
	err    error
}

func (log *auditLog) Record(_ context.Context, event authority.AuditEvent) error {
	if log.err != nil {
		return log.err
	}
	log.events = append(log.events, event)
	return nil
}

func TestProjectScopeMatrix(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for _, scope := range []authority.Scope{
		authority.Read, authority.PlanWrite, authority.Claim, authority.ExecutionStart,
		authority.ExecutionReport, authority.ExecutionComplete, authority.InstructionPublish, authority.ReviewWrite,
	} {
		t.Run(string(scope), func(t *testing.T) {
			identity := authority.Identity{
				ActorID: "agent", Role: authority.Agent, WorkspaceID: "workspace", SessionID: "session",
				BoundProjectID: "project", ExpiresAt: now.Add(time.Hour),
				ProjectScopes: map[string]map[authority.Scope]bool{
					"project":       {authority.Read: true, scope: true},
					"other-project": {authority.Read: true, scope: true},
				},
			}
			store := identities{"credential": identity}
			log := &auditLog{}
			operation := authority.Operation{WorkspaceID: "workspace", ProjectID: "project", Scope: scope}
			assertDecision(t, store, log, "credential", operation, now, authority.Allowed)
			identity.ProjectScopes["project"][scope] = false
			assertDecision(t, store, log, "credential", operation, now, authority.Forbidden)
			operation.ProjectID = "other-project"
			assertDecision(t, store, log, "credential", operation, now, authority.NotFound)
			if len(log.events) != 3 || log.events[0].ActorID != "agent" || log.events[0].SessionID != "session" || log.events[2].Decision != authority.NotFound {
				t.Fatalf("unexpected audit: %+v", log.events)
			}
		})
	}
}

func TestOwnerBoundaryAndRevocation(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	owner := authority.Identity{ActorID: "owner", Role: authority.Owner, WorkspaceID: "workspace", ExpiresAt: now.Add(time.Hour)}
	agent := authority.Identity{
		ActorID: "agent", Role: authority.Agent, WorkspaceID: "workspace", SessionID: "session",
		BoundProjectID: "project", ExpiresAt: now.Add(time.Hour),
		WorkspaceScopes: map[authority.Scope]bool{authority.ProjectCreate: true, authority.OwnerOnly: true},
		ProjectScopes:   map[string]map[authority.Scope]bool{"project": {authority.Read: true, authority.ExecutionReport: true}},
	}
	log := &auditLog{}
	store := identities{"browser": owner, "token": agent}
	operation := authority.Operation{WorkspaceID: "workspace", Scope: authority.OwnerOnly}
	assertDecision(t, store, log, "browser", operation, now, authority.Allowed)
	assertDecision(t, store, log, "token", operation, now, authority.Forbidden)
	assertDecision(t, store, log, "bad-token", operation, now, authority.Unauthenticated)

	operation.Scope = authority.ProjectCreate
	assertDecision(t, store, log, "token", operation, now, authority.Allowed)
	agent.WorkspaceScopes[authority.ProjectCreate] = false
	assertDecision(t, store, log, "token", operation, now, authority.Forbidden)

	operation = authority.Operation{WorkspaceID: "workspace", ProjectID: "project", SessionID: "session", Scope: authority.ExecutionReport}
	assertDecision(t, store, log, "token", operation, now, authority.Allowed)
	operation.SessionID = "sibling"
	assertDecision(t, store, log, "token", operation, now, authority.Forbidden)
	operation.SessionID = "session"
	assertDecision(t, store, log, "token", operation, agent.ExpiresAt, authority.TokenRevoked)
	agent.Revoked = true
	store["token"] = agent
	assertDecision(t, store, log, "token", operation, now, authority.TokenRevoked)
	assertDecision(t, store, log, "browser", operation, now, authority.Allowed)

	log.err = errors.New("audit unavailable")
	if got, err := authority.Check(t.Context(), store, log, "browser", operation, now); err == nil || got == authority.Allowed {
		t.Fatalf("authorization succeeded without an audit record: %q, %v", got, err)
	}
}

func assertDecision(t *testing.T, store identities, log *auditLog, token string, operation authority.Operation, now time.Time, want authority.Decision) {
	t.Helper()
	got, err := authority.Check(t.Context(), store, log, token, operation, now)
	if err != nil || got != want {
		t.Fatalf("scope %s: got %q, %v; want %q", operation.Scope, got, err, want)
	}
}
