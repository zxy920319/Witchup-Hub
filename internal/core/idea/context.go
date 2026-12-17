package idea

import (
	"errors"
	"strings"
	"time"
)

// A source is an explicitly shared excerpt. Restricted references are not embedded.
type Note struct {
	Section     string    `json:"section"`
	Kind        string    `json:"kind"`
	Text        string    `json:"text"`
	Attribution string    `json:"attribution"`
	Source      string    `json:"source,omitempty"`
	Unverified  bool      `json:"unverified,omitempty"`
	Corrects    int64     `json:"corrects,omitempty"`
	Occurred    time.Time `json:"occurred"`
	Version     int64     `json:"version"`
}

type Context []Note

func (c Context) Apply(n Note, version int64) (Context, error) {
	invalid := errors.New("invalid note")
	n.Version = version
	if n.Occurred.IsZero() {
		n.Occurred = time.Now().UTC()
	}
	if strings.TrimSpace(n.Text) == "" || strings.TrimSpace(n.Attribution) == "" {
		return c, invalid
	}
	switch n.Section {
	case "origin", "understanding", "insights", "questions", "resume", "decisions":
	default:
		return c, invalid
	}
	switch n.Kind {
	case "decision":
		if n.Section != "decisions" {
			return c, invalid
		}
		if n.Attribution != "user" || strings.TrimSpace(n.Source) == "" || n.Unverified {
			n.Kind = "candidate"
			n.Section = "insights"
		}
	case "withdraw":
		if n.Corrects == 0 {
			return c, invalid
		}
	case "fact", "hypothesis", "suggestion", "dissent", "thought", "feedback", "candidate":
		if n.Section == "decisions" {
			return c, invalid
		}
	default:
		return c, invalid
	}
	out := make(Context, 0, len(c)+1)
	found := n.Corrects == 0
	for _, old := range c {
		if old.Version == n.Corrects {
			if old.Kind == "decision" && n.Kind != "decision" && n.Kind != "withdraw" {
				return c, invalid
			}
			found = true
			continue
		}
		out = append(out, old)
	}
	if !found {
		return c, invalid
	}
	if n.Kind != "withdraw" {
		out = append(out, n)
	}
	return out, nil
}

func (c Context) Brief() map[string]any {
	result := map[string]any{"truncated": false, "full": "idea_get"}
	for _, section := range []string{"origin", "understanding", "decisions", "insights", "questions", "resume"} {
		lines := []string{}
		for i := len(c) - 1; i >= 0; i-- {
			n := c[i]
			if n.Section != section {
				continue
			}
			if len(lines) == 5 {
				result["truncated"] = true
				break
			}
			text := []rune(n.Text)
			if len(text) > 240 {
				text = text[:240]
				result["truncated"] = true
			}
			lines = append(lines, n.Kind+" · "+string(text))
		}
		if len(lines) == 0 {
			lines = append(lines, "未知")
		}
		result[section] = lines
	}
	return result
}
