package postgres

import (
	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/evidence"
	"slices"
	"testing"
)

func TestTraceDeliveryScope(t *testing.T) {
	p, id := uuid.New(), uuid.New()
	s := evidence.Subject{ProjectID: p.String(), TicketID: id.String(), ExecutionID: "run", SnapshotID: "snapshot", SnapshotSHA256: "digest", RepositoryID: "repo", ConfigurationRevision: 2, Ref: "refs/heads/main", Commit: "new"}
	d := TraceDelivery{Current: true, Binding: "repo", Execution: "run", Digest: "digest", Git: VerifiedDelivery{Target: "main", Snapshot: "snapshot", BindingRevision: 2, Result: "new"}}
	old := d
	old.Current = false
	old.Git.Result = "old"
	for _, key := range []string{"commit", "execution", "snapshot", "target", "binding", "match"} {
		subject := s
		switch key {
		case "commit":
			subject.Commit = "old"
		case "execution":
			subject.ExecutionID = "previous"
		case "snapshot":
			subject.SnapshotID = "previous"
		case "target":
			subject.Ref = "refs/heads/release"
		case "binding":
			subject.ConfigurationRevision = 1
		}
		var e evidence.Entry
		e.ID = "check"
		e.Observation.Subject = subject
		e.Observation.Dimension = evidence.Checks
		e.Observation.Outcome = "pass"
		trace := Trace{Ticket: id, Deliveries: []TraceDelivery{old, d}, Observations: []evidence.Entry{e}}
		trace.classify(p)
		if slices.Contains(trace.Missing, "checks") != (key != "match") || !slices.Contains(trace.Missing, "deployment") || slices.Contains(trace.Missing, "integration") {
			t.Fatal(key, trace.Missing)
		}
	}
}
