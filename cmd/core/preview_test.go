package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/adapters/memory"
	"github.com/zxy920319/WuMode-Hub/internal/coreclient"
)

func TestPreviewClient(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		token := uuid.NewString()
		configured := ""
		if enabled {
			configured = token
		}
		handler, err := previewHandler(&memory.Storage{}, configured)
		if err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(handler)
		defer server.Close()
		client, err := coreclient.NewClientWithResponses(server.URL)
		if err != nil {
			t.Fatal(err)
		}
		params := &coreclient.UpdateProjectParams{IfMatch: `"project-` + previewID + `-v1"`, IdempotencyKey: uuid.New()}
		resp, err := client.UpdateProjectWithResponse(t.Context(), uuid.MustParse(previewID), params, coreclient.UpdateProjectJSONRequestBody{Name: "New"}, func(_ context.Context, r *http.Request) error {
			r.Header.Set("Authorization", "Bearer "+token)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if !enabled {
			if resp.StatusCode() != 401 {
				t.Fatal(resp.StatusCode())
			}
		} else if resp.JSON200 == nil || resp.JSON200.Data.Name != "New" || resp.JSON200.Data.RowVersion != 2 {
			t.Fatal(string(resp.Body))
		}
	}
}
