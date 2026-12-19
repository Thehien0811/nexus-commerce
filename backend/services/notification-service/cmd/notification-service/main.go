package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/notification-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("notification-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_notification"))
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
		log.Info("notification_store_ready", "backend", "postgres")
	} else {
		log.Warn("notification_store_ready", "backend", "memory")
	}

	srv := app.NewNotificationServer(store, log)

	bus, nats := events.Open(config.Get("NATS_URL", ""), log)
	defer bus.Close()
	log.Info("events_ready", "backend", map[bool]string{true: "nats-jetstream", false: "memory"}[nats])
	if err := bus.Subscribe("orders.>", "notification-orders", srv.HandleEvent); err != nil {
		log.Warn("subscribe_failed", "subject", "orders.>", "error", err)
	}
	if err := bus.Subscribe("inventory.>", "notification-inventory", srv.HandleEvent); err != nil {
		log.Warn("subscribe_failed", "subject", "inventory.>", "error", err)
	}

	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("notification-service", log, readinessChecks...)
	go func() {
		if err := httpx.Serve(ctx, log, "notification-service", ":"+config.Get("HTTP_PORT", "9008"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "notification-service", ":"+config.Get("GRPC_PORT", "9108"), func(s *grpc.Server) {
		notificationv1.RegisterNotificationServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
