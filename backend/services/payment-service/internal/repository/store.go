package repository

import (
	"context"
	"errors"
	"github.com/nexus-commerce/backend/services/payment-service/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Payment = domain.Payment
type Store = domain.Repository

var errNotFound = domain.ErrNotFound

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
