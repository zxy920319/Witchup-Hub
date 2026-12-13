package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zxy920319/witchup/internal/adapters/memory"
	"github.com/zxy920319/witchup/internal/core"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr, err := core.Address(os.Getenv("WITCHUP_CORE_ADDR"))
	if err == nil {
		err = run(ctx, addr)
	}
	if err != nil {
		slog.Error("Core stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	storage := &memory.Storage{}
	defer storage.Close()
	handler, err := previewHandler(storage, os.Getenv("WITCHUP_CORE_FIXTURE_TOKEN"))
	if err != nil {
		return err
	}
	handler, cleanup, err := calendarPreview(ctx, handler)
	if err != nil {
		return err
	}
	defer cleanup()
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	slog.Info("Core listening", "address", listener.Addr().String(), "calendar_preview", os.Getenv("WITCHUP_CALENDAR_DATABASE") != "")
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return err
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
