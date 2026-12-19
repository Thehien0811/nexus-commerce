package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/catalog-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("catalog-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_catalog"))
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
		log.Info("catalog_store_ready", "backend", "postgres")
	} else {
		log.Warn("catalog_store_ready", "backend", "memory")
	}
	if config.Bool("SEED_DEMO_DATA", true) {
		n, err := app.SeedCatalog(ctx, store)
		if err != nil {
			log.Warn("catalog_seed_failed", "error", err)
		} else if n > 0 {
			log.Info("catalog_seeded", "records", n)
		}
	}

	srv := app.NewCatalogServer(store)
	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("catalog-service", log, readinessChecks...)
	go func() {
		if err := httpx.Serve(ctx, log, "catalog-service", ":"+config.Get("HTTP_PORT", "9003"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	if err := grpcx.Serve(ctx, log, "catalog-service", ":"+config.Get("GRPC_PORT", "9103"), func(s *grpc.Server) {
		catalogv1.RegisterCatalogServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
