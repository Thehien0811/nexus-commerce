package repository

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/nexus-commerce/backend/services/order-service/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nexus-commerce/backend/pkg/ids"
)

type ShippingAddress = domain.ShippingAddress
type OrderItem = domain.OrderItem
type Order = domain.Order
type ListFilter = domain.ListFilter
type DayStat = domain.DayStat
type Stats = domain.Stats
type Saga = domain.Saga
type OutboxEvent = domain.OutboxEvent
type Store = domain.Repository

var errNotFound = domain.ErrNotFound

func fillDays(byDay map[string]*DayStat, days int) []DayStat {
	if days <= 0 || days > 90 {
		days = 14
	}
	now := time.Now().UTC()
	out := make([]DayStat, 0, days)
	for i := days - 1; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		if stat, ok := byDay[date]; ok {
			out = append(out, *stat)
		} else {
			out = append(out, DayStat{Date: date})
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

func (p *pgStore) FindIdempotentOrder(ctx context.Context, userID, key string) (Order, error) {
	var id string
	err := p.pool.QueryRow(ctx, `SELECT id FROM orders WHERE user_id=$1 AND idempotency_key=$2`, userID, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, errNotFound
	}
	if err != nil {
		return Order{}, err
	}
	return p.GetOrder(ctx, id)
}

func (p *pgStore) StartCheckout(ctx context.Context, o Order, cartID, idempotencyKey string) (Order, bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Order{}, false, err
	}
	defer tx.Rollback(ctx)
	if idempotencyKey != "" {
		var existingID string
		err := tx.QueryRow(ctx, `SELECT id FROM orders WHERE user_id=$1 AND idempotency_key=$2`, o.UserID, idempotencyKey).Scan(&existingID)
		if err == nil {
			if err := tx.Commit(ctx); err != nil {
				return Order{}, false, err
			}
			existing, err := p.GetOrder(ctx, existingID)
			return existing, true, err
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Order{}, false, err
		}
	}
	now := time.Now().UTC()
	o.CreatedAt, o.UpdatedAt = now, now
	o.Status, o.PaymentStatus = "pending", "pending"
	_, err = tx.Exec(ctx, `INSERT INTO orders (id,user_id,user_email,status,payment_status,payment_id,payment_method,subtotal_cents,shipping_cents,total_cents,currency,
		addr_full_name,addr_phone,addr_line1,addr_line2,addr_city,addr_state,addr_postal_code,addr_country,idempotency_key,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,'',$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		ON CONFLICT (user_id,idempotency_key) WHERE idempotency_key <> '' DO NOTHING`,
		o.ID, o.UserID, o.UserEmail, o.Status, o.PaymentStatus, o.PaymentMethod, o.SubtotalCents, o.ShippingCents, o.TotalCents, o.Currency,
		o.Shipping.FullName, o.Shipping.Phone, o.Shipping.Line1, o.Shipping.Line2, o.Shipping.City, o.Shipping.State, o.Shipping.PostalCode, o.Shipping.Country,
		idempotencyKey, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return Order{}, false, err
	}
	var insertedID string
	if err := tx.QueryRow(ctx, `SELECT id FROM orders WHERE user_id=$1 AND idempotency_key=$2`, o.UserID, idempotencyKey).Scan(&insertedID); idempotencyKey != "" && err == nil && insertedID != o.ID {
		if err := tx.Commit(ctx); err != nil {
			return Order{}, false, err
		}
		existing, err := p.GetOrder(ctx, insertedID)
		return existing, true, err
	}
	if idempotencyKey != "" && insertedID != o.ID {
		return Order{}, false, errors.New("failed to create idempotent order")
	}
	for _, it := range o.Items {
		_, err = tx.Exec(ctx, `INSERT INTO order_items (id,order_id,product_id,name,sku,price_cents,quantity,line_total_cents) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			it.ID, o.ID, it.ProductID, it.Name, it.SKU, it.PriceCents, it.Quantity, it.LineTotalCents)
		if err != nil {
			return Order{}, false, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO order_sagas (order_id,kind,status,step,item_index,cart_id) VALUES ($1,'checkout','running','reserve',0,$2)`, o.ID, cartID)
	if err != nil {
		return Order{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, false, err
	}
	return o, false, nil
}

func (p *pgStore) StartCancellation(ctx context.Context, id string) (Order, bool, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Order{}, false, err
	}
	defer tx.Rollback(ctx)
	o, err := scanOrder(tx.QueryRow(ctx, `SELECT `+orderColumns+` FROM orders WHERE id=$1 FOR UPDATE`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, false, errNotFound
	}
	if err != nil {
		return Order{}, false, err
	}
	if o.Status == "cancelled" {
		return o, true, tx.Commit(ctx)
	}
	if o.Status == "pending" || o.Status == "shipped" || o.Status == "delivered" || o.Status == "failed" {
		return Order{}, false, errors.New("order cannot be cancelled in its current status")
	}
	var kind, sagaStatus string
	err = tx.QueryRow(ctx, `SELECT kind,status FROM order_sagas WHERE order_id=$1`, id).Scan(&kind, &sagaStatus)
	if err == nil && kind == "cancel" && (sagaStatus == "running" || sagaStatus == "compensating") {
		if err := tx.Commit(ctx); err != nil {
			return Order{}, false, err
		}
		o, err := p.GetOrder(ctx, id)
		return o, true, err
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Order{}, false, err
	}
	_, err = tx.Exec(ctx, `UPDATE orders SET status='cancellation_pending',updated_at=NOW() WHERE id=$1`, id)
	if err != nil {
		return Order{}, false, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO order_sagas(order_id,kind,status,step,item_index,payment_id)
		VALUES($1,'cancel','running','refund',0,$2)
		ON CONFLICT(order_id) DO UPDATE SET kind='cancel',status='running',step='refund',item_index=0,payment_id=EXCLUDED.payment_id,
		failure_reason='',last_error='',next_attempt_at=NOW(),locked_until=NULL,updated_at=NOW()`, id, o.PaymentID)
	if err != nil {
		return Order{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, false, err
	}
	o, err = p.GetOrder(ctx, id)
	return o, false, err
}

func (p *pgStore) GetSaga(ctx context.Context, id string) (Saga, error) {
	var s Saga
	err := p.pool.QueryRow(ctx, `SELECT order_id,kind,status,step,item_index,payment_id,failure_reason,cart_id,last_error
		FROM order_sagas WHERE order_id=$1`, id).Scan(&s.OrderID, &s.Kind, &s.Status, &s.Step, &s.ItemIndex, &s.PaymentID, &s.FailureReason, &s.CartID, &s.LastError)
	if errors.Is(err, pgx.ErrNoRows) {
		return Saga{}, errNotFound
	}
	return s, err
}

func (p *pgStore) ClaimSaga(ctx context.Context, id string) (bool, error) {
	tag, err := p.pool.Exec(ctx, `UPDATE order_sagas SET locked_until=NOW()+INTERVAL '60 seconds', updated_at=NOW()
		WHERE order_id=$1 AND status IN ('running','compensating') AND next_attempt_at<=NOW()
		AND (locked_until IS NULL OR locked_until<NOW())`, id)
	return tag.RowsAffected() == 1, err
}

func (p *pgStore) ClaimNextSaga(ctx context.Context) (Saga, bool, error) {
	var id string
	err := p.pool.QueryRow(ctx, `UPDATE order_sagas SET locked_until=NOW()+INTERVAL '60 seconds', updated_at=NOW()
		WHERE order_id=(SELECT order_id FROM order_sagas WHERE status IN ('running','compensating')
		AND next_attempt_at<=NOW() AND (locked_until IS NULL OR locked_until<NOW())
		ORDER BY next_attempt_at,created_at LIMIT 1 FOR UPDATE SKIP LOCKED)
		RETURNING order_id`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Saga{}, false, nil
	}
	if err != nil {
		return Saga{}, false, err
	}
	s, err := p.GetSaga(ctx, id)
	return s, err == nil, err
}

func (p *pgStore) SaveSaga(ctx context.Context, s Saga, retryAt time.Time) error {
	_, err := p.pool.Exec(ctx, `UPDATE order_sagas SET status=$2,step=$3,item_index=$4,payment_id=$5,failure_reason=$6,last_error=$7,
		next_attempt_at=$8,locked_until=CASE WHEN $8>NOW() THEN NULL ELSE locked_until END,updated_at=NOW() WHERE order_id=$1`,
		s.OrderID, s.Status, s.Step, s.ItemIndex, s.PaymentID, s.FailureReason, s.LastError, retryAt)
	return err
}

func (p *pgStore) FinishSaga(ctx context.Context, s Saga, orderStatus, paymentStatus, paymentID, subject string, data map[string]any) error {
	payload, err := json.Marshal(map[string]any{"type": subject, "data": data})
	if err != nil {
		return err
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `UPDATE orders SET status=$2,payment_status=$3,payment_id=$4,updated_at=NOW() WHERE id=$1`, s.OrderID, orderStatus, paymentStatus, paymentID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE order_sagas SET status=$2,step='done',last_error='',locked_until=NULL,updated_at=NOW() WHERE order_id=$1`, s.OrderID, s.Status)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO order_outbox (id,subject,payload) VALUES ($1,$2,$3)`, ids.New(), subject, payload)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *pgStore) PendingOutbox(ctx context.Context, limit int) ([]OutboxEvent, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,subject,payload FROM order_outbox WHERE published_at IS NULL ORDER BY created_at LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]OutboxEvent, 0)
	for rows.Next() {
		var event OutboxEvent
		if err := rows.Scan(&event.ID, &event.Subject, &event.Payload); err != nil {
			return nil, err
		}
		out = append(out, event)
	}
	return out, rows.Err()
}

func (p *pgStore) MarkOutboxPublished(ctx context.Context, id string) error {
	_, err := p.pool.Exec(ctx, `UPDATE order_outbox SET published_at=NOW() WHERE id=$1 AND published_at IS NULL`, id)
	return err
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

func (p *pgStore) UpdateStatusAndOutbox(ctx context.Context, id, status string) (Order, error) {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return Order{}, err
	}
	defer tx.Rollback(ctx)
	var orderID, userID, userEmail, savedStatus string
	err = tx.QueryRow(ctx, `UPDATE orders SET status=$2,updated_at=NOW() WHERE id=$1
		RETURNING id,user_id,user_email,status`, id, status).Scan(&orderID, &userID, &userEmail, &savedStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, errNotFound
	}
	if err != nil {
		return Order{}, err
	}
	payload, err := json.Marshal(map[string]any{"type": "orders.status_changed", "data": map[string]any{
		"order_id": orderID, "user_id": userID, "user_email": userEmail, "status": savedStatus,
	}})
	if err != nil {
		return Order{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO order_outbox(id,subject,payload) VALUES($1,'orders.status_changed',$2)`, ids.New(), payload); err != nil {
		return Order{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Order{}, err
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
