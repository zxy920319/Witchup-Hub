package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"strings"
)

type material struct {
	Topic       string          `json:"topic"`
	Message     string          `json:"message"`
	Kind        string          `json:"type"`
	Description string          `json:"description"`
	Text        string          `json:"text"`
	Original    []byte          `json:"original"`
	Preview     []byte          `json:"preview"`
	Config      json.RawMessage `json:"config,omitempty"`
	Missing     string          `json:"missing"`
}
type selection struct {
	Topic   string     `json:"topic"`
	Message string     `json:"message"`
	Idea    uuid.UUID  `json:"idea_id"`
	Content int64      `json:"content_version"`
	Ticket  *uuid.UUID `json:"ticket_id,omitempty"`
	Trace   uuid.UUID  `json:"trace_id"`
	Items   []material `json:"items"`
}
type materialFile struct {
	role, name string
	data       []byte
}

func (m material) parts() ([]materialFile, error) {
	ext := map[string]string{"markdown": "md", "table": "csv", "formula": "tex", "code": "txt", "mermaid": "mmd", "svg": "svg", "chart": "json", "prototype": "html", "image": "bin", "preview": "bin"}[m.Kind]
	if ext == "" || strings.TrimSpace(m.Description) == "" || m.Text != "" && m.Original != nil {
		return nil, invalid
	}
	source := m.Original
	if m.Text != "" {
		source = []byte(m.Text)
	}
	if m.Kind == "image" && m.Text != "" || m.Kind == "preview" && len(source) > 0 || len(source) == 0 && strings.TrimSpace(m.Missing) == "" {
		return nil, invalid
	}
	var files []materialFile
	if len(source) > 0 {
		if m.Kind == "chart" && (!json.Valid(source) || len(m.Config) == 0 || string(m.Config) == "null") {
			return nil, invalid
		}
		files = append(files, materialFile{"source", "source." + ext, source})
	}
	if len(m.Config) > 0 && string(m.Config) != "null" {
		if m.Kind != "chart" {
			return nil, invalid
		}
		files = append(files, materialFile{"config", "config.json", m.Config})
	}
	if len(m.Preview) > 0 {
		files = append(files, materialFile{"preview", "preview.bin", m.Preview})
	}
	return files, nil
}

// Select locally. Only the chosen material and stable references cross the wire.
func extractMaterial(in remote.Request, call func(string, remote.Request) (remote.Response, error)) (remote.Response, error) {
	var empty remote.Response
	var s selection
	dec := json.NewDecoder(bytes.NewReader(in.Task))
	dec.DisallowUnknownFields()
	if dec.Decode(&s) != nil || in.Key == uuid.Nil || in.Object == uuid.Nil || s.Idea == uuid.Nil || s.Trace == uuid.Nil || s.Content < 1 || s.Message == "" || s.Topic == "" {
		return empty, invalid
	}
	var chosen *material
	for i, m := range s.Items {
		if m.Topic != s.Topic || m.Message != s.Message {
			continue
		}
		if chosen != nil {
			return empty, errors.New("select one artifact per request")
		}
		chosen = &s.Items[i]
	}
	if chosen == nil {
		return empty, invalid
	}
	parts, e := chosen.parts()
	if e != nil {
		return empty, e
	}
	trace, e := call("manage", remote.Request{Kind: "idea_sources", Object: s.Trace, Task: json.RawMessage(`{"from":"source"}`)})
	if e != nil {
		return empty, e
	}
	var links struct {
		Items []struct {
			Topic      string
			Idea       uuid.UUID  `json:"idea_id"`
			First      string     `json:"first_message"`
			Last       string     `json:"last_message"`
			Ticket     *uuid.UUID `json:"ticket_id"`
			Superseded bool
		}
	}
	if json.Unmarshal(trace.Context, &links) != nil || len(links.Items) != 1 {
		return empty, errors.New("source unavailable")
	}
	l := links.Items[0]
	if l.Idea != s.Idea || l.Topic != s.Topic || l.Superseded || s.Message != l.First && s.Message != l.Last || s.Ticket != nil && (l.Ticket == nil || *l.Ticket != *s.Ticket) {
		return empty, errors.New("source mismatch")
	}
	task := map[string]any{"idea_id": s.Idea, "content_version": s.Content, "trace_id": s.Trace, "ticket_id": s.Ticket, "description": chosen.Description, "type": chosen.Kind, "missing": chosen.Missing}
	for _, part := range parts {
		derive := func(label string) uuid.UUID { return uuid.NewSHA1(in.Key, []byte(part.role+"/"+label)) }
		id, v := derive("file"), derive("version")
		raw, _ := json.Marshal(map[string]any{"data": part.data, "name": part.name, "version_id": v})
		if _, e = call("files", remote.Request{Kind: "put", Object: id, Key: derive("put"), Task: raw}); e != nil {
			return empty, e
		}
		task[part.role] = map[string]uuid.UUID{"file_id": id, "version_id": v}
	}
	raw, _ := json.Marshal(task)
	return call("files", remote.Request{Kind: "artifact", Object: in.Object, Key: in.Key, Version: in.Version, Task: raw})
}
