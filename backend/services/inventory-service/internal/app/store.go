package app

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNotFound = errors.New("not found")

type Item struct {
	ProductID         string
	SKU               string
	Quantity          int32
	Reserved          int32
	LowStockThreshold int32
	UpdatedAt         time.Time
}

func (i Item) Available() int32 { return i.Quantity - i.Reserved }

func (i Item) Low() bool { return i.Available() <= i.LowStockThreshold }

type Store interface {
	Get(ctx context.Context, productID string) (Item, error)
	GetBatch(ctx context.Context, productIDs []string) ([]Item, error)
	Set(ctx context.Context, item Item) (Item, error)
	Reserve(ctx context.Context, productID string, qty int32) (Item, error)
	Release(ctx context.Context, productID string, qty int32) (Item, error)
	List(ctx context.Context, page, size int, lowOnly bool, query string) ([]Item, int64, error)
	LowStockCount(ctx context.Context) (int64, error)
	Delete(ctx context.Context, productID string) error
}

type memoryStore struct {
	mu    sync.RWMutex
	items map[string]Item
}

func NewMemoryStore() Store { return &memoryStore{items: map[string]Item{}} }

func (m *memoryStore) Get(_ context.Context, productID string) (Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	it, ok := m.items[productID]
	if !ok {
		return Item{}, errNotFound
	}
	return it, nil
}

func (m *memoryStore) GetBatch(_ context.Context, productIDs []string) ([]Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Item, 0, len(productIDs))
	for _, id := range productIDs {
		if it, ok := m.items[id]; ok {
			out = append(out, it)
		} else {
			out = append(out, Item{ProductID: id})
		}
	}
	return out, nil
}

func (m *memoryStore) Set(_ context.Context, item Item) (Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if item.Quantity < 0 {
		return Item{}, errors.New("quantity cannot be negative")
	}
	if item.LowStockThreshold == 0 {
		item.LowStockThreshold = 5
	}
	if existing, ok := m.items[item.ProductID]; ok {
		if item.Quantity < existing.Reserved {
			return Item{}, errors.New("quantity cannot be less than reserved")
		}
		item.Reserved = existing.Reserved
		if item.SKU == "" {
			item.SKU = existing.SKU
		}
	}
	item.UpdatedAt = time.Now().UTC()
	m.items[item.ProductID] = item
	return item, nil
}

func (m *memoryStore) Reserve(_ context.Context, productID string, qty int32) (Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[productID]
	if !ok || it.Available() < qty || qty <= 0 {
		return Item{}, errors.New("insufficient stock")
	}
	it.Reserved += qty
	it.UpdatedAt = time.Now().UTC()
	m.items[productID] = it
	return it, nil
}

func (m *memoryStore) Release(_ context.Context, productID string, qty int32) (Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.items[productID]
	if !ok {
		return Item{}, errNotFound
	}
	if qty > 0 {
		it.Reserved -= qty
		if it.Reserved < 0 {
			it.Reserved = 0
		}
	}
	it.UpdatedAt = time.Now().UTC()
	m.items[productID] = it
	return it, nil
}

func (m *memoryStore) List(_ context.Context, page, size int, lowOnly bool, query string) ([]Item, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(query))
	all := make([]Item, 0, len(m.items))
	for _, it := range m.items {
		if lowOnly && !it.Low() {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(it.SKU+" "+it.ProductID), q) {
			continue
		}
		all = append(all, it)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].SKU < all[j].SKU })
	total := int64(len(all))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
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

func (m *memoryStore) LowStockCount(_ context.Context) (int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var n int64
	for _, it := range m.items {
		if it.Low() {
			n++
		}
	}
	return n, nil
}

func (m *memoryStore) Delete(_ context.Context, productID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, productID)
	return nil
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

const itemColumns = `product_id, sku, quantity, reserved, low_stock_threshold, updated_at`

func scanItem(row interface{ Scan(...any) error }) (Item, error) {
	var it Item
	err := row.Scan(&it.ProductID, &it.SKU, &it.Quantity, &it.Reserved, &it.LowStockThreshold, &it.UpdatedAt)
	return it, err
}

func (p *pgStore) Get(ctx context.Context, productID string) (Item, error) {
	it, err := scanItem(p.pool.QueryRow(ctx, `SELECT `+itemColumns+` FROM inventory WHERE product_id=$1`, productID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, errNotFound
	}
	return it, err
}

func (p *pgStore) GetBatch(ctx context.Context, productIDs []string) ([]Item, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+itemColumns+` FROM inventory WHERE product_id = ANY($1)`, productIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := map[string]Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		found[it.ProductID] = it
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]Item, 0, len(productIDs))
	for _, id := range productIDs {
		if it, ok := found[id]; ok {
			out = append(out, it)
		} else {
			out = append(out, Item{ProductID: id})
		}
	}
	return out, nil
}

func (p *pgStore) Set(ctx context.Context, item Item) (Item, error) {
	if item.Quantity < 0 {
		return Item{}, errors.New("quantity cannot be negative")
	}
	if item.LowStockThreshold <= 0 {
		item.LowStockThreshold = 5
	}
	row := p.pool.QueryRow(ctx, `INSERT INTO inventory (product_id, sku, quantity, low_stock_threshold, updated_at)
		VALUES ($1,$2,$3,$4,NOW())
		ON CONFLICT (product_id) DO UPDATE SET
			sku = COALESCE(NULLIF(EXCLUDED.sku,''), inventory.sku),
			quantity = EXCLUDED.quantity,
			low_stock_threshold = EXCLUDED.low_stock_threshold,
			updated_at = NOW()
		WHERE inventory.reserved <= EXCLUDED.quantity
		RETURNING `+itemColumns, item.ProductID, item.SKU, item.Quantity, item.LowStockThreshold)
	it, err := scanItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, errors.New("quantity cannot be less than reserved")
	}
	return it, err
}

func (p *pgStore) Reserve(ctx context.Context, productID string, qty int32) (Item, error) {
	if qty <= 0 {
		return Item{}, errors.New("insufficient stock")
	}
	it, err := scanItem(p.pool.QueryRow(ctx, `UPDATE inventory SET reserved = reserved + $2, updated_at = NOW()
		WHERE product_id=$1 AND quantity - reserved >= $2 RETURNING `+itemColumns, productID, qty))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, errors.New("insufficient stock")
	}
	return it, err
}

func (p *pgStore) Release(ctx context.Context, productID string, qty int32) (Item, error) {
	if qty < 0 {
		qty = 0
	}
	it, err := scanItem(p.pool.QueryRow(ctx, `UPDATE inventory SET reserved = GREATEST(reserved - $2, 0), updated_at = NOW()
		WHERE product_id=$1 RETURNING `+itemColumns, productID, qty))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, errNotFound
	}
	return it, err
}

func (p *pgStore) List(ctx context.Context, page, size int, lowOnly bool, query string) ([]Item, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	if lowOnly {
		where = append(where, "quantity - reserved <= low_stock_threshold")
	}
	if q := strings.TrimSpace(query); q != "" {
		args = append(args, "%"+strings.ToLower(q)+"%")
		where = append(where, "(LOWER(sku) LIKE $1 OR LOWER(product_id) LIKE $1)")
	}
	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM inventory WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	args = append(args, size, (page-1)*size)
	rows, err := p.pool.Query(ctx, `SELECT `+itemColumns+` FROM inventory WHERE `+whereSQL+
		` ORDER BY sku ASC LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]Item, 0)
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, it)
	}
	return out, total, rows.Err()
}

func (p *pgStore) LowStockCount(ctx context.Context) (int64, error) {
	var n int64
	err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM inventory WHERE quantity - reserved <= low_stock_threshold`).Scan(&n)
	return n, err
}

func (p *pgStore) Delete(ctx context.Context, productID string) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM inventory WHERE product_id=$1`, productID)
	return err
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
