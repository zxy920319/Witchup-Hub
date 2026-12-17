package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMaterialMatrix(t *testing.T) {
	for typ, text := range map[string]string{"code": "print(1)", "markdown": "\x60\x60\x60go\nx\n\x60\x60\x60", "table": "a,b\n1,2", "formula": "a^2", "mermaid": "flowchart LR\n A-->B", "svg": "<svg/>", "prototype": "<style></style><script></script>", "chart": "[1,2]", "image": "", "preview": ""} {
		m := material{Kind: typ, Description: "test", Text: text}
		switch typ {
		case "chart":
			m.Config = json.RawMessage(`{"type":"bar"}`)
		case "image":
			m.Original = []byte{1, 2}
		case "preview":
			m.Preview = []byte{3, 4}
			m.Missing = "no source"
		}
		parts, e := m.parts()
		if e != nil || len(parts) < 1 {
			t.Fatal(typ, e)
		}
		if dir := os.Getenv("WITCHUP_RENDER_FIXTURE"); dir != "" && (typ == "mermaid" || typ == "chart") {
			for _, part := range parts {
				if err := os.WriteFile(filepath.Join(dir, part.name), part.data, 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if text != "" && string(parts[0].data) != text || typ == "preview" && parts[0].role != "preview" || typ == "chart" && len(parts) != 2 {
			t.Fatal(typ)
		}
	}
	if _, e := (material{Kind: "preview", Original: []byte{1}, Description: "x"}).parts(); e == nil {
		t.Fatal("preview promoted")
	}
}
func TestExtractRetry(t *testing.T) {
	id := uuid.New()
	s := selection{Idea: id, Trace: uuid.New(), Content: 1, Topic: "chart", Message: "m1", Items: []material{{Topic: "other", Message: "m1", Text: "private"}, {Topic: "chart", Message: "m1", Kind: "chart", Description: "bars", Text: "[1]", Config: json.RawMessage(`{"type":"bar"}`)}}}
	raw, _ := json.Marshal(s)
	req := remote.Request{Object: uuid.New(), Key: uuid.New(), Task: raw}
	receipts := map[uuid.UUID]remote.Request{}
	fail := true
	invoke := func(action string, in remote.Request) (remote.Response, error) {
		if action == "manage" {
			return remote.Response{Context: json.RawMessage(`{"items":[{"idea_id":"` + id.String() + `","topic":"chart","first_message":"m1"}]}`)}, nil
		}
		if bytes.Contains(in.Task, []byte("private")) {
			t.Fatal("mixed topic")
		}
		if prior, ok := receipts[in.Key]; ok && !reflect.DeepEqual(prior, in) {
			t.Fatal("changed retry")
		}
		receipts[in.Key] = in
		if fail && len(receipts) == 2 {
			fail = false
			return remote.Response{}, errors.New("interrupted")
		}
		return remote.Response{}, nil
	}
	if _, e := extractMaterial(req, invoke); e == nil {
		t.Fatal("lost error")
	}
	for range 2 {
		if _, e := extractMaterial(req, invoke); e != nil {
			t.Fatal(e)
		}
	}
	if len(receipts) != 3 {
		t.Fatal("duplicate")
	}
}
