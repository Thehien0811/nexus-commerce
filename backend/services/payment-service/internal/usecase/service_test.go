package usecase

import (
	"context"
	"testing"

	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestChargeSuccessAndDecline(t *testing.T) {
	srv := NewPaymentServer(&testPaymentStore{})
	ctx := context.Background()

	res, err := srv.Charge(ctx, &paymentv1.ChargeRequest{
		UserId: "u1", OrderId: "o1", AmountCents: 12000, Currency: "usd", Method: "CARD",
	})
	if err != nil {
		t.Fatalf("charge: %v", err)
	}
	if res.Status != "succeeded" || res.PaymentId == "" {
		t.Fatalf("unexpected charge response: %+v", res)
	}
	pay, err := srv.GetPayment(ctx, &paymentv1.GetPaymentRequest{PaymentId: res.PaymentId})
	if err != nil {
		t.Fatalf("get payment: %v", err)
	}
	if pay.Status != "succeeded" || pay.Currency != "USD" || pay.Method != "card" {
		t.Fatalf("unexpected payment: %+v", pay)
	}

	declined, err := srv.Charge(ctx, &paymentv1.ChargeRequest{
		UserId: "u1", OrderId: "o2", AmountCents: MockProviderDeclineAmountCents, Method: "card",
	})
	if err != nil {
		t.Fatalf("declined charge should return a response: %v", err)
	}
	if declined.Status != "failed" || declined.Message != "payment declined by issuer" {
		t.Fatalf("unexpected decline response: %+v", declined)
	}
	stored, err := srv.GetPayment(ctx, &paymentv1.GetPaymentRequest{PaymentId: declined.PaymentId})
	if err != nil || stored.Status != "failed" {
		t.Fatalf("expected persisted failed payment, got %+v err=%v", stored, err)
	}

	if _, err := srv.Charge(ctx, &paymentv1.ChargeRequest{AmountCents: 0}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid amount, got %v", err)
	}
	if _, err := srv.Charge(ctx, &paymentv1.ChargeRequest{AmountCents: 100, Method: "crypto"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid method, got %v", err)
	}
}

func TestRefundPartialAndFull(t *testing.T) {
	srv := NewPaymentServer(&testPaymentStore{})
	ctx := context.Background()

	charged, err := srv.Charge(ctx, &paymentv1.ChargeRequest{AmountCents: 10000, Method: "wallet"})
	if err != nil {
		t.Fatalf("charge: %v", err)
	}
	paymentID := charged.PaymentId

	partial, err := srv.Refund(ctx, &paymentv1.RefundRequest{PaymentId: paymentID, AmountCents: 4000})
	if err != nil {
		t.Fatalf("partial refund: %v", err)
	}
	if !partial.Success || partial.Status != "partially_refunded" {
		t.Fatalf("unexpected partial refund: %+v", partial)
	}
	if _, err := srv.Refund(ctx, &paymentv1.RefundRequest{PaymentId: paymentID, AmountCents: 7000}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid refund above remaining amount, got %v", err)
	}
	final, err := srv.Refund(ctx, &paymentv1.RefundRequest{PaymentId: paymentID, AmountCents: 6000})
	if err != nil {
		t.Fatalf("final refund: %v", err)
	}
	if final.Status != "refunded" {
		t.Fatalf("expected fully refunded, got %+v", final)
	}
	if _, err := srv.Refund(ctx, &paymentv1.RefundRequest{PaymentId: paymentID, AmountCents: 1}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected double refund to fail, got %v", err)
	}
	pay, _ := srv.GetPayment(ctx, &paymentv1.GetPaymentRequest{PaymentId: paymentID})
	if pay.Status != "refunded" {
		t.Fatalf("expected status refunded, got %+v", pay)
	}

	declined, err := srv.Charge(ctx, &paymentv1.ChargeRequest{AmountCents: MockProviderDeclineAmountCents})
	if err != nil {
		t.Fatalf("decline charge: %v", err)
	}
	if _, err := srv.Refund(ctx, &paymentv1.RefundRequest{PaymentId: declined.PaymentId, AmountCents: 100}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("failed payment must not be refundable, got %v", err)
	}
	if _, err := srv.GetPayment(ctx, &paymentv1.GetPaymentRequest{PaymentId: "missing"}); status.Code(err) != codes.NotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}
