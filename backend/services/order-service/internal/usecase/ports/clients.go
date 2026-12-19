package ports

import (
	"context"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
)

// These interfaces describe the outbound service operations required by order workflows.
type CartClient interface {
	GetCart(context.Context, string, string) (*cartv1.Cart, error)
	ClearCart(context.Context, string, string) error
}

type InventoryClient interface {
	Reserve(context.Context, string, int32, string) (bool, string, error)
	Release(context.Context, string, int32, string) error
}

type PaymentClient interface {
	Charge(context.Context, string, string, int64, string, string) (string, string, error)
	Refund(context.Context, string, int64) error
}

type UserClient interface {
	GetAddress(context.Context, string, string) (*orderv1.ShippingAddress, error)
}
