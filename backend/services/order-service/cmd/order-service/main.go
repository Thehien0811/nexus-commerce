package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/order-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/order-service/internal/transport/grpc"
	usecase "github.com/nexus-commerce/backend/services/order-service/internal/usecase"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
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
	defer pool.Close()
	if err := repository.Migrate(ctx, pool); err != nil {
		log.Error("database_migrate_failed", "error", err)
		os.Exit(1)
	}
	store := repository.NewPGStore(pool)
	log.Info("order_store_ready", "backend", "postgres")

	cartConn := dial(config.Get("CART_GRPC_ADDR", "localhost:9105"), log, "cart")
	defer cartConn.Close()
	inventoryConn := dial(config.Get("INVENTORY_GRPC_ADDR", "localhost:9104"), log, "inventory")
	defer inventoryConn.Close()
	paymentConn := dial(config.Get("PAYMENT_GRPC_ADDR", "localhost:9107"), log, "payment")
	defer paymentConn.Close()
	userConn := dial(config.Get("USER_GRPC_ADDR", "localhost:9102"), log, "user")
	defer userConn.Close()

	bus, nats := events.Open(config.Get("NATS_URL", ""), log)
	if bus != nil {
		defer bus.Close()
	}
	if !nats {
		log.Warn("order_outbox_waiting_for_nats", "message", "events remain in PostgreSQL outbox until NATS JetStream is available")
	}
	log.Info("events_ready", "backend", map[bool]string{true: "nats-jetstream", false: "memory"}[nats])

	srv := usecase.NewOrderServer(
		store,
		repository.NewGRPCCartClient(cartv1.NewCartServiceClient(cartConn)),
		repository.NewGRPCInventoryClient(inventoryv1.NewInventoryServiceClient(inventoryConn)),
		repository.NewGRPCPaymentClient(paymentv1.NewPaymentServiceClient(paymentConn)),
		repository.NewGRPCUserClient(userv1.NewUserServiceClient(userConn)),
		bus, log,
	)
	go srv.RunWorker(ctx)
	httpSrv := httpx.NewServer("order-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	go func() {
		if err := httpx.Serve(ctx, log, "order-service", ":"+config.Get("HTTP_PORT", "9006"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "order-service", ":"+config.Get("GRPC_PORT", "9106"), func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
