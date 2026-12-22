package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/nexus-commerce/backend/services/inventory-service/internal/domain"
)

type testInventoryStore map[string]Item

func (s testInventoryStore) Get(_ context.Context, id string) (Item, error) {
	item, ok := s[id]
	if !ok {
		return Item{}, domain.ErrNotFound
	}
	return item, nil
}
func (s testInventoryStore) GetBatch(ctx context.Context, ids []string) ([]Item, error) {
	items := make([]Item, 0, len(ids))
	for _, id := range ids {
		if item, err := s.Get(ctx, id); err == nil {
			items = append(items, item)
		}
	}
	return items, nil
}
func (s testInventoryStore) Set(_ context.Context, item Item) (Item, error) {
	if existing, ok := s[item.ProductID]; ok {
		if item.Quantity < existing.Reserved {
			return Item{}, errors.New("quantity cannot be less than reserved stock")
		}
		item.Reserved = existing.Reserved
	}
	s[item.ProductID] = item
	return item, nil
}
func (s testInventoryStore) Reserve(ctx context.Context, orderID, id string, qty int32) (Item, error) {
	item, err := s.Get(ctx, id)
	if err != nil {
		return Item{}, err
	}
	if item.Available() < qty {
		return Item{}, domain.ErrInsufficientStock
	}
	item.Reserved += qty
	s[id] = item
	return item, nil
}
func (s testInventoryStore) Release(ctx context.Context, orderID, id string, qty int32) (Item, bool, error) {
	item, err := s.Get(ctx, id)
	if err != nil {
		return Item{}, false, err
	}
	item.Reserved -= qty
	if item.Reserved < 0 {
		item.Reserved = 0
	}
	s[id] = item
	return item, true, nil
}
func (s testInventoryStore) List(_ context.Context, page, size int, lowOnly bool, query string) ([]Item, int64, error) {
	all := make([]Item, 0, len(s))
	for _, item := range s {
		if lowOnly && !item.Low() || query != "" && !strings.Contains(strings.ToLower(item.SKU), strings.ToLower(query)) {
			continue
		}
		all = append(all, item)
	}
	total := int64(len(all))
	start := (page - 1) * size
	if start >= len(all) {
		return []Item{}, total, nil
	}
	end := start + size
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}
func (s testInventoryStore) LowStockCount(_ context.Context) (int64, error) {
	var count int64
	for _, item := range s {
		if item.Low() {
			count++
		}
	}
	return count, nil
}
func (s testInventoryStore) Delete(_ context.Context, id string) error {
	delete(s, id)
	return nil
}
