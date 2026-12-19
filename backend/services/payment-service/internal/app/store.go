package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNotFound = errors.New("not found")

type Payment struct {
	ID            string
	UserID        string
	OrderID       string
	AmountCents   int64
	RefundedCents int64
	Currency      string
	Method        string
	Status        string
	CreatedAt     time.Time
}

type Store interface {
	Create(ctx context.Context, p Payment) (Payment, error)
	Get(ctx context.Context, id string) (Payment, error)
	UpdateRefund(ctx context.Context, id string, refundedCents int64, status string) (Payment, error)
}

type memoryStore struct {
	mu   sync.RWMutex
	data map[string]Payment
}

func NewMemoryStore() Store { return &memoryStore{data: map[string]Payment{}} }

func (m *memoryStore) Create(_ context.Context, p Payment) (Payment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[p.ID] = p
	return p, nil
}

func (m *memoryStore) Get(_ context.Context, id string) (Payment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.data[id]
	if !ok {
		return Payment{}, errNotFound
	}
	return p, nil
}

func (m *memoryStore) UpdateRefund(_ context.Context, id string, refundedCents int64, status string) (Payment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.data[id]
	if !ok {
		return Payment{}, errNotFound
	}
	p.RefundedCents = refundedCents
	p.Status = status
	m.data[id] = p
	return p, nil
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

const paymentColumns = `id,user_id,order_id,amount_cents,refunded_cents,currency,method,status,created_at`

func scanPayment(row interface{ Scan(...any) error }) (Payment, error) {
	var pay Payment
	err := row.Scan(&pay.ID, &pay.UserID, &pay.OrderID, &pay.AmountCents, &pay.RefundedCents,
		&pay.Currency, &pay.Method, &pay.Status, &pay.CreatedAt)
	return pay, err
}

func (p *pgStore) Create(ctx context.Context, pay Payment) (Payment, error) {
	_, err := p.pool.Exec(ctx, `INSERT INTO payments (id,user_id,order_id,amount_cents,refunded_cents,currency,method,status,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		pay.ID, pay.UserID, pay.OrderID, pay.AmountCents, pay.RefundedCents, pay.Currency, pay.Method, pay.Status, pay.CreatedAt)
	if err != nil {
		return Payment{}, err
	}
	return pay, nil
}

func (p *pgStore) Get(ctx context.Context, id string) (Payment, error) {
	pay, err := scanPayment(p.pool.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, errNotFound
	}
	return pay, err
}

func (p *pgStore) UpdateRefund(ctx context.Context, id string, refundedCents int64, status string) (Payment, error) {
	pay, err := scanPayment(p.pool.QueryRow(ctx, `UPDATE payments SET refunded_cents=$2, status=$3 WHERE id=$1 RETURNING `+paymentColumns,
		id, refundedCents, status))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, errNotFound
	}
	return pay, err
}
