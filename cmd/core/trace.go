package main

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
	"net/http"
)

func (s *ownerServer) trace(w http.ResponseWriter, r *http.Request) {
	var in struct{ Project, Ticket uuid.UUID }
	if !readBody(w, r, &in) || in.Project == uuid.Nil {
		w.WriteHeader(400)
		return
	}
	q := db.New(s.store.Pool)
	var out any
	var err error
	if in.Ticket == uuid.Nil {
		out, err = q.TraceTickets(r.Context(), s.store.Workspace, in.Project)
	} else {
		out, err = q.Trace(r.Context(), s.store.Workspace, in.Project, in.Ticket)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		w.WriteHeader(404)
		return
	}
	if err != nil {
		w.WriteHeader(503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}
