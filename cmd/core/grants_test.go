package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
)

// Test-only lookup key. Production uses the protected Linux key mount.
type testKeys struct{}

func (testKeys) Digest(s string) ([32]byte, error) {
	return sha256.Sum256([]byte("test-only/" + s)), nil
}

func testGrants(t *testing.T, ctx context.Context, h *ownerServer, cookie *http.Cookie, csrf string, call func(string, *http.Cookie, string, string, string, int) *httptest.ResponseRecorder) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	w, p := h.store.Workspace, uuid.New()
	q := db.New(h.store.Pool)
	_, err := q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: w, ID: p, ProjectKey: "TEST", Name: "Test", DefaultTicketType: "general"})
	must(err)
	call("devices", nil, "", "", "", 401)
	call("devices", cookie, "", "", "Bearer fixture", 401)
	call("devices", cookie, "{}", "", "", 403)
	call("devices", cookie, "{}", csrf, "", 400)
	unknown, err := json.Marshal(db.Enrollment{Project: uuid.New(), Label: "Other", Profile: "default", Native: uuid.NewString(), Path: "opaque", Branch: "main"})
	must(err)
	call("devices", cookie, string(unknown), csrf, "", 404)
	s, d := registerTestSession(t, ctx, q, w, p)
	peer, _ := registerTestSession(t, ctx, q, w, p)
	call("grants", cookie, "{}", csrf, "", 503)
	h.keys = testKeys{}
	g := db.Grants{Owners: h.store, Keys: h.keys}
	call("grants", cookie, "{}", "", "", 403)
	call("grants", cookie, "{}", csrf, "Bearer fixture", 401)
	call("grants", nil, "{}", csrf, "Bearer fixture", 401)
	type result struct {
		ID    uuid.UUID
		Token string
	}
	issue := func(sid uuid.UUID, scopes []authority.Scope, expiry time.Time, status int) result {
		data, err := json.Marshal(db.GrantRequest{Session: sid, Project: p, Scopes: scopes, Expires: expiry})
		must(err)
		r := call("grants", cookie, string(data), csrf, "", status)
		var out result
		if status == 201 {
			must(json.Unmarshal(r.Body.Bytes(), &out))
			if len(out.Token) != 68 || out.ID == uuid.Nil || r.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("invalid grant response")
			}
		}
		return out
	}
	expiry := time.Now().Add(time.Hour)
	read := []authority.Scope{authority.Read}
	issue(s, read, time.Now().Add(-time.Hour), 400)
	issue(s, []authority.Scope{authority.Claim}, expiry, 400)
	issue(s, []authority.Scope{authority.Read, authority.OwnerOnly}, expiry, 400)
	issue(s, []authority.Scope{authority.Read, "calendar:personal"}, expiry, 400)
	issue(uuid.New(), read, expiry, 404)
	base := issue(s, read, expiry, 201)
	other := issue(peer, read, expiry, 201)
	listing := call("devices", cookie, "", "", "", 200).Body.Bytes()
	if bytes.Contains(listing, []byte(base.Token)) || bytes.Contains(listing, []byte("verifier")) {
		t.Fatal("sensitive settings response")
	}
	var settings db.DeviceSettings
	must(json.Unmarshal(listing, &settings))
	if len(settings.Devices) != 2 || len(settings.Grants) != 2 || len(settings.Projects) != 1 {
		t.Fatal("invalid active registration list")
	}
	check := func(token string, op authority.Operation, want authority.Decision) {
		t.Helper()
		id, got, err := g.Authorize(ctx, token, op)
		must(err)
		if got != want || (id.ActorID != "") != (got == authority.Allowed) {
			t.Fatalf("%s got %s want %s", op.Scope, got, want)
		}
	}
	project := authority.Operation{WorkspaceID: w.String(), ProjectID: p.String(), SessionID: s.String(), Scope: authority.Read}
	check(base.Token, project, authority.Allowed)
	check("unknown", project, authority.Unauthenticated)
	for _, scope := range []authority.Scope{authority.PlanWrite, authority.Claim, authority.ExecutionStart, authority.ExecutionReport, authority.ExecutionComplete, authority.ProjectCreate, authority.InstructionPublish, authority.ReviewWrite} {
		op := project
		op.Scope = scope
		if scope == authority.ProjectCreate {
			op.ProjectID = ""
			op.SessionID = ""
		}
		grant := issue(s, []authority.Scope{authority.Read, scope}, expiry, 201)
		check(grant.Token, op, authority.Allowed)
		check(base.Token, op, authority.Forbidden)
	}
	for _, scope := range []authority.Scope{authority.OwnerOnly, "calendar:personal"} {
		op := project
		op.Scope = scope
		check(base.Token, op, authority.Forbidden)
	}
	op := project
	op.ProjectID = uuid.NewString()
	check(base.Token, op, authority.NotFound)
	op = project
	op.SessionID = peer.String()
	check(base.Token, op, authority.Forbidden)
	op = project
	op.WorkspaceID = uuid.NewString()
	check(base.Token, op, authority.NotFound)
	revoke := func(path string, id uuid.UUID) {
		data, _ := json.Marshal(map[string]uuid.UUID{"id": id})
		call(path, cookie, string(data), csrf, "", 204)
	}
	// A single owner-issued grant can serve multiple independent Codex chats.
	raw, err := json.Marshal(db.GrantRequest{Session: s, Project: p, Scopes: read, CodexDevice: true})
	must(err)
	var shared result
	must(json.Unmarshal(call("grants", cookie, string(raw), csrf, "", 201).Body.Bytes(), &shared))
	scope := project
	scope.SessionID = ""
	first, second := uuid.NewString(), uuid.NewString()
	resolve := func(token, native string, op authority.Operation, want authority.Decision) string {
		t.Helper()
		id, got, err := g.AuthorizeNative(ctx, token, op, native)
		must(err)
		if got != want {
			t.Fatalf("thread authorization got %s want %s", got, want)
		}
		return id.SessionID
	}
	resolve(base.Token, first, scope, authority.Forbidden)
	resolve(shared.Token, "invalid", scope, authority.Forbidden)
	denied := scope
	denied.Scope = authority.Claim
	resolve(shared.Token, first, denied, authority.Forbidden)
	denied = scope
	denied.ProjectID = uuid.NewString()
	resolve(shared.Token, first, denied, authority.NotFound)
	var n int
	must(h.store.Pool.QueryRow(ctx, "SELECT count(*) FROM collaboration_sessions WHERE native_id=$1", first).Scan(&n))
	if n != 0 {
		t.Fatal("denied request registered a session")
	}
	ids := make(chan string, 4)
	for range 4 {
		go func() {
			id, decision, e := g.AuthorizeNative(ctx, shared.Token, scope, first)
			if e != nil || decision != authority.Allowed {
				ids <- ""
				return
			}
			ids <- id.SessionID
		}()
	}
	var thread string
	for range 4 {
		got := <-ids
		if got == "" || thread != "" && thread != got {
			t.Fatal("concurrent first contact diverged")
		}
		thread = got
	}
	otherThread := resolve(shared.Token, second, scope, authority.Allowed)
	if thread == otherThread || thread == s.String() {
		t.Fatal("thread identity reused")
	}
	must(h.store.Pool.QueryRow(ctx, "SELECT count(DISTINCT resolved_session_id) FROM agent_grant_audit WHERE grant_id=$1", shared.ID).Scan(&n))
	if n != 2 {
		t.Fatal("unattributed access")
	}
	_, err = h.store.Pool.Exec(ctx, "UPDATE collaboration_sessions SET ended_at=clock_timestamp() WHERE id=$1", thread)
	must(err)
	ticketA, ticketB := uuid.New(), uuid.New()
	_, err = h.store.Pool.Exec(ctx, "INSERT INTO ticket_work(workspace_id,project_id,id,session_id) VALUES ($1,$2,$3,$5),($1,$2,$4,$5)", w, p, ticketA, ticketB, otherThread)
	must(err)
	for _, ticket := range []uuid.UUID{ticketA, ticketB} {
		list, e := h.linkedSessions(ctx, p, ticket)
		must(e)
		if len(list) != 1 || list[0].ID.String() != otherThread || list[0].Native != second {
			t.Fatal("shared session")
		}
		body, _ := json.Marshal(map[string]any{"Project": p, "Ticket": ticket, "Session": otherThread})
		rec := httptest.NewRecorder()
		request := httptest.NewRequest("POST", "/", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		h.launchLink(rec, request)
		if rec.Code != 200 {
			t.Fatal("link", rec.Code)
		}
		var uri string
		must(json.Unmarshal(rec.Body.Bytes(), &uri))
		if !bytes.Contains([]byte(uri), []byte("/"+otherThread+"/"+second+"/")) {
			t.Fatal("session mismatch")
		}
	}
	_, err = h.store.Pool.Exec(ctx, "UPDATE ticket_work SET session_id=$1 WHERE id=$2", thread, ticketA)
	must(err)
	list, e := h.linkedSessions(ctx, p, ticketA)
	must(e)
	if len(list) != 1 || !list[0].Ended {
		t.Fatal("missing ended session")
	}
	resolve(shared.Token, first, scope, authority.Forbidden)
	revoke("grants/revoke", shared.ID)
	resolve(shared.Token, second, scope, authority.TokenRevoked)
	resolve(shared.Token, uuid.NewString(), scope, authority.TokenRevoked)
	revoke("grants/revoke", base.ID)
	check(base.Token, project, authority.TokenRevoked)
	fresh := issue(s, read, expiry, 201)
	check(fresh.Token, project, authority.Allowed)
	_, err = h.store.Pool.Exec(ctx, "UPDATE agent_grants SET scopes=ARRAY['read','claim'] WHERE id=$1", fresh.ID)
	if err == nil {
		t.Fatal("grant scope was mutable")
	}
	expired := uuid.NewString()
	digest, err := g.Keys.Digest(expired)
	must(err)
	_, err = h.store.Pool.Exec(ctx, `INSERT INTO agent_grants(workspace_id,id,project_id,session_id,verifier,scopes,issued_by,issued_at,expires_at)
 SELECT workspace_id,$1,project_id,session_id,$2,scopes,issued_by,now()-interval '2 hours',now()-interval '1 hour' FROM agent_grants WHERE id=$3`, uuid.New(), digest[:], fresh.ID)
	must(err)
	check(expired, project, authority.TokenRevoked)
	revoke("devices/revoke", d)
	check(fresh.Token, project, authority.TokenRevoked)
	issue(s, read, expiry, 404)
	project.SessionID = peer.String()
	check(other.Token, project, authority.Allowed)
	var count int
	must(h.store.Pool.QueryRow(ctx, "SELECT count(DISTINCT action) FROM agent_grant_audit WHERE workspace_id=$1", w).Scan(&count))
	if count != 4 {
		t.Fatal("missing audit")
	}
	_, err = h.store.Pool.Exec(ctx, "ALTER TABLE agent_grant_audit ADD CONSTRAINT unavailable CHECK (false) NOT VALID")
	must(err)
	_, decision, err := g.Authorize(ctx, other.Token, project)
	if err == nil || decision == authority.Allowed {
		t.Fatal("failed open without audit")
	}
	_, err = h.store.Pool.Exec(ctx, "ALTER TABLE agent_grant_audit DROP CONSTRAINT unavailable")
	must(err)
}

func registerTestSession(t *testing.T, ctx context.Context, q *db.Queries, w, p uuid.UUID) (uuid.UUID, uuid.UUID) {
	t.Helper()
	return registerBoundSession(t, ctx, q, w, p, "native", "opaque")
}
func registerBoundSession(t *testing.T, ctx context.Context, q *db.Queries, w, p uuid.UUID, native, path string) (uuid.UUID, uuid.UUID) {
	return registerProviderSession(t, ctx, q, w, p, native, path, "codex")
}
func registerProviderSession(t *testing.T, ctx context.Context, q *db.Queries, w, p uuid.UUID, native, path, provider string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	actor, device, profile, binding, id := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err := q.CreateActor(ctx, db.CreateActorParams{WorkspaceID: w, ID: actor, Role: "agent"})
	must(err)
	_, err = q.RegisterDevice(ctx, db.RegisterDeviceParams{WorkspaceID: w, ID: device, Label: "PC", PublicID: uuid.New()})
	must(err)
	_, err = q.RegisterAgentInstance(ctx, db.RegisterAgentInstanceParams{WorkspaceID: w, DeviceID: device, ID: profile, ActorID: actor, Provider: provider, ProfileLabel: "default"})
	must(err)
	_, err = q.BindWorkspace(ctx, db.BindWorkspaceParams{WorkspaceID: w, ProjectID: p, DeviceID: device, ID: binding, LocalPath: path, Branch: "main"})
	must(err)
	_, err = q.RegisterSession(ctx, db.RegisterSessionParams{WorkspaceID: w, ProjectID: p, DeviceID: device, ProfileID: profile, BindingID: binding, ID: id, ActorID: actor, NativeID: native})
	must(err)
	return id, device
}
