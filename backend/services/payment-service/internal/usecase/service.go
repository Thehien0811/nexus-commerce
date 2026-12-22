package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	"github.com/nexus-commerce/backend/pkg/ids"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// MockProviderDeclineAmountCents is the deterministic amount that the mock
// provider declines. It is intentionally far above demo order totals so normal
// checkout flows succeed while failure handling can still be exercised.
const MockProviderDeclineAmountCents int64 = 99999999

type PaymentServer struct {
	paymentv1.UnimplementedPaymentServiceServer
	store Store
}

func NewPaymentServer(store Store) *PaymentServer { return &PaymentServer{store: store} }

func toProto(p Payment) *paymentv1.Payment {
	return &paymentv1.Payment{
		Id: p.ID, UserId: p.UserID, OrderId: p.OrderID, AmountCents: p.AmountCents,
		Currency: p.Currency, Method: p.Method, Status: p.Status,
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func validMethod(m string) bool {
	switch m {
	case "card", "wallet", "cod":
		return true
	}
	return false
}

// Charge simulates a payment provider capture. The mock is deterministic:
// valid payment methods and positive amounts succeed, except the sentinel
// decline amount which is persisted as a failed payment and returned with a
// failed status so callers can exercise decline handling.
func (s *PaymentServer) Charge(ctx context.Context, req *paymentv1.ChargeRequest) (*paymentv1.ChargeResponse, error) {
	if req.GetAmountCents() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "amount must be positive")
	}
	method := strings.ToLower(strings.TrimSpace(req.GetMethod()))
	if method == "" {
		method = "card"
	}
	if !validMethod(method) {
		return nil, status.Error(codes.InvalidArgument, "unsupported payment method")
	}
	currency := strings.ToUpper(strings.TrimSpace(req.GetCurrency()))
	if currency == "" {
		currency = "USD"
	}
	payStatus, message := "succeeded", "payment captured"
	if req.GetAmountCents() == MockProviderDeclineAmountCents {
		payStatus, message = "failed", "payment declined by issuer"
	}
	pay, err := s.store.Create(ctx, Payment{
		ID: ids.New(), UserID: req.GetUserId(), OrderID: req.GetOrderId(), AmountCents: req.GetAmountCents(),
		Currency: currency, Method: method, Status: payStatus, CreatedAt: time.Now().UTC(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to record payment")
	}
	return &paymentv1.ChargeResponse{PaymentId: pay.ID, Status: pay.Status, Message: message}, nil
}

// Refund supports full and partial refunds of captured payments. Refunds are
// accumulated so double refunds and refunds above the captured amount are
// rejected, and the payment status reflects partial vs full refunds.
func (s *PaymentServer) Refund(ctx context.Context, req *paymentv1.RefundRequest) (*paymentv1.RefundResponse, error) {
	key := ids.New()
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("idempotency-key"); len(values) > 0 && strings.TrimSpace(values[0]) != "" {
			key = strings.TrimSpace(values[0])
		}
	}
	current, err := s.store.Get(ctx, req.GetPaymentId())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "payment not found")
		}
		return nil, status.Error(codes.Internal, "failed to load payment")
	}
	if current.Status == "succeeded" || current.Status == "partially_refunded" {
		remaining := current.AmountCents - current.RefundedCents
		if req.GetAmountCents() <= 0 || req.GetAmountCents() > remaining {
			return nil, status.Errorf(codes.InvalidArgument, "refund amount must be between 1 and %d", remaining)
		}
	}
	pay, err := s.store.RefundOnce(ctx, req.GetPaymentId(), key, req.GetAmountCents())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "payment not found")
		}
		return nil, status.Error(codes.FailedPrecondition, "payment cannot be refunded")
	}
	return &paymentv1.RefundResponse{Success: true, Status: pay.Status}, nil
}

func (s *PaymentServer) GetPayment(ctx context.Context, req *paymentv1.GetPaymentRequest) (*paymentv1.Payment, error) {
	pay, err := s.store.Get(ctx, req.GetPaymentId())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "payment not found")
		}
		return nil, status.Error(codes.Internal, "failed to load payment")
	}
	return toProto(pay), nil
}
