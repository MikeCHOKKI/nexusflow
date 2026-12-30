// ─── Payment Service — Entry Point ─────────────────────────────
package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	nexusflow "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"

	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/config"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/db"
	internalgrpc "github.com/MikeCHOKKI/nexusflow/service-payment/internal/grpc"
	"github.com/MikeCHOKKI/nexusflow/service-payment/internal/payment"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
)

func main() {
	telemetry.SetupLogs("service-payment")

	// ── Load configuration ──────────────────────────────────────
	cfg := config.Load()

	// ── PostgreSQL ──────────────────────────────────────────────
	store, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		telemetry.Fatal("cannot connect to PostgreSQL", err)
	}
	defer store.Close()

	payments := payment.NewService(store, payment.StubProvider{})

	// ── Start gRPC server ───────────────────────────────────────
	addr := fmt.Sprintf(":%d", cfg.GRPCPort)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		telemetry.Fatal("cannot listen", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(telemetry.UnaryServer))

	// Register the PaymentService
	paymentServer := internalgrpc.NewPaymentServer(payments)
	nexusflow.RegisterPaymentServiceServer(grpcServer, paymentServer)

	// Enable reflection for debugging (grpcurl, etc.)
	reflection.Register(grpcServer)

	telemetry.ServeMonitoring(":9090", "service-payment",
		telemetry.Dependency{Name: "postgres", Check: store.Ping},
	)

	// ── Graceful shutdown ───────────────────────────────────────
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		slog.Info("shutting down")
		grpcServer.GracefulStop()
	}()

	slog.Info("listening", "address", addr)
	if err := grpcServer.Serve(lis); err != nil {
		telemetry.Fatal("cannot serve", err)
	}
}
