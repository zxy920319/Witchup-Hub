package main

import (
	"net/http/httptest"
	"testing"
)

func TestMessengerScope(t *testing.T) {
	for _, x := range []struct {
		method, path string
		allowed      bool
	}{
		{"GET", "push", true}, {"POST", "push", true}, {"POST", "stream", false}, {"GET", "active", true}, {"POST", "state", true}, {"GET", "preferences", true}, {"POST", "preferences", true}, {"GET", "metrics", false}, {"POST", "notices", false}, {"GET", "../metrics", false}, {"GET", "active?x", false}, {"GET", "state", false}, {"POST", "reconcile", false}} {
		if messengerRoute(httptest.NewRequest(x.method, messengerPath+x.path, nil)) != x.allowed {
			t.Fatal(x)
		}
	}
}
