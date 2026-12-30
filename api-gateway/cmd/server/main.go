// ─── API Gateway — Entry Point ─────────────────────────────────
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/client"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/config"
	"github.com/MikeCHOKKI/nexusflow/api-gateway/internal/middleware"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
)

func main() {
	telemetry.SetupLogs("api-gateway")

	// ── Configuration ──────────────────────────────────────────
	cfg := config.Load()

	// ── Redis ──────────────────────────────────────────────────
	rdb, err := middleware.NewRedisClient(cfg.RedisURL)
	if err != nil {
		telemetry.Fatal("invalid Redis configuration", err)
	}
	defer rdb.Close()

	telemetry.ServeMonitoring(":9090", "api-gateway", telemetry.Dependency{
		Name:     "redis",
		Optional: true,
		Check:    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
	})

	// ── gRPC Clients ───────────────────────────────────────────
	clients, err := client.New(
		cfg.UserServiceAddr,
		cfg.CatalogServiceAddr,
		cfg.OrderServiceAddr,
		cfg.PaymentServiceAddr,
	)
	if err != nil {
		telemetry.Fatal("cannot create the gRPC clients", err)
	}
	defer clients.Close()

	// ── Router ─────────────────────────────────────────────────
	router := newRouter(cfg, clients, rdb)

	// ── HTTP Server ────────────────────────────────────────────
	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("listening", "address", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			telemetry.Fatal("cannot serve", err)
		}
	}()

	<-quit
	slog.Info("shutting down")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		telemetry.Fatal("shutdown interrupted", err)
	}
}
