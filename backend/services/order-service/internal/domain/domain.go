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

type Repository interface {
	CreateOrder(context.Context, Order) (Order, error)
	GetOrder(context.Context, string) (Order, error)
	ListOrders(context.Context, ListFilter) ([]Order, int64, error)
	UpdateStatus(context.Context, string, string) (Order, error)
	UpdatePaymentStatus(context.Context, string, string) (Order, error)
	Stats(context.Context, int) (Stats, error)
}
