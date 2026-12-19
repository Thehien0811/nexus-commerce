package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID        string
	UserID    string
	Email     string
	Channel   string
	Template  string
	Subject   string
	Body      string
	Status    string
	CreatedAt time.Time
}

type Store interface {
	Create(ctx context.Context, n Notification) (Notification, error)
	List(ctx context.Context, userID string, limit int) ([]Notification, error)
}

const memoryStoreLimit = 1000

type memoryStore struct {
	mu    sync.RWMutex
	items []Notification
}

func NewMemoryStore() Store { return &memoryStore{} }

func (m *memoryStore) Create(_ context.Context, n Notification) (Notification, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items = append([]Notification{n}, m.items...)
	if len(m.items) > memoryStoreLimit {
		m.items = m.items[:memoryStoreLimit]
	}
	return n, nil
}

func (m *memoryStore) List(_ context.Context, userID string, limit int) ([]Notification, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Notification, 0, limit)
	for _, n := range m.items {
		if userID != "" && n.UserID != userID {
			continue
		}
		out = append(out, n)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

const notificationColumns = `id,user_id,email,channel,template,subject,body,status,created_at`

func scanNotification(row interface{ Scan(...any) error }) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.UserID, &n.Email, &n.Channel, &n.Template, &n.Subject, &n.Body, &n.Status, &n.CreatedAt)
	return n, err
}

func (p *pgStore) Create(ctx context.Context, n Notification) (Notification, error) {
	saved, err := scanNotification(p.pool.QueryRow(ctx, `INSERT INTO notifications
		(id,user_id,email,channel,template,subject,body,status,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING `+notificationColumns,
		n.ID, n.UserID, n.Email, n.Channel, n.Template, n.Subject, n.Body, n.Status, n.CreatedAt))
	if err != nil {
		return Notification{}, err
	}
	return saved, nil
}

func (p *pgStore) List(ctx context.Context, userID string, limit int) ([]Notification, error) {
	query := `SELECT ` + notificationColumns + ` FROM notifications`
	args := make([]any, 0, 2)
	if userID != "" {
		args = append(args, userID)
		query += fmt.Sprintf(` WHERE user_id=$%d`, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, len(args))
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Notification, 0, limit)
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
