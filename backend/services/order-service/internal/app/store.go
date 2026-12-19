package app

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNotFound = errors.New("not found")

type ShippingAddress struct {
	FullName   string
	Phone      string
	Line1      string
	Line2      string
	City       string
	State      string
	PostalCode string
	Country    string
}

type OrderItem struct {
	ID             string
	ProductID      string
	Name           string
	SKU            string
	PriceCents     int64
	Quantity       int32
	LineTotalCents int64
}

type Order struct {
	ID            string
	UserID        string
	UserEmail     string
	Status        string
	PaymentStatus string
	PaymentID     string
	PaymentMethod string
	SubtotalCents int64
	ShippingCents int64
	TotalCents    int64
	Currency      string
	Shipping      ShippingAddress
	Items         []OrderItem
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ListFilter struct {
	UserID   string
	IsAdmin  bool
	Status   string
	Page     int
	PageSize int
}

type DayStat struct {
	Date         string
	RevenueCents int64
	OrdersCount  int64
}

type Stats struct {
	TotalRevenueCents int64
	OrdersCount       int64
	SalesByDay        []DayStat
}

type Store interface {
	CreateOrder(ctx context.Context, o Order) (Order, error)
	GetOrder(ctx context.Context, id string) (Order, error)
	ListOrders(ctx context.Context, f ListFilter) ([]Order, int64, error)
	UpdateStatus(ctx context.Context, id, status string) (Order, error)
	UpdatePaymentStatus(ctx context.Context, id, status string) (Order, error)
	Stats(ctx context.Context, days int) (Stats, error)
}

type memoryStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryStore() Store { return &memoryStore{orders: map[string]Order{}} }

func (m *memoryStore) CreateOrder(_ context.Context, o Order) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	m.orders[o.ID] = o
	return o, nil
}

func (m *memoryStore) GetOrder(_ context.Context, id string) (Order, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.orders[id]
	if !ok {
		return Order{}, errNotFound
	}
	return o, nil
}

func (m *memoryStore) ListOrders(_ context.Context, f ListFilter) ([]Order, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	all := make([]Order, 0)
	for _, o := range m.orders {
		if !f.IsAdmin && o.UserID != f.UserID {
			continue
		}
		if f.Status != "" && o.Status != f.Status {
			continue
		}
		all = append(all, o)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	total := int64(len(all))
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 10
	}
	start := (f.Page - 1) * f.PageSize
	if start >= len(all) {
		return []Order{}, total, nil
	}
	end := start + f.PageSize
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], total, nil
}

func (m *memoryStore) UpdateStatus(_ context.Context, id, status string) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[id]
	if !ok {
		return Order{}, errNotFound
	}
	o.Status = status
	o.UpdatedAt = time.Now().UTC()
	m.orders[id] = o
	return o, nil
}

func (m *memoryStore) UpdatePaymentStatus(_ context.Context, id, status string) (Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.orders[id]
	if !ok {
		return Order{}, errNotFound
	}
	o.PaymentStatus = status
	o.UpdatedAt = time.Now().UTC()
	m.orders[id] = o
	return o, nil
}

func (m *memoryStore) Stats(_ context.Context, days int) (Stats, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var st Stats
	byDay := map[string]*DayStat{}
	for _, o := range m.orders {
		if o.Status == "cancelled" {
			continue
		}
		st.TotalRevenueCents += o.TotalCents
		st.OrdersCount++
		d := o.CreatedAt.UTC().Format("2006-01-02")
		if byDay[d] == nil {
			byDay[d] = &DayStat{Date: d}
		}
		byDay[d].RevenueCents += o.TotalCents
		byDay[d].OrdersCount++
	}
	st.SalesByDay = fillDays(byDay, days)
	return st, nil
}

func fillDays(byDay map[string]*DayStat, days int) []DayStat {
	if days <= 0 || days > 90 {
		days = 14
	}
	now := time.Now().UTC()
	out := make([]DayStat, 0, days)
	for i := days - 1; i >= 0; i-- {
		d := now.AddDate(0, 0, -i).Format("2006-01-02")
		if stat, ok := byDay[d]; ok {
			out = append(out, *stat)
		} else {
			out = append(out, DayStat{Date: d})
		}
	}
	return out
}

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

func (p *pgStore) CreateOrder(ctx context.Context, o Order) (Order, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	now := time.Now().UTC()
	o.CreatedAt, o.UpdatedAt = now, now
	_, err = tx.Exec(ctx, `INSERT INTO orders (id,user_id,user_email,status,payment_status,payment_id,payment_method,subtotal_cents,shipping_cents,total_cents,currency,
		addr_full_name,addr_phone,addr_line1,addr_line2,addr_city,addr_state,addr_postal_code,addr_country,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`,
		o.ID, o.UserID, o.UserEmail, o.Status, o.PaymentStatus, o.PaymentID, o.PaymentMethod, o.SubtotalCents, o.ShippingCents, o.TotalCents, o.Currency,
		o.Shipping.FullName, o.Shipping.Phone, o.Shipping.Line1, o.Shipping.Line2, o.Shipping.City, o.Shipping.State, o.Shipping.PostalCode, o.Shipping.Country, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return Order{}, err
	}
	for _, it := range o.Items {
		_, err := tx.Exec(ctx, `INSERT INTO order_items (id,order_id,product_id,name,sku,price_cents,quantity,line_total_cents) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			it.ID, o.ID, it.ProductID, it.Name, it.SKU, it.PriceCents, it.Quantity, it.LineTotalCents)
		if err != nil {
			return Order{}, err
		}
	}
	return o, tx.Commit(ctx)
}

const orderColumns = `id,user_id,user_email,status,payment_status,payment_id,payment_method,subtotal_cents,shipping_cents,total_cents,currency,
	addr_full_name,addr_phone,addr_line1,addr_line2,addr_city,addr_state,addr_postal_code,addr_country,created_at,updated_at`

func scanOrder(row interface{ Scan(...any) error }) (Order, error) {
	var o Order
	var sh ShippingAddress
	err := row.Scan(&o.ID, &o.UserID, &o.UserEmail, &o.Status, &o.PaymentStatus, &o.PaymentID, &o.PaymentMethod,
		&o.SubtotalCents, &o.ShippingCents, &o.TotalCents, &o.Currency,
		&sh.FullName, &sh.Phone, &sh.Line1, &sh.Line2, &sh.City, &sh.State, &sh.PostalCode, &sh.Country,
		&o.CreatedAt, &o.UpdatedAt)
	o.Shipping = sh
	return o, err
}

func (p *pgStore) loadItems(ctx context.Context, orders []Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]string, len(orders))
	idx := make(map[string]int, len(orders))
	for i, o := range orders {
		ids[i] = o.ID
		idx[o.ID] = i
		orders[i].Items = []OrderItem{}
	}
	rows, err := p.pool.Query(ctx, `SELECT id,order_id,product_id,name,sku,price_cents,quantity,line_total_cents FROM order_items WHERE order_id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var it OrderItem
		var orderID string
		if err := rows.Scan(&it.ID, &orderID, &it.ProductID, &it.Name, &it.SKU, &it.PriceCents, &it.Quantity, &it.LineTotalCents); err != nil {
			return err
		}
		if i, ok := idx[orderID]; ok {
			orders[i].Items = append(orders[i].Items, it)
		}
	}
	return rows.Err()
}

func (p *pgStore) GetOrder(ctx context.Context, id string) (Order, error) {
	o, err := scanOrder(p.pool.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id=$1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, errNotFound
	}
	if err != nil {
		return Order{}, err
	}
	list := []Order{o}
	if err := p.loadItems(ctx, list); err != nil {
		return Order{}, err
	}
	return list[0], nil
}

func (p *pgStore) ListOrders(ctx context.Context, f ListFilter) ([]Order, int64, error) {
	where := []string{"1=1"}
	args := []any{}
	if !f.IsAdmin {
		args = append(args, f.UserID)
		where = append(where, "user_id=$"+itoa(len(args)))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, "status=$"+itoa(len(args)))
	}
	whereSQL := joinAnd(where)
	var total int64
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM orders WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 10
	}
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	rows, err := p.pool.Query(ctx, `SELECT `+orderColumns+` FROM orders WHERE `+whereSQL+
		` ORDER BY created_at DESC LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]Order, 0)
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if err := p.loadItems(ctx, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (p *pgStore) UpdateStatus(ctx context.Context, id, status string) (Order, error) {
	tag, err := p.pool.Exec(ctx, `UPDATE orders SET status=$2, updated_at=NOW() WHERE id=$1`, id, status)
	if err != nil {
		return Order{}, err
	}
	if tag.RowsAffected() == 0 {
		return Order{}, errNotFound
	}
	return p.GetOrder(ctx, id)
}

func (p *pgStore) UpdatePaymentStatus(ctx context.Context, id, status string) (Order, error) {
	tag, err := p.pool.Exec(ctx, `UPDATE orders SET payment_status=$2, updated_at=NOW() WHERE id=$1`, id, status)
	if err != nil {
		return Order{}, err
	}
	if tag.RowsAffected() == 0 {
		return Order{}, errNotFound
	}
	return p.GetOrder(ctx, id)
}

func (p *pgStore) Stats(ctx context.Context, days int) (Stats, error) {
	var st Stats
	if err := p.pool.QueryRow(ctx, `SELECT COALESCE(SUM(total_cents),0), COUNT(*) FROM orders WHERE status <> 'cancelled'`).
		Scan(&st.TotalRevenueCents, &st.OrdersCount); err != nil {
		return st, err
	}
	if days <= 0 || days > 90 {
		days = 14
	}
	rows, err := p.pool.Query(ctx, `SELECT TO_CHAR(created_at AT TIME ZONE 'UTC','YYYY-MM-DD'), COALESCE(SUM(total_cents),0), COUNT(*)
		FROM orders WHERE status <> 'cancelled' AND created_at >= NOW() - ($1 * INTERVAL '1 day')
		GROUP BY 1 ORDER BY 1`, days)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	byDay := map[string]*DayStat{}
	for rows.Next() {
		var d DayStat
		if err := rows.Scan(&d.Date, &d.RevenueCents, &d.OrdersCount); err != nil {
			return st, err
		}
		copyD := d
		byDay[d.Date] = &copyD
	}
	if err := rows.Err(); err != nil {
		return st, err
	}
	st.SalesByDay = fillDays(byDay, days)
	return st, nil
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

func joinAnd(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " AND "
		}
		out += p
	}
	return out
}
