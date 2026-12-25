package board

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"github.com/zxy920319/WuMode-Hub/internal/core/executioncontext"
)

type policyReader struct {
	sub     Submission
	missing evidence.Dimension
	ref     string
}

func (r policyReader) RequireIntegration(Completion, executioncontext.Repository) error { return nil }
func (r policyReader) RequireOwnerAcceptance(Completion, []string) error                { return nil }
func (r policyReader) Entries(s evidence.Subject) ([]evidence.Entry, error) {
	s.Ref = r.ref
	var rows []evidence.Entry
	for _, d := range []evidence.Dimension{evidence.Checks, evidence.Integration, evidence.Acceptance} {
		source, actor := evidence.ProviderVerified, "github"
		if d == evidence.Acceptance {
			source, actor = evidence.OwnerConfirmation, "owner"
		}
		if d == r.missing {
			source = evidence.AgentReport
		}
		o := evidence.Observation{Subject: s, Dimension: d, PolicyRevision: 1, Digest: SubmissionDigest(r.sub), Outcome: evidence.Pass, ObservedAt: testTime}
		rows = append(rows, evidence.Entry{Report: evidence.Report{ID: string(d), Source: source, ActorID: actor, Observation: o}, RecordedAt: testTime})
	}
	return rows, nil
}
func TestBoundCompletion(t *testing.T) {
	p := workProject(t, Code)
	ticket, err := p.AddTicket(Ticket{ID: "work", Title: "Work"})
	requireOK(t, err)
	current := currentWork(ticket, "rules")
	current.Repository.GitHubID = "42"
	current.Repository.IntegrationBranch = "parent/work"
	run, current := startWork(t, p, ticket, current, "one")
	sub := submissionFor(run)
	sub.Result.RepositoryID = run.Workspace.RepositoryID
	sub.Result.BaseCommit = run.Workspace.BaseCommit
	sub.Result.ResultCommit = strings.Repeat("b", 40)
	sub.Result.ChangedPaths = []string{"file.go"}
	sub.Result.Tests = []TestResult{{Command: "test", Status: Passed, Evidence: "ok", ObservedAt: testTime}}
	finish := func(r policyReader) (Completion, error) {
		return p.Complete(runMatch(t, p, run), Actor{SessionID: "one"}, sub, current, r)
	}
	r := policyReader{sub: sub, ref: "refs/heads/main"}
	if _, err = finish(r); !errors.Is(err, ErrPolicy) {
		t.Fatal(err)
	}
	r.ref = "refs/heads/parent/work"
	for _, d := range []evidence.Dimension{evidence.Integration, evidence.Checks, evidence.Acceptance} {
		r.missing = d
		if _, err = finish(r); !errors.Is(err, ErrPolicy) {
			t.Fatal(d, err)
		}
	}
	r.missing = ""
	r.sub.Summary += "changed"
	if _, err = finish(r); !errors.Is(err, ErrPolicy) {
		t.Fatal(err)
	}
	r.sub = sub
	c, err := finish(r)
	requireOK(t, err)
	c.Decision.EvidenceIDs[0] = "tamper"
	requireOK(t, p.PublishPolicy(Policy{CodeDelivery, 2}))
	prior, err := p.Completion(ticket.ID, c.ID)
	requireOK(t, err)
	if prior.Decision.Policy.Revision != 1 || prior.Decision.EvidenceIDs[0] != "integration" || len(prior.Decision.EvidenceIDs) != 3 {
		t.Fatal(prior)
	}
}
func TestResearchPolicy(t *testing.T) {
	sub := Submission{SubmittedAt: time.Now(), Result: Result{Body: "findings"}}
	receipt, err := evaluate(Policy{Research, 1}, evidence.Subject{}, sub, nil)
	if err != nil || receipt.Policy.Preset != Research {
		t.Fatal(err)
	}
}
