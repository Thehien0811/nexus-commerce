package domain

import "context"

type Product struct {
	ID, Name, Slug, Description, Currency, ImageURL, CategoryID, CategoryName, SKU, CreatedAt string
	PriceCents                                                                                int64
	Featured                                                                                  bool
}

type CatalogRepository interface {
	ListProducts(context.Context, int, int) ([]Product, error)
}
