package postgres

import (
	"context"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zxy920319/WuMode-Hub/internal/core/repository"
	"strings"
	"testing"
)

func testChanges(t *testing.T, ctx context.Context, pool *pgxpool.Pool, w, p, owner, ticket uuid.UUID) {
	q := New(pool)
	b, err := q.CurrentBinding(ctx, w, p)
	check(t, err)
	c := []repository.Change{{SHA: strings.Repeat("a", 40), PR: 7}, {SHA: strings.Repeat("b", 40)}}
	for range 2 {
		check(t, q.StageChanges(ctx, w, p, b, c))
	}
	items, err := q.Changes(ctx, w, p)
	check(t, err)
	if len(items) != 2 || items[0].Status != "pending" || items[1].Status != "pending" {
		t.Fatal(items)
	}
	s := Owners{pool, w}
	token := strings.Repeat("t", 43)
	if s.Triage(ctx, token, p, b.Revision, c[0].SHA, &ticket, "reason") == nil {
		t.Fatal("unauthenticated")
	}
	check(t, q.createOwnerCredential(ctx, createOwnerCredentialParams{WorkspaceID: w, ActorID: owner, Salt: make([]byte, 32), PasswordHash: make([]byte, 32)}))
	_, err = q.openOwnerSession(ctx, openOwnerSessionParams{WorkspaceID: w, ID: uuid.New(), Verifier: sessionDigest(token)})
	check(t, err)
	if s.Triage(ctx, token, p, b.Revision, c[0].SHA, nil, " ") == nil {
		t.Fatal("empty reason")
	}
	check(t, s.Triage(ctx, token, p, b.Revision, c[0].SHA, &ticket, "known feature"))
	check(t, s.Triage(ctx, token, p, b.Revision, c[1].SHA, nil, "documentation only"))
	check(t, q.StageChanges(ctx, w, p, b, c))
	items, err = q.Changes(ctx, w, p)
	check(t, err)
	if len(items) != 2 {
		t.Fatal(items)
	}
	for _, item := range items {
		if item.ActorID != owner.String() || item.Reason == "" || item.PR == 7 && (item.Status != "linked" || item.TicketID != ticket.String()) || item.PR == 0 && item.Status != "dismissed" {
			t.Fatal(item)
		}
	}
	_, err = pool.Exec(ctx, "DELETE FROM change_decisions")
	expectState(t, err, "23514")
}
