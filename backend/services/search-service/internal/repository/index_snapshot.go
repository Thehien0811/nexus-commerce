package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	"github.com/nexus-commerce/backend/services/search-service/internal/usecase/ports"
	"google.golang.org/protobuf/encoding/protojson"
)

type indexSnapshotStore struct{ pool *pgxpool.Pool }

// NewIndexSnapshotStore persists the catalog snapshot used to rebuild search's derived index.
func NewIndexSnapshotStore(pool *pgxpool.Pool) ports.IndexSnapshot {
	return indexSnapshotStore{pool: pool}
}

func (s indexSnapshotStore) Load(ctx context.Context) ([]*catalogv1.Product, error) {
	var payload []byte
	if err := s.pool.QueryRow(ctx, `SELECT products FROM search_index_snapshot WHERE id=1`).Scan(&payload); err != nil {
		return nil, err
	}
	var response catalogv1.ProductsResponse
	if err := protojson.Unmarshal(payload, &response); err != nil {
		return nil, err
	}
	return response.GetItems(), nil
}

func (s indexSnapshotStore) Save(ctx context.Context, products []*catalogv1.Product) error {
	payload, err := protojson.Marshal(&catalogv1.ProductsResponse{Items: products})
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO search_index_snapshot (id,products,updated_at)
		VALUES (1,$1::jsonb,NOW()) ON CONFLICT (id) DO UPDATE SET products=EXCLUDED.products, updated_at=NOW()`, string(payload))
	return err
}
