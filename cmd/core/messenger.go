package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const messengerPath = "/app/messenger/"

func messengerRoute(r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, messengerPath) || r.URL.RawQuery != "" {
		return false
	}
	switch r.Method + " " + strings.TrimPrefix(r.URL.Path, messengerPath) {
	case "GET active", "GET history", "GET preferences", "GET desktop", "POST preferences", "POST state":
		return true
	}
	return false
}

// Only called after owner authorization and, for mutations, the session CSRF check.
func serveMessenger(w http.ResponseWriter, r *http.Request) {
	if !messengerRoute(r) {
		w.WriteHeader(404)
		return
	}
	var b []byte
	var err error
	if r.Method == "POST" {
		if !single(r, "Content-Type", "application/json") {
			w.WriteHeader(415)
			return
		}
		b, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 32768))
		if err != nil || !json.Valid(b) {
			w.WriteHeader(400)
			return
		}
	}
	key, err := os.ReadFile("/run/messenger/owner")
	if err != nil || len(key) < 32 {
		w.WriteHeader(503)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), r.Method, "http://127.0.0.1:8787/v1/"+strings.TrimPrefix(r.URL.Path, messengerPath), bytes.NewReader(b))
	if err != nil {
		w.WriteHeader(503)
		return
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(key)))
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		switch res.StatusCode {
		case 400, 409, 429:
			w.WriteHeader(res.StatusCode)
		default:
			w.WriteHeader(503)
		}
		return
	}
	const limit = 16 << 20
	payload, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(payload) > limit || !json.Valid(payload) {
		w.WriteHeader(502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(payload)
}
