package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/zxy920319/witchup/internal/adapters/memory"
	"github.com/zxy920319/witchup/internal/adapters/secretfiles"
	"github.com/zxy920319/witchup/internal/core"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "reconcile-parent-acceptances":
			if err := reconcileParents(ctx); err != nil {
				slog.Error("parent acceptance reconciliation rejected")
				os.Exit(1)
			}
			return
		case "memory-status", "memory-sync", "memory-rebuild":
			if err := memoryAdmin(ctx, os.Args[1]); err != nil {
				slog.Error("Memory operation failed; check memory-status")
				os.Exit(1)
			}
			return
		case "migrate":
			if migrateOwner(ctx) != nil {
				slog.Error("owner migration failed")
				os.Exit(1)
			}
			return
		case "healthcheck":
			if ready(ctx) != nil {
				os.Exit(1)
			}
			return
		}
	}
	if len(os.Args) > 1 {
		if len(os.Args) != 2 || os.Args[1] != "bootstrap-owner" {
			slog.Error("unknown command")
			os.Exit(1)
		}

		if err := bootstrapOwner(ctx); err != nil {
			slog.Error("Owner bootstrap failed", "error", err)
			os.Exit(1)
		}
		return
	}
	addr, err := core.Address(os.Getenv("WITCHUP_CORE_ADDR"))
	if err == nil {
		err = run(ctx, addr)
	}
	if err != nil {
		slog.Error("Core stopped", "error", err)
		os.Exit(1)
	}
}

func ownerMode() bool {
	for _, key := range []string{"DATABASE", "ORIGIN", "WORKSPACE", "PROXY", "TAILSCALE_ID", "CERT", "KEY"} {
		if os.Getenv("WITCHUP_OWNER_"+key) != "" {
			return true
		}
	}
	return false
}

func run(ctx context.Context, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer listener.Close()

	if ownerMode() {
		if os.Getenv("WITCHUP_CORE_FIXTURE_TOKEN") != "" || os.Getenv("WITCHUP_CALENDAR_DATABASE") != "" {
			return errors.New("owner mode cannot serve preview fixtures")
		}
		store, err := ownerStore(ctx)
		if err != nil {
			return err
		}
		defer store.Pool.Close()
		proxy := os.Getenv("WITCHUP_OWNER_PROXY")
		owner, err := ownerHandler(store, os.Getenv("WITCHUP_OWNER_ORIGIN"), proxy)
		if err != nil {
			return err
		}
		if project := os.Getenv("WITCHUP_OWNER_PROJECT"); project != "" {
			id, err := uuid.Parse(project)
			if err != nil || id == uuid.Nil {
				return errors.New("invalid calendar project")
			}
			owner.app = &installedCalendar{root: "/web/calendar", project: id}
		}
		owner.github, err = configuredApp(os.Getenv("WITCHUP_GITHUB_APP_FILE"))
		if err != nil {
			return errors.New("invalid GitHub App configuration")
		}
		owner.memorySource, err = configuredMemory(owner.github, os.Getenv("WITCHUP_MEMORY_REPOSITORY_ID"), os.Getenv("WITCHUP_MEMORY_BRANCH"))
		if err != nil {
			return errors.New("invalid Memory source or repository not selected")
		}
		if path := os.Getenv("WITCHUP_GITHUB_WEBHOOK_SECRET_FILE"); path != "" {
			raw, err := os.ReadFile(path)
			if err != nil {
				return errors.New("cannot load GitHub webhook key")
			}
			owner.hookKey = bytes.TrimSpace(raw)
			if len(owner.hookKey) < 32 {
				return errors.New("invalid GitHub webhook key")
			}
		}
		if path := os.Getenv("WITCHUP_DEVICE_KEYS"); path != "" {
			keys, err := secretfiles.Load(path)
			if err != nil {
				return err
			}
			owner.keys = keys
		}
		if _, e := os.Stat(producerFile); owner.app != nil && e == nil {
			messengerCtx, cancelMessenger := context.WithCancel(ctx)
			defer cancelMessenger()
			go owner.runMessenger(messengerCtx)
			go forwardBoards(messengerCtx)
		}
		if v := os.Getenv("WITCHUP_SYNC_PROJECT"); v != "" {
			id, err := uuid.Parse(v)
			if err != nil || id == uuid.Nil {
				return errors.New("invalid sync project")
			}
			syncCtx, stop := context.WithCancel(ctx)
			defer stop()
			go owner.followMerges(syncCtx, id)
		}
		cert, key := os.Getenv("WITCHUP_OWNER_CERT"), os.Getenv("WITCHUP_OWNER_KEY")
		tailID, tailMode := os.LookupEnv("WITCHUP_OWNER_TAILSCALE_ID")
		if tailMode && proxy != "" {
			return errors.New("Tailscale requires direct TLS")
		}
		if proxy == "" {
			pair, err := tls.LoadX509KeyPair(cert, key)
			if err != nil {
				return errors.New("owner TLS certificate and key required")
			}
			if tailMode {
				return owner.serveTailnet(ctx, listener, pair, tailID)
			}
			listener = tls.NewListener(listener, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}})
		} else if cert != "" || key != "" {
			return errors.New("choose direct TLS or one trusted proxy")
		}
		return serve(ctx, listener, owner)
	}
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
	return serve(ctx, listener, handler)
}
func serve(ctx context.Context, listener net.Listener, handler http.Handler) error {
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
