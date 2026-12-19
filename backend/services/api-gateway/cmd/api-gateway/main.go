package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httptransport "github.com/nexus-commerce/backend/services/api-gateway/internal/transport/http"

	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/logger"
	"github.com/nexus-commerce/backend/services/api-gateway/internal/infrastructure/authorization"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("api-gateway")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_api_gateway"))
	if err != nil {
		log.Error("database_open_failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("database_ready", "database", config.Get("DATABASE_NAME", "nexus_api_gateway"))

	conn := func(env, fallback, name string) *grpc.ClientConn {
		c, err := grpcx.Dial(config.Get(env, fallback))
		if err != nil {
			log.Error("dial_failed", "dependency", name, "error", err)
			os.Exit(1)
		}
		return c
	}
	authConn := conn("AUTH_GRPC_ADDR", "localhost:9101", "auth")
	defer authConn.Close()
	userConn := conn("USER_GRPC_ADDR", "localhost:9102", "user")
	defer userConn.Close()
	catalogConn := conn("CATALOG_GRPC_ADDR", "localhost:9103", "catalog")
	defer catalogConn.Close()
	inventoryConn := conn("INVENTORY_GRPC_ADDR", "localhost:9104", "inventory")
	defer inventoryConn.Close()
	cartConn := conn("CART_GRPC_ADDR", "localhost:9105", "cart")
	defer cartConn.Close()
	orderConn := conn("ORDER_GRPC_ADDR", "localhost:9106", "order")
	defer orderConn.Close()
	paymentConn := conn("PAYMENT_GRPC_ADDR", "localhost:9107", "payment")
	defer paymentConn.Close()
	searchConn := conn("SEARCH_GRPC_ADDR", "localhost:9109", "search")
	defer searchConn.Close()
	notificationConn := conn("NOTIFICATION_GRPC_ADDR", "localhost:9108", "notification")
	defer notificationConn.Close()

	authorizer, err := authorization.New()
	if err != nil {
		log.Error("authorization_policy_load_failed", "error", err)
		os.Exit(1)
	}

	gw := httptransport.NewGateway(
		authv1.NewAuthServiceClient(authConn),
		userv1.NewUserServiceClient(userConn),
		catalogv1.NewCatalogServiceClient(catalogConn),
		inventoryv1.NewInventoryServiceClient(inventoryConn),
		cartv1.NewCartServiceClient(cartConn),
		orderv1.NewOrderServiceClient(orderConn),
		paymentv1.NewPaymentServiceClient(paymentConn),
		searchv1.NewSearchServiceClient(searchConn),
		notificationv1.NewNotificationServiceClient(notificationConn),
		authorizer,
		log,
		config.CSV("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),
	)

	addr := ":" + config.Get("PORT", "8080")
	srv := &http.Server{Addr: addr, Handler: gw.Handler(), ReadHeaderTimeout: 10 * time.Second}
	serveErr := make(chan error, 1)
	go func() {
		log.Info("gateway_listening", "addr", addr)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http_server_error", "error", err)
		}
		stop()
	case <-ctx.Done():
	}
	log.Info("shutting_down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
