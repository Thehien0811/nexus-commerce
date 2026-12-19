package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/payment-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/payment-service/internal/transport/grpc"
	usecase "github.com/nexus-commerce/backend/services/payment-service/internal/usecase"
	"os"
	"os/signal"
	"syscall"

	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("payment-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_payment"))
	if err != nil {
		log.Error("database_open_failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := repository.Migrate(ctx, pool); err != nil {
		log.Error("database_migrate_failed", "error", err)
		os.Exit(1)
	}
	store := repository.NewPGStore(pool)
	log.Info("payment_store_ready", "backend", "postgres")

	srv := usecase.NewPaymentServer(store)
	httpSrv := httpx.NewServer("payment-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	go func() {
		if err := httpx.Serve(ctx, log, "payment-service", ":"+config.Get("HTTP_PORT", "9007"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "payment-service", ":"+config.Get("GRPC_PORT", "9107"), func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
