package core_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zxy920319/WuMode-Hub/internal/adapters/memory"
	"github.com/zxy920319/WuMode-Hub/internal/core"
	"github.com/zxy920319/WuMode-Hub/internal/coreclient"
)

func TestGeneratedClientCompatibility(t *testing.T) {
	storage := &memory.Storage{}
	server := httptest.NewServer(core.Handler(storage))
	defer server.Close()

	client, err := coreclient.NewClientWithResponses(server.URL, coreclient.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	liveness, err := client.GetLivenessWithResponse(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if liveness.StatusCode() != http.StatusOK || liveness.JSON200 == nil || liveness.JSON200.Status != coreclient.Ok {
		t.Fatalf("unexpected liveness: %d %s", liveness.StatusCode(), liveness.Body)
	}
	ready, err := client.GetReadinessWithResponse(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if ready.StatusCode() != http.StatusOK || ready.JSON200 == nil || ready.JSON200.Status != coreclient.ReadinessStatusReady {
		t.Fatalf("unexpected readiness: %d %s", ready.StatusCode(), ready.Body)
	}
	storage.Close()
	failed, err := client.GetReadinessWithResponse(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if failed.StatusCode() != http.StatusServiceUnavailable || failed.JSON503 == nil || failed.JSON503.Status != coreclient.ReadinessStatusNotReady {
		t.Fatalf("unexpected readiness failure: %d %s", failed.StatusCode(), failed.Body)
	}
}

func TestUnsupportedAPIVersion(t *testing.T) {
	server := httptest.NewServer(core.Handler(&memory.Storage{}))
	defer server.Close()

	for _, path := range []string{"/api/v2/health/live", "/api/v99/projects"} {
		response, err := server.Client().Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		var payload coreclient.ErrorEnvelope
		err = json.NewDecoder(response.Body).Decode(&payload)
		response.Body.Close()
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if response.StatusCode != http.StatusNotFound || payload.Error.Code != "UNSUPPORTED_API_VERSION" || payload.Error.Retryable || payload.Meta.RequestId == "" {
			t.Fatalf("%s: unexpected version error %d %+v", path, response.StatusCode, payload)
		}
	}
}
