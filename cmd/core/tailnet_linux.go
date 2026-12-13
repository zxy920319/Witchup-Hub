package main

import (
	"context"
	"golang.org/x/sys/unix"
	"net"
	"syscall"
)

func listenTailnet(ctx context.Context, addr string) (net.Listener, error) {
	cfg := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
		var bindErr error
		if err := raw.Control(func(fd uintptr) {
			bindErr = unix.SetsockoptString(int(fd), unix.SOL_SOCKET, unix.SO_BINDTODEVICE, "tailscale0")
		}); err != nil {
			return err
		}
		return bindErr
	}}
	return cfg.Listen(ctx, "tcp", addr)
}
