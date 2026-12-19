package database

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Open creates a pgx pool and verifies connectivity. A missing DSN is an error;
// services must not start with volatile storage in place of PostgreSQL.
func Open(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return OpenForDatabase(ctx, dsn, "")
}

// OpenForDatabase creates a pgx pool connected to databaseName. This lets
// services share a PostgreSQL server while keeping separate logical databases.
func OpenForDatabase(ctx context.Context, dsn, databaseName string) (*pgxpool.Pool, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database url is required")
	}
	cfg, err := parseConfig(dsn, databaseName)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 20
	cfg.MinConns = 2
	cfg.MaxConnLifetime = 30 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func parseConfig(dsn, databaseName string) (*pgxpool.Config, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	if databaseName != "" {
		cfg.ConnConfig.Database = databaseName
	}
	return cfg, nil
}

// Migrate applies ordered SQL files embedded by a service. Each service keeps
// its own migration history even when several services share a PostgreSQL
// server. The service key also serializes concurrent application startup.
func Migrate(ctx context.Context, pool *pgxpool.Pool, service string, files fs.FS) error {
	if pool == nil {
		return nil
	}
	if strings.TrimSpace(service) == "" {
		return fmt.Errorf("migration service name is required")
	}
	entries, err := fs.ReadDir(files, "migrations")
	if err != nil {
		return fmt.Errorf("read %s migrations: %w", service, err)
	}
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS nexus_schema_migrations (
			service TEXT NOT NULL,
			version TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (service, version)
		)`); err != nil {
		return fmt.Errorf("create migration history: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".sql" {
			continue
		}
		version := strings.TrimSuffix(entry.Name(), ".sql")
		if !strings.Contains(version, "_") || strings.HasPrefix(version, "_") {
			return fmt.Errorf("invalid migration filename %q for service %s", entry.Name(), service)
		}
		sql, err := fs.ReadFile(files, path.Join("migrations", entry.Name()))
		if err != nil {
			return fmt.Errorf("read migration %s/%s: %w", service, entry.Name(), err)
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("begin migration %s/%s: %w", service, entry.Name(), err)
		}
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`, service, version); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("lock migration %s/%s: %w", service, entry.Name(), err)
		}
		var applied bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM nexus_schema_migrations WHERE service = $1 AND version = $2
		)`, service, version).Scan(&applied); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("check migration %s/%s: %w", service, entry.Name(), err)
		}
		if applied {
			_ = tx.Rollback(ctx)
			continue
		}
		if _, err := tx.Exec(ctx, string(sql)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply migration %s/%s: %w", service, entry.Name(), err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO nexus_schema_migrations (service, version) VALUES ($1, $2)`, service, version); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("record migration %s/%s: %w", service, entry.Name(), err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("commit migration %s/%s: %w", service, entry.Name(), err)
		}
	}
	return nil
}
