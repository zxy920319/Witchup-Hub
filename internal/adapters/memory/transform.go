package memory

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/core/recovery"
)

type record = map[string]any
type rows map[string][]record

// Restored state and immutable export evidence have different semantics.
// No imported data is installed into a runtime registry.
type restoredState struct {
	Workspace string `json:"workspace_id"`
	Owner     string `json:"owner_id"`
	Locale    string `json:"locale"`
	Payload   rows   `json:"payload"`
}

var versionSuffix = regexp.MustCompile(`-v([0-9]+)"$`)

func next(value any) (int64, error) {
	n, ok := value.(json.Number)
	if !ok {
		return 0, recovery.ErrInvalid
	}
	v, err := n.Int64()
	if err != nil || v < 0 || v >= 1<<53-1 {
		return 0, recovery.ErrInvalid
	}
	return v + 1, nil
}

func bump(r record) error {
	if _, ok := r["row_version"]; ok {
		v, err := next(r["row_version"])
		if err != nil {
			return err
		}
		r["row_version"] = v
	}
	tag, ok := r["etag"].(string)
	if !ok {
		return nil
	}
	parts := versionSuffix.FindStringSubmatch(tag)
	if parts == nil {
		return nil
	}
	v, err := next(json.Number(parts[1]))
	if err != nil {
		return err
	}
	r["etag"] = versionSuffix.ReplaceAllString(tag, "-v"+strconv.FormatInt(v, 10)+"\"")
	return nil
}

func indexBySession(records []record) map[any]bool {
	ids := map[any]bool{}
	for _, r := range records {
		ids[r["session_id"]] = true
	}
	return ids
}

func uncertain(status any) bool {
	return status == "saved" || status == "sending" || status == "unknown"
}

func transform(data []byte, workspace, owner string, at time.Time) ([]byte, recovery.Report, error) {
	var zero recovery.Report
	var bundle struct{ Payload rows }
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if dec.Decode(&bundle) != nil || len(bundle.Payload["workspaces"]) == 0 {
		return nil, zero, recovery.ErrInvalid
	}
	p := bundle.Payload
	state := restoredState{Workspace: workspace, Owner: owner, Payload: p}
	report := recovery.Report{SchemaVersion: 2, ID: uuid.NewString()}
	for _, collection := range p {
		report.Restored += len(collection)
	}
	source := p["workspaces"][0]["id"]
	for _, name := range []string{"projects", "agents"} {
		for _, r := range p[name] {
			source = r["workspace_id"]
			r["workspace_id"] = workspace
			if err := bump(r); err != nil {
				return nil, zero, err
			}
			if name == "projects" {
				r["directory_grant_id"] = nil
				delete(r, "counts")
				delete(r, "work_summary")
			} else {
				r["disabled"], r["historical_only"] = true, true
			}
		}
	}
	for _, w := range p["workspaces"] {
		if w["id"] == source {
			state.Locale, _ = w["locale"].(string)
		}
	}
	if state.Locale == "" {
		return nil, zero, recovery.ErrInvalid
	}
	for _, r := range p["references"] {
		if r["local_source"] != nil {
			r["availability"] = "unavailable"
			r["checked_at"], r["source_byte_length"], r["source_modified_at"] = nil, nil, nil
		}
	}
	messages, events := indexBySession(p["messages"]), indexBySession(p["session_events"])
	for _, s := range p["sessions"] {
		if err := bump(s); err != nil {
			return nil, zero, err
		}
		s["binding_mode"], s["active"], s["directory_grant_id"] = "unbound", false, nil
		s["runtime"], s["expected_turn_id"], s["writer_state"], s["provider_auth"] = "unknown", nil, "none", "unknown"
		s["capabilities"] = record{"history_read": messages[s["id"]], "events_read": events[s["id"]], "turn_start": false, "turn_steer": false, "provider_reply": false, "resume": false, "open_original": false, "unavailable_reason": "IMPORTED_THREAD_READ_ONLY"}
		report.SessionsUnbound++
	}
	interrupted := map[any]bool{}
	for _, e := range p["executions"] {
		if e["state"] != "active" {
			continue
		}
		if err := bump(e); err != nil {
			return nil, zero, err
		}
		e["state"], e["ended_at"] = "stopped", at.UTC().Format(time.RFC3339Nano)
		interrupted[e["ticket_id"]] = true
		report.ExecutionsStopped++
	}
	for _, ticket := range p["tickets"] {
		ticket["active_execution_id"] = nil
		if ticket["state"] == "done" || ticket["state"] == "cancelled" {
			continue
		}
		if ticket["state"] == "backlog" {
			ticket["state"], ticket["board_column"] = "todo", "todo"
		}
		epoch, err := next(ticket["assignment_epoch"])
		if err != nil {
			return nil, zero, err
		}
		if err := bump(ticket); err != nil {
			return nil, zero, err
		}
		ticket["assignee"], ticket["session_id"], ticket["assignment_epoch"] = nil, nil, epoch
		if interrupted[ticket["id"]] || ticket["state"] == "in_progress" {
			ticket["state"], ticket["board_column"] = "blocked", "todo"
			ticket["attention"] = record{"kind": "missing_resource", "summary": "Imported execution stopped. Review context and assign again before continuing."}
			ticket["blockage"] = record{"action": "block_before_start", "reason": "Imported execution stopped", "unblock_condition": "Confirm local context and reassign before starting", "assignment_epoch": epoch}
		}
	}
	for _, request := range p["provider_requests"] {
		if request["state"] == "pending" {
			request["state"] = "expired"
		}
		request["can_approve"], request["approval_unavailable_reason"] = false, "IMPORTED_THREAD_READ_ONLY"
	}
	for _, name := range []string{"provider_effects", "deliveries"} {
		for _, r := range p[name] {
			if !uncertain(r["status"]) {
				continue
			}
			r["status"] = "unknown"
			if name == "deliveries" {
				r["retry_policy"] = "reconcile_first"
			}
			if response, ok := r["response"].(record); ok && uncertain(response["status"]) {
				response["status"], response["retry_policy"] = "unknown", "reconcile_first"
			}
		}
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return nil, zero, fmt.Errorf("restore state: %w", err)
	}
	return raw, report, nil
}
