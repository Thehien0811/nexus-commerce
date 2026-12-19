package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nexus-commerce/backend/services/auth-service/internal/domain"
)

type pgTokenStore struct{ pool *pgxpool.Pool }

func NewPGTokenStore(pool *pgxpool.Pool) domain.RefreshTokenRepository {
	return pgTokenStore{pool: pool}
}

func (s pgTokenStore) Get(ctx context.Context, token string) (string, bool, error) {
	var userID string
	err := s.pool.QueryRow(ctx, `SELECT user_id FROM auth_refresh_tokens WHERE token=$1 AND expires_at > NOW()`, token).Scan(&userID)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	return userID, err == nil, err
}

func (s pgTokenStore) Set(ctx context.Context, token, userID string, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)
	_, err := s.pool.Exec(ctx, `INSERT INTO auth_refresh_tokens (token,user_id,expires_at)
		VALUES ($1,$2,$3) ON CONFLICT (token) DO UPDATE SET
		user_id=EXCLUDED.user_id, expires_at=EXCLUDED.expires_at`, token, userID, expiresAt)
	return err
}

func (s pgTokenStore) Delete(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM auth_refresh_tokens WHERE token=$1`, token)
	return err
}
