package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/services/order-service/internal/usecase/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CartClient = ports.CartClient
type InventoryClient = ports.InventoryClient
type PaymentClient = ports.PaymentClient
type UserClient = ports.UserClient

type OrderServer struct {
	orderv1.UnimplementedOrderServiceServer
	store     Store
	cart      CartClient
	inventory InventoryClient
	payment   PaymentClient
	users     UserClient
	bus       events.Bus
	log       *slog.Logger
}

func NewOrderServer(store Store, cart CartClient, inventory InventoryClient, payment PaymentClient, users UserClient, bus events.Bus, log *slog.Logger) *OrderServer {
	return &OrderServer{store: store, cart: cart, inventory: inventory, payment: payment, users: users, bus: bus, log: log}
}

func toProtoAddress(a ShippingAddress) *orderv1.ShippingAddress {
	return &orderv1.ShippingAddress{
		FullName: a.FullName, Phone: a.Phone, Line1: a.Line1, Line2: a.Line2,
		City: a.City, State: a.State, PostalCode: a.PostalCode, Country: a.Country,
	}
}

func toProtoOrder(o Order) *orderv1.Order {
	items := make([]*orderv1.OrderItem, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, &orderv1.OrderItem{
			Id: it.ID, ProductId: it.ProductID, Name: it.Name, Sku: it.SKU,
			PriceCents: it.PriceCents, Quantity: it.Quantity, LineTotalCents: it.LineTotalCents,
		})
	}
	return &orderv1.Order{
		Id: o.ID, UserId: o.UserID, UserEmail: o.UserEmail, Status: o.Status,
		PaymentStatus: o.PaymentStatus, PaymentId: o.PaymentID, PaymentMethod: o.PaymentMethod,
		SubtotalCents: o.SubtotalCents, ShippingCents: o.ShippingCents, TotalCents: o.TotalCents,
		Currency: o.Currency, ShippingAddress: toProtoAddress(o.Shipping), Items: items,
		CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: o.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *OrderServer) publish(ctx context.Context, subject string, data map[string]any) {
	if s.bus == nil {
		return
	}
	if err := s.bus.Publish(ctx, subject, events.Event{Data: data}); err != nil && s.log != nil {
		s.log.Warn("event_publish_failed", "subject", subject, "error", err)
	}
}

func (s *OrderServer) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.Order, error) {
	userID := strings.TrimSpace(req.GetUserId())
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}
	var shipping ShippingAddress
	if req.GetAddressId() != "" {
		addr, err := s.users.GetAddress(ctx, userID, req.GetAddressId())
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "shipping address not found")
		}
		shipping = ShippingAddress{
			FullName: addr.GetFullName(), Phone: addr.GetPhone(), Line1: addr.GetLine1(), Line2: addr.GetLine2(),
			City: addr.GetCity(), State: addr.GetState(), PostalCode: addr.GetPostalCode(), Country: addr.GetCountry(),
		}
	} else if req.GetShippingAddress() != nil {
		sa := req.GetShippingAddress()
		shipping = ShippingAddress{
			FullName: sa.GetFullName(), Phone: sa.GetPhone(), Line1: sa.GetLine1(), Line2: sa.GetLine2(),
			City: sa.GetCity(), State: sa.GetState(), PostalCode: sa.GetPostalCode(), Country: sa.GetCountry(),
		}
	}
	if shipping.FullName == "" || shipping.Line1 == "" || shipping.City == "" || shipping.PostalCode == "" || shipping.Country == "" {
		return nil, status.Error(codes.InvalidArgument, "a complete shipping address is required")
	}

	cart, err := s.cart.GetCart(ctx, req.GetCartId(), userID)
	if err != nil {
		return nil, err
	}
	if len(cart.GetItems()) == 0 {
		return nil, status.Error(codes.FailedPrecondition, "cart is empty")
	}

	method := strings.ToLower(strings.TrimSpace(req.GetPaymentMethod()))
	if method == "" {
		method = "card"
	}
	orderID := ids.New()
	reserved := make([]*cartv1.CartItem, 0, len(cart.GetItems()))
	releaseAll := func() {
		for _, it := range reserved {
			_ = s.inventory.Release(context.Background(), it.GetProductId(), it.GetQuantity(), orderID)
		}
	}
	var subtotal int64
	for _, it := range cart.GetItems() {
		ok, msg, err := s.inventory.Reserve(ctx, it.GetProductId(), it.GetQuantity(), orderID)
		if err != nil {
			releaseAll()
			return nil, status.Error(codes.Unavailable, "inventory service unavailable")
		}
		if !ok {
			releaseAll()
			if msg == "" {
				msg = "insufficient stock"
			}
			return nil, status.Errorf(codes.FailedPrecondition, "%s: %s", it.GetName(), msg)
		}
		reserved = append(reserved, it)
		subtotal += it.GetPriceCents() * int64(it.GetQuantity())
	}
	shippingCents := int64(999)
	if subtotal >= 10000 {
		shippingCents = 0
	}
	total := subtotal + shippingCents

	paymentID, payStatus, err := s.payment.Charge(ctx, userID, orderID, total, "USD", method)
	if err != nil {
		releaseAll()
		return nil, status.Error(codes.FailedPrecondition, "payment could not be processed")
	}
	if payStatus != "succeeded" {
		releaseAll()
		return nil, status.Error(codes.FailedPrecondition, "payment was declined")
	}

	items := make([]OrderItem, 0, len(cart.GetItems()))
	for _, it := range cart.GetItems() {
		items = append(items, OrderItem{
			ID: ids.New(), ProductID: it.GetProductId(), Name: it.GetName(), SKU: it.GetSku(),
			PriceCents: it.GetPriceCents(), Quantity: it.GetQuantity(),
			LineTotalCents: it.GetPriceCents() * int64(it.GetQuantity()),
		})
	}
	order, err := s.store.CreateOrder(ctx, Order{
		ID: orderID, UserID: userID, UserEmail: req.GetUserEmail(), Status: "paid",
		PaymentStatus: "paid", PaymentID: paymentID, PaymentMethod: method,
		SubtotalCents: subtotal, ShippingCents: shippingCents, TotalCents: total, Currency: "USD",
		Shipping: shipping, Items: items,
	})
	if err != nil {
		if refundErr := s.payment.Refund(ctx, paymentID, total); refundErr != nil && s.log != nil {
			s.log.Warn("order_payment_rollback_failed", "payment_id", paymentID, "error", refundErr)
		}
		releaseAll()
		return nil, status.Error(codes.Internal, "failed to create order")
	}
	_ = s.cart.ClearCart(ctx, req.GetCartId(), userID)
	s.publish(ctx, "orders.created", map[string]any{
		"order_id": order.ID, "user_id": userID, "user_email": order.UserEmail, "total_cents": order.TotalCents,
	})
	return toProtoOrder(order), nil
}

func (s *OrderServer) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.Order, error) {
	o, err := s.store.GetOrder(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "order not found")
		}
		return nil, status.Error(codes.Internal, "failed to load order")
	}
	if !req.GetIsAdmin() && o.UserID != req.GetUserId() {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	return toProtoOrder(o), nil
}

func (s *OrderServer) ListOrders(ctx context.Context, req *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error) {
	page, size := int(req.GetPage()), int(req.GetPageSize())
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	orders, total, err := s.store.ListOrders(ctx, ListFilter{
		UserID: req.GetUserId(), IsAdmin: req.GetIsAdmin(), Status: req.GetStatus(), Page: page, PageSize: size,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list orders")
	}
	out := make([]*orderv1.Order, 0, len(orders))
	for _, o := range orders {
		out = append(out, toProtoOrder(o))
	}
	return &orderv1.ListOrdersResponse{Items: out, Total: total, Page: int32(page), PageSize: int32(size)}, nil
}

var validStatuses = map[string]bool{
	"pending": true, "paid": true, "processing": true, "shipped": true, "delivered": true, "cancelled": true,
}

func (s *OrderServer) UpdateOrderStatus(ctx context.Context, req *orderv1.UpdateOrderStatusRequest) (*orderv1.Order, error) {
	next := strings.ToLower(strings.TrimSpace(req.GetStatus()))
	if !validStatuses[next] {
		return nil, status.Error(codes.InvalidArgument, "invalid order status")
	}
	existing, err := s.store.GetOrder(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	updated, err := s.store.UpdateStatus(ctx, req.GetId(), next)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update order")
	}
	if next == "cancelled" && existing.Status != "cancelled" {
		for _, it := range existing.Items {
			_ = s.inventory.Release(ctx, it.ProductID, it.Quantity, existing.ID)
		}
		if existing.PaymentID != "" && existing.PaymentStatus == "paid" {
			if err := s.payment.Refund(ctx, existing.PaymentID, existing.TotalCents); err == nil {
				persisted, persistErr := s.store.UpdatePaymentStatus(ctx, existing.ID, "refunded")
				if persistErr == nil {
					updated = persisted
				} else {
					updated.PaymentStatus = "refunded"
					if s.log != nil {
						s.log.Warn("order_payment_status_persist_failed", "order_id", existing.ID, "error", persistErr)
					}
				}
			}
		}
	}
	s.publish(ctx, "orders.status_changed", map[string]any{
		"order_id": updated.ID, "user_id": updated.UserID, "user_email": updated.UserEmail, "status": next,
	})
	return toProtoOrder(updated), nil
}

func (s *OrderServer) GetSalesStats(ctx context.Context, req *orderv1.GetSalesStatsRequest) (*orderv1.SalesStats, error) {
	days := int(req.GetDays())
	if days <= 0 || days > 90 {
		days = 14
	}
	st, err := s.store.Stats(ctx, days)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to compute stats")
	}
	out := &orderv1.SalesStats{TotalRevenueCents: st.TotalRevenueCents, OrdersCount: st.OrdersCount}
	for _, d := range st.SalesByDay {
		out.SalesByDay = append(out.SalesByDay, &orderv1.SalesByDay{Date: d.Date, RevenueCents: d.RevenueCents, OrdersCount: d.OrdersCount})
	}
	return out, nil
}
