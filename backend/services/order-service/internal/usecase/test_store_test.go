package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/nexus-commerce/backend/services/order-service/internal/domain"
)

type testOrderStore struct {
	orders map[string]Order
	sagas  map[string]Saga
	outbox map[string]domain.OutboxEvent
	keys   map[string]string
}

func (s *testOrderStore) init() {
	if s.orders == nil {
		s.orders = map[string]Order{}
	}
	if s.sagas == nil {
		s.sagas = map[string]Saga{}
	}
	if s.outbox == nil {
		s.outbox = map[string]domain.OutboxEvent{}
	}
	if s.keys == nil {
		s.keys = map[string]string{}
	}
}

func (s *testOrderStore) CreateOrder(_ context.Context, order Order) (Order, error) {
	s.init()
	s.orders[order.ID] = order
	return order, nil
}
func (s *testOrderStore) FindIdempotentOrder(_ context.Context, userID, key string) (Order, error) {
	s.init()
	id := s.keys[userID+"/"+key]
	if order, ok := s.orders[id]; ok {
		return order, nil
	}
	return Order{}, domain.ErrNotFound
}
func (s *testOrderStore) StartCheckout(_ context.Context, order Order, cartID, key string) (Order, bool, error) {
	s.init()
	if key != "" {
		if id := s.keys[order.UserID+"/"+key]; id != "" {
			return s.orders[id], true, nil
		}
		s.keys[order.UserID+"/"+key] = order.ID
	}
	order.Status, order.PaymentStatus = "pending", "pending"
	s.orders[order.ID] = order
	s.sagas[order.ID] = Saga{OrderID: order.ID, Kind: "checkout", Status: "running", Step: "reserve", CartID: cartID}
	return order, false, nil
}
func (s *testOrderStore) StartCancellation(ctx context.Context, id string) (Order, bool, error) {
	s.init()
	o, err := s.GetOrder(ctx, id)
	if err != nil {
		return Order{}, false, err
	}
	if o.Status == "cancelled" {
		return o, true, nil
	}
	if o.Status == "shipped" || o.Status == "delivered" || o.Status == "failed" || o.Status == "pending" {
		return Order{}, false, errors.New("order cannot be cancelled")
	}
	o.Status = "cancellation_pending"
	s.orders[id] = o
	s.sagas[id] = Saga{OrderID: id, Kind: "cancel", Status: "running", Step: "refund", PaymentID: o.PaymentID}
	return o, false, nil
}
func (s *testOrderStore) GetOrder(_ context.Context, id string) (Order, error) {
	order, ok := s.orders[id]
	if !ok {
		return Order{}, domain.ErrNotFound
	}
	return order, nil
}
func (s *testOrderStore) ListOrders(_ context.Context, filter ListFilter) ([]Order, int64, error) {
	items := make([]Order, 0, len(s.orders))
	for _, order := range s.orders {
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
func (s *testOrderStore) UpdateStatus(ctx context.Context, id, status string) (Order, error) {
	order, err := s.GetOrder(ctx, id)
	if err != nil {
		return Order{}, err
	}
	order.Status = status
	s.orders[id] = order
	return order, nil
}
func (s *testOrderStore) UpdatePaymentStatus(ctx context.Context, id, status string) (Order, error) {
	order, err := s.GetOrder(ctx, id)
	if err != nil {
		return Order{}, err
	}
	order.PaymentStatus = status
	s.orders[id] = order
	return order, nil
}
func (s *testOrderStore) UpdateStatusAndOutbox(ctx context.Context, id, status string) (Order, error) {
	o, err := s.UpdateStatus(ctx, id, status)
	if err != nil {
		return Order{}, err
	}
	return o, nil
}
func (s *testOrderStore) GetSaga(_ context.Context, id string) (Saga, error) {
	s.init()
	saga, ok := s.sagas[id]
	if !ok {
		return Saga{}, domain.ErrNotFound
	}
	return saga, nil
}
func (s *testOrderStore) ClaimSaga(_ context.Context, id string) (bool, error) {
	s.init()
	saga, ok := s.sagas[id]
	return ok && (saga.Status == "running" || saga.Status == "compensating"), nil
}
func (s *testOrderStore) ClaimNextSaga(_ context.Context) (Saga, bool, error) {
	s.init()
	for _, saga := range s.sagas {
		if saga.Status == "running" || saga.Status == "compensating" {
			return saga, true, nil
		}
	}
	return Saga{}, false, nil
}
func (s *testOrderStore) SaveSaga(_ context.Context, saga Saga, _ time.Time) error {
	s.sagas[saga.OrderID] = saga
	return nil
}
func (s *testOrderStore) FinishSaga(_ context.Context, saga Saga, orderStatus, paymentStatus, paymentID, subject string, data map[string]any) error {
	o := s.orders[saga.OrderID]
	o.Status, o.PaymentStatus, o.PaymentID = orderStatus, paymentStatus, paymentID
	s.orders[saga.OrderID] = o
	saga.Step = "done"
	s.sagas[saga.OrderID] = saga
	payload, _ := json.Marshal(map[string]any{"type": subject, "data": data})
	s.outbox[saga.OrderID+subject] = domain.OutboxEvent{ID: saga.OrderID + subject, Subject: subject, Payload: payload}
	return nil
}
func (s *testOrderStore) PendingOutbox(_ context.Context, _ int) ([]domain.OutboxEvent, error) {
	out := make([]domain.OutboxEvent, 0, len(s.outbox))
	for _, event := range s.outbox {
		out = append(out, event)
	}
	return out, nil
}
func (s *testOrderStore) MarkOutboxPublished(_ context.Context, id string) error {
	delete(s.outbox, id)
	return nil
}
func (s *testOrderStore) Stats(context.Context, int) (Stats, error) { return Stats{}, nil }
