package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	db "github.com/zxy920319/WuMode-Hub/internal/adapters/postgres"
)

type personalRequest struct {
	Action                       string
	ID, RequestID                uuid.UUID
	Revision                     int64
	Category, Title, Body, Query string
	Disabled                     bool
	Offset                       int
}

func (in personalRequest) valid() bool {
	if strings.ContainsRune(in.Title+in.Body+in.Query, 0) {
		return false
	}
	switch in.Action {
	case "list", "history":
		return in.Offset >= 0 && in.Offset%25 == 0 && in.RequestID == uuid.Nil &&
			in.Revision == 0 && in.Category == "" && in.Title == "" && in.Body == "" &&
			(in.Action == "list" && in.ID == uuid.Nil && utf8.RuneCountInString(in.Query) <= 200 ||
				in.Action == "history" && in.ID != uuid.Nil && in.Query == "" && !in.Disabled)
	case "save":
		return in.ID != uuid.Nil && in.RequestID != uuid.Nil && in.Offset == 0 && in.Query == "" &&
			in.Revision >= 0 && in.Revision < 1<<53-1 &&
			(in.Category == "preference" || in.Category == "habit" || in.Category == "goal" || in.Category == "note") &&
			strings.TrimSpace(in.Title) != "" && utf8.RuneCountInString(in.Title) <= 200 &&
			strings.TrimSpace(in.Body) != "" && utf8.RuneCountInString(in.Body) <= 16384
	}
	return false
}

func (s *ownerServer) personalMemory(w http.ResponseWriter, r *http.Request) {
	var in personalRequest
	if !readLimited(w, r, &in, 128<<10) || !in.valid() {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if in.Action == "save" {
		m, err := s.store.SavePersonal(r.Context(), in.RequestID, db.PersonalMemory{
			ID: in.ID, Revision: in.Revision, Title: in.Title, Body: in.Body, Category: in.Category, Disabled: in.Disabled,
		})
		if errors.Is(err, db.ErrPersonalConflict) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(m)
		return
	}
	items, err := s.store.PersonalMemories(r.Context(), in.ID, strings.TrimSpace(in.Query), in.Disabled, in.Offset)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	_ = json.NewEncoder(w).Encode(struct {
		Items []db.PersonalMemory
		More  bool
	}{items[:min(25, len(items))], len(items) > 25})
}
