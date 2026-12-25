package main

import (
	"net/http"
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
			if w.Code != 426 || w.Header().Get("WuMode-Version") != "1" || w.Header().Get("Witchup-Version") != "1" {
				t.Fatal("client version was not rejected")
			}
		}
	}
}

func TestRemoteVersionAcceptsCurrentLegacyAndMatchingDual(t *testing.T) {
	for name, set := range map[string]func(http.Header){
		"current": func(h http.Header) { h.Set("WuMode-Version", "1") },
		"legacy":  func(h http.Header) { h.Set("Witchup-Version", "1") },
		"dual": func(h http.Header) {
			h.Set("WuMode-Version", "1")
			h.Set("Witchup-Version", "1")
		},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://core.test/remote/v1/status", nil)
			req.Header.Set("Content-Type", "application/json")
			set(req.Header)
			w := httptest.NewRecorder()
			new(ownerServer).remote(w, req)
			if w.Code == http.StatusUpgradeRequired {
				t.Fatal("valid protocol header rejected")
			}
		})
	}
	for _, mismatch := range []bool{false, true} {
		req := httptest.NewRequest(http.MethodPost, "https://core.test/remote/v1/status", nil)
		req.Header.Set("WuMode-Version", "1")
		req.Header.Set("Witchup-Version", "1")
		if mismatch {
			req.Header.Set("Witchup-Version", "2")
		} else {
			req.Header.Add("WuMode-Version", "1")
		}
		w := httptest.NewRecorder()
		new(ownerServer).remote(w, req)
		if w.Code != http.StatusUpgradeRequired {
			t.Fatalf("ambiguous protocol header accepted (mismatch=%v)", mismatch)
		}
	}
}
