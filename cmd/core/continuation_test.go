package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/remote"
)

func testContinuation(t *testing.T, ctx context.Context, h *ownerServer, actor, p uuid.UUID, send func(string, string, remote.Request, int) remote.Response, owner uuid.UUID) {
	t.Helper()
	grants := db.Grants{Owners: h.store, Keys: h.keys}
	a, b := uuid.NewString(), uuid.NewString()
	register := func(native string) uuid.UUID {
		sid, _ := registerBoundSession(t, ctx, db.New(h.store.Pool), h.store.Workspace, p, native, "test")
		return sid
	}
	var issued []uuid.UUID
	defer func() {
		for _, gid := range issued {
			if err := grants.RevokeGrant(ctx, owner, gid); err != nil {
				t.Error(err)
			}
		}
	}()
	issue := func(sid uuid.UUID, claim bool) string {
		scopes := []authority.Scope{authority.Read, authority.ExecutionStart, authority.ExecutionReport}
		if claim {
			scopes = append(scopes, authority.Claim)
		}
		gid, token, err := grants.Issue(ctx, owner, db.GrantRequest{Session: sid, Project: p, Scopes: scopes, CodexDevice: true})
		if err != nil {
			t.Fatal(err)
		}
		issued = append(issued, gid)
		return token
	}
	sid := register(a)
	key, limited, other := issue(sid, true), issue(sid, false), issue(register(uuid.NewString()), true)
	post := func(path string, data any) {
		raw, _ := json.Marshal(data)
		r := httptest.NewRequest("POST", boardPath+path, bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		h.board(rr, r, actor)
		if rr.Code != 204 {
			t.Fatalf("board %s %d", path, rr.Code)
		}
	}
	// Both conversations participate in both tickets. The second handoff
	// must leave the first ticket writable by its new execution.
	var first remote.Request
	for i := 0; i < 2; i++ {
		id := uuid.New()
		defer func() {
			if _, err := h.store.Pool.Exec(ctx, "DELETE FROM owner_captures WHERE project_id=$1 AND id=$2", p, id); err != nil {
				t.Error(err)
			}
		}()
		post("", map[string]any{"ID": id, "Project": p, "Title": "Shared ticket"})
		post("/edit", db.BoardEdit{ID: id, Project: p, Version: 1, Request: uuid.New(), Title: "Shared ticket", Description: "Verify delivery", Tags: []string{}, Plan: &db.BoardPlan{Type: "general", Prepared: true, Criteria: []string{"Works"}}})
		read := func(native, token string) remote.Response {
			return send("context", token, remote.Request{Ticket: id, Native: native}, 200)
		}
		c := read(a, key)
		req := remote.Request{Native: a, Ticket: id, Snapshot: *c.Snapshot, Version: c.Version, Key: uuid.New()}
		req.Version = send("claim", key, req, 200).Version
		req.Key = uuid.New()
		req.Workspace = json.RawMessage(`{"checkout":"isolated"}`)
		run := send("start", key, req, 200)
		req.Execution, req.Version, req.Summary, req.Key = *run.Execution, run.Version, "Waiting for review", uuid.New()
		next := req
		next.Native, next.Kind, next.Key, next.Summary = b, "continue_blocked", uuid.New(), "Resume after review"
		send("start", key, next, 409)
		send("block", key, req, 200)
		c = read(b, key)
		if c.Assigned || c.Execution != nil || c.Continuable == nil || *c.Continuable != req.Execution || read(b, limited).Continuable != nil || read(b, other).Continuable != nil {
			t.Fatal("incorrect continuation eligibility")
		}
		next.Key, next.Snapshot = uuid.New(), *c.Snapshot
		send("start", key, next, 409)
		next.Key, next.Version = uuid.New(), c.Version
		send("start", limited, next, 403)
		send("start", other, next, 409)
		bad := next
		bad.Key, bad.Kind = uuid.New(), ""
		send("start", key, bad, 409)
		bad = next
		bad.Key, bad.Execution = uuid.New(), uuid.New()
		send("start", key, bad, 409)
		bad = next
		bad.Key, bad.Summary = uuid.New(), ""
		send("start", key, bad, 400)
		result := send("start", key, next, 200)
		retry := send("start", key, next, 200)
		if result.Execution == nil || *result.Execution == req.Execution || *retry.Execution != *result.Execution || result.Version != c.Version+2 || !read(b, key).Assigned || read(a, key).Assigned {
			t.Fatal("incorrect assignment or receipt")
		}
		req.Key, req.Version = uuid.New(), result.Version
		send("report", key, req, 409)
		var ok bool
		err := h.store.Pool.QueryRow(ctx, `SELECT e.state='handed_off' AND e.session_id=$1 AND r.session_id=$2 AND r.recipient=$2 AND r.reason=$3
 FROM executions e JOIN run_events r ON (r.workspace_id,r.project_id,r.execution_id)=(e.workspace_id,e.project_id,e.id)
 WHERE e.id=$4 AND r.kind='continue_blocked'`, sid, result.Session, next.Summary, req.Execution).Scan(&ok)
		if err != nil || !ok {
			t.Fatal("incorrect continuation provenance", err)
		}
		report := remote.Request{Ticket: id, Native: b, Key: uuid.New(), Snapshot: *result.Snapshot, Version: result.Version, Execution: *result.Execution, Summary: "Resumed"}
		if i == 0 {
			first = report
		} else {
			send("report", key, report, 200)
		}
	}
	send("report", key, first, 200)
}
