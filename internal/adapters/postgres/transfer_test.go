package postgres

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
	"strings"
	"testing"
)

func testTransfers(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, owner uuid.UUID) {
	q := New(pool)
	project := func(key string) Command {
		p, a := uuid.New(), uuid.New()
		_, err := q.CreateProject(ctx, CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: key, Name: key, DefaultTicketType: "general"})
		check(t, err)
		_, err = q.CreateActor(ctx, CreateActorParams{WorkspaceID: w, ID: a, Role: "agent"})
		check(t, err)
		ss := deviceFixture(t, ctx, q, w, p, a, uuid.New(), uuid.New(), key)
		_, err = q.RegisterSession(ctx, ss)
		check(t, err)
		return Command{WorkspaceID: w, ProjectID: p, ActorID: a, SessionID: &ss.ID, Operation: "POST /remote/v1/manage"}
	}
	from, to := project("FROMX"), project("TOX")
	grant, issuer := uuid.New(), uuid.New()
	_, err := pool.Exec(ctx, `INSERT INTO owner_credentials VALUES($1,$2,sha256('a'),sha256('b')) ON CONFLICT DO NOTHING`, w, owner)
	check(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO owner_sessions(workspace_id,id,verifier,expires_at) VALUES($1,$2,sha256('x'),now()+interval '1 hour')`, w, issuer)
	check(t, err)
	_, err = pool.Exec(ctx, `INSERT INTO agent_grants(workspace_id,id,project_id,session_id,verifier,scopes,issued_by,expires_at) VALUES($1,$2,$3,$4,sha256('y'),'{read,plan:write}',$5,now()+interval '1 hour')`, w, grant, from.ProjectID, *from.SessionID, issuer)
	check(t, err)
	run := func(c Command, r remote.Request) (bool, error) {
		c.Key = r.Key
		c.Payload, _ = json.Marshal(r)
		if r.Kind == "task" {
			c.Operation += "/task/" + r.Object.String()
		}
		_, replay, err := ExecuteOnce(ctx, pool, c, func(ctx context.Context, q *Queries) (Reply, []Message, error) {
			if r.Kind == "task" {
				return q.ManageProject(ctx, c, r)
			}
			return q.TransferTickets(ctx, c, r, grant)
		})
		return replay, err
	}
	first, second := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{first, second} {
		plan := BoardPlan{Type: "code", WorkBranch: "codex/old", Criteria: []string{"preserved"}}
		if id == second {
			plan.Dependencies = []uuid.UUID{first}
		}
		raw, _ := json.Marshal(BoardEdit{Title: "transfer", Description: "original", Tags: []string{}, Plan: &plan})
		_, err = run(from, remote.Request{Kind: "task", Object: id, Key: uuid.New(), Task: raw})
		check(t, err)
	}
	offer := func(version int64) remote.Request {
		raw, _ := json.Marshal(map[uuid.UUID]int64{first: 2, second: version})
		id := uuid.New()
		_, err = run(from, remote.Request{Kind: "offer_tickets", Object: id, Source: to.ProjectID.String(), Task: raw, Key: uuid.New()})
		check(t, err)
		return remote.Request{Kind: "accept_tickets", Object: id, Key: uuid.New()}
	}
	if _, err = run(to, offer(8)); err == nil {
		t.Fatal("stale batch accepted")
	}
	// A source-only move cannot cut either end of a dependency.
	for _, single := range []uuid.UUID{first, second} {
		raw, _ := json.Marshal(map[uuid.UUID]int64{single: 2})
		id := uuid.New()
		_, err = run(from, remote.Request{Kind: "offer_tickets", Object: id, Source: to.ProjectID.String(), Task: raw, Key: uuid.New()})
		check(t, err)
		if _, err = run(to, remote.Request{Kind: "accept_tickets", Object: id, Key: uuid.New()}); err == nil {
			t.Fatal("split dependency")
		}
	}
	denied := offer(2)
	_, err = pool.Exec(ctx, "UPDATE agent_grants SET revoked_at=now() WHERE workspace_id=$1 AND id=$2", w, grant)
	check(t, err)
	if _, err = run(to, denied); err == nil {
		t.Fatal("revoked offer accepted")
	}
	grant = uuid.New()
	_, err = pool.Exec(ctx, `INSERT INTO agent_grants(workspace_id,id,project_id,session_id,verifier,scopes,issued_by,expires_at) VALUES($1,$2,$3,$4,sha256('replacement'),'{read,plan:write}',$5,now()+interval '1 hour')`, w, grant, from.ProjectID, *from.SessionID, issuer)
	check(t, err)
	good := offer(2)
	if _, err = run(from, good); err == nil {
		t.Fatal("wrong project accepted")
	}
	_, err = run(to, good)
	check(t, err)
	replay, err := run(to, good)
	check(t, err)
	if !replay {
		t.Fatal("missing replay")
	}
	for _, id := range []uuid.UUID{first, second} {
		var same bool
		check(t, pool.QueryRow(ctx, "SELECT count(*)=2 AND count(DISTINCT ticket_key)=1 FROM ticket_numbers WHERE workspace_id=$1 AND ticket_id=$2", w, id).Scan(&same))
		if !same {
			t.Fatal("transfer changed ticket key")
		}
		arg := RemoteContextParams{WorkspaceID: w, ProjectID: to.ProjectID, ID: id}
		row, err := q.LiveContext(ctx, arg)
		check(t, err)
		if row.RowVersion != 3 || !strings.Contains(row.CanonicalJson, "preserved") || !strings.Contains(row.CanonicalJson, from.ProjectID.String()) || strings.Contains(row.CanonicalJson, "codex/old") || id == second && !strings.Contains(row.CanonicalJson, first.String()) {
			t.Fatal(row.CanonicalJson)
		}
		arg.ProjectID = from.ProjectID
		if _, err = q.LiveContext(ctx, arg); err == nil {
			t.Fatal("source still active")
		}
	}
}
