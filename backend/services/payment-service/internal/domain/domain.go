package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Payment struct {
	ID, UserID, OrderID string
	AmountCents         int64
	RefundedCents       int64
	Currency, Method    string
	Status              string
	CreatedAt           time.Time
}

type Repository interface {
	Create(context.Context, Payment) (Payment, error)
	Get(context.Context, string) (Payment, error)
	UpdateRefund(context.Context, string, int64, string) (Payment, error)
	RefundOnce(context.Context, string, string, int64) (Payment, error)
}
