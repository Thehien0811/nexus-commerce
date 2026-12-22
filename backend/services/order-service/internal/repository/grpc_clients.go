package repository

import (
	"context"
	"errors"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/services/order-service/internal/usecase/ports"
	"google.golang.org/grpc/metadata"
)

type grpcCartClient struct{ c cartv1.CartServiceClient }

// NewGRPCCartClient adapts the generated cart client for order operations.
func NewGRPCCartClient(c cartv1.CartServiceClient) ports.CartClient {
	return grpcCartClient{c: c}
}

func (g grpcCartClient) GetCart(ctx context.Context, cartID, userID string) (*cartv1.Cart, error) {
	return g.c.GetCart(ctx, &cartv1.GetCartRequest{CartId: cartID, UserId: userID})
}
func (g grpcCartClient) ClearCart(ctx context.Context, cartID, userID string) error {
	_, err := g.c.ClearCart(ctx, &cartv1.ClearCartRequest{CartId: cartID, UserId: userID})
	return err
}

type grpcInventoryClient struct {
	c inventoryv1.InventoryServiceClient
}

// NewGRPCInventoryClient adapts the generated inventory client for orders.
func NewGRPCInventoryClient(c inventoryv1.InventoryServiceClient) ports.InventoryClient {
	return grpcInventoryClient{c: c}
}

func (g grpcInventoryClient) Reserve(ctx context.Context, productID string, qty int32, orderID string) (bool, string, error) {
	res, err := g.c.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{ProductId: productID, Quantity: qty, OrderId: orderID})
	if err != nil {
		return false, "", err
	}
	return res.GetSuccess(), res.GetMessage(), nil
}
func (g grpcInventoryClient) Release(ctx context.Context, productID string, qty int32, orderID string) error {
	res, err := g.c.ReleaseStock(ctx, &inventoryv1.ReleaseStockRequest{ProductId: productID, Quantity: qty, OrderId: orderID})
	if err == nil && !res.GetSuccess() {
		return errors.New("inventory release was not applied")
	}
	return err
}

type grpcPaymentClient struct {
	c paymentv1.PaymentServiceClient
}

// NewGRPCPaymentClient adapts the generated payment client for orders.
func NewGRPCPaymentClient(c paymentv1.PaymentServiceClient) ports.PaymentClient {
	return grpcPaymentClient{c: c}
}

func (g grpcPaymentClient) Charge(ctx context.Context, userID, orderID string, amountCents int64, currency, method string) (string, string, error) {
	res, err := g.c.Charge(ctx, &paymentv1.ChargeRequest{UserId: userID, OrderId: orderID, AmountCents: amountCents, Currency: currency, Method: method})
	if err != nil {
		return "", "", err
	}
	return res.GetPaymentId(), res.GetStatus(), nil
}
func (g grpcPaymentClient) Refund(ctx context.Context, paymentID string, amountCents int64) error {
	ctx = metadata.AppendToOutgoingContext(ctx, "idempotency-key", "order-cancel:"+paymentID)
	res, err := g.c.Refund(ctx, &paymentv1.RefundRequest{PaymentId: paymentID, AmountCents: amountCents})
	if err == nil && !res.GetSuccess() {
		return errors.New("payment refund was not applied")
	}
	return err
}

type grpcUserClient struct{ c userv1.UserServiceClient }

// NewGRPCUserClient adapts the generated user client for order operations.
func NewGRPCUserClient(c userv1.UserServiceClient) ports.UserClient {
	return grpcUserClient{c: c}
}

func (g grpcUserClient) GetAddress(ctx context.Context, userID, addressID string) (*orderv1.ShippingAddress, error) {
	a, err := g.c.GetAddress(ctx, &userv1.GetAddressRequest{UserId: userID, AddressId: addressID})
	if err != nil {
		return nil, err
	}
	return &orderv1.ShippingAddress{
		FullName: a.GetFullName(), Phone: a.GetPhone(), Line1: a.GetLine1(), Line2: a.GetLine2(),
		City: a.GetCity(), State: a.GetState(), PostalCode: a.GetPostalCode(), Country: a.GetCountry(),
	}, nil
}
