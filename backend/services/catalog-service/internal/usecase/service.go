package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/pkg/seed"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CatalogServer struct {
	catalogv1.UnimplementedCatalogServiceServer
	store Store
}

func NewCatalogServer(store Store) *CatalogServer { return &CatalogServer{store: store} }

func toProtoCategory(c Category) *catalogv1.Category {
	return &catalogv1.Category{
		Id: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description, ImageUrl: c.ImageURL,
		CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: c.UpdatedAt.UTC().Format(time.RFC3339),
		ProductCount: c.ProductCount,
	}
}

func toProtoProduct(p Product) *catalogv1.Product {
	return &catalogv1.Product{
		Id: p.ID, Name: p.Name, Slug: p.Slug, Description: p.Description, PriceCents: p.PriceCents,
		Currency: p.Currency, ImageUrl: p.ImageURL, CategoryId: p.CategoryID, CategoryName: p.CategoryName,
		Sku: p.SKU, Featured: p.Featured,
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func mapStoreError(err error) error {
	switch {
	case errors.Is(err, errNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, errConflict):
		return status.Error(codes.AlreadyExists, "a record with that slug or sku already exists")
	case errors.Is(err, errInUse):
		return status.Error(codes.FailedPrecondition, "category still has products")
	case errors.Is(err, errInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func (s *CatalogServer) ListProducts(ctx context.Context, req *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error) {
	page := int(req.GetPage())
	size := int(req.GetPageSize())
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 12
	}
	items, total, err := s.store.ListProducts(ctx, Filter{
		Query: req.GetQuery(), CategoryID: req.GetCategoryId(), CategorySlug: req.GetCategorySlug(),
		MinPriceCents: req.GetMinPriceCents(), MaxPriceCents: req.GetMaxPriceCents(), Sort: req.GetSort(),
		Page: page, PageSize: size, FeaturedOnly: req.GetFeaturedOnly(), IDs: req.GetIds(),
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list products")
	}
	out := make([]*catalogv1.Product, 0, len(items))
	for _, p := range items {
		out = append(out, toProtoProduct(p))
	}
	return &catalogv1.ProductsResponse{Items: out, Total: total, Page: int32(page), PageSize: int32(size)}, nil
}

func (s *CatalogServer) GetProduct(ctx context.Context, req *catalogv1.GetProductRequest) (*catalogv1.Product, error) {
	if req.GetId() == "" && req.GetSlug() == "" {
		return nil, status.Error(codes.InvalidArgument, "id or slug required")
	}
	p, err := s.store.GetProduct(ctx, req.GetId(), req.GetSlug())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Internal, "failed to load product")
	}
	return toProtoProduct(p), nil
}

func (s *CatalogServer) CreateProduct(ctx context.Context, req *catalogv1.CreateProductRequest) (*catalogv1.Product, error) {
	p := Product{
		ID: ids.New(), Name: strings.TrimSpace(req.GetName()), Slug: strings.TrimSpace(req.GetSlug()),
		Description: req.GetDescription(), PriceCents: req.GetPriceCents(), Currency: req.GetCurrency(),
		ImageURL: req.GetImageUrl(), CategoryID: req.GetCategoryId(), SKU: strings.TrimSpace(req.GetSku()),
		Featured: req.GetFeatured(),
	}
	created, err := s.store.CreateProduct(ctx, p)
	if err != nil {
		return nil, mapStoreError(err)
	}
	return toProtoProduct(created), nil
}

func (s *CatalogServer) UpdateProduct(ctx context.Context, req *catalogv1.UpdateProductRequest) (*catalogv1.Product, error) {
	p := Product{
		ID: req.GetId(), Name: strings.TrimSpace(req.GetName()), Slug: strings.TrimSpace(req.GetSlug()),
		Description: req.GetDescription(), PriceCents: req.GetPriceCents(), Currency: req.GetCurrency(),
		ImageURL: req.GetImageUrl(), CategoryID: req.GetCategoryId(), SKU: strings.TrimSpace(req.GetSku()),
		Featured: req.GetFeatured(),
	}
	updated, err := s.store.UpdateProduct(ctx, p)
	if err != nil {
		return nil, mapStoreError(err)
	}
	return toProtoProduct(updated), nil
}

func (s *CatalogServer) DeleteProduct(ctx context.Context, req *catalogv1.DeleteProductRequest) (*catalogv1.DeleteProductResponse, error) {
	if err := s.store.DeleteProduct(ctx, req.GetId()); err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Internal, "failed to delete product")
	}
	return &catalogv1.DeleteProductResponse{Success: true}, nil
}

func (s *CatalogServer) CountProducts(ctx context.Context, _ *catalogv1.CountProductsRequest) (*catalogv1.CountProductsResponse, error) {
	n, err := s.store.CountProducts(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count products")
	}
	return &catalogv1.CountProductsResponse{Count: n}, nil
}

func (s *CatalogServer) ListCategories(ctx context.Context, _ *catalogv1.ListCategoriesRequest) (*catalogv1.CategoriesResponse, error) {
	list, err := s.store.ListCategories(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list categories")
	}
	out := make([]*catalogv1.Category, 0, len(list))
	for _, c := range list {
		out = append(out, toProtoCategory(c))
	}
	return &catalogv1.CategoriesResponse{Items: out}, nil
}

func (s *CatalogServer) GetCategory(ctx context.Context, req *catalogv1.GetCategoryRequest) (*catalogv1.Category, error) {
	c, err := s.store.GetCategory(ctx, req.GetId(), req.GetSlug())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "category not found")
		}
		return nil, status.Error(codes.Internal, "failed to load category")
	}
	return toProtoCategory(c), nil
}

func (s *CatalogServer) CreateCategory(ctx context.Context, req *catalogv1.CreateCategoryRequest) (*catalogv1.Category, error) {
	c, err := s.store.CreateCategory(ctx, Category{
		ID: ids.New(), Name: strings.TrimSpace(req.GetName()), Slug: strings.TrimSpace(req.GetSlug()),
		Description: req.GetDescription(), ImageURL: req.GetImageUrl(),
	})
	if err != nil {
		return nil, mapStoreError(err)
	}
	return toProtoCategory(c), nil
}

func (s *CatalogServer) UpdateCategory(ctx context.Context, req *catalogv1.UpdateCategoryRequest) (*catalogv1.Category, error) {
	c, err := s.store.UpdateCategory(ctx, Category{
		ID: req.GetId(), Name: strings.TrimSpace(req.GetName()), Slug: strings.TrimSpace(req.GetSlug()),
		Description: req.GetDescription(), ImageURL: req.GetImageUrl(),
	})
	if err != nil {
		return nil, mapStoreError(err)
	}
	return toProtoCategory(c), nil
}

func (s *CatalogServer) DeleteCategory(ctx context.Context, req *catalogv1.DeleteCategoryRequest) (*catalogv1.DeleteCategoryResponse, error) {
	if err := s.store.DeleteCategory(ctx, req.GetId()); err != nil {
		return nil, mapStoreError(err)
	}
	return &catalogv1.DeleteCategoryResponse{Success: true}, nil
}

func SeedCatalog(ctx context.Context, store Store) (int, error) {
	count := 0
	for _, c := range seed.Categories {
		if _, err := store.GetCategory(ctx, c.ID, ""); err == nil {
			continue
		} else if !errors.Is(err, errNotFound) {
			return count, err
		}
		if _, err := store.CreateCategory(ctx, Category{ID: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description, ImageURL: c.ImageURL}); err != nil {
			if errors.Is(err, errConflict) {
				continue
			}
			return count, err
		}
		count++
	}
	for _, p := range seed.Products {
		if _, err := store.GetProduct(ctx, p.ID, ""); err == nil {
			continue
		} else if !errors.Is(err, errNotFound) {
			return count, err
		}
		if _, err := store.CreateProduct(ctx, Product{
			ID: p.ID, Name: p.Name, Slug: p.Slug, Description: p.Description, PriceCents: p.PriceCents,
			Currency: p.Currency, ImageURL: p.ImageURL, CategoryID: p.CategoryID, SKU: p.SKU, Featured: p.Featured,
		}); err != nil {
			if errors.Is(err, errConflict) {
				continue
			}
			return count, err
		}
		count++
	}
	return count, nil
}
