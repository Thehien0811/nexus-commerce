package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Item struct {
	ProductID         string
	SKU               string
	Quantity          int32
	Reserved          int32
	LowStockThreshold int32
	UpdatedAt         time.Time
}

func (i Item) Available() int32 { return i.Quantity - i.Reserved }
func (i Item) Low() bool        { return i.Available() <= i.LowStockThreshold }

type Repository interface {
	Get(context.Context, string) (Item, error)
	GetBatch(context.Context, []string) ([]Item, error)
	Set(context.Context, Item) (Item, error)
	Reserve(context.Context, string, int32) (Item, error)
	Release(context.Context, string, int32) (Item, error)
	List(context.Context, int, int, bool, string) ([]Item, int64, error)
	LowStockCount(context.Context) (int64, error)
	Delete(context.Context, string) error
}
