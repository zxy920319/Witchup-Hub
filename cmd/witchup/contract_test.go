package main

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/remote"
)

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
