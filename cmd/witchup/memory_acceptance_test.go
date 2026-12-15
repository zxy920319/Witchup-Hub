package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMemoryFixtureCLI(t *testing.T) {
	if os.Getenv("MI_CHILD") != "1" {
		t.Skip("run via TestOwnerSessions")
	}
	var fixture struct {
		profile
		Hub, Stage, Commit string
	}
	if json.NewDecoder(os.Stdin).Decode(&fixture) != nil {
		t.Fatal("fixture")
	}
	p := fixture.profile
	hub := p
	hub.Native = uuid.NewString()
	hub.Token = fixture.Hub
	device := uuid.MustParse(p.Native)
	call := func(action, body string) (map[string]any, error) {
		var out bytes.Buffer
		err := hub.memory(p, device, action, strings.NewReader(body), &out)
		if err != nil {
			return nil, err
		}
		var data map[string]any
		err = json.Unmarshal(out.Bytes(), &data)
		return data, err
	}
	if fixture.Stage == "denied" {
		if _, err := call("spaces", ""); err != memoryDenied {
			t.Fatal("expected denial")
		}
		fmt.Println("MI18 denial confirmed")
		return
	}
	if fixture.Stage == "unavailable" {
		if _, err := call("spaces", ""); err == nil || !strings.Contains(err.Error(), "503") {
			t.Fatal("expected unavailable")
		}
		fmt.Println("MI18 unavailable confirmed")
		return
	}
	for _, action := range []string{"status", "spaces"} {
		if _, err := call(action, ""); err != nil {
			t.Fatal(err)
		}
	}
	for _, action := range []string{"search", "context"} {
		body := `{"query":"Witchup"}`
		key := "hits"
		if action == "context" {
			body = `{"task":"Witchup","token_budget":8000}`
			key = "evidence"
		}
		var samples []time.Duration
		for i := 0; i < 20; i++ {
			start := time.Now()
			result, err := call(action, body)
			samples = append(samples, time.Since(start))
			if err != nil || result["commit"] != fixture.Commit || len(result[key].([]any)) == 0 {
				t.Fatal(action, err)
			}
			if action == "context" && result["instructions"].([]any)[0].(map[string]any)["text"] != "必须 <通过> & verify" {
				t.Fatal("publication")
			}
			if i == 0 {
				first := result[key].([]any)[0].(map[string]any)
				for _, kind := range []string{"chunk", "document"} {
					id := kind + "_id"
					input, _ := json.Marshal(map[string]any{id: first[id], "snapshot": result["snapshot"]})
					expanded, err := call(kind, string(input))
					if err != nil || expanded["commit"] != fixture.Commit || expanded["path"] != first["path"] {
						t.Fatal(kind, err)
					}
				}
			}
		}
		sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
		fmt.Printf("MI18 %s n=20 p95=%s\n", action, samples[18])
	}
}
