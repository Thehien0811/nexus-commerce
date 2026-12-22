package usecase

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/services/order-service/internal/usecase/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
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

func (s *OrderServer) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.Order, error) {
	userID := strings.TrimSpace(req.GetUserId())
	if userID == "" {
		return nil, status.Error(codes.Unauthenticated, "authentication required")
	}
	idempotencyKey := checkoutIdempotencyKey(ctx)
	if idempotencyKey != "" {
		if existing, err := s.store.FindIdempotentOrder(ctx, userID, idempotencyKey); err == nil {
			if existing.Status == "failed" {
				return nil, status.Error(codes.FailedPrecondition, "checkout could not be completed")
			}
			return toProtoOrder(existing), nil
		} else if !errors.Is(err, errNotFound) {
			return nil, status.Error(codes.Internal, "failed to check checkout idempotency")
		}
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
	var subtotal int64
	for _, it := range cart.GetItems() {
		subtotal += it.GetPriceCents() * int64(it.GetQuantity())
	}
	shippingCents := int64(999)
	if subtotal >= 10000 {
		shippingCents = 0
	}
	total := subtotal + shippingCents

	items := make([]OrderItem, 0, len(cart.GetItems()))
	for _, it := range cart.GetItems() {
		items = append(items, OrderItem{
			ID: ids.New(), ProductID: it.GetProductId(), Name: it.GetName(), SKU: it.GetSku(),
			PriceCents: it.GetPriceCents(), Quantity: it.GetQuantity(),
			LineTotalCents: it.GetPriceCents() * int64(it.GetQuantity()),
		})
	}
	orderID := ids.New()
	order, duplicate, err := s.store.StartCheckout(ctx, Order{
		ID: orderID, UserID: userID, UserEmail: req.GetUserEmail(), Status: "pending",
		PaymentStatus: "pending", PaymentMethod: method,
		SubtotalCents: subtotal, ShippingCents: shippingCents, TotalCents: total, Currency: "USD",
		Shipping: shipping, Items: items,
	}, req.GetCartId(), idempotencyKey)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to start checkout")
	}
	if !duplicate {
		if err := s.RunSaga(ctx, order.ID); err != nil && s.log != nil {
			s.log.Warn("checkout_saga_deferred", "order_id", order.ID, "error", err)
		}
	}
	order, err = s.store.GetOrder(ctx, order.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to load checkout state")
	}
	if order.Status == "failed" {
		return nil, status.Error(codes.FailedPrecondition, "checkout could not be completed")
	}
	return toProtoOrder(order), nil
}

func checkoutIdempotencyKey(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("idempotency-key"); len(values) > 0 {
			return strings.TrimSpace(values[0])
		}
	}
	return ""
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
	if _, err := s.store.GetOrder(ctx, req.GetId()); err != nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	var err error
	var updated Order
	if next == "cancelled" {
		updated, _, err = s.store.StartCancellation(ctx, req.GetId())
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, "order cannot be cancelled in its current status")
		}
		if updated.Status != "cancelled" {
			if err := s.RunSaga(ctx, updated.ID); err != nil && s.log != nil {
				s.log.Warn("cancellation_saga_deferred", "order_id", updated.ID, "error", err)
			}
			updated, err = s.store.GetOrder(ctx, updated.ID)
			if err != nil {
				return nil, status.Error(codes.Internal, "failed to load cancellation state")
			}
		}
	} else {
		updated, err = s.store.UpdateStatusAndOutbox(ctx, req.GetId(), next)
		if err != nil {
			return nil, status.Error(codes.Internal, "failed to update order")
		}
	}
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
