package main

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/zxy920319/WuMode-Hub/internal/compat"
)

type installedCalendar struct {
	root    string
	project uuid.UUID
}

var shellFiles = map[string]string{
	"/app/runtime.js": "assets/runtime.js", "/app/g6.js": "assets/g6.js",
	"/app/": "index.html", "/app/classic/": "index.html", "/app/calendar.js": "assets/calendar.js",
	"/app/calendar.css": "calendar.css", "/app/manifest.webmanifest": "manifest.webmanifest",
	"/app/192.png": "192.png", "/app/512.png": "512.png", "/app/sw.js": "sw.js",
}

func (s *ownerServer) shell(w http.ResponseWriter, r *http.Request) bool {
	file, ok := shellFiles[r.URL.Path]
	if !ok || s.app == nil || r.Method != "GET" {
		return false
	}
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; frame-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'; object-src 'none'")
	if file == "manifest.webmanifest" {
		w.Header().Set("Content-Type", "application/manifest+json")
	}
	http.ServeFile(w, r, filepath.Join(s.app.root, file))
	return true
}
func (s *ownerServer) appData(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	v := calendarView{messengerRunning: s.messengerRunning.Load(), pool: s.store.Pool, workspace: s.store.Workspace, owner: owner, project: s.app.project}
	if r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/app/data/agenda/") {
		v.ownerDay(w, r, strings.TrimPrefix(r.URL.Path, "/app/data/agenda/"))
		return
	}
	if key := compat.Header(r, compat.ProjectHeader, compat.LegacyProjectHeader); key != "" {
		id, err := uuid.Parse(key)
		if err != nil {
			w.WriteHeader(400)
			return
		}
		var visible bool
		if err = s.store.Pool.QueryRow(r.Context(), "SELECT EXISTS(SELECT FROM projects WHERE workspace_id=$1 AND id=$2 AND NOT archived)", s.store.Workspace, id).Scan(&visible); err != nil {
			w.WriteHeader(503)
			return
		}
		if !visible {
			w.WriteHeader(409)
			return
		}
		v.project = id
	}
	v.authorized(w, r, strings.TrimPrefix(r.URL.Path, "/app/data/"))
}
