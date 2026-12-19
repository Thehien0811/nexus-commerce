package usecase

import (
	"context"
	"strings"

	"github.com/nexus-commerce/backend/services/order-service/internal/domain"
)

type testOrderStore map[string]Order

func (s testOrderStore) CreateOrder(_ context.Context, order Order) (Order, error) {
	s[order.ID] = order
	return order, nil
}
func (s testOrderStore) GetOrder(_ context.Context, id string) (Order, error) {
	order, ok := s[id]
	if !ok {
		return Order{}, domain.ErrNotFound
	}
	return order, nil
}
func (s testOrderStore) ListOrders(_ context.Context, filter ListFilter) ([]Order, int64, error) {
	items := make([]Order, 0, len(s))
	for _, order := range s {
		if !filter.IsAdmin && order.UserID != filter.UserID || filter.Status != "" && !strings.EqualFold(order.Status, filter.Status) {
			continue
		}
		items = append(items, order)
	}
	total := int64(len(items))
	start := (filter.Page - 1) * filter.PageSize
	if start >= len(items) {
		return []Order{}, total, nil
	}
	end := start + filter.PageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], total, nil
}
func (s testOrderStore) UpdateStatus(ctx context.Context, id, status string) (Order, error) {
	order, err := s.GetOrder(ctx, id)
	if err != nil {
		return Order{}, err
	}
	order.Status = status
	s[id] = order
	return order, nil
}
func (s testOrderStore) UpdatePaymentStatus(ctx context.Context, id, status string) (Order, error) {
	order, err := s.GetOrder(ctx, id)
	if err != nil {
		return Order{}, err
	}
	order.PaymentStatus = status
	s[id] = order
	return order, nil
}
func (s testOrderStore) Stats(context.Context, int) (Stats, error) { return Stats{}, nil }
