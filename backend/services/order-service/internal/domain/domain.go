package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type ShippingAddress struct {
	FullName, Phone, Line1, Line2, City, State, PostalCode, Country string
}

type OrderItem struct {
	ID, ProductID, Name, SKU string
	PriceCents               int64
	Quantity                 int32
	LineTotalCents           int64
}

type Order struct {
	ID, UserID, UserEmail, Status, PaymentStatus, PaymentID, PaymentMethod string
	SubtotalCents, ShippingCents, TotalCents                               int64
	Currency                                                               string
	Shipping                                                               ShippingAddress
	Items                                                                  []OrderItem
	CreatedAt, UpdatedAt                                                   time.Time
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

type Saga struct {
	OrderID, Kind, Status, Step string
	ItemIndex                   int
	PaymentID, FailureReason    string
	CartID, LastError           string
}

type OutboxEvent struct {
	ID, Subject string
	Payload     []byte
}

type Repository interface {
	CreateOrder(context.Context, Order) (Order, error)
	FindIdempotentOrder(context.Context, string, string) (Order, error)
	StartCheckout(context.Context, Order, string, string) (Order, bool, error)
	StartCancellation(context.Context, string) (Order, bool, error)
	GetOrder(context.Context, string) (Order, error)
	ListOrders(context.Context, ListFilter) ([]Order, int64, error)
	UpdateStatus(context.Context, string, string) (Order, error)
	UpdateStatusAndOutbox(context.Context, string, string) (Order, error)
	UpdatePaymentStatus(context.Context, string, string) (Order, error)
	GetSaga(context.Context, string) (Saga, error)
	ClaimSaga(context.Context, string) (bool, error)
	ClaimNextSaga(context.Context) (Saga, bool, error)
	SaveSaga(context.Context, Saga, time.Time) error
	FinishSaga(context.Context, Saga, string, string, string, string, map[string]any) error
	PendingOutbox(context.Context, int) ([]OutboxEvent, error)
	MarkOutboxPublished(context.Context, string) error
	Stats(context.Context, int) (Stats, error)
}
