// Command http serves the service-request API.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"service-request/config"
	"service-request/internal/authclient"
	"service-request/internal/database"
	"service-request/internal/org"
	"service-request/internal/transport/http"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("http service stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	auth, err := authclient.New(cfg.AuthGRPCAddr, cfg.InternalSecret)
	if err != nil {
		return err
	}
	defer auth.Close()

	server := http.NewServer(db, auth, org.NewProjection(db, auth), logger)
	failed := make(chan error, 1)
	go func() { failed <- server.Listen(cfg.HTTPPort) }()
	logger.Info("listening", "port", cfg.HTTPPort)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
