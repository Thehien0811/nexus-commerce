package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/order-service/internal/app"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func dial(addr string, log *slog.Logger, name string) *grpc.ClientConn {
	conn, err := grpcx.Dial(addr)
	if err != nil {
		log.Error("dial_failed", "dependency", name, "error", err)
		os.Exit(1)
	}
	return conn
}

func main() {
	log := logger.New("order-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_order"))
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
		log.Info("order_store_ready", "backend", "postgres")
	} else {
		log.Warn("order_store_ready", "backend", "memory")
	}

	cartConn := dial(config.Get("CART_GRPC_ADDR", "localhost:9105"), log, "cart")
	defer cartConn.Close()
	inventoryConn := dial(config.Get("INVENTORY_GRPC_ADDR", "localhost:9104"), log, "inventory")
	defer inventoryConn.Close()
	paymentConn := dial(config.Get("PAYMENT_GRPC_ADDR", "localhost:9107"), log, "payment")
	defer paymentConn.Close()
	userConn := dial(config.Get("USER_GRPC_ADDR", "localhost:9102"), log, "user")
	defer userConn.Close()

	bus, nats := events.Open(config.Get("NATS_URL", ""), log)
	defer bus.Close()
	log.Info("events_ready", "backend", map[bool]string{true: "nats-jetstream", false: "memory"}[nats])

	srv := app.NewOrderServer(
		store,
		app.NewGRPCCartClient(cartv1.NewCartServiceClient(cartConn)),
		app.NewGRPCInventoryClient(inventoryv1.NewInventoryServiceClient(inventoryConn)),
		app.NewGRPCPaymentClient(paymentv1.NewPaymentServiceClient(paymentConn)),
		app.NewGRPCUserClient(userv1.NewUserServiceClient(userConn)),
		bus, log,
	)
	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("order-service", log, readinessChecks...)
	go func() {
		if err := httpx.Serve(ctx, log, "order-service", ":"+config.Get("HTTP_PORT", "9006"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "order-service", ":"+config.Get("GRPC_PORT", "9106"), func(s *grpc.Server) {
		orderv1.RegisterOrderServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
