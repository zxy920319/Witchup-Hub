package postgres

import (
	"encoding/json"
	"reflect"
	"strings"
)

// Resolve only against the authorized lineage of this snapshot. A move must
// never silently substitute another ancestor or persist its goal on the child.
func goalContext(raw string) (string, error) {
	if !strings.Contains(raw, `"goal_source"`) {
		return raw, nil
	}
	var c struct {
		Ticket struct {
			Definition struct {
				Source string `json:"goal_source"`
				Key    string `json:"goal_source_key"`
			}
		}
		Ancestors []struct {
			ID         string `json:"ticket_id"`
			Version    int64  `json:"task_version"`
			Definition struct{ Goal string }
		}
	}
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return "", err
	}
	d := c.Ticket.Definition
	if d.Source == "" {
		return raw, nil
	}
	ref := map[string]any{"ticket_id": d.Source, "ticket_key": d.Key, "applicable": false}
	for _, a := range c.Ancestors {
		if a.ID == d.Source {
			ref["task_version"] = a.Version
			ref["applicable"] = a.Definition.Goal != ""
			break
		}
	}
	data, err := json.Marshal(ref)
	return strings.TrimSuffix(raw, "}") + `,"goal_reference":` + string(data) + "}", err
}

// Ignore only changes to an unreferenced ancestor goal. Keep every other
// constraint, move, version-only change and the referenced source significant.
func withoutUnrelatedGoals(old, current string) string {
	if !strings.Contains(old+current, `"goal"`) {
		return current
	}
	type object map[string]json.RawMessage
	var a, b object
	var left, right []json.RawMessage
	if json.Unmarshal([]byte(old), &a) != nil || json.Unmarshal([]byte(current), &b) != nil ||
		json.Unmarshal(a["ancestors"], &left) != nil || json.Unmarshal(b["ancestors"], &right) != nil || len(left) != len(right) {
		return current
	}
	var ref struct {
		ID string `json:"ticket_id"`
	}
	if b["goal_reference"] != nil && json.Unmarshal(b["goal_reference"], &ref) != nil {
		return current
	}
	changed := false
	for i := range right {
		var l, r object
		if json.Unmarshal(left[i], &l) != nil || json.Unmarshal(right[i], &r) != nil {
			return current
		}
		var id string
		if json.Unmarshal(r["ticket_id"], &id) != nil || id == ref.ID || string(l["ticket_id"]) != string(r["ticket_id"]) {
			continue
		}
		var x, y object
		if json.Unmarshal(l["definition"], &x) != nil || json.Unmarshal(r["definition"], &y) != nil || string(x["goal"]) == string(y["goal"]) {
			continue
		}
		delete(x, "goal")
		delete(y, "goal")
		if reflect.DeepEqual(x, y) {
			right[i] = left[i]
			changed = true
		}
	}
	if !changed {
		return current
	}
	b["ancestors"], _ = json.Marshal(right)
	result, _ := json.Marshal(b)
	return string(result)
}
