package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/cart-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/cart-service/internal/transport/grpc"
	"github.com/nexus-commerce/backend/services/cart-service/internal/usecase"
	"os"
	"os/signal"
	"syscall"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("cart-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_cart"))
	if err != nil {
		log.Error("database_open_failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := repository.Migrate(ctx, pool); err != nil {
		log.Error("database_migrate_failed", "error", err)
		os.Exit(1)
	}

	catalogConn, err := grpcx.Dial(config.Get("CATALOG_GRPC_ADDR", "localhost:9103"))
	if err != nil {
		log.Error("catalog_dial_failed", "error", err)
		os.Exit(1)
	}
	defer catalogConn.Close()
	inventoryConn, err := grpcx.Dial(config.Get("INVENTORY_GRPC_ADDR", "localhost:9104"))
	if err != nil {
		log.Error("inventory_dial_failed", "error", err)
		os.Exit(1)
	}
	defer inventoryConn.Close()

	log.Info("cart_store_ready", "backend", "postgres")

	srv := usecase.NewCartServer(
		repository.NewCartStore(pool),
		repository.NewGRPCCatalogClient(catalogv1.NewCatalogServiceClient(catalogConn)),
		repository.NewGRPCInventoryClient(inventoryv1.NewInventoryServiceClient(inventoryConn)),
	)
	httpSrv := httpx.NewServer("cart-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	go func() {
		if err := httpx.Serve(ctx, log, "cart-service", ":"+config.Get("HTTP_PORT", "9005"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	if err := grpcx.Serve(ctx, log, "cart-service", ":"+config.Get("GRPC_PORT", "9105"), func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
