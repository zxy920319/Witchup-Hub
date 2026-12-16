package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	db "github.com/zxy920319/witchup/internal/adapters/postgres"
	"github.com/zxy920319/witchup/migrations"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestAssistant(t *testing.T) {
	if os.Getenv("WA_DISPOSABLE") != "1" {
		t.Skip("requires disposable postgres")
	}
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	pool, err := pgxpool.New(ctx, "postgres://postgres@wa-m2-pg/postgres?sslmode=disable")
	must(err)
	defer pool.Close()
	conn := stdlib.OpenDBFromPool(pool)
	defer conn.Close()
	provider, err := migrations.Provider(conn)
	must(err)
	_, err = provider.Up(ctx)
	must(err)
	ws, p, d := uuid.New(), uuid.New(), uuid.New()
	store := db.Owners{Pool: pool, Workspace: ws}
	pass := uuid.NewString()
	must(store.Bootstrap(ctx, pass))
	cookie, err := store.Login(ctx, pass)
	must(err)
	origin := "https://core.test"
	h, err := ownerHandler(store, origin, "")
	must(err)
	q := db.New(pool)
	_, err = q.CreateProject(ctx, db.CreateProjectParams{WorkspaceID: ws, ID: p, ProjectKey: "TEST", Name: "Assistant", DefaultTicketType: "general"})
	must(err)
	secret := strings.Repeat("a", 64)
	input := assistantInput{ProjectID: p, DeviceID: d, RequestID: uuid.New(), Fingerprint: fmt.Sprintf("%x", sha256.Sum256([]byte(secret)))}
	call := func(op string, want int) string {
		t.Helper()
		path := "/assistant/v1/" + op
		input.Action = ""
		if strings.HasPrefix(op, "owner:") {
			path = "/owner/assistant"
			input.Action = strings.TrimPrefix(op, "owner:")
		}
		body, _ := json.Marshal(input)
		r := httptest.NewRequest("POST", origin+path, strings.NewReader(string(body)))
		r.URL.Scheme = ""
		r.URL.Host = ""
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		if input.Action != "" {
			r.AddCookie(&http.Cookie{Name: ownerCookie, Value: cookie})
			r.Header.Set("X-CSRF-Token", csrf(cookie))
		} else {
			r.Header.Set("Authorization", "Bearer "+secret)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Fatalf("%s got %d want %d", op, rec.Code, want)
		}
		return rec.Body.String()
	}
	call("owner:pair", 200)
	input = assistantInput{ProjectID: p, DeviceID: d, InstanceID: uuid.New(), RequestID: uuid.New(), Provider: "local", Version: 1}
	call("reconcile", 200)
	input.RequestID = uuid.New()
	var lease struct {
		LeaseID    uuid.UUID
		Generation int64
	}
	must(json.Unmarshal([]byte(call("register", 200)), &lease))
	if lease.Generation != 1 || lease.LeaseID == uuid.Nil {
		t.Fatal("missing lease")
	}
	if strings.Contains(call("owner:list", 200), "\"available\":true") {
		t.Fatal("cold")
	}
	input.Generation = 1
	input.LeaseID = lease.LeaseID
	input.Ready = true
	input.Model = "fixture"
	input.Capabilities = []string{"ticket.review"}
	input.RequestID = uuid.New()
	call("renew", 200)
	if !strings.Contains(call("owner:list", 200), "\"available\":true") {
		t.Fatal("ready")
	}
	input.RequestID = uuid.New()
	input.ProjectID = uuid.New()
	call("renew", 403)
	input.ProjectID = p
	old := input.InstanceID
	input.InstanceID = uuid.New()
	call("renew", 409)
	input.InstanceID = old
	call("unregister", 204)
	input.RequestID = uuid.New()
	call("renew", 409)
	call("register", 200)
	_, err = pool.Exec(ctx, "UPDATE assistant_devices SET expires_at=now() WHERE device_id=$1", d)
	must(err)
	if strings.Contains(call("owner:list", 200), "\"available\":true") {
		t.Fatal("expired")
	}
	input.RequestID = uuid.New()
	call("owner:revoke", 200)
	call("reconcile", 403)
}
