package domain

import (
	"context"
	"time"
)

type ProductSnapshot struct {
	ID       string
	Name     string
	Slug     string
	ImageURL string
	Price    int64
	SKU      string
}

type Repository interface {
	Get(context.Context, string) (string, bool, error)
	Set(context.Context, string, string, time.Duration) error
	Delete(context.Context, string) error
}

type CatalogClient interface {
	GetProduct(context.Context, string) (ProductSnapshot, error)
}

type InventoryClient interface {
	GetAvailable(context.Context, string) (int32, error)
}
