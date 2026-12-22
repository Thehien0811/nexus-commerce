package usecase

import (
	"context"
	"errors"
	"sync"
	"testing"

	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/events"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type captureBus struct {
	mu    sync.Mutex
	items []publishedEvent
}

type publishedEvent struct {
	subject string
	data    map[string]any
}

func (b *captureBus) Publish(_ context.Context, subject string, event events.Event) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, publishedEvent{subject: subject, data: event.Data})
	return nil
}
func (b *captureBus) Subscribe(string, string, events.Handler) error { return nil }
func (b *captureBus) Close()                                         {}
func (b *captureBus) count(subject string) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, it := range b.items {
		if it.subject == subject {
			n++
		}
	}
	return n
}

type fakeReservationGate struct {
	available    map[string]int32
	holds        map[string]int32
	invalidated  int
	reserveError error
}

func (g *fakeReservationGate) Reserve(_ context.Context, orderID, productID string, quantity, initial int32) (bool, error) {
	if g.reserveError != nil {
		return false, g.reserveError
	}
	if g.available == nil {
		g.available = map[string]int32{}
	}
	if g.holds == nil {
		g.holds = map[string]int32{}
	}
	if _, ok := g.available[productID]; !ok {
		g.available[productID] = initial
	}
	reservationKey := productID + "/" + orderID
	if prior, ok := g.holds[reservationKey]; ok {
		return prior == quantity, nil
	}
	if g.available[productID] < quantity {
		return false, nil
	}
	g.available[productID] -= quantity
	g.holds[reservationKey] = quantity
	return true, nil
}

func (g *fakeReservationGate) Release(_ context.Context, orderID, productID string, _ int32) error {
	key := productID + "/" + orderID
	if held, ok := g.holds[key]; ok {
		g.available[productID] += held
		delete(g.holds, key)
	}
	return nil
}

func (g *fakeReservationGate) Invalidate(_ context.Context, productID string) error {
	delete(g.available, productID)
	g.invalidated++
	return nil
}

func TestInventoryReserveReleaseAndLowStockEvent(t *testing.T) {
	store := testInventoryStore{}
	bus := &captureBus{}
	srv := NewInventoryServer(store, bus, nil, nil)
	ctx := context.Background()

	item, err := srv.SetStock(ctx, &inventoryv1.SetStockRequest{
		ProductId: "p1", Sku: "SKU-1", Quantity: 10, LowStockThreshold: 3,
	})
	if err != nil {
		t.Fatalf("set stock: %v", err)
	}
	if item.Available != 10 || item.Quantity != 10 || item.Reserved != 0 {
		t.Fatalf("unexpected item: %+v", item)
	}
	if bus.count("inventory.low") != 0 {
		t.Fatal("did not expect low stock event for healthy stock")
	}

	res, err := srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{ProductId: "p1", Quantity: 4, OrderId: "o1"})
	if err != nil || !res.Success || res.Available != 6 {
		t.Fatalf("reserve: %+v %v", res, err)
	}
	stored, _ := store.Get(ctx, "p1")
	if stored.Quantity != 10 || stored.Reserved != 4 || stored.Available() != 6 {
		t.Fatalf("reservation should not reduce quantity: %+v", stored)
	}

	res, err = srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{ProductId: "p1", Quantity: 4, OrderId: "o2"})
	if err != nil || !res.Success || res.Available != 2 {
		t.Fatalf("second reserve: %+v %v", res, err)
	}
	if bus.count("inventory.low") != 1 {
		t.Fatalf("expected low stock event after reservation, got %d", bus.count("inventory.low"))
	}

	short, err := srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{ProductId: "p1", Quantity: 10})
	if err != nil || short.Success {
		t.Fatalf("expected insufficient stock response, got %+v %v", short, err)
	}

	if _, err := srv.SetStock(ctx, &inventoryv1.SetStockRequest{ProductId: "p1", Quantity: 5}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected quantity below reserved to be rejected, got %v", err)
	}

	released, err := srv.ReleaseStock(ctx, &inventoryv1.ReleaseStockRequest{ProductId: "p1", Quantity: 8, OrderId: "o2"})
	if err != nil || !released.Success {
		t.Fatalf("release: %+v %v", released, err)
	}
	stored, _ = store.Get(ctx, "p1")
	if stored.Reserved != 0 || stored.Available() != 10 {
		t.Fatalf("expected fully released reservation, got %+v", stored)
	}

	if _, err := srv.DeleteStock(ctx, &inventoryv1.DeleteStockRequest{ProductId: "p1"}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := srv.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: "p1"}); status.Code(err) != codes.NotFound {
		t.Fatalf("expected not found after delete, got %v", err)
	}
}

func TestInventoryListAndLowStockCount(t *testing.T) {
	store := testInventoryStore{}
	srv := NewInventoryServer(store, nil, nil, nil)
	ctx := context.Background()
	_, _ = srv.SetStock(ctx, &inventoryv1.SetStockRequest{ProductId: "p1", Sku: "A-1", Quantity: 10, LowStockThreshold: 2})
	_, _ = srv.SetStock(ctx, &inventoryv1.SetStockRequest{ProductId: "p2", Sku: "B-2", Quantity: 1, LowStockThreshold: 2})

	count, err := srv.LowStockCount(ctx, &inventoryv1.LowStockCountRequest{})
	if err != nil || count.Count != 1 {
		t.Fatalf("low stock count: %+v %v", count, err)
	}
	list, err := srv.ListInventory(ctx, &inventoryv1.ListInventoryRequest{LowStockOnly: true})
	if err != nil || len(list.Items) != 1 || list.Items[0].ProductId != "p2" {
		t.Fatalf("low stock list: %+v %v", list, err)
	}
	search, err := srv.ListInventory(ctx, &inventoryv1.ListInventoryRequest{Query: "a-1"})
	if err != nil || len(search.Items) != 1 || search.Items[0].ProductId != "p1" {
		t.Fatalf("search list: %+v %v", search, err)
	}
}

func TestReserveUsesPostgresWhenRedisGateIsStaleOrUnavailable(t *testing.T) {
	ctx := context.Background()
	store := testInventoryStore{"p1": {ProductID: "p1", Quantity: 3}}
	gate := &fakeReservationGate{available: map[string]int32{"p1": 1}}
	srv := NewInventoryServer(store, nil, gate, nil)
	res, err := srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{OrderId: "o1", ProductId: "p1", Quantity: 2})
	if err != nil || !res.GetSuccess() || gate.invalidated != 1 {
		t.Fatalf("stale Redis denial should defer to PostgreSQL and invalidate cache: %+v err=%v invalidated=%d", res, err, gate.invalidated)
	}
	res, err = srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{OrderId: "o2", ProductId: "p1", Quantity: 2})
	if err != nil || res.GetSuccess() {
		t.Fatalf("PostgreSQL should reject an oversell after stale cache fallback: %+v err=%v", res, err)
	}

	store = testInventoryStore{"p2": {ProductID: "p2", Quantity: 4}}
	gate = &fakeReservationGate{reserveError: errors.New("redis unavailable")}
	srv = NewInventoryServer(store, nil, gate, nil)
	res, err = srv.ReserveStock(ctx, &inventoryv1.ReserveStockRequest{OrderId: "o3", ProductId: "p2", Quantity: 3})
	if err != nil || !res.GetSuccess() || gate.invalidated != 1 {
		t.Fatalf("Redis failure should use PostgreSQL: %+v err=%v invalidated=%d", res, err, gate.invalidated)
	}
}
