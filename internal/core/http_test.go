package core_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zxy920319/WuMode-Hub/internal/adapters/memory"
	"github.com/zxy920319/WuMode-Hub/internal/core"
)

func TestHealthEndpoints(t *testing.T) {
	storage := &memory.Storage{}
	server := httptest.NewServer(core.Handler(storage))
	defer server.Close()

	check := func(path string, wantCode int, wantBody string) {
		t.Helper()
		response, err := server.Client().Get(server.URL + "/api/v1/health/" + path)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != wantCode || strings.TrimSpace(string(body)) != wantBody {
			t.Fatalf("%s: got %d %q, want %d %q", path, response.StatusCode, body, wantCode, wantBody)
		}
		if value := response.Header.Get("Cache-Control"); value != "no-store" {
			t.Fatalf("%s: Cache-Control = %q", path, value)
		}
	}

	check("live", http.StatusOK, `{"status":"ok"}`)
	check("ready", http.StatusOK, `{"status":"ready"}`)
	storage.Close()
	check("live", http.StatusOK, `{"status":"ok"}`)
	check("ready", http.StatusServiceUnavailable, `{"status":"not_ready"}`)
}

func TestAddress(t *testing.T) {
	for input, want := range map[string]string{
		"":            "127.0.0.1:8080",
		"127.0.0.1:0": "127.0.0.1:0",
		"[::1]:65535": "[::1]:65535",
	} {
		got, err := core.Address(input)
		if err != nil || got != want {
			t.Errorf("Address(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, input := range []string{"0.0.0.0:8080", "[::]:8080", "localhost:8080", "127.0.0.1:65536", "127.0.0.1:http"} {
		if _, err := core.Address(input); err == nil {
			t.Errorf("Address(%q) accepted invalid binding", input)
		}
	}
}
