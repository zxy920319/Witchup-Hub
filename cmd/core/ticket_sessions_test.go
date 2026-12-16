package main

import (
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestLaunchGrant(t *testing.T) {
	var l launchStore
	p, s, d := uuid.New(), uuid.New(), uuid.New()
	g := launchGrant{p, s, d, time.Now().Add(time.Minute)}
	k := l.issue(g)
	if !l.take(k, p, s, d) || l.take(k, p, s, d) {
		t.Fatal("one use")
	}
	if l.take(l.issue(g), p, s, uuid.New()) || l.take(l.issue(g), p, uuid.New(), d) || l.take(l.issue(g), uuid.New(), s, d) {
		t.Fatal("binding")
	}
	g.Until = time.Now()
	if l.take(l.issue(g), p, s, d) {
		t.Fatal("expired")
	}
}
