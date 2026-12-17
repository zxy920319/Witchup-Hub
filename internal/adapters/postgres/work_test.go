package postgres

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgtype"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testWork(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, p, owner, ticket, snapshot uuid.UUID) {
	t.Helper()
	q := New(pool)
	check(t, q.RegisterTicket(ctx, RegisterTicketParams{WorkspaceID: w, ProjectID: p, ID: ticket}))
	_, err := pool.Exec(ctx, "DELETE FROM ticket_work WHERE id=$1", ticket)
	expectState(t, err, "23514")
	var sessions [2]uuid.UUID
	for i := range sessions {
		actor := uuid.New()
		_, err := q.CreateActor(ctx, CreateActorParams{WorkspaceID: w, ID: actor, Role: "agent"})
		check(t, err)
		sessions[i] = uuid.New()
		arg := deviceFixture(t, ctx, q, w, p, actor, uuid.New(), uuid.New(), "opaque")
		arg.ID = sessions[i]
		_, err = q.RegisterSession(ctx, arg)
		check(t, err)
	}
	work := func() TicketWork {
		item, err := q.GetWork(ctx, GetWorkParams{WorkspaceID: w, ProjectID: p, ID: ticket})
		check(t, err)
		return item
	}
	events := func() []AuditEvent {
		rows, err := q.AuditAfter(ctx, AuditAfterParams{WorkspaceID: w, ProjectID: p, Limit: 100})
		check(t, err)
		for i, row := range rows {
			if row.Position != int64(i+1) {
				t.Fatalf("gap at %d: %+v", i, row)
			}
		}
		return rows
	}
	claim := ClaimTicketParams{WorkspaceID: w, ProjectID: p, TicketID: ticket, ExpectedVersion: 1}
	// Hold two distinct connections so a one-connection pool can't serialize the test.
	c1, err := pool.Acquire(ctx)
	check(t, err)
	c2, err := pool.Acquire(ctx)
	check(t, err)
	start := make(chan struct{})
	outcomes := make(chan error, 2)
	for i, c := range []*pgxpool.Conn{c1, c2} {
		arg := claim
		arg.SessionID = sessions[i]
		go func() { <-start; _, err := New(c).ClaimTicket(ctx, arg); outcomes <- err }()
	}
	close(start)
	winners := 0
	for range 2 {
		err := <-outcomes
		if err == nil {
			winners++
		} else if !errors.Is(err, pgx.ErrNoRows) {
			t.Error(err)
		}
	}
	c1.Release()
	c2.Release()
	item := work()
	winner := uuid.UUID(item.SessionID.Bytes)
	loser := sessions[0]
	if loser == winner {
		loser = sessions[1]
	}
	if winners != 1 || item.State != "todo" || item.AssignmentEpoch != 1 || item.RowVersion != 2 || !item.SessionID.Valid {
		t.Fatalf("claim: %d %+v", winners, item)
	}
	if rows := events(); len(rows) != 4 || rows[3].Action != "ticket.claimed" || uuid.UUID(rows[3].SessionID.Bytes) != winner {
		t.Fatal(rows)
	}
	begin := StartExecutionParams{WorkspaceID: w, ProjectID: p, TicketID: ticket, ExecutionID: uuid.New(), SnapshotID: uuid.New(), ExpectedVersion: 2, SessionID: winner, WorkspaceReport: []byte(`{"mode":"isolated"}`)}
	_, err = q.StartExecution(ctx, begin)
	expectState(t, err, "23503")
	if work() != item || len(events()) != 4 {
		t.Fatal("failed FK left state or audit behind")
	}
	begin.SnapshotID = snapshot
	_, err = q.StartExecution(ctx, begin)
	check(t, err)
	check(t, EndSession(ctx, pool, w, p, winner))
	stopped, err := q.GetExecution(ctx, GetExecutionParams{WorkspaceID: w, ProjectID: p, ID: begin.ExecutionID})
	check(t, err)
	released := work()
	if stopped.State != "stopped" || !stopped.EndedAt.Valid || released.SessionID.Valid || released.State != "in_progress" {
		t.Fatal(stopped, released)
	}
	claim.ExpectedVersion = released.RowVersion
	claim.SessionID = winner
	_, err = q.ClaimTicket(ctx, claim)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("ended session claimed", err)
	}
	claim.SessionID = loser
	next, err := q.ClaimTicket(ctx, claim)
	check(t, err)
	begin.ExecutionID = uuid.New()
	begin.SessionID = loser
	begin.ExpectedVersion = next.RowVersion
	_, err = q.StartExecution(ctx, begin)
	check(t, err)
	submit := SubmitResultParams{WorkspaceID: w, ProjectID: p, SessionID: loser, ExecutionID: begin.ExecutionID, ResultID: uuid.New(), Payload: []byte(`{"summary":"passed"}`)}
	before := len(events())
	bad := submit
	bad.Payload = []byte("[]")
	_, err = SubmitResult(ctx, pool, bad)
	expectState(t, err, "23514")
	if work().State != "in_progress" || len(events()) != before {
		t.Fatal("partial completion")
	}
	wrong := submit
	wrong.SessionID = winner
	_, err = SubmitResult(ctx, pool, wrong)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("unrelated session submitted", err)
	}
	_, err = SubmitResult(ctx, pool, submit)
	check(t, err)
	_, err = SubmitResult(ctx, pool, submit)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("duplicate completion", err)
	}
	result, err := q.GetResult(ctx, GetResultParams{WorkspaceID: w, ProjectID: p, ID: submit.ResultID})
	check(t, err)
	if string(result.Payload) != string(submit.Payload) || work().State != "done" || len(events()) != before+3 {
		t.Fatal("result or audit missing")
	}
	t.Run("reopen releases completed assignment for a fresh session", func(t *testing.T) {
		tx, err := pool.Begin(ctx)
		check(t, err)
		defer tx.Rollback(ctx)
		queries := New(tx)
		done := work()
		edit := BoardEdit{ID: ticket, Project: p, Version: done.RowVersion, Placement: &Placement{Lane: "todo"}}
		check(t, queries.recordOwnerMove(ctx, w, owner, edit, "done", "reopen"))
		current, err := queries.GetWork(ctx, GetWorkParams{WorkspaceID: w, ProjectID: p, ID: ticket})
		check(t, err)
		if current.SessionID.Valid || current.AssignmentEpoch != done.AssignmentEpoch+1 || current.RowVersion != done.RowVersion+1 {
			t.Fatal("stale assignment after reopen", current)
		}
		actor := uuid.New()
		_, err = queries.CreateActor(ctx, CreateActorParams{WorkspaceID: w, ID: actor, Role: "agent"})
		check(t, err)
		session := deviceFixture(t, ctx, queries, w, p, actor, uuid.New(), uuid.New(), "reopen")
		session.ID = uuid.New()
		_, err = queries.RegisterSession(ctx, session)
		check(t, err)
		fresh := claim
		fresh.SessionID, fresh.ExpectedVersion = session.ID, current.RowVersion
		claimed, err := queries.ClaimTicket(ctx, fresh)
		check(t, err)
		run := begin
		run.ExecutionID, run.SessionID, run.ExpectedVersion = uuid.New(), session.ID, claimed.RowVersion
		_, err = queries.StartExecution(ctx, run)
		check(t, err)
		edit.Version = claimed.RowVersion + 1
		check(t, queries.recordOwnerMove(ctx, w, owner, edit, "in_progress", "active"))
		active, err := queries.GetWork(ctx, GetWorkParams{WorkspaceID: w, ProjectID: p, ID: ticket})
		check(t, err)
		if active.SessionID != claimed.SessionID || active.AssignmentEpoch != claimed.AssignmentEpoch {
			t.Fatal("active assignment changed")
		}
		_, err = queries.GetResult(ctx, GetResultParams{WorkspaceID: w, ProjectID: p, ID: submit.ResultID})
		check(t, err)
	})
	receipt := RecordReceiptParams{WorkspaceID: w, ProjectID: p, ExecutionID: begin.ExecutionID, Kind: "review", Evidence: []byte(`{"verified":true}`)}
	foreign := uuid.New()
	_, err = q.CreateProject(ctx, CreateProjectParams{WorkspaceID: w, ID: foreign, ProjectKey: "OTHER", Name: "Other", DefaultTicketType: "general"})
	check(t, err)
	invalid := receipt
	invalid.ID = uuid.New()
	invalid.ProjectID = foreign
	_, err = q.RecordReceipt(ctx, invalid)
	expectState(t, err, "23503")
	// Inject a failure after the business insert, inside its audit trigger.
	before = len(events())
	_, err = pool.Exec(ctx, "ALTER TABLE audit_events ADD CONSTRAINT reject_receipt CHECK (action <> 'receipt.recorded')")
	check(t, err)
	rejected := receipt
	rejected.ID = uuid.New()
	_, err = q.RecordReceipt(ctx, rejected)
	expectState(t, err, "23514")
	_, err = pool.Exec(ctx, "ALTER TABLE audit_events DROP CONSTRAINT reject_receipt")
	check(t, err)
	if len(events()) != before {
		t.Fatal("failed audit advanced cursor")
	}
	writes := make(chan error, 12)
	for range cap(writes) {
		r := receipt
		r.ID = uuid.New()
		go func() { _, err := q.RecordReceipt(ctx, r); writes <- err }()
	}
	for range cap(writes) {
		check(t, <-writes)
	}
	receipts, err := q.ListReceipts(ctx, ListReceiptsParams{WorkspaceID: w, ProjectID: p, ExecutionID: begin.ExecutionID})
	check(t, err)
	page, err := q.AuditAfter(ctx, AuditAfterParams{WorkspaceID: w, ProjectID: p, Position: int64(before), Limit: 3})
	check(t, err)
	if len(page) != 3 || page[0].Position != int64(before+1) {
		t.Fatal("audit cursor", page)
	}
	if len(receipts) != cap(writes) || len(events()) != before+cap(writes) {
		t.Fatal("lost receipt or audit event")
	}
	seen := map[uuid.UUID]bool{}
	for _, event := range events()[before:] {
		if event.Action != "receipt.recorded" || !event.ActorID.Valid || !event.SessionID.Valid || uuid.UUID(event.SessionID.Bytes) != loser {
			t.Fatal(event)
		}
		seen[event.SubjectID] = true
	}
	for _, row := range receipts {
		if !seen[row.ID] || row.ID == rejected.ID {
			t.Fatal("missing or orphaned event", row.ID)
		}
	}
	retro := RecordRetrospectiveParams{WorkspaceID: w, ProjectID: p, ID: uuid.New(), ActorID: owner, Revision: 1, Report: []byte(fmt.Sprintf(`{"source":"%s"}`, result.ID))}
	check(t, q.RecordRetrospective(ctx, retro))
	report, err := q.GetRetrospective(ctx, GetRetrospectiveParams{WorkspaceID: w, ProjectID: p, ID: retro.ID, Revision: 1})
	check(t, err)
	if string(report.Report) != string(retro.Report) {
		t.Fatal(report)
	}
	file := RecordAttachmentParams{WorkspaceID: w, ProjectID: p, ID: uuid.New(), ActorID: owner, Filename: "empty.txt", MediaType: "text/plain", Sha256: "bad"}
	expectState(t, q.RecordAttachment(ctx, file), "23514")
	file.Sha256 = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	check(t, q.RecordAttachment(ctx, file))
	stored, err := q.GetAttachment(ctx, GetAttachmentParams{WorkspaceID: w, ProjectID: p, ID: file.ID})
	check(t, err)
	if stored.Sha256 != file.Sha256 {
		t.Fatal(stored)
	}
	testShutdownRace(t, ctx, pool, w, p)
	for _, table := range []string{"collaboration_sessions", "executions", "audit_events", "execution_results", "receipts", "retrospectives", "attachments"} {
		for _, stmt := range []string{"UPDATE " + table + " SET id=id", "DELETE FROM " + table} {
			_, err = pool.Exec(ctx, stmt)
			expectState(t, err, "23514")
		}
	}
}
func testShutdownRace(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, p uuid.UUID) {
	t.Helper()
	q := New(pool)
	ticket, session, snapshot, run := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	check(t, q.RegisterTicket(ctx, RegisterTicketParams{WorkspaceID: w, ProjectID: p, ID: ticket}))
	actor := uuid.New()
	_, err := q.CreateActor(ctx, CreateActorParams{WorkspaceID: w, ID: actor, Role: "agent"})
	check(t, err)
	arg := deviceFixture(t, ctx, q, w, p, actor, uuid.New(), uuid.New(), "opaque")
	arg.ID, arg.NativeID = session, "shutdown"
	_, err = q.RegisterSession(ctx, arg)
	check(t, err)
	raw := fmt.Sprintf(`{"ticket":{"id":"%s"}}`, ticket)
	check(t, q.StoreSnapshot(ctx, StoreSnapshotParams{WorkspaceID: w, ProjectID: p, TicketID: ticket, ID: snapshot, CanonicalJson: raw, Digest: fmt.Sprintf("%x", sha256.Sum256([]byte(raw))), CreatedAt: pgtype.Timestamptz{Time: time.Now(), Valid: true}}))
	_, err = q.ClaimTicket(ctx, ClaimTicketParams{WorkspaceID: w, ProjectID: p, TicketID: ticket, ExpectedVersion: 1, SessionID: session})
	check(t, err)
	_, err = q.StartExecution(ctx, StartExecutionParams{WorkspaceID: w, ProjectID: p, TicketID: ticket, ExecutionID: run, SnapshotID: snapshot, ExpectedVersion: 2, SessionID: session, WorkspaceReport: []byte("{}")})
	check(t, err)
	submit := SubmitResultParams{WorkspaceID: w, ProjectID: p, SessionID: session, ExecutionID: run, ResultID: uuid.New(), Payload: []byte("{}")}
	start := make(chan struct{})
	ended, submitted := make(chan error, 1), make(chan error, 1)
	go func() { <-start; ended <- EndSession(ctx, pool, w, p, session) }()
	go func() { <-start; _, err := SubmitResult(ctx, pool, submit); submitted <- err }()
	close(start)
	endErr, submitErr := <-ended, <-submitted
	check(t, endErr)
	work, err := q.GetWork(ctx, GetWorkParams{WorkspaceID: w, ProjectID: p, ID: ticket})
	check(t, err)
	execution, err := q.GetExecution(ctx, GetExecutionParams{WorkspaceID: w, ProjectID: p, ID: run})
	check(t, err)
	_, resultErr := q.GetResult(ctx, GetResultParams{WorkspaceID: w, ProjectID: p, ID: submit.ResultID})
	if submitErr == nil {
		check(t, resultErr)
		if work.State != "done" || execution.State != "completed" {
			t.Fatal(work, execution)
		}
	} else if !errors.Is(submitErr, pgx.ErrNoRows) || !errors.Is(resultErr, pgx.ErrNoRows) || execution.State != "stopped" || work.State != "in_progress" || work.SessionID.Valid {
		t.Fatalf("inconsistent shutdown: %v %v %+v %+v", submitErr, resultErr, execution, work)
	}
}
