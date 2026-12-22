package usecase

import (
	"context"
	"errors"

	"github.com/nexus-commerce/backend/services/payment-service/internal/domain"
)

type testPaymentStore struct {
	payments map[string]Payment
	refunds  map[string]int64
}

func (s *testPaymentStore) init() {
	if s.payments == nil {
		s.payments = map[string]Payment{}
	}
	if s.refunds == nil {
		s.refunds = map[string]int64{}
	}
}

func (s *testPaymentStore) Create(_ context.Context, payment Payment) (Payment, error) {
	s.init()
	if payment.OrderID != "" {
		for _, existing := range s.payments {
			if existing.OrderID == payment.OrderID {
				return existing, nil
			}
		}
	}
	s.payments[payment.ID] = payment
	return payment, nil
}
func (s *testPaymentStore) Get(_ context.Context, id string) (Payment, error) {
	s.init()
	payment, ok := s.payments[id]
	if !ok {
		return Payment{}, domain.ErrNotFound
	}
	return payment, nil
}
func (s *testPaymentStore) UpdateRefund(ctx context.Context, id string, refunded int64, status string) (Payment, error) {
	payment, err := s.Get(ctx, id)
	if err != nil {
		return Payment{}, err
	}
	payment.RefundedCents, payment.Status = refunded, status
	s.payments[id] = payment
	return payment, nil
}
func (s *testPaymentStore) RefundOnce(ctx context.Context, id, key string, amount int64) (Payment, error) {
	s.init()
	pay, err := s.Get(ctx, id)
	if err != nil {
		return Payment{}, err
	}
	refundKey := id + "/" + key
	if previous, ok := s.refunds[refundKey]; ok {
		if previous != amount {
			return Payment{}, errors.New("idempotency key reused")
		}
		return pay, nil
	}
	if (pay.Status != "succeeded" && pay.Status != "partially_refunded") || amount <= 0 || amount > pay.AmountCents-pay.RefundedCents {
		return Payment{}, errors.New("invalid refund amount")
	}
	pay.RefundedCents += amount
	pay.Status = "partially_refunded"
	if pay.RefundedCents == pay.AmountCents {
		pay.Status = "refunded"
	}
	s.payments[id] = pay
	s.refunds[refundKey] = amount
	return pay, nil
}
