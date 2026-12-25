package main

import (
	"net/http/httptest"
	"testing"
)

func TestRemoteVersion(t *testing.T) {
	for _, header := range []string{"WuMode-Version", "Witchup-Version"} {
		for _, v := range []string{"", "0", "2"} {
			req := httptest.NewRequest("POST", "https://core.test/remote/v1/status", nil)
			req.Header.Set(header, v)
			w := httptest.NewRecorder()
			new(ownerServer).remote(w, req)
			if w.Code != 426 || w.Header().Get("WuMode-Version") != "1" {
				t.Fatal("client version was not rejected")
			}
		}
	}
}
