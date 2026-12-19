package usecase

import (
	"context"

	"github.com/nexus-commerce/backend/services/payment-service/internal/domain"
)

type testPaymentStore map[string]Payment

func (s testPaymentStore) Create(_ context.Context, payment Payment) (Payment, error) {
	s[payment.ID] = payment
	return payment, nil
}
func (s testPaymentStore) Get(_ context.Context, id string) (Payment, error) {
	payment, ok := s[id]
	if !ok {
		return Payment{}, domain.ErrNotFound
	}
	return payment, nil
}
func (s testPaymentStore) UpdateRefund(ctx context.Context, id string, refunded int64, status string) (Payment, error) {
	payment, err := s.Get(ctx, id)
	if err != nil {
		return Payment{}, err
	}
	payment.RefundedCents, payment.Status = refunded, status
	s[id] = payment
	return payment, nil
}
