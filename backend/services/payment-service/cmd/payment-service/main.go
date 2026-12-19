package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/payment-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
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
	var store app.Store = app.NewMemoryStore()
	if pool != nil {
		defer pool.Close()
		if err := app.Migrate(ctx, pool); err != nil {
			log.Error("database_migrate_failed", "error", err)
			os.Exit(1)
		}
		store = app.NewPGStore(pool)
		log.Info("payment_store_ready", "backend", "postgres")
	} else {
		log.Warn("payment_store_ready", "backend", "memory")
	}

	srv := app.NewPaymentServer(store)
	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("payment-service", log, readinessChecks...)
	go func() {
		if err := httpx.Serve(ctx, log, "payment-service", ":"+config.Get("HTTP_PORT", "9007"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "payment-service", ":"+config.Get("GRPC_PORT", "9107"), func(s *grpc.Server) {
		paymentv1.RegisterPaymentServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
