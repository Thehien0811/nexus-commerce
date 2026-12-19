package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInUse    = errors.New("in use")
	ErrInvalid  = errors.New("invalid")
)

type Category struct {
	ID           string
	Name         string
	Slug         string
	Description  string
	ImageURL     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ProductCount int64
}

type Product struct {
	ID           string
	Name         string
	Slug         string
	Description  string
	PriceCents   int64
	Currency     string
	ImageURL     string
	CategoryID   string
	CategoryName string
	SKU          string
	Featured     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Filter struct {
	Query         string
	CategoryID    string
	CategorySlug  string
	MinPriceCents int64
	MaxPriceCents int64
	Sort          string
	Page          int
	PageSize      int
	FeaturedOnly  bool
	IDs           []string
}

type Repository interface {
	ListProducts(context.Context, Filter) ([]Product, int64, error)
	GetProduct(context.Context, string, string) (Product, error)
	CreateProduct(context.Context, Product) (Product, error)
	UpdateProduct(context.Context, Product) (Product, error)
	DeleteProduct(context.Context, string) error
	CountProducts(context.Context) (int64, error)
	ListCategories(context.Context) ([]Category, error)
	GetCategory(context.Context, string, string) (Category, error)
	CreateCategory(context.Context, Category) (Category, error)
	UpdateCategory(context.Context, Category) (Category, error)
	DeleteCategory(context.Context, string) error
}
