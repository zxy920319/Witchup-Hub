package main

import (
	"encoding/json"
	"io"
	"strings"
)

// Semantic selection belongs to the Skill. This offline compiler checks evidence
// against the selected messages without sending the transcript to the Hub.
type discussion struct {
	Messages []struct{ ID, Role, Text string }
	Topics   []struct {
		Title string
		Base  int64
		Items []struct {
			Message, Quote, Kind, Text string
			Corrects                   int64
		}
	}
}
type topicDraft struct {
	Title    string                 `json:"title"`
	Base     int64                  `json:"base"`
	Sections map[string][]draftItem `json:"sections"`
}
type draftItem struct {
	Message     string `json:"message"`
	Quote       string `json:"quote"`
	Kind        string `json:"kind"`
	Text        string `json:"text"`
	Attribution string `json:"attribution"`
	Corrects    int64  `json:"corrects,omitempty"`
}

func ideaDraft(r io.Reader, w io.Writer) error {
	var d discussion
	limited := &io.LimitedReader{R: r, N: (2 << 20) + 1}
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	if dec.Decode(&d) != nil || dec.Decode(new(any)) != io.EOF || limited.N == 0 || len(d.Topics) == 0 {
		return invalid
	}
	messages := map[string]int{}
	for i, m := range d.Messages {
		if _, seen := messages[m.ID]; seen || strings.TrimSpace(m.ID) == "" || (m.Role != "user" && m.Role != "assistant") {
			return invalid
		}
		messages[m.ID] = i
	}
	sections := map[string]string{"motivation": "origin", "fact": "understanding", "preference": "understanding", "artifact": "understanding", "decision": "decisions", "alternative": "insights", "rejection": "insights", "hypothesis": "insights", "suggestion": "insights", "dissent": "insights", "question": "questions", "next": "resume"}
	var result []topicDraft
	for _, topic := range d.Topics {
		if strings.TrimSpace(topic.Title) == "" || topic.Base < 0 || len(topic.Items) == 0 {
			return invalid
		}
		out := topicDraft{topic.Title, topic.Base, map[string][]draftItem{}}
		for _, section := range sections {
			out.Sections[section] = []draftItem{}
		}
		for _, item := range topic.Items {
			idx, ok := messages[item.Message]
			if !ok || strings.TrimSpace(item.Quote) == "" || item.Corrects < 0 || item.Corrects > topic.Base {
				return invalid
			}
			m := d.Messages[idx]
			if !strings.Contains(m.Text, item.Quote) {
				return invalid
			}
			kind := item.Kind
			if kind == "decision" {
				if m.Role != "user" {
					kind = "suggestion"
				} else if strings.ContainsAny(m.Text, "？?") || strings.HasSuffix(strings.TrimSpace(m.Text), "吗") {
					kind = "question"
				}
			}
			section, ok := sections[kind]
			if !ok {
				return invalid
			}
			text := item.Text
			if text == "" || kind == "decision" {
				text = item.Quote
			}
			out.Sections[section] = append(out.Sections[section], draftItem{m.ID, item.Quote, kind, text, m.Role, item.Corrects})
		}
		result = append(result, out)
	}
	return json.NewEncoder(w).Encode(result)
}
