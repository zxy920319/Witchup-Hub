// Package authority checks privileges of authenticated identities against trusted resource bindings.
package authority

import (
	"context"
	"errors"
	"time"
)

type Role string

const (
	Owner Role = "owner"
	Agent Role = "agent"
)

type Scope string

const (
	Read               Scope = "read"
	PlanWrite          Scope = "plan:write"
	Claim              Scope = "claim"
	ExecutionStart     Scope = "execution:start"
	ExecutionReport    Scope = "execution:report"
	ExecutionComplete  Scope = "execution:complete"
	ProjectCreate      Scope = "project:create"
	InstructionPublish Scope = "instruction:publish"
	SpecPublish        Scope = "spec:publish"
	VaultManage        Scope = "vault:manage"
	CalendarRead       Scope = "calendar:read"
	CalendarWrite      Scope = "calendar:write"
	ProjectManage      Scope = "project:manage"
	ReviewWrite        Scope = "review:write"
	OwnerOnly          Scope = "owner_only"
)

type Decision string

const (
	Allowed         Decision = "ALLOWED"
	Unauthenticated Decision = "UNAUTHENTICATED"
	TokenRevoked    Decision = "TOKEN_REVOKED"
	Forbidden       Decision = "FORBIDDEN"
	NotFound        Decision = "NOT_FOUND"
)

// Identity is supplied by the credential verifier, never decoded from an API request.
// A bound agent session can act only on its own project.
type Identity struct {
	ActorID         string
	WorkspaceID     string
	Role            Role
	SessionID       string
	BoundProjectID  string
	ExpiresAt       time.Time
	Revoked         bool
	Disabled        bool
	WorkspaceScopes map[Scope]bool
	ProjectScopes   map[string]map[Scope]bool
}

// Operation describes the resource and least privilege the server resolved for a command.
// SessionID is supplied for operations tied to a specific agent session.
type Operation struct {
	WorkspaceID string
	ProjectID   string
	SessionID   string
	Scope       Scope
}

type AuditEvent struct {
	ActorID     string
	SessionID   string
	WorkspaceID string
	ProjectID   string
	Scope       Scope
	Decision    Decision
	ObservedAt  time.Time
}

// Verifier resolves current credential state each time it is called.
type Verifier interface {
	Resolve(context.Context, string) (Identity, error)
}

type Auditor interface {
	Record(context.Context, AuditEvent) error
}

var ErrUnknownCredential = errors.New("unknown credential")

// Check resolves the credential again for each decision, including command retries.
// An auditor error prevents an otherwise permitted action from proceeding.
func Check(ctx context.Context, verifier Verifier, auditor Auditor, credential string, operation Operation, now time.Time) (Decision, error) {
	event, err := CheckEvent(ctx, verifier, auditor, credential, operation, now)
	return event.Decision, err
}

// CheckEvent returns the audited principal for replay scoping without resolving credentials twice.
func CheckEvent(ctx context.Context, verifier Verifier, auditor Auditor, credential string, operation Operation, now time.Time) (AuditEvent, error) {
	event := AuditEvent{
		WorkspaceID: operation.WorkspaceID,
		ProjectID:   operation.ProjectID,
		Scope:       operation.Scope,
		ObservedAt:  now,
		Decision:    Unauthenticated,
	}
	if credential != "" {
		identity, err := verifier.Resolve(ctx, credential)
		if err != nil && !errors.Is(err, ErrUnknownCredential) {
			return AuditEvent{}, err
		}
		if err == nil {
			event.ActorID = identity.ActorID
			event.SessionID = identity.SessionID
			event.Decision = Decide(identity, operation, now)
		}
	}
	if err := auditor.Record(ctx, event); err != nil {
		return AuditEvent{}, err
	}
	return event, nil
}

// Decide evaluates a trusted identity snapshot. Request handlers use Check
// for fresh credential resolution and audit before entering domain operations.
func Decide(identity Identity, operation Operation, now time.Time) Decision {
	if identity.ActorID == "" || identity.WorkspaceID == "" {
		return Unauthenticated
	}
	if identity.Revoked || !now.Before(identity.ExpiresAt) {
		return TokenRevoked
	}
	if identity.Disabled || (identity.Role != Owner && identity.Role != Agent) {
		return Forbidden
	}
	if operation.WorkspaceID == "" || identity.WorkspaceID != operation.WorkspaceID {
		return NotFound
	}
	switch operation.Scope {
	case OwnerOnly:
		if identity.Role == Owner {
			return Allowed
		}
		return Forbidden
	case ProjectCreate:
		if operation.ProjectID != "" || operation.SessionID != "" {
			return Forbidden
		}
		if identity.Role == Owner || (identity.SessionID != "" && identity.WorkspaceScopes[ProjectCreate]) {
			return Allowed
		}
		return Forbidden
	case Read, PlanWrite, Claim, ExecutionStart, ExecutionReport, ExecutionComplete, InstructionPublish, SpecPublish, VaultManage, CalendarRead, CalendarWrite, ProjectManage, ReviewWrite:
		// Project operations are handled below.
	default:
		return Forbidden
	}
	if operation.ProjectID == "" {
		return NotFound
	}
	if identity.Role == Owner {
		return Allowed
	}
	if identity.BoundProjectID != "" && identity.BoundProjectID != operation.ProjectID {
		return NotFound
	}
	grant, found := identity.ProjectScopes[operation.ProjectID]
	if !found {
		return NotFound
	}
	if !grant[Read] || !grant[operation.Scope] {
		return Forbidden
	}
	if operation.Scope != Read && identity.SessionID == "" {
		return Forbidden
	}
	if operation.SessionID != "" && identity.SessionID != operation.SessionID {
		return Forbidden
	}
	return Allowed
}
