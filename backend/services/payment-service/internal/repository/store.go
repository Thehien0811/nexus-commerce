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
	created, err := scanPayment(p.pool.QueryRow(ctx, `INSERT INTO payments (id,user_id,order_id,amount_cents,refunded_cents,currency,method,status,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (order_id) WHERE order_id <> '' DO NOTHING RETURNING `+paymentColumns,
		pay.ID, pay.UserID, pay.OrderID, pay.AmountCents, pay.RefundedCents, pay.Currency, pay.Method, pay.Status, pay.CreatedAt))
	if err == nil {
		return created, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, err
	}
	existing, err := scanPayment(p.pool.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE order_id=$1`, pay.OrderID))
	if err != nil {
		return Payment{}, err
	}
	if existing.UserID != pay.UserID || existing.AmountCents != pay.AmountCents || existing.Currency != pay.Currency || existing.Method != pay.Method {
		return Payment{}, errors.New("order payment request conflicts with existing payment")
	}
	return existing, nil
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

func (p *pgStore) RefundOnce(ctx context.Context, id, key string, amount int64) (Payment, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Payment{}, err
	}
	defer tx.Rollback(ctx)
	var recordedAmount int64
	err = tx.QueryRow(ctx, `SELECT amount_cents FROM payment_refunds WHERE payment_id=$1 AND idempotency_key=$2`, id, key).Scan(&recordedAmount)
	if err == nil {
		if recordedAmount != amount {
			return Payment{}, errors.New("refund idempotency key reused with a different amount")
		}
		pay, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE id=$1`, id))
		if err != nil {
			return Payment{}, err
		}
		return pay, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, err
	}
	pay, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE id=$1 FOR UPDATE`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, errNotFound
	}
	if err != nil {
		return Payment{}, err
	}
	err = tx.QueryRow(ctx, `SELECT amount_cents FROM payment_refunds WHERE payment_id=$1 AND idempotency_key=$2`, id, key).Scan(&recordedAmount)
	if err == nil {
		if recordedAmount != amount {
			return Payment{}, errors.New("refund idempotency key reused with a different amount")
		}
		pay, err := scanPayment(tx.QueryRow(ctx, `SELECT `+paymentColumns+` FROM payments WHERE id=$1`, id))
		if err != nil {
			return Payment{}, err
		}
		return pay, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Payment{}, err
	}
	if (pay.Status != "succeeded" && pay.Status != "partially_refunded") || amount <= 0 || amount > pay.AmountCents-pay.RefundedCents {
		return Payment{}, errors.New("payment cannot be refunded for the requested amount")
	}
	pay.RefundedCents += amount
	pay.Status = "partially_refunded"
	if pay.RefundedCents == pay.AmountCents {
		pay.Status = "refunded"
	}
	pay, err = scanPayment(tx.QueryRow(ctx, `UPDATE payments SET refunded_cents=$2,status=$3 WHERE id=$1 RETURNING `+paymentColumns, id, pay.RefundedCents, pay.Status))
	if err != nil {
		return Payment{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO payment_refunds(payment_id,idempotency_key,amount_cents,status) VALUES($1,$2,$3,$4)`, id, key, amount, pay.Status)
	if err != nil {
		return Payment{}, err
	}
	return pay, tx.Commit(ctx)
}
