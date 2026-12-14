package main

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"net/http/httptest"
	"testing"
)

func testRecords(t *testing.T, h *ownerServer, actor, p, ticket uuid.UUID) {
	post := func(c panelCommand, status int) {
		t.Helper()
		raw, _ := json.Marshal(c)
		r := httptest.NewRequest("POST", boardPath+"/workspace", bytes.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.workspacePanel(w, r, actor)
		if w.Code != status {
			t.Fatalf("%s %d", c.Kind, w.Code)
		}
	}
	c := panelCommand{Action: "record", ID: uuid.New(), Project: p, Kind: "reference", Title: "Original", Note: "source1", Body: "text"}
	post(c, 204)
	post(c, 409)
	c.Version++
	c.Note = "source2"
	post(c, 204)
	c.Version = 0
	c.ID = uuid.New()
	c.Kind = "attachment"
	c.Body = "!"
	post(c, 400)
	c.Body = "dGVzdA=="
	post(c, 204)
	c.ID = uuid.New()
	c.Kind = "tool"
	c.Body = "ready"
	post(c, 204)
	c.Action = "retro"
	c.ID = uuid.New()
	post(c, 204)
	c.Note = c.ID.String() + "@1"
	c.Action = "record"
	c.ID = uuid.New()
	c.Kind = "candidate"
	post(c, 204)
	c.Version = 1
	c.Kind = "action"
	post(c, 400)
	c.Kind = "approved"
	post(c, 204)
	c.Kind = "action"
	c.Version = 2
	c.Note = uuid.NewString()
	post(c, 409)
	c.Note = ticket.String()
	post(c, 204)
	w := httptest.NewRecorder()
	h.workspacePanel(w, httptest.NewRequest("GET", boardPath+"/workspace/records/"+p.String(), nil), actor)
	for _, k := range []string{"source1", "source2", "dGVzdA==", "ready", "approved", "@1", ticket.String()} {
		if !bytes.Contains(w.Body.Bytes(), []byte(k)) {
			t.Fatal(k, w.Code)
		}
	}
}
