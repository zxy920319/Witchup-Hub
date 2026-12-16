package main

import (
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

func TestManagementLimits(t *testing.T) {
	draft := strings.Repeat("中文", 2048)
	large := strings.Repeat("文", 400000)
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in remote.Request
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Summary != draft {
			t.Error("draft changed")
		}
		w.Header().Set("Witchup-Version", remote.Version)
		json.NewEncoder(w).Encode(map[string]any{"device_id": uuid.New(), "session_id": uuid.New(), "context": large})
	}))
	defer s.Close()
	p := profile{Origin: s.URL, Project: uuid.New(), Native: "native", Token: "fixture", Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw})}
	out, err := p.call("manage", remote.Request{Summary: draft})
	if err != nil || len(out.Context) != len(large)+2 {
		t.Fatalf("long round trip: %v", err)
	}
	for _, action := range []string{"manage", "report"} {
		_, err := p.call(action, remote.Request{Summary: strings.Repeat("a", int(remote.RequestLimit(action)))})
		if err == nil || !strings.Contains(err.Error(), "exceeds") {
			t.Fatalf("%s limit: %v", action, err)
		}
	}
}

func TestProjectSelectorMismatch(t *testing.T) {
	if run([]string{"--project", uuid.NewString(), "config", "https://example.com", uuid.NewString()}, t.TempDir(), "native", nil, nil) != invalid {
		t.Fatal("allowed configuration of a different project")
	}
}

func TestRemoteContract(t *testing.T) {
	for _, s := range []string{"http://test", "https://user@test", "https://test/", "https://test?token=x", "https://test#fragment", "https://test/path"} {
		if validOrigin(s) {
			t.Fatal("unsafe origin", s)
		}
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Witchup-Version") != "1" || r.Header.Get("Origin") != "https://"+r.Host || r.Header.Get("Authorization") != "Bearer fixture" {
			t.Error("wrong wire contract")
		}
		switch r.URL.Path {
		case "/remote/v1/status":
			w.Header().Set("Witchup-Version", "2")
		case "/remote/v1/context":
			w.Header().Set("Witchup-Version", "1")
			http.Redirect(w, r, "/redirected", 307)
		default:
			t.Error("followed redirect")
		}
	}))
	defer server.Close()
	p := profile{Origin: server.URL, Project: uuid.New(), Native: "native", Token: "fixture", Roots: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})}
	for action, want := range map[string]string{"status": "incompatible Core version", "context": "Core returned HTTP 307"} {
		if _, err := p.call(action, remote.Request{}); err == nil || err.Error() != want {
			t.Fatalf("%s: %v", action, err)
		}
	}
}

func TestCompleteBytes(t *testing.T) {
	p := profile{Project: uuid.New(), Native: "native"}
	req := remote.Request{Evidence: map[string]string{"AC-1": "中文"}, Merges: []remote.Merge{{PR: 1}, {PR: 2}}}
	limit := int(remote.RequestLimit("complete"))
	base, err := p.encodeRequest("complete", req)
	if err != nil || limit != 256<<10 {
		t.Fatal("wrong budget", err)
	}
	for _, delta := range []int{-1, 0, 1} {
		req.Evidence["AC-1"] = "中文" + strings.Repeat("a", limit-len(base)+delta)
		raw, err := p.encodeRequest("complete", req)
		if delta > 0 {
			if err == nil || !strings.Contains(err.Error(), "excess bytes: 1)") {
				t.Fatal("overrun", err)
			}
		} else if err != nil || len(raw) != limit+delta {
			t.Fatal("boundary", delta, err)
		}
	}
}

func TestDeliveryApprovalRequest(t *testing.T) {
	in := remote.Request{Version: 3, Key: uuid.New(), Task: json.RawMessage(`{"Release":"r","Product":"Vault","Version":"v1","Scope":"build","Environment":"local","Tickets":["A"],"Evidence":"authorized"}`)}
	if approvalRequest(&in) != nil || in.Kind != "delivery" || !strings.Contains(string(in.Task), "agent_approve") {
		t.Fatal("approval encoding")
	}
	if approvalRequest(&in) == nil {
		t.Fatal("accepted injected action")
	}
}
