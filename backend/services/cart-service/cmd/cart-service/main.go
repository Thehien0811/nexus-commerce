package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/cart-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/kv"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("cart-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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

	store, redis := kv.Open(ctx, config.Get("REDIS_URL", ""))
	defer store.Close()
	log.Info("cart_store_ready", "backend", map[bool]string{true: "redis", false: "memory"}[redis])

	srv := app.NewCartServer(
		store,
		app.NewGRPCCatalogClient(catalogv1.NewCatalogServiceClient(catalogConn)),
		app.NewGRPCInventoryClient(inventoryv1.NewInventoryServiceClient(inventoryConn)),
	)
	httpSrv := httpx.NewServer("cart-service", log)
	go func() {
		if err := httpx.Serve(ctx, log, "cart-service", ":"+config.Get("HTTP_PORT", "9005"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	if err := grpcx.Serve(ctx, log, "cart-service", ":"+config.Get("GRPC_PORT", "9105"), func(s *grpc.Server) {
		cartv1.RegisterCartServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
