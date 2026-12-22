package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/services/order-service/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Saga = domain.Saga

const sagaRetryDelay = 3 * time.Second

// RunSaga claims and advances one persisted checkout or cancellation saga.
func (s *OrderServer) RunSaga(ctx context.Context, orderID string) error {
	claimed, err := s.store.ClaimSaga(ctx, orderID)
	if err != nil || !claimed {
		return err
	}
	return s.runClaimedSaga(ctx, orderID)
}

func (s *OrderServer) runClaimedSaga(ctx context.Context, orderID string) error {
	for steps := 0; steps < 100; steps++ {
		saga, err := s.store.GetSaga(ctx, orderID)
		if err != nil {
			return err
		}
		order, err := s.store.GetOrder(ctx, orderID)
		if err != nil {
			return err
		}
		var nextErr error
		if saga.Kind == "cancel" {
			nextErr = s.advanceCancellation(ctx, saga, order)
		} else {
			nextErr = s.advanceCheckout(ctx, saga, order)
		}
		if nextErr != nil {
			saga.LastError = nextErr.Error()
			if saveErr := s.store.SaveSaga(ctx, saga, time.Now().Add(sagaRetryDelay)); saveErr != nil {
				return errors.Join(nextErr, saveErr)
			}
			return nextErr
		}
		if saga.Status == "completed" || saga.Status == "failed" {
			return nil
		}
	}
	return errors.New("saga exceeded synchronous step limit")
}

func (s *OrderServer) advanceCheckout(ctx context.Context, saga Saga, order Order) error {
	switch saga.Step {
	case "reserve":
		if saga.ItemIndex >= len(order.Items) {
			saga.Step = "charge"
			return s.store.SaveSaga(ctx, saga, time.Now())
		}
		item := order.Items[saga.ItemIndex]
		reserved, message, err := s.inventory.Reserve(ctx, item.ProductID, item.Quantity, order.ID)
		if err != nil {
			if code := status.Code(err); code == codes.FailedPrecondition || code == codes.InvalidArgument || code == codes.NotFound {
				saga.Status = "compensating"
				saga.Step = "compensate_refund"
				saga.FailureReason = err.Error()
				return s.store.SaveSaga(ctx, saga, time.Now())
			}
			return err
		}
		if !reserved {
			saga.Status = "compensating"
			saga.Step = "compensate_refund"
			saga.FailureReason = message
			if saga.FailureReason == "" {
				saga.FailureReason = "insufficient stock for " + item.Name
			}
			return s.store.SaveSaga(ctx, saga, time.Now())
		}
		saga.ItemIndex++
		return s.store.SaveSaga(ctx, saga, time.Now())
	case "charge":
		paymentID, paymentStatus, err := s.payment.Charge(ctx, order.UserID, order.ID, order.TotalCents, order.Currency, order.PaymentMethod)
		if err != nil {
			return err
		}
		if paymentStatus != "succeeded" {
			saga.Status = "compensating"
			saga.Step = "compensate_refund"
			saga.FailureReason = "payment was declined"
			return s.store.SaveSaga(ctx, saga, time.Now())
		}
		saga.PaymentID = paymentID
		saga.Step = "clear_cart"
		return s.store.SaveSaga(ctx, saga, time.Now())
	case "clear_cart":
		if err := s.cart.ClearCart(ctx, saga.CartID, order.UserID); err != nil {
			return err
		}
		saga.Status = "completed"
		return s.store.FinishSaga(ctx, saga, "paid", "paid", saga.PaymentID, "orders.created", map[string]any{
			"order_id": order.ID, "user_id": order.UserID, "user_email": order.UserEmail, "total_cents": order.TotalCents,
		})
	case "compensate_refund":
		if saga.PaymentID != "" {
			if err := s.payment.Refund(ctx, saga.PaymentID, order.TotalCents); err != nil {
				return err
			}
		}
		saga.Step = "compensate_release"
		return s.store.SaveSaga(ctx, saga, time.Now())
	case "compensate_release":
		if saga.ItemIndex > 0 {
			item := order.Items[saga.ItemIndex-1]
			if err := s.inventory.Release(ctx, item.ProductID, item.Quantity, order.ID); err != nil {
				return err
			}
			saga.ItemIndex--
			return s.store.SaveSaga(ctx, saga, time.Now())
		}
		saga.Status = "failed"
		paymentStatus := "failed"
		if saga.PaymentID != "" {
			paymentStatus = "refunded"
		}
		return s.store.FinishSaga(ctx, saga, "failed", paymentStatus, saga.PaymentID, "orders.status_changed", map[string]any{
			"order_id": order.ID, "user_id": order.UserID, "user_email": order.UserEmail, "status": "failed",
		})
	default:
		return errors.New("unknown checkout saga step: " + saga.Step)
	}
}

func (s *OrderServer) advanceCancellation(ctx context.Context, saga Saga, order Order) error {
	switch saga.Step {
	case "refund":
		if order.PaymentID != "" && order.PaymentStatus == "paid" {
			if err := s.payment.Refund(ctx, order.PaymentID, order.TotalCents); err != nil {
				return err
			}
			saga.PaymentID = order.PaymentID
		}
		saga.ItemIndex = len(order.Items)
		saga.Step = "release"
		return s.store.SaveSaga(ctx, saga, time.Now())
	case "release":
		if saga.ItemIndex > 0 {
			item := order.Items[saga.ItemIndex-1]
			if err := s.inventory.Release(ctx, item.ProductID, item.Quantity, order.ID); err != nil {
				return err
			}
			saga.ItemIndex--
			return s.store.SaveSaga(ctx, saga, time.Now())
		}
		saga.Status = "completed"
		paymentStatus := order.PaymentStatus
		if saga.PaymentID != "" {
			paymentStatus = "refunded"
		}
		return s.store.FinishSaga(ctx, saga, "cancelled", paymentStatus, saga.PaymentID, "orders.status_changed", map[string]any{
			"order_id": order.ID, "user_id": order.UserID, "user_email": order.UserEmail, "status": "cancelled",
		})
	default:
		return errors.New("unknown cancellation saga step: " + saga.Step)
	}
}

// RunWorker recovers due sagas and publishes the transactional outbox.
func (s *OrderServer) RunWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		for i := 0; i < 20; i++ {
			saga, ok, err := s.store.ClaimNextSaga(ctx)
			if err != nil || !ok {
				if err != nil && s.log != nil {
					s.log.Warn("saga_claim_failed", "error", err)
				}
				break
			}
			if err := s.runClaimedSaga(ctx, saga.OrderID); err != nil && s.log != nil {
				s.log.Warn("saga_step_deferred", "order_id", saga.OrderID, "error", err)
			}
		}
		s.publishOutbox(ctx)
	}
}

func (s *OrderServer) publishOutbox(ctx context.Context) {
	if s.bus == nil {
		return
	}
	durableBus, ok := s.bus.(interface{ Durable() bool })
	if !ok || !durableBus.Durable() {
		return
	}
	eventsToPublish, err := s.store.PendingOutbox(ctx, 100)
	if err != nil {
		if s.log != nil {
			s.log.Warn("outbox_read_failed", "error", err)
		}
		return
	}
	for _, outbox := range eventsToPublish {
		var payload struct {
			Data map[string]any `json:"data"`
		}
		if err := json.Unmarshal(outbox.Payload, &payload); err != nil {
			if s.log != nil {
				s.log.Error("outbox_decode_failed", "event_id", outbox.ID, "error", err)
			}
			continue
		}
		if err := s.bus.Publish(ctx, outbox.Subject, events.Event{ID: outbox.ID, Type: outbox.Subject, Data: payload.Data}); err != nil {
			if s.log != nil {
				s.log.Warn("outbox_publish_failed", "event_id", outbox.ID, "error", err)
			}
			continue
		}
		if err := s.store.MarkOutboxPublished(ctx, outbox.ID); err != nil && s.log != nil {
			s.log.Warn("outbox_mark_published_failed", "event_id", outbox.ID, "error", err)
		}
	}
}
