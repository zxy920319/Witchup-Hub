//go:build !linux

package main

import (
	"context"
	"errors"
	"net"
)

func listenTailnet(context.Context, string) (net.Listener, error) {
	return nil, errors.New("Tailscale owner mode requires Linux")
}
