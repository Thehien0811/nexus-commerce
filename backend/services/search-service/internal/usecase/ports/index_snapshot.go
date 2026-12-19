package ports

import (
	"context"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
)

type IndexSnapshot interface {
	Load(context.Context) ([]*catalogv1.Product, error)
	Save(context.Context, []*catalogv1.Product) error
}
