package main

import (
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	nexusflow "github.com/MikeCHOKKI/nexusflow/protos/gen/go/nexusflow"
	"github.com/MikeCHOKKI/nexusflow/service-user/internal/config"
	"github.com/MikeCHOKKI/nexusflow/service-user/internal/db"
	grpcserver "github.com/MikeCHOKKI/nexusflow/service-user/internal/grpc"
	"github.com/MikeCHOKKI/nexusflow/service-user/internal/service"
	"github.com/MikeCHOKKI/nexusflow/shared/go/telemetry"
)

func main() {
	telemetry.SetupLogs("service-user")

	// ─── Configuration ──────────────────────────────────────────
	cfg := config.Load()

	// ─── PostgreSQL ─────────────────────────────────────────────
	pg, err := db.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		telemetry.Fatal("cannot connect to PostgreSQL", err)
	}
	defer pg.Close()

	// ─── Redis ──────────────────────────────────────────────────
	rdb, err := db.NewRedisClient(cfg.RedisURL)
	if err != nil {
		telemetry.Fatal("invalid Redis configuration", err)
	}
	defer rdb.Close()

	// ─── Services ───────────────────────────────────────────────
	authSvc := service.NewAuthService(pg, rdb, cfg.JWTSecret)

	// ─── Serveur gRPC ───────────────────────────────────────────
	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		telemetry.Fatal("cannot listen", err)
	}

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(telemetry.UnaryServer))

	userSrv := grpcserver.NewUserServer(authSvc, pg)
	nexusflow.RegisterUserServiceServer(grpcServer, userSrv)

	// Activer la reflection gRPC (utile pour grpcurl, Postman…).
	reflection.Register(grpcServer)

	telemetry.ServeMonitoring(":9090", "service-user",
		telemetry.Dependency{Name: "postgres", Check: pg.Ping},
		telemetry.Dependency{Name: "redis", Optional: true, Check: rdb.Ping},
	)

	// ─── Démarrage ──────────────────────────────────────────────
	go func() {
		slog.Info("listening", "address", lis.Addr().String())
		if err := grpcServer.Serve(lis); err != nil {
			telemetry.Fatal("cannot serve", err)
		}
	}()

	// ─── Graceful shutdown ──────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutting down")

	grpcServer.GracefulStop()
}
