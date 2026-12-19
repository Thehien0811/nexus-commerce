package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/search-service/internal/app"
	"os"
	"os/signal"
	"syscall"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("search-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	catalogConn, err := grpcx.Dial(config.Get("CATALOG_GRPC_ADDR", "localhost:9103"))
	if err != nil {
		log.Error("catalog_dial_failed", "error", err)
		os.Exit(1)
	}
	defer catalogConn.Close()

	srv := app.NewSearchServer(app.NewGRPCCatalogClient(catalogv1.NewCatalogServiceClient(catalogConn)))
	httpSrv := httpx.NewServer("search-service", log)
	go func() {
		if err := httpx.Serve(ctx, log, "search-service", ":"+config.Get("HTTP_PORT", "9009"), httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()
	if err := grpcx.Serve(ctx, log, "search-service", ":"+config.Get("GRPC_PORT", "9109"), func(s *grpc.Server) {
		searchv1.RegisterSearchServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}
