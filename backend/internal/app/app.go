package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/raykavin/echochat/internal/adapter/inbound/httpapi"
	"github.com/raykavin/echochat/internal/adapter/outbound/postgres"
	"github.com/raykavin/echochat/internal/modules/messages/application"
	"github.com/raykavin/echochat/internal/realtime"
)

func listenAddress() string {
	// Docker forwards the host's loopback port to the workspace bridge.
	if os.Getenv("ECHOCHAT_DEVCONTAINER") == "true" {
		return "0.0.0.0:3000"
	}
	return "127.0.0.1:3000"
}

func Run(ctx context.Context) error {
	if os.Getenv("ECHOCHAT_DEMO") != "true" {
		return errors.New("only local demo sessions are implemented, set ECHOCHAT_DEMO=true for local use")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL required")
	}
	setup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	db, err := postgres.Open(setup, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(setup); err != nil {
		return err
	}
	cancel()
	hub := realtime.New()
	server := &http.Server{
		Addr:              listenAddress(),
		Handler:           httpapi.New(db, application.New(db, hub), hub),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()
	slog.Info("EchoChat local demo", "addr", server.Addr)
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		timeout, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		return server.Shutdown(timeout)
	}
}
