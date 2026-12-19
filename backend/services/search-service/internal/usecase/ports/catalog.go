package ports

import (
	"context"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
)

// CatalogClient is the outbound dependency used to populate the local search index.
type CatalogClient interface {
	ListProducts(context.Context, *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error)
}
