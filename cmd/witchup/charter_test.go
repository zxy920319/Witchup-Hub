package main

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net/url"
	"strings"
	"testing"
)

func TestCharterRead(t *testing.T) {
	for _, tc := range []string{"ok", "updated", "denied", "offline", "lag", "conflict", "scope", "space", "id", "empty", "snapshot", "commit", "bad input"} {
		t.Run(tc, func(t *testing.T) {
			sha := strings.Repeat("a", 40)
			if tc == "updated" {
				sha = strings.Repeat("b", 40)
			}
			input := `{"commit":"` + sha + `"}`
			if tc == "bad input" {
				input = "{}"
			}
			for range 2 {
				p := profile{Project: uuid.New()}
				var out bytes.Buffer
				calls := 0
				err := p.readCharter(strings.NewReader(input), &out, func(path string, body []byte) ([]byte, error) {
					calls++
					if calls == 1 {
						if path != "search" || !bytes.Contains(body, []byte(p.Project.String())) {
							t.Fatal(path)
						}
						if tc == "offline" {
							return nil, io.EOF
						}
						index := sha
						if tc == "lag" {
							index = strings.Repeat("c", 40)
						}
						return json.Marshal(map[string]string{"snapshot": "s", "commit": index})
					}
					u, e := url.Parse(path)
					if e != nil || u.Path != "documents/"+charterID || u.Query().Get("project_id") != p.Project.String() || u.Query().Get("snapshot") != "s" || body != nil {
						t.Fatal(path)
					}
					if tc == "denied" {
						return nil, memoryDenied
					}
					if tc == "conflict" {
						return nil, invalid
					}
					origin := map[string]string{"scope": "space", "space_id": "witchup"}
					doc := map[string]any{"origin": origin, "document_id": charterID, "snapshot": "s", "commit": sha, "markdown": "text " + sha}
					switch tc {
					case "scope":
						origin["scope"] = "project"
					case "space":
						origin["space_id"] = "other"
					case "id":
						doc["document_id"] = "other"
					case "empty":
						doc["markdown"] = " "
					case "snapshot", "commit":
						doc[tc] = "changed"
					}
					return json.Marshal(doc)
				})
				if tc == "ok" || tc == "updated" {
					if err != nil || !strings.Contains(out.String(), "text "+sha) {
						t.Fatal(err)
					}
				} else if err == nil || out.Len() != 0 {
					t.Fatal("unexpected output")
				}
				if tc == "lag" && calls != 1 || tc == "bad input" && calls != 0 {
					t.Fatal(calls)
				}
			}
		})
	}
}
