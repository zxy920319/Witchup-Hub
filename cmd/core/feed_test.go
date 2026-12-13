package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/internal/core/calendar"
)

func testFeed(t *testing.T, ctx context.Context, v calendarView) {
	server, err := ownerHandler(db.Owners{Workspace: v.workspace, Pool: v.pool}, "https://core.test", "")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 40)
	entry := db.CalendarWrite{WorkspaceID: v.workspace, OwnerID: v.owner, ID: uuid.New(), Entry: calendar.Entry{Title: "private", Start: day, Zone: "Europe/Dublin", Kind: calendar.PersonalTask, AllDay: true}}
	q := db.New(v.pool)
	if _, err = q.AddEntry(ctx, entry); err != nil {
		t.Fatal(err)
	}
	personal := entry.ID
	entry.ID = uuid.New()
	entry.ProjectID = pgtype.UUID{Bytes: v.project, Valid: true}
	entry.Entry = calendar.Entry{Title: "daily", Start: day.Add(10 * time.Hour), Zone: "Europe/Dublin", Kind: calendar.RecurringTask, Recurrence: "FREQ=DAILY;COUNT=2"}
	if _, err = q.AddEntry(ctx, entry); err != nil {
		t.Fatal(err)
	}
	manage := func(body string, code int) string {
		req := httptest.NewRequest("POST", "/owner/feeds", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.manageFeed(w, req, v.owner)
		if w.Code != code {
			t.Fatal(w.Code)
		}
		return w.Body.String()
	}
	read := func(token, path string, code int) string {
		req := httptest.NewRequest("GET", "https://core.test/feeds/"+path, nil)
		req.URL.Scheme, req.URL.Host = "", ""
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		server.ServeHTTP(w, req)
		if w.Code != code {
			t.Fatal(path, w.Code)
		}
		return w.Body.String()
	}
	var grant struct{ ID, Token string }
	if err = json.Unmarshal([]byte(manage(`{"Project":"`+v.project.String()+`"}`, 200)), &grant); err != nil {
		t.Fatal(err)
	}
	read("invalid", "calendar.ics", 401)
	for _, code := range []int{401, 200, 403} {
		req := httptest.NewRequest("GET", "https://core.test/feeds/calendar.ics", nil)
		req.URL.Scheme, req.URL.Host = "", ""
		if code != 401 {
			req.SetBasicAuth("witchup", grant.Token)
		}
		if code == 403 {
			req.Method = "POST"
		}
		w := httptest.NewRecorder()
		server.ServeHTTP(w, req)
		if w.Code != code || code == 401 && !strings.Contains(w.Header().Get("WWW-Authenticate"), "Basic") {
			t.Fatal(w.Code)
		}
	}
	before := read(grant.Token, "calendar.ics", 200)
	if strings.Contains(before, "private") || strings.Count(before, "BEGIN:VEVENT") != 2 {
		t.Fatal("scope")
	}
	scope := db.SeriesScope{WorkspaceID: v.workspace, OwnerID: v.owner, SeriesID: entry.ID}
	slots, err := scope.Agenda(ctx, v.pool, day, 3)
	if err != nil || len(slots) != 2 {
		t.Fatal(err)
	}
	_, err = scope.Reschedule(ctx, v.pool, db.ScheduleChange{OccurrenceID: slots[0].ID, OccurrenceVersion: 1, SeriesVersion: 1, Local: day.Add(13 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	after := read(grant.Token, "calendar.ics", 200)
	uid := "UID:" + entry.ID.String() + "-" + day.Format(time.DateOnly) + "@witchup"
	if !strings.Contains(before, uid) || !strings.Contains(after, uid) || !strings.Contains(after, "SEQUENCE:3") || before == after {
		t.Fatal("reschedule")
	}
	if body := read(grant.Token, "agenda", 200); strings.Contains(body, "private") || !strings.Contains(body, "daily") {
		t.Fatal("agenda")
	}
	manage(`{"Revoke":"`+grant.ID+`"}`, 204)
	read(grant.Token, "agenda", 401)
	if err = json.Unmarshal([]byte(manage(`{"Item":"`+personal.String()+`"}`, 200)), &grant); err != nil {
		t.Fatal(err)
	}
	text := read(grant.Token, "calendar.ics", 200)
	if !strings.Contains(text, "DTSTART;VALUE=DATE:") || strings.Contains(text, "daily") {
		t.Fatal("personal scope")
	}
}
