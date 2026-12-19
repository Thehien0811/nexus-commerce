package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/services/cart-service/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CartStore struct{ pool *pgxpool.Pool }

func NewCartStore(pool *pgxpool.Pool) domain.Repository { return CartStore{pool: pool} }

func (s CartStore) Get(ctx context.Context, key string) (string, bool, error) {
	var value string
	err := s.pool.QueryRow(ctx, `SELECT value FROM cart_state WHERE key=$1 AND (expires_at IS NULL OR expires_at > NOW())`, key).Scan(&value)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	return value, err == nil, err
}

func (s CartStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	var expiresAt any
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO cart_state (key,value,expires_at,updated_at)
		VALUES ($1,$2,$3,NOW()) ON CONFLICT (key) DO UPDATE SET
		value=EXCLUDED.value, expires_at=EXCLUDED.expires_at, updated_at=NOW()`, key, value, expiresAt)
	return err
}

func (s CartStore) Delete(ctx context.Context, key string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM cart_state WHERE key=$1`, key)
	return err
}

type grpcCatalogClient struct {
	client catalogv1.CatalogServiceClient
}

func NewGRPCCatalogClient(client catalogv1.CatalogServiceClient) domain.CatalogClient {
	return grpcCatalogClient{client: client}
}

func (c grpcCatalogClient) GetProduct(ctx context.Context, id string) (domain.ProductSnapshot, error) {
	product, err := c.client.GetProduct(ctx, &catalogv1.GetProductRequest{Id: id})
	if err != nil {
		return domain.ProductSnapshot{}, err
	}
	return domain.ProductSnapshot{ID: product.GetId(), Name: product.GetName(), Slug: product.GetSlug(),
		ImageURL: product.GetImageUrl(), Price: product.GetPriceCents(), SKU: product.GetSku()}, nil
}

type grpcInventoryClient struct {
	client inventoryv1.InventoryServiceClient
}

func NewGRPCInventoryClient(client inventoryv1.InventoryServiceClient) domain.InventoryClient {
	return grpcInventoryClient{client: client}
}

func (c grpcInventoryClient) GetAvailable(ctx context.Context, productID string) (int32, error) {
	item, err := c.client.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: productID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return 0, nil
		}
		return 0, err
	}
	return item.GetAvailable(), nil
}
