package main

import (
	"net/http/httptest"
	"testing"
)

func TestRemoteVersion(t *testing.T) {
	for _, v := range []string{"", "0", "2"} {
		req := httptest.NewRequest("POST", "https://core.test/remote/v1/status", nil)
		req.Header.Set("Witchup-Version", v)
		w := httptest.NewRecorder()
		new(ownerServer).remote(w, req)
		if w.Code != 426 || w.Header().Get("Witchup-Version") != "1" {
			t.Fatal("client version was not rejected")
		}
	}
}
