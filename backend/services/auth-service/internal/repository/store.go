package repository

import (
	"context"
	"errors"
	"github.com/nexus-commerce/backend/services/auth-service/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User = domain.User
type Store = domain.UserRepository

var errNotFound = domain.ErrNotFound
var errEmailExists = domain.ErrEmailExists

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

func (p *pgStore) CreateUser(ctx context.Context, u User) (User, error) {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	_, err := p.pool.Exec(ctx,
		`INSERT INTO auth_users (id, email, name, role, password_hash, created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		u.ID, u.Email, u.Name, u.Role, u.PasswordHash, u.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return User{}, errEmailExists
		}
		return User{}, err
	}
	return u, nil
}

func (p *pgStore) GetByEmail(ctx context.Context, email string) (User, error) {
	return p.scanOne(ctx, `SELECT id, email, name, role, password_hash, created_at FROM auth_users WHERE email=$1`, email)
}

func (p *pgStore) GetByID(ctx context.Context, id string) (User, error) {
	return p.scanOne(ctx, `SELECT id, email, name, role, password_hash, created_at FROM auth_users WHERE id=$1`, id)
}

func (p *pgStore) scanOne(ctx context.Context, q string, arg any) (User, error) {
	var u User
	err := p.pool.QueryRow(ctx, q, arg).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, errNotFound
	}
	return u, err
}

func (p *pgStore) Count(ctx context.Context) (int64, error) {
	var n int64
	err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth_users`).Scan(&n)
	return n, err
}

func isUniqueViolation(err error) bool {
	for err != nil {
		if s, ok := err.(interface{ SQLState() string }); ok && s.SQLState() == "23505" {
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			break
		}
		err = u.Unwrap()
	}
	return false
}
