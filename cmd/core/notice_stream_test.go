package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNoticeStream(t *testing.T) {
	var revoked atomic.Bool
	origin := "https://hub.example"
	changes := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		streamNotices(w, r, origin, func(ctx context.Context, cursor string) (string, error) {
			if revoked.Load() {
				return "", io.EOF
			}
			if cursor == "" {
				return strings.Repeat("a", 64), nil
			}
			select {
			case <-changes:
				if revoked.Load() {
					return "", io.EOF
				}
				if cursor == strings.Repeat("b", 64) {
					for !revoked.Load() && ctx.Err() == nil {
						time.Sleep(time.Millisecond)
					}
					return "", io.EOF
				}
				return strings.Repeat("b", 64), nil
			case <-ctx.Done():
				return "", ctx.Err()
			}
		})
	}))
	defer srv.Close()
	address := "ws" + strings.TrimPrefix(srv.URL, "http")
	if c, _, e := websocket.DefaultDialer.Dial(address, http.Header{"Origin": {"https://elsewhere.example"}}); e == nil {
		c.Close()
		t.Fatal("cross origin")
	}
	connect := func() *websocket.Conn {
		c, _, err := websocket.DefaultDialer.Dial(address, http.Header{"Origin": {origin}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	read := func(c *websocket.Conn) {
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, b, err := c.ReadMessage()
		if err != nil || string(b) != "refresh" {
			t.Fatal("expected invalidation", err)
		}
	}
	a, b := connect(), connect()
	read(a)
	read(b)
	close(changes)
	read(a)
	read(b)
	a.Close()
	a = connect()
	read(a)
	read(a)
	revoked.Store(true)
	for _, c := range []*websocket.Conn{a, b} {
		if _, _, e := c.ReadMessage(); e == nil {
			t.Fatal("after revocation")
		}
	}
}
