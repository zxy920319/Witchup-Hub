package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/core/board"
)

type testAccess struct {
	identity authority.Identity
	events   []authority.AuditEvent
	auditErr error
}

func (a *testAccess) Resolve(_ context.Context, token string) (authority.Identity, error) {
	if token != "fixture" {
		return authority.Identity{}, authority.ErrUnknownCredential
	}
	return a.identity, nil
}
func (a *testAccess) Record(_ context.Context, e authority.AuditEvent) error {
	a.events = append(a.events, e)
	return a.auditErr
}
func (*testAccess) Ping(context.Context) error { return nil }

func TestProjectUpdateFixture(t *testing.T) {
	raw, err := os.ReadFile("../../api/compat/project-update.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		InitialName string
		Scenarios   []struct {
			Name, Etag, Key, NameValue, Code, PersistedName string
			Envelope                                        json.RawMessage
			Status                                          int
			Replayed                                        bool
		}
	}
	if err = json.Unmarshal(raw, &fixture); err != nil || len(fixture.Scenarios) != 6 {
		t.Fatal("invalid fixture", err)
	}
	id := uuid.NewString()
	a := &testAccess{identity: authority.Identity{Role: authority.Agent, ActorID: "agent", SessionID: "session", WorkspaceID: "workspace", ExpiresAt: time.Now().Add(time.Hour), ProjectScopes: map[string]map[authority.Scope]bool{id: {authority.Read: true, authority.PlanWrite: true}}}}
	preview, err := NewProjectPreview("workspace", id, "PARITY", fixture.InitialName, a, a)
	if err != nil {
		t.Fatal(err)
	}
	handler := HandlerWithProjects(a, preview)
	patch := func(token, key, etag, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/"+id, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("If-Match", etag)
		r.Header.Set("Idempotency-Key", key)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	initial := "\"project-" + id + "-v1\""
	current := initial
	keys := map[string]string{"none": ""}
	var first string
	for _, s := range fixture.Scenarios {
		if _, ok := keys[s.Key]; !ok {
			keys[s.Key] = uuid.NewString()
		}
		before := preview.project.Details()
		tag := map[string]string{"initial": initial, "current": current}[s.Etag]
		body, _ := json.Marshal(map[string]string{"name": s.NameValue})
		w := patch("fixture", keys[s.Key], tag, string(body))
		var result struct {
			Error struct {
				Code, Message string
				Retryable     bool
			}
			Meta struct {
				Replayed  bool
				RequestID string `json:"request_id"`
			}
			Data json.RawMessage
		}
		if w.Code != s.Status || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Meta.RequestID == "" || result.Error.Code != s.Code || result.Error.Message != s.Code || result.Error.Retryable || result.Meta.Replayed != s.Replayed {
			t.Fatalf("%s: %d %s", s.Name, w.Code, w.Body)
		}
		expected := strings.NewReplacer("<request>", result.Meta.RequestID, "<project>", id, "<workspace>", preview.workspace, "<created>", preview.created).Replace(string(s.Envelope))
		var actual, want any
		if json.Unmarshal(w.Body.Bytes(), &actual) != nil || json.Unmarshal([]byte(expected), &want) != nil || !reflect.DeepEqual(actual, want) {
			t.Fatalf("%s: got %s want %s", s.Name, w.Body, expected)
		}
		after := preview.project.Details()
		if after.Name != s.PersistedName {
			t.Fatal(s.Name, after)
		}
		if s.Code != "" || s.Replayed {
			if before != after {
				t.Fatal("unexpected mutation", s.Name)
			}
		} else {
			if after.Version != before.Version+1 {
				t.Fatal(after)
			}
			current = "\"project-" + id + "-v2\""
			first = string(result.Data)
		}
		if s.Code == "" {
			var data struct {
				ID, Name, Etag, Key string
				Version             uint64 `json:"row_version"`
			}
			if json.Unmarshal(result.Data, &data) != nil || data.ID != id || data.Name != after.Name || data.Key != "PARITY" || data.Version != after.Version || data.Etag != current || w.Header().Get("ETag") != current || string(result.Data) != first {
				t.Fatal(w.Body.String())
			}
		}
	}
	retry := func(token string) int { return patch(token, keys["update"], initial, `{"name":"Revised"}`).Code }
	if retry("invalid") != 401 {
		t.Fatal("unauthenticated replay")
	}
	a.identity.SessionID = "another"
	if retry("fixture") != 412 {
		t.Fatal("cross-session replay")
	}
	a.identity.SessionID = "session"
	a.identity.ProjectScopes[id][authority.PlanWrite] = false
	if retry("fixture") != 403 {
		t.Fatal("missing grant")
	}
	a.identity.Revoked = true
	if retry("fixture") != 401 || len(a.events) != 10 || len(preview.project.History()) != 2 || preview.project.History()[1].Action != "project.updated" {
		t.Fatal("audit or revision mismatch")
	}

	a.identity.Revoked = false
	a.identity.ProjectScopes[id][authority.PlanWrite] = true
	a.auditErr = context.DeadlineExceeded
	failed := patch("fixture", keys["update"], initial, `{"name":"Revised"}`)
	var outage struct {
		Error struct {
			Code      string
			Retryable bool
		}
	}
	if failed.Code != http.StatusServiceUnavailable || json.Unmarshal(failed.Body.Bytes(), &outage) != nil || outage.Error.Code != "AUTHORITY_UNAVAILABLE" || !outage.Error.Retryable {
		t.Fatal(failed.Body.String())
	}
	a.auditErr = nil
	var group sync.WaitGroup
	key := uuid.NewString()
	for range 20 {
		group.Go(func() {
			if w := patch("fixture", key, current, `{"name":"Concurrent"}`); w.Code != 200 {
				t.Errorf("concurrent write %d", w.Code)
			}
		})
	}
	group.Wait()
	if d := preview.project.Details(); d.Version != 3 || d.Name != "Concurrent" || len(preview.project.History()) != 3 {
		t.Fatal(d)
	}
	if retry("fixture") != 200 || preview.project.Details().Name != "Concurrent" {
		t.Fatal("old replay overwrote newer data")
	}
}

func TestProjectRequestValidation(t *testing.T) {
	id := uuid.NewString()
	a := &testAccess{identity: authority.Identity{Role: authority.Owner, ActorID: "owner", WorkspaceID: "workspace", ExpiresAt: time.Now().Add(time.Hour)}}
	preview, err := NewProjectPreview("workspace", id, "PARITY", "Original", a, a)
	if err != nil {
		t.Fatal(err)
	}
	handler := HandlerWithProjects(a, preview)
	const valid = `{"name":"Revised"}`
	const invalid = "VALIDATION_FAILED"
	for _, tc := range []struct {
		label, path, media, body string
		status                   int
		code                     string
	}{
		{"malformed id", "bad", "application/json", valid, 400, invalid},
		{"unknown project", uuid.NewString(), "application/json", valid, 404, "NOT_FOUND"},
		{"not JSON", id, "text/plain", valid, 400, invalid},
		{"unknown field", id, "application/json", `{"name":"a","extra":1}`, 400, invalid},
		{"null", id, "application/json", `{"name":null}`, 400, invalid},
		{"blank", id, "application/json", `{"name":" "}`, 422, invalid},
		{"oversize", id, "application/json", valid + strings.Repeat(" ", 512*1024-len(valid)+1), 413, "PAYLOAD_TOO_LARGE"},
		{"at limit", id, "application/json; charset=utf-8", valid + strings.Repeat(" ", 512*1024-len(valid)), 200, ""},
	} {
		t.Run(tc.label, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/"+tc.path, strings.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer fixture")
			r.Header.Set("Content-Type", tc.media)
			r.Header.Set("If-Match", projectTag(preview.project.Details()))
			r.Header.Set("Idempotency-Key", uuid.NewString())
			before := preview.project.Details()
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			var result struct{ Error struct{ Code string } }
			if w.Code != tc.status || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Error.Code != tc.code {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			if tc.status != 200 && before != preview.project.Details() {
				t.Fatal("rejected update mutated project")
			}
		})
	}
}

func TestProjectError(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{board.ErrArchived, 409, "ARCHIVED"}, {board.ErrActiveExecution, 409, "ACTIVE_EXECUTION"},
		{board.ErrInvalid, 422, "VALIDATION_FAILED"}, {board.ErrVersion, 412, "VERSION_MISMATCH"},
		{board.ErrNotFound, 404, "NOT_FOUND"}, {context.DeadlineExceeded, 503, "SERVICE_UNAVAILABLE"},
	} {
		status, code := projectError(fmt.Errorf("private detail: %w", tc.err))
		if status != tc.status || code != tc.code {
			t.Errorf("%v: %d %s", tc.err, status, code)
		}
	}
}
