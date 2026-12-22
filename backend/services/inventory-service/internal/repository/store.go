package repository

import (
	"context"
	"errors"
	"github.com/nexus-commerce/backend/services/inventory-service/internal/domain"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Item = domain.Item
type Store = domain.Repository

var errNotFound = domain.ErrNotFound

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

func (p *pgStore) Reserve(ctx context.Context, orderID, productID string, qty int32) (Item, error) {
	if orderID == "" || qty <= 0 {
		return Item{}, errors.New("order id and positive quantity are required")
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Item{}, err
	}
	defer tx.Rollback(ctx)
	it, err := scanItem(tx.QueryRow(ctx, `SELECT `+itemColumns+` FROM inventory WHERE product_id=$1 FOR UPDATE`, productID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, errNotFound
	}
	if err != nil {
		return Item{}, err
	}
	var existingQty int32
	var reservationStatus string
	err = tx.QueryRow(ctx, `SELECT quantity,status FROM inventory_reservations WHERE order_id=$1 AND product_id=$2`, orderID, productID).Scan(&existingQty, &reservationStatus)
	if err == nil {
		if existingQty != qty || reservationStatus != "reserved" {
			return Item{}, domain.ErrReservationConflict
		}
		return it, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Item{}, err
	}
	if it.Available() < qty {
		return Item{}, domain.ErrInsufficientStock
	}
	it, err = scanItem(tx.QueryRow(ctx, `UPDATE inventory SET reserved=reserved+$2,updated_at=NOW() WHERE product_id=$1 RETURNING `+itemColumns, productID, qty))
	if err != nil {
		return Item{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO inventory_reservations(order_id,product_id,quantity,status) VALUES($1,$2,$3,'reserved')`, orderID, productID, qty)
	if err != nil {
		return Item{}, err
	}
	return it, tx.Commit(ctx)
}

func (p *pgStore) Release(ctx context.Context, orderID, productID string, qty int32) (Item, bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Item{}, false, err
	}
	defer tx.Rollback(ctx)
	it, err := scanItem(tx.QueryRow(ctx, `SELECT `+itemColumns+` FROM inventory WHERE product_id=$1 FOR UPDATE`, productID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Item{}, false, errNotFound
	}
	if err != nil {
		return Item{}, false, err
	}
	var reservedQty int32
	var status string
	err = tx.QueryRow(ctx, `SELECT quantity,status FROM inventory_reservations WHERE order_id=$1 AND product_id=$2 FOR UPDATE`, orderID, productID).Scan(&reservedQty, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, false, tx.Commit(ctx)
	}
	if err != nil {
		return Item{}, false, err
	}
	if status == "released" {
		return it, true, tx.Commit(ctx)
	}
	if qty != reservedQty {
		return Item{}, false, errors.New("release quantity does not match reservation")
	}
	it, err = scanItem(tx.QueryRow(ctx, `UPDATE inventory SET reserved=GREATEST(reserved-$2,0),updated_at=NOW() WHERE product_id=$1 RETURNING `+itemColumns, productID, reservedQty))
	if err != nil {
		return Item{}, false, err
	}
	_, err = tx.Exec(ctx, `UPDATE inventory_reservations SET status='released',updated_at=NOW() WHERE order_id=$1 AND product_id=$2`, orderID, productID)
	if err != nil {
		return Item{}, false, err
	}
	return it, true, tx.Commit(ctx)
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
