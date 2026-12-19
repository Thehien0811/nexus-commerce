package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/catalog-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/catalog-service/internal/transport/grpc"
	usecase "github.com/nexus-commerce/backend/services/catalog-service/internal/usecase"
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
	log := logger.New("catalog-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_catalog"))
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
	log.Info("catalog_store_ready", "backend", "postgres")
	if config.Bool("SEED_DEMO_DATA", true) {
		n, err := usecase.SeedCatalog(ctx, store)
		if err != nil {
			log.Warn("catalog_seed_failed", "error", err)
		} else if n > 0 {
			log.Info("catalog_seeded", "records", n)
		}
	}

	srv := usecase.NewCatalogServer(store)
	httpSrv := httpx.NewServer("catalog-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	go func() {
		if err := httpx.Serve(ctx, log, "catalog-service", ":"+config.Get("HTTP_PORT", "9003"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	if err := grpcx.Serve(ctx, log, "catalog-service", ":"+config.Get("GRPC_PORT", "9103"), func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
