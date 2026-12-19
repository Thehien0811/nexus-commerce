package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/notification-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/notification-service/internal/transport/grpc"
	usecase "github.com/nexus-commerce/backend/services/notification-service/internal/usecase"
	"os"
	"os/signal"
	"syscall"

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
	defer pool.Close()
	if err := repository.Migrate(ctx, pool); err != nil {
		log.Error("database_migrate_failed", "error", err)
		os.Exit(1)
	}
	store := repository.NewPGStore(pool)
	log.Info("notification_store_ready", "backend", "postgres")

	srv := usecase.NewNotificationServer(store, log)

	bus, nats := events.Open(config.Get("NATS_URL", ""), log)
	defer bus.Close()
	log.Info("events_ready", "backend", map[bool]string{true: "nats-jetstream", false: "memory"}[nats])
	if err := bus.Subscribe("orders.>", "notification-orders", srv.HandleEvent); err != nil {
		log.Warn("subscribe_failed", "subject", "orders.>", "error", err)
	}
	if err := bus.Subscribe("inventory.>", "notification-inventory", srv.HandleEvent); err != nil {
		log.Warn("subscribe_failed", "subject", "inventory.>", "error", err)
	}

	httpSrv := httpx.NewServer("notification-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	go func() {
		if err := httpx.Serve(ctx, log, "notification-service", ":"+config.Get("HTTP_PORT", "9008"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "notification-service", ":"+config.Get("GRPC_PORT", "9108"), func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
