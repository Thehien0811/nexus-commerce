package app

import (
	"context"
	"testing"
	"time"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	"github.com/nexus-commerce/backend/pkg/kv"
)

type fakeCatalog struct{}

func (fakeCatalog) GetProduct(_ context.Context, id string) (ProductSnapshot, error) {
	return ProductSnapshot{ID: id, Name: "Test Product", Slug: "test-product", Price: 1299, SKU: "SKU-1"}, nil
}

type fakeInventory struct{ stock int32 }

func (f fakeInventory) GetAvailable(context.Context, string) (int32, error) { return f.stock, nil }

func TestCartLifecycle(t *testing.T) {
	srv := NewCartServer(kv.NewMemory(), fakeCatalog{}, fakeInventory{stock: 5})
	ctx := context.Background()
	req := func() *cartv1.GetCartRequest { return &cartv1.GetCartRequest{CartId: "guest-1"} }

	cart, err := srv.AddItem(ctx, &cartv1.AddItemRequest{CartId: "guest-1", ProductId: "p1", Quantity: 2})
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if cart.SubtotalCents != 2598 || cart.ItemCount != 2 || len(cart.Items) != 1 {
		t.Fatalf("unexpected cart: %+v", cart)
	}
	itemID := cart.Items[0].Id

	if _, err := srv.AddItem(ctx, &cartv1.AddItemRequest{CartId: "guest-1", ProductId: "p1", Quantity: 4}); err == nil {
		t.Fatal("expected stock validation error")
	}
	cart, err = srv.UpdateItem(ctx, &cartv1.UpdateItemRequest{CartId: "guest-1", ItemId: itemID, Quantity: 5})
	if err != nil || cart.ItemCount != 5 {
		t.Fatalf("update: %+v %v", cart, err)
	}
	cart, err = srv.RemoveItem(ctx, &cartv1.RemoveItemRequest{CartId: "guest-1", ItemId: itemID})
	if err != nil || len(cart.Items) != 0 || cart.SubtotalCents != 0 {
		t.Fatalf("remove: %+v %v", cart, err)
	}
	cart, err = srv.GetCart(ctx, req())
	if err != nil || cart.Id != "guest-1" {
		t.Fatalf("get: %+v %v", cart, err)
	}
	_ = time.Second
}

func TestGuestCartMigratesToUserCart(t *testing.T) {
	srv := NewCartServer(kv.NewMemory(), fakeCatalog{}, fakeInventory{stock: 10})
	ctx := context.Background()

	if _, err := srv.AddItem(ctx, &cartv1.AddItemRequest{CartId: "guest-1", ProductId: "p1", Quantity: 2}); err != nil {
		t.Fatalf("guest add: %v", err)
	}
	cart, err := srv.GetCart(ctx, &cartv1.GetCartRequest{CartId: "guest-1", UserId: "user-1"})
	if err != nil {
		t.Fatalf("migrated get: %v", err)
	}
	if cart.Id != "user-1" || cart.ItemCount != 2 || len(cart.Items) != 1 {
		t.Fatalf("expected migrated cart, got %+v", cart)
	}
	guest, err := srv.GetCart(ctx, &cartv1.GetCartRequest{CartId: "guest-1"})
	if err != nil {
		t.Fatalf("guest get: %v", err)
	}
	if len(guest.Items) != 0 {
		t.Fatalf("guest cart should be cleared, got %+v", guest)
	}
	cart, err = srv.AddItem(ctx, &cartv1.AddItemRequest{CartId: "guest-1", UserId: "user-1", ProductId: "p1", Quantity: 1})
	if err != nil || cart.ItemCount != 3 {
		t.Fatalf("user add after merge: %+v %v", cart, err)
	}
}
