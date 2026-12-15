package main

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/authority"
	"github.com/zxy920319/witchup/internal/remote"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type mergeFixture struct{ before func() }

func (f mergeFixture) RoundTrip(r *http.Request) (*http.Response, error) {
	if f.before != nil {
		f.before()
	}
	var body string
	switch r.URL.Path {
	case "/repos/team/demo/pulls/7", "/repos/team/demo/pulls/8":
		body = `{"number":7,"html_url":"https://github.com/team/demo/pull/7","state":"closed","merged":true,"merged_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z","merge_commit_sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","base":{"ref":"release","repo":{"id":42,"full_name":"team/demo"}},"head":{"ref":"feature/demo","sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","repo":{"id":42}}}`
		if strings.HasSuffix(r.URL.Path, "/8") {
			body = strings.ReplaceAll(strings.ReplaceAll(body, `"number":7`, `"number":8`), "/pull/7", "/pull/8")
		}
	case "/repos/team/demo/git/ref/heads/release":
		body = `{"ref":"refs/heads/release","object":{"type":"commit","sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}}`
	default:
		return nil, io.ErrUnexpectedEOF
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func testCodeTicket(t *testing.T, ctx context.Context, h *ownerServer, actor, p uuid.UUID, send func(string, string, remote.Request, int) remote.Response, token string, owner uuid.UUID) {
	t.Helper()
	w := h.store.Workspace
	exec := func(sql string, args ...any) {
		if _, err := h.store.Pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("UPDATE projects SET default_ticket_type='code' WHERE id=$1", p)
	exec("INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method) VALUES($1,$2,$3,1,42,'team/demo','main','merge')", w, p, uuid.New())
	id := uuid.New()
	defer exec("DELETE FROM owner_captures WHERE project_id=$1 AND id=$2", p, id)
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
	post("", map[string]any{"ID": id, "Project": p, "Title": "Ship code"})
	var kind string
	if err := h.store.Pool.QueryRow(ctx, "SELECT task_type FROM owner_captures WHERE id=$1", id).Scan(&kind); err != nil || kind != "code" {
		t.Fatal(kind, err)
	}
	post("/edit", db.BoardEdit{ID: id, Project: p, Version: 1, Request: uuid.New(), Title: "Ship code", Description: "Verify delivery", Tags: []string{}, Plan: &db.BoardPlan{Type: "code", WorkBranch: "feature/demo", TargetBranch: "main", Prepared: true, Criteria: []string{"Works"}}})
	c := send("context", token, remote.Request{Ticket: id}, 200)
	req := remote.Request{Ticket: id, Snapshot: *c.Snapshot, Version: c.Version, Key: uuid.New()}
	req.Version = send("claim", token, req, 200).Version
	req.Key = uuid.New()
	req.Workspace = json.RawMessage(`{"checkout":"isolated"}`)
	send("start", token, req, 400)
	req.Key = uuid.New()
	req.Workspace = json.RawMessage(`{"checkout":"isolated","github_id":42,"branch":"feature/demo","target_branch":"main","base_commit":"cccccccccccccccccccccccccccccccccccccccc","dirty":false}`)
	run := send("start", token, req, 200)
	req.Execution = *run.Execution
	req.Version = run.Version
	sid, _ := registerBoundSession(t, ctx, db.New(h.store.Pool), w, p, "native", "second")
	grants := db.Grants{Owners: h.store, Keys: h.keys}
	grant, other, err := grants.Issue(ctx, owner, db.GrantRequest{Session: sid, Project: p, Scopes: []authority.Scope{authority.Read, authority.ExecutionStart, authority.ExecutionReport, authority.ExecutionComplete, authority.PlanWrite}, Expires: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	req.Recipient = sid
	req.Summary = "transfer work"
	req.Key = uuid.New()
	send("handoff", other, req, 409)
	req.Key = uuid.New()
	req.Version = send("handoff", token, req, 200).Version
	req.Key = uuid.New()
	send("report", token, req, 409)
	token = other
	req.Recipient = uuid.Nil
	req.Execution = uuid.Nil
	req.Key = uuid.New()
	run = send("start", token, req, 200)
	req.Execution = *run.Execution
	req.Version = run.Version
	req.Workspace = nil
	req.Key = uuid.New()
	req.Summary = "switch to feature target"
	req.Target = "release"
	req.Version = send("retarget", token, req, 200).Version
	req.Key = uuid.New()
	req.Target = ""
	send("report", token, req, 409)
	fresh := send("context", token, remote.Request{Ticket: id}, 200)
	if fresh.Execution == nil || *fresh.Execution != req.Execution || !bytes.Contains(fresh.Context, []byte("release")) {
		t.Fatal("retarget")
	}
	req.Snapshot = *fresh.Snapshot
	req.Key = uuid.New()
	send("report", token, req, 409)
	for _, action := range []string{"ack", "block", "resume"} {
		if action == "block" || action == "resume" {
			change := remote.Request{Kind: "task", Object: id, Key: uuid.New(), Version: req.Version, Task: json.RawMessage(`{"Title":"Updated during execution","Description":"Revise while active","Tags":[]}`)}
			saved := send("manage", token, change, 200)
			current := send("context", token, remote.Request{Ticket: id}, 200)
			if current.Execution == nil || *current.Execution != req.Execution || !current.Assigned || current.Version != saved.Version || *current.Snapshot == req.Snapshot {
				t.Fatal("edit changed execution or lost revision")
			}
			req.Version = saved.Version
			req.Key = uuid.New()
			send("report", token, req, 409)
			req.Snapshot = *current.Snapshot
			req.Key = uuid.New()
			req.Version = send("ack", token, req, 200).Version
		}
		req.Key = uuid.New()
		req.Version = send(action, token, req, 200).Version
		if action == "block" {
			req.Key = uuid.New()
			send("report", token, req, 409)
		}
	}
	req.Key = uuid.New()
	req.Summary = "Code delivery"
	req.Evidence = map[string]string{"AC-1": "verified"}
	send("report", token, req, 200)
	req.Key = uuid.New()
	send("complete", token, req, 400)
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = mergeFixture{}
	req.Key = uuid.New()
	req.Merges = []remote.Merge{{PR: 7, Head: strings.Repeat("c", 40), Result: strings.Repeat("b", 40)}}
	send("complete", token, req, 400)
	req.Key = uuid.New()
	req.Merges[0].Contribution = "Implement delivery"
	req.Merges[0].Head = strings.Repeat("a", 40)
	shortGrant, shortToken, err := grants.Issue(ctx, owner, db.GrantRequest{Session: sid, Project: p, Scopes: []authority.Scope{authority.Read, authority.ExecutionComplete}, Expires: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	revoked := false
	http.DefaultTransport = mergeFixture{before: func() {
		if !revoked {
			if err := grants.RevokeGrant(ctx, owner, shortGrant); err != nil {
				t.Fatal(err)
			}
			revoked = true
		}
	}}
	send("complete", shortToken, req, 409)
	if !revoked {
		t.Fatal("did not exercise revocation during verification")
	}
	req.Key = uuid.New()
	calls := 0
	http.DefaultTransport = mergeFixture{before: func() {
		calls++
		if calls != 1 {
			return
		}
		time.Sleep(50 * time.Millisecond)
		if n := h.store.Pool.Stat().AcquiredConns(); n != 0 {
			t.Errorf("provider holds %d connections", n)
		}
		exec("INSERT INTO repository_bindings(workspace_id,project_id,binding_id,revision,github_id,full_name,canonical_branch,merge_method) VALUES($1,$2,$3,2,42,'team/demo','main','merge')", w, p, uuid.New())
	}}
	send("complete", token, req, 409)
	fresh = send("context", token, remote.Request{Ticket: id}, 200)
	if *fresh.Snapshot != req.Snapshot {
		req.Snapshot = *fresh.Snapshot
		req.Key = uuid.New()
		req.Version = send("ack", token, req, 200).Version
	}
	req.Key = uuid.New()
	second := req.Merges[0]
	second.PR = 8
	req.Merges = append(req.Merges, second)
	calls = 0
	http.DefaultTransport = mergeFixture{before: func() { calls++ }}
	if send("complete", token, req, 200).State != "done" {
		t.Fatal("not done")
	}
	send("complete", token, req, 200)
	if calls != 4 {
		t.Fatalf("expected two PR and two ref lookups including replay, got %d", calls)
	}
	proof := send("history", token, remote.Request{Object: id}, 200)
	for _, value := range []string{"Implement delivery", "release", req.Merges[0].Result, id.String()} {
		if !bytes.Contains(proof.Context, []byte(value)) {
			t.Fatal("missing contribution", value)
		}
	}
	if err := grants.RevokeGrant(ctx, owner, grant); err != nil {
		t.Fatal(err)
	}
	send("complete", token, req, 401)
}
