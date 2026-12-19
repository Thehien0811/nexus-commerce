package main

import (
	"context"
	"github.com/nexus-commerce/backend/services/auth-service/internal/app"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	pkgauth "github.com/nexus-commerce/backend/pkg/auth"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/database"
	"github.com/nexus-commerce/backend/pkg/grpcx"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/pkg/kv"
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
	if pool != nil {
		defer pool.Close()
		if err := app.Migrate(ctx, pool); err != nil {
			log.Error("database_migrate_failed", "error", err)
			os.Exit(1)
		}
	}

	var store app.Store = app.NewMemoryStore()
	if pool != nil {
		store = app.NewPGStore(pool)
		log.Info("auth_store_ready", "backend", "postgres")
	} else {
		log.Warn("auth_store_ready", "backend", "memory")
	}
	seedAdmin(ctx, store, log)

	storeKV, redis := kv.Open(ctx, config.Get("REDIS_URL", ""))
	defer storeKV.Close()
	log.Info("kv_ready", "backend", map[bool]string{true: "redis", false: "memory"}[redis])

	tokens := pkgauth.NewManager(
		config.Get("JWT_SECRET", "dev-secret-change-me"),
		config.Duration("ACCESS_TOKEN_TTL", 15*time.Minute),
	)
	refreshTTL := config.Duration("REFRESH_TOKEN_TTL", 7*24*time.Hour)
	srv := app.NewAuthServer(store, storeKV, tokens, refreshTTL)

	var readinessChecks []httpx.ReadinessCheck
	if pool != nil {
		readinessChecks = append(readinessChecks, func(ctx context.Context) error { return pool.Ping(ctx) })
	}
	httpSrv := httpx.NewServer("auth-service", log, readinessChecks...)
	httpAddr := ":" + config.Get("HTTP_PORT", "9001")
	go func() {
		if err := httpx.Serve(ctx, log, "auth-service", httpAddr, httpSrv); err != nil {
			log.Error("http_server_error", "error", err)
			stop()
		}
	}()

	grpcAddr := ":" + config.Get("GRPC_PORT", "9101")
	if err := grpcx.Serve(ctx, log, "auth-service", grpcAddr, func(s *grpc.Server) {
		authv1.RegisterAuthServiceServer(s, srv)
	}); err != nil {
		log.Error("grpc_server_error", "error", err)
		os.Exit(1)
	}
}

func seedAdmin(ctx context.Context, store app.Store, log *slog.Logger) {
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
	_, err = store.CreateUser(ctx, app.User{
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
