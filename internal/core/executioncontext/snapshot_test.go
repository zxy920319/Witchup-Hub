package executioncontext

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func loadFixture(t *testing.T) (Content, string) {
	t.Helper()
	data, err := os.ReadFile("../../../api/compat/execution-context.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Content Content `json:"content"`
		SHA256  string  `json:"sha256"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture.Content, fixture.SHA256
}

func TestSnapshotMatchesLegacyAndPreservesHistory(t *testing.T) {
	current, expected := loadFixture(t)
	ledger := NewLedger()
	at := time.Unix(100, 0)
	first, err := ledger.Capture(current, at)
	if err != nil || first.SHA256 != expected {
		t.Fatalf("snapshot = %q, %v; want legacy digest %q", first.SHA256, err, expected)
	}
	current.ReferenceIDs = []string{"ref-b", "ref-a", "ref-b"}
	replay, err := ledger.Capture(current, at.Add(time.Hour))
	if err != nil || replay.ID != first.ID || !replay.CreatedAt.Equal(at) {
		t.Fatalf("unchanged context created a new snapshot: %+v, %v", replay, err)
	}
	first.CanonicalJSON[0] = '!'
	current.Specs[0].Revision++
	current.Specs[0].Body = "New Spec"
	current.Specs[0].SHA256 = digest(current.Specs[0].Body)
	second, err := ledger.Capture(current, at.Add(time.Hour))
	if err != nil || second.ID == first.ID || second.SHA256 == first.SHA256 {
		t.Fatalf("published Spec did not change snapshot: %+v, %v", second, err)
	}
	saved, err := ledger.Snapshot(current.Ticket.ID, first.ID)
	if err != nil || saved.SHA256 != expected || saved.CanonicalJSON[0] != '{' ||
		!strings.Contains(string(saved.CanonicalJSON), "Spec details") {
		t.Fatalf("original snapshot changed: %+v, %v", saved, err)
	}
	if _, err := ledger.Snapshot("another-ticket", first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("foreign snapshot returned %v", err)
	}
}

func TestStaleAcknowledgementAndWorkspaceBase(t *testing.T) {
	current, _ := loadFixture(t)
	ledger := NewLedger()
	at := time.Unix(100, 0)
	first, err := ledger.Capture(current, at)
	if err != nil {
		t.Fatal(err)
	}
	execution := Execution{
		ID: "execution", TicketID: current.Ticket.ID,
		SessionID: *current.Ticket.SessionID, AssignmentEpoch: current.Ticket.AssignmentEpoch,
	}
	workspace := Workspace{
		Host: "windows", Label: "checkout", Branch: "ticket/wu-011", RepositoryIdentityMatch: true,
		RepositoryID: "repo", BaseCommit: strings.Repeat("a", 40),
	}
	if _, err := ledger.Begin(execution, current, first.ID, workspace, at); err != nil {
		t.Fatal(err)
	}
	if err := ledger.RequireAcknowledged(execution, current, first.ID); err != nil {
		t.Fatal(err)
	}

	current.Ticket.TaskVersion++
	second, err := ledger.Capture(current, at.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{first.ID, second.ID} {
		if err := ledger.RequireAcknowledged(execution, current, id); !errors.Is(err, ErrStale) {
			t.Fatalf("unacknowledged context was allowed: %v", err)
		}
	}
	if _, err := ledger.Acknowledge(execution, current, first.ID, workspace, at); !errors.Is(err, ErrStale) {
		t.Fatalf("stale acknowledgement returned %v", err)
	}
	other := execution
	other.SessionID = "another-session"
	if _, err := ledger.Acknowledge(other, current, second.ID, workspace, at); !errors.Is(err, ErrAssignmentChanged) {
		t.Fatalf("foreign acknowledgement returned %v", err)
	}
	moved := workspace
	moved.Label = "different checkout"
	if _, err := ledger.Acknowledge(execution, current, second.ID, moved, at); !errors.Is(err, ErrWorkspaceBusy) {
		t.Fatalf("acknowledgement moved the checkout: %v", err)
	}

	base := workspace.BaseCommit
	workspace.BaseCommit = strings.Repeat("b", 40)
	ack, err := ledger.Acknowledge(execution, current, second.ID, workspace, at.Add(time.Second))
	if err != nil || ack.Workspace.BaseCommit != workspace.BaseCommit || ack.SnapshotSHA256 != second.SHA256 {
		t.Fatalf("fresh acknowledgement returned %+v, %v", ack, err)
	}
	if err := ledger.RequireAcknowledged(execution, current, second.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Acknowledge(execution, current, second.ID, workspace, at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	history, err := ledger.History(execution)
	if err != nil || len(history) != 2 || history[0].Workspace.BaseCommit != base {
		t.Fatalf("acknowledgement history changed: %+v, %v", history, err)
	}
}

func TestSnapshotRejectsUnverifiableInputs(t *testing.T) {
	at := time.Unix(100, 0)
	ledger := NewLedger()
	current, _ := loadFixture(t)
	current.Specs[0].Body = "Changed without publication"
	if _, err := ledger.Capture(current, at); !errors.Is(err, ErrChecksum) {
		t.Fatalf("mismatched publication checksum returned %v", err)
	}

	current, _ = loadFixture(t)
	current.Ticket.TaskVersion = 1 << 53
	if _, err := ledger.Capture(current, at); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unsafe integer returned %v", err)
	}

	current, _ = loadFixture(t)
	current.Instruction.Body = strings.Repeat("x", maxSnapshotBytes)
	current.Instruction.SHA256 = digest(current.Instruction.Body)
	if _, err := ledger.Capture(current, at); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversize snapshot returned %v", err)
	}
	if len(ledger.snapshots) != 0 {
		t.Fatalf("invalid input saved %d snapshots", len(ledger.snapshots))
	}
}

func TestExecutionTargetAndParticipant(t *testing.T) {
	current, _ := loadFixture(t)
	at := time.Unix(100, 0)
	ledger := NewLedger()
	first, err := ledger.Capture(current, at)
	if err != nil {
		t.Fatal(err)
	}
	execution := Execution{ID: "linked-execution", TicketID: current.Ticket.ID, SessionID: "authorized-linked-session", AssignmentEpoch: current.Ticket.AssignmentEpoch}
	workspace := Workspace{Host: "windows", Label: "checkout", Branch: current.Repository.IntegrationBranch, RepositoryID: current.Repository.ID, RepositoryIdentityMatch: true, BaseCommit: strings.Repeat("a", 40)}
	// A caller has already authorized the linked session for this ticket.
	if _, err := ledger.Begin(execution, current, first.ID, workspace, at); !errors.Is(err, ErrWorkBranchRequired) {
		t.Errorf("begin on the integration branch returned %v", err)
	}
	workspace.Branch = "ticket/wu-011"
	if _, err := ledger.Begin(execution, current, first.ID, workspace, at); err != nil {
		t.Fatalf("authorized linked session could not begin: %v", err)
	}
	if err := ledger.RequireAcknowledged(execution, current, first.ID); err != nil {
		t.Fatal(err)
	}
	workspace.Branch = current.Repository.IntegrationBranch
	if _, err := ledger.Acknowledge(execution, current, first.ID, workspace, at); !errors.Is(err, ErrWorkBranchRequired) {
		t.Errorf("acknowledging on the integration branch returned %v", err)
	}
	workspace.Branch = "ticket/wu-011"
	for name, edit := range map[string]func(*Repository){
		"repository ID":          func(repo *Repository) { repo.ID = "other" },
		"configuration revision": func(repo *Repository) { repo.ConfigurationRevision++ },
		"integration branch":     func(repo *Repository) { repo.IntegrationBranch = "release" },
	} {
		t.Run(name, func(t *testing.T) {
			next := current
			repo := *current.Repository
			edit(&repo)
			next.Repository = &repo
			work := workspace
			work.RepositoryID = repo.ID
			second, err := ledger.Capture(next, at)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ledger.Acknowledge(execution, next, second.ID, work, at); !errors.Is(err, ErrTargetChanged) {
				t.Errorf("target change accepted during acknowledgement: %v", err)
			}
			if err := ledger.RequireAcknowledged(execution, next, second.ID); !errors.Is(err, ErrTargetChanged) {
				t.Errorf("target change accepted during submission: %v", err)
			}
			newExecution := execution
			newExecution.ID += name
			if _, err := ledger.Begin(newExecution, next, second.ID, work, at); err != nil {
				t.Fatalf("new execution could not use the updated target: %v", err)
			}
		})
	}
}

func TestSnapshotRejectsInvalidUTF8(t *testing.T) {
	at := time.Unix(100, 0)
	ledger := NewLedger()
	for name, corrupt := range map[string]func(*Content){
		"publication": func(c *Content) {
			c.Instruction.Body = string([]byte{0xff})
			c.Instruction.SHA256 = digest(c.Instruction.Body)
		},
		"definition": func(c *Content) { c.Ticket.Definition.Scope = []string{string([]byte{0xff})} },
		"alias":      func(c *Content) { c.Repository.Aliases = []string{string([]byte{0xff})} },
	} {
		t.Run(name, func(t *testing.T) {
			current, _ := loadFixture(t)
			corrupt(&current)
			if _, err := ledger.Capture(current, at); !errors.Is(err, ErrInvalid) {
				t.Fatalf("invalid UTF-8 returned %v", err)
			}
		})
	}
	current, _ := loadFixture(t)
	current.Instruction.Body = "Literal replacement character: \ufffd"
	current.Instruction.SHA256 = digest(current.Instruction.Body)
	if _, err := ledger.Capture(current, at); err != nil {
		t.Fatalf("valid UTF-8 was rejected: %v", err)
	}
}

func TestOnlySupplementalReferencesPreserveClosure(t *testing.T) {
	c, _ := loadFixture(t)
	l := NewLedger()
	before, e := l.Capture(c, time.Now())
	if e != nil {
		t.Fatal(e)
	}
	c.ReferenceIDs = append(c.ReferenceIDs, "m6-note")
	if _, e = l.ClosureHash(c, before.ID); e != nil {
		t.Fatal(e)
	}
	if e = l.RequireCurrent(c, before.ID); !errors.Is(e, ErrStale) {
		t.Fatal("active work silently acknowledged", e)
	}
	c.ReferenceIDs = []string{"ref-a", "replacement", "other"}
	if _, e = l.ClosureHash(c, before.ID); !errors.Is(e, ErrStale) {
		t.Fatal("replacement accepted", e)
	}
	c.ReferenceIDs = []string{"ref-a", "ref-b", "m6-note"}
	c.Ticket.TaskVersion++
	if _, e = l.ClosureHash(c, before.ID); !errors.Is(e, ErrStale) {
		t.Fatal("changed requirement accepted", e)
	}
}
