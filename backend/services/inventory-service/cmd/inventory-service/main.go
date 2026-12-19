package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/inventory-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("inventory-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_inventory"))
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
		log.Info("inventory_store_ready", "backend", "postgres")
	} else {
		log.Warn("inventory_store_ready", "backend", "memory")
	}
	if config.Bool("SEED_DEMO_DATA", true) {
		n, err := app.SeedInventory(ctx, store)
		if err != nil {
			log.Warn("inventory_seed_failed", "error", err)
		} else if n > 0 {
			log.Info("inventory_seeded", "records", n)
		}
	}

	bus, nats := events.Open(config.Get("NATS_URL", ""), log)
	defer bus.Close()
	log.Info("events_ready", "backend", map[bool]string{true: "nats-jetstream", false: "memory"}[nats])

	srv := app.NewInventoryServer(store, bus)
	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("inventory-service", log, readinessChecks...)
	go func() {
		if err := httpx.Serve(ctx, log, "inventory-service", ":"+config.Get("HTTP_PORT", "9004"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	if err := grpcx.Serve(ctx, log, "inventory-service", ":"+config.Get("GRPC_PORT", "9104"), func(s *grpc.Server) {
		inventoryv1.RegisterInventoryServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
