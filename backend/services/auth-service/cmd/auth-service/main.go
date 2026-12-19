package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/auth-service/internal/repository"
	grpctransport "github.com/nexus-commerce/backend/services/auth-service/internal/transport/grpc"
	usecase "github.com/nexus-commerce/backend/services/auth-service/internal/usecase"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	pkgauth "github.com/nexus-commerce/backend/pkg/auth"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/pkg/logger"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
)

func main() {
	log := logger.New("auth-service")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.OpenForDatabase(ctx, config.Get("DATABASE_URL", ""), config.Get("DATABASE_NAME", "nexus_auth"))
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
	log.Info("auth_store_ready", "backend", "postgres")
	seedAdmin(ctx, store, log)

	tokens := pkgauth.NewManager(
		config.Get("JWT_SECRET", "dev-secret-change-me"),
		config.Duration("ACCESS_TOKEN_TTL", 15*time.Minute),
	)
	refreshTTL := config.Duration("REFRESH_TOKEN_TTL", 7*24*time.Hour)
	srv := usecase.NewAuthServer(store, repository.NewPGTokenStore(pool), tokens, refreshTTL)

	httpSrv := httpx.NewServer("auth-service", log, func(ctx context.Context) error { return pool.Ping(ctx) })
	httpAddr := ":" + config.Get("HTTP_PORT", "9001")
	go func() {
		if err := httpx.Serve(ctx, log, "auth-service", httpAddr, httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	grpcAddr := ":" + config.Get("GRPC_PORT", "9101")
	if err := grpcx.Serve(ctx, log, "auth-service", grpcAddr, func(s *grpc.Server) {
		grpctransport.Register(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}

func seedAdmin(ctx context.Context, store usecase.Store, log *slog.Logger) {
	email := config.Get("ADMIN_EMAIL", "admin@nexus.local")
	password := config.Get("ADMIN_PASSWORD", "admin12345")
	if _, err := store.GetByEmail(ctx, email); err == nil {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("admin_seed_failed", "error", err)
		return
	}
	_, err = store.CreateUser(ctx, usecase.User{
		ID:           ids.New(),
		Email:        email,
		Name:         config.Get("ADMIN_NAME", "Nexus Admin"),
		Role:         "admin",
		PasswordHash: string(hash),
	})
	if err != nil {
		log.Warn("admin_seed_skipped", "error", err)
		return
	}
	log.Info("admin_seeded", "email", email)
}
