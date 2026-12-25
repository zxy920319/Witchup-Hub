package memory

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/zxy920319/WuMode-Hub/internal/core/authority"
	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

// Exercise the adapter after schema validation with just the affected fields.
func TestInactiveRestore(t *testing.T) {
	raw := []byte(`{"payload":{
 "workspaces":[{"id":"prior","locale":"zh-CN"}],
 "projects":[{"id":"p","workspace_id":"prior","row_version":2,"directory_grant_id":"old"}],
 "agents":[{"id":"a","workspace_id":"prior","row_version":1}],
 "references":[{"local_source":{"relative_path":"saved"},"availability":"available","source_byte_length":9}],
 "sessions":[{"id":"s","active":true,"binding_mode":"managed","etag":"\"session-s-v1\""}],
 "messages":[{"session_id":"s"}],
 "tickets":[{"id":"t","state":"in_progress","session_id":"s","assignee":"a","assignment_epoch":3,"row_version":4,"active_execution_id":"e"}],
 "executions":[{"id":"e","ticket_id":"t","state":"active","etag":"\"execution-e-v1\""}],
 "deliveries":[{"status":"sending","retry_policy":"retry"},{"status":"accepted"}],
 "provider_effects":[{"status":"saved","response":{"status":"sending"}}],
 "provider_requests":[{"state":"pending","can_approve":true}]
 }}`)
	target := NewRestoreTarget("new", "owner")
	a := recovery.Access{Workspace: "new", Now: time.Now, Current: func() authority.Identity {
		return authority.Identity{WorkspaceID: "new", ActorID: "owner", Role: authority.Owner, ExpiresAt: time.Now().Add(time.Hour)}
	}}
	restore := func(b []byte) (recovery.Report, error) {
		return target.Restore("new", "owner", "key", fmt.Sprintf("%x", sha256.Sum256(b)), b)
	}
	invalid := bytes.Replace(raw, []byte(`"assignment_epoch":3`), []byte(`"assignment_epoch":9007199254740991`), 1)
	if _, err := restore(invalid); err == nil {
		t.Fatal("overflow accepted")
	}
	if empty, err := target.Empty("new", "owner"); !empty || err != nil {
		t.Fatal("partial restore")
	}
	report, err := restore(raw)
	if err != nil || report.SchemaVersion != 2 || report.SessionsUnbound != 1 || report.ExecutionsStopped != 1 {
		t.Fatal(report, err)
	}
	data, err := target.Restored(a)
	if err != nil {
		t.Fatal(err)
	}
	var view restoredState
	if err := json.Unmarshal(data, &view); err != nil {
		t.Fatal(err)
	}
	if view.Workspace != "new" || view.Owner != "owner" || view.Locale != "zh-CN" {
		t.Fatal(view)
	}
	p := view.Payload
	if p["projects"][0]["directory_grant_id"] != nil || p["agents"][0]["disabled"] != true || p["references"][0]["availability"] != "unavailable" {
		t.Fatal("live grant")
	}
	s := p["sessions"][0]
	if s["active"] != false || s["binding_mode"] != "unbound" || s["capabilities"].(record)["turn_start"] != false || s["capabilities"].(record)["history_read"] != true {
		t.Fatal(s)
	}
	e := p["executions"][0]
	if e["state"] != "stopped" || e["ended_at"] == nil || e["etag"] != "\"execution-e-v2\"" {
		t.Fatal(e)
	}
	ticket := p["tickets"][0]
	if ticket["state"] != "blocked" || ticket["assignment_epoch"] != float64(4) || ticket["session_id"] != nil || ticket["active_execution_id"] != nil || ticket["blockage"].(record)["action"] != "block_before_start" {
		t.Fatal(ticket)
	}
	if p["provider_requests"][0]["state"] != "expired" || p["provider_requests"][0]["can_approve"] != false {
		t.Fatal("live approval")
	}
	if p["deliveries"][0]["status"] != "unknown" || p["deliveries"][0]["retry_policy"] != "reconcile_first" || p["deliveries"][1]["status"] != "accepted" || p["provider_effects"][0]["status"] != "unknown" || p["provider_effects"][0]["response"].(record)["retry_policy"] != "reconcile_first" {
		t.Fatal("unsafe replay")
	}
	original, err := target.History(a)
	if err != nil || !bytes.Equal(original, raw) {
		t.Fatal("source evidence changed")
	}
}
