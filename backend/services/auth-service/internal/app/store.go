package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errNotFound      = errors.New("not found")
	errEmailExists   = errors.New("email already registered")
	errInvalidRecord = errors.New("invalid record")
)

type User struct {
	ID           string
	Email        string
	Name         string
	Role         string
	PasswordHash string
	CreatedAt    time.Time
}

type Store interface {
	CreateUser(ctx context.Context, u User) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
	GetByID(ctx context.Context, id string) (User, error)
	Count(ctx context.Context) (int64, error)
}

type memoryStore struct {
	mu     sync.RWMutex
	byID   map[string]User
	byMail map[string]string
}

func NewMemoryStore() Store {
	return &memoryStore{byID: map[string]User{}, byMail: map[string]string{}}
}

func (m *memoryStore) CreateUser(_ context.Context, u User) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byMail[u.Email]; ok {
		return User{}, errEmailExists
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	m.byID[u.ID] = u
	m.byMail[u.Email] = u.ID
	return u, nil
}

func (m *memoryStore) GetByEmail(_ context.Context, email string) (User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.byMail[email]
	if !ok {
		return User{}, errNotFound
	}
	return m.byID[id], nil
}

func (m *memoryStore) GetByID(_ context.Context, id string) (User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.byID[id]
	if !ok {
		return User{}, errNotFound
	}
	return u, nil
}

func (m *memoryStore) Count(_ context.Context) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return int64(len(m.byID)), nil
}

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
