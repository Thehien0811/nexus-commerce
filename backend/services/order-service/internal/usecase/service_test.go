package usecase

import (
	"context"
	"errors"
	"testing"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type fakeCart struct {
	cart    *cartv1.Cart
	cleared bool
}

func (f *fakeCart) GetCart(context.Context, string, string) (*cartv1.Cart, error) {
	return f.cart, nil
}
func (f *fakeCart) ClearCart(context.Context, string, string) error {
	f.cleared = true
	return nil
}

type fakeInventory struct {
	stock    map[string]int32
	released map[string]int32
}

func (f *fakeInventory) Reserve(_ context.Context, productID string, qty int32, _ string) (bool, string, error) {
	if f.stock[productID] < qty {
		return false, "insufficient stock", nil
	}
	f.stock[productID] -= qty
	return true, "", nil
}
func (f *fakeInventory) Release(_ context.Context, productID string, qty int32, _ string) error {
	if f.released == nil {
		f.released = map[string]int32{}
	}
	f.released[productID] += qty
	f.stock[productID] += qty
	return nil
}

type fakePayment struct {
	refunded bool
	charges  int
}

func (f *fakePayment) Charge(context.Context, string, string, int64, string, string) (string, string, error) {
	f.charges++
	return "pay_123", "succeeded", nil
}
func (f *fakePayment) Refund(context.Context, string, int64) error {
	f.refunded = true
	return nil
}

type fakeUsers struct{}

func (fakeUsers) GetAddress(context.Context, string, string) (*orderv1.ShippingAddress, error) {
	return &orderv1.ShippingAddress{
		FullName: "Ada Lovelace", Line1: "1 Analytical Way", City: "London", PostalCode: "SW1A 1AA", Country: "UK",
	}, nil
}

func TestCreateOrderReservesStockAndChargesPayment(t *testing.T) {
	cart := &fakeCart{cart: &cartv1.Cart{Id: "u1", Items: []*cartv1.CartItem{
		{ProductId: "p1", Name: "Headphones", Sku: "EL-1", PriceCents: 6000, Quantity: 2},
	}}}
	inv := &fakeInventory{stock: map[string]int32{"p1": 5}}
	pay := &fakePayment{}
	srv := NewOrderServer(&testOrderStore{}, cart, inv, pay, fakeUsers{}, nil, nil)
	ctx := context.Background()

	order, err := srv.CreateOrder(ctx, &orderv1.CreateOrderRequest{
		UserId: "u1", UserEmail: "ada@example.com", AddressId: "addr-1", PaymentMethod: "card",
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if order.Status != "paid" || order.TotalCents != 12000 || order.ShippingCents != 0 {
		t.Fatalf("unexpected totals: %+v", order)
	}
	if inv.stock["p1"] != 3 {
		t.Fatalf("expected stock 3, got %d", inv.stock["p1"])
	}
	if !cart.cleared {
		t.Fatal("expected cart to be cleared")
	}

	// Overselling is rejected and reserved stock is released.
	inv.stock["p1"] = 1
	cart.cart.Items[0].Quantity = 2
	if _, err := srv.CreateOrder(ctx, &orderv1.CreateOrderRequest{UserId: "u1", AddressId: "addr-1"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("expected failed precondition, got %v", err)
	}

	// Cancelling refunds payment and restocks inventory.
	cancelled, err := srv.UpdateOrderStatus(ctx, &orderv1.UpdateOrderStatusRequest{Id: order.Id, Status: "cancelled"})
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if cancelled.Status != "cancelled" || cancelled.PaymentStatus != "refunded" || !pay.refunded {
		t.Fatalf("expected refund on cancellation: %+v refunded=%v", cancelled, pay.refunded)
	}
	persisted, err := srv.store.GetOrder(ctx, order.Id)
	if err != nil || persisted.PaymentStatus != "refunded" {
		t.Fatalf("expected refunded payment status persisted, got %+v err=%v", persisted, err)
	}
	if inv.stock["p1"] != 3 {
		t.Fatalf("expected restocked inventory, got %d", inv.stock["p1"])
	}
}

func TestCheckoutIdempotencyReturnsExistingOrder(t *testing.T) {
	store := &testOrderStore{}
	cart := &fakeCart{cart: &cartv1.Cart{Id: "cart-1", Items: []*cartv1.CartItem{{ProductId: "p1", PriceCents: 1200, Quantity: 1}}}}
	pay := &fakePayment{}
	srv := NewOrderServer(store, cart, &fakeInventory{stock: map[string]int32{"p1": 2}}, pay, fakeUsers{}, nil, nil)
	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("idempotency-key", "checkout-abc"))
	req := &orderv1.CreateOrderRequest{UserId: "u1", CartId: "cart-1", ShippingAddress: &orderv1.ShippingAddress{
		FullName: "Ada", Line1: "1 Way", City: "London", PostalCode: "SW1", Country: "UK",
	}}
	first, err := srv.CreateOrder(ctx, req)
	if err != nil {
		t.Fatalf("first checkout: %v", err)
	}
	second, err := srv.CreateOrder(ctx, req)
	if err != nil {
		t.Fatalf("replayed checkout: %v", err)
	}
	if first.Id != second.Id || pay.charges != 1 {
		t.Fatalf("retry created duplicate work: first=%s second=%s charges=%d", first.Id, second.Id, pay.charges)
	}
}

type failingOrderStore struct{ Store }

func (failingOrderStore) StartCheckout(context.Context, Order, string, string) (Order, bool, error) {
	return Order{}, false, errors.New("database unavailable")
}

func TestCreateOrderFailsBeforeStartingSagaWhenPersistFails(t *testing.T) {
	cart := &fakeCart{cart: &cartv1.Cart{Id: "u1", Items: []*cartv1.CartItem{
		{ProductId: "p1", Name: "Headphones", Sku: "EL-1", PriceCents: 6000, Quantity: 2},
	}}}
	inv := &fakeInventory{stock: map[string]int32{"p1": 5}}
	pay := &fakePayment{}
	srv := NewOrderServer(failingOrderStore{Store: &testOrderStore{}}, cart, inv, pay, fakeUsers{}, nil, nil)

	_, err := srv.CreateOrder(context.Background(), &orderv1.CreateOrderRequest{
		UserId: "u1", AddressId: "addr-1", PaymentMethod: "card",
	})
	if status.Code(err) != codes.Internal {
		t.Fatalf("expected internal error, got %v", err)
	}
	if pay.refunded || pay.charges != 0 {
		t.Fatal("payment must not be touched when saga persistence fails")
	}
	if inv.stock["p1"] != 5 {
		t.Fatalf("expected stock to remain unchanged, got %d", inv.stock["p1"])
	}
	if cart.cleared {
		t.Fatal("cart must not be cleared when order persistence fails")
	}
}
