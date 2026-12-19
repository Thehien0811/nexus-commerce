package repository

import (
	"context"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	"github.com/nexus-commerce/backend/services/search-service/internal/usecase/ports"
)

// CatalogClient is the narrow catalog dependency used to build and refresh
// the local search index.
type CatalogClient interface {
	ListProducts(ctx context.Context, in *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error)
}

type grpcCatalogClient struct {
	c catalogv1.CatalogServiceClient
}

// NewGRPCCatalogClient adapts the generated catalog client for search.
func NewGRPCCatalogClient(c catalogv1.CatalogServiceClient) ports.CatalogClient {
	return grpcCatalogClient{c: c}
}

func (g grpcCatalogClient) ListProducts(ctx context.Context, in *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error) {
	return g.c.ListProducts(ctx, in)
}
