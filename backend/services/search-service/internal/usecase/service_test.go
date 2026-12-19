package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeCatalog struct {
	mu       sync.Mutex
	products []*catalogv1.Product
	calls    int
	fail     bool
}

func (f *fakeCatalog) ListProducts(_ context.Context, req *catalogv1.ListProductsRequest) (*catalogv1.ProductsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail {
		return nil, errors.New("catalog down")
	}
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	size := int(req.GetPageSize())
	if size < 1 {
		size = 12
	}
	total := len(f.products)
	start := (page - 1) * size
	if start >= total {
		return &catalogv1.ProductsResponse{Items: []*catalogv1.Product{}, Total: int64(total), Page: int32(page), PageSize: int32(size)}, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	items := append([]*catalogv1.Product(nil), f.products[start:end]...)
	return &catalogv1.ProductsResponse{Items: items, Total: int64(total), Page: int32(page), PageSize: int32(size)}, nil
}

func (f *fakeCatalog) setFail(fail bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = fail
}

func sampleProducts() []*catalogv1.Product {
	return []*catalogv1.Product{
		{Id: "p1", Name: "Aurora Wireless Headphones", Slug: "aurora-wireless-headphones", Sku: "EL-AUR-001", CategoryId: "cat-electronics", CategoryName: "Electronics", Description: "Adaptive noise cancelling over-ear headphones with 40-hour battery", PriceCents: 24900, Featured: true, CreatedAt: "2024-01-03T00:00:00Z"},
		{Id: "p2", Name: "Pulse Smart Watch", Slug: "pulse-smart-watch", Sku: "EL-PLS-002", CategoryId: "cat-electronics", CategoryName: "Electronics", Description: "Titanium smart watch with GPS and health tracking", PriceCents: 32900, Featured: true, CreatedAt: "2024-02-01T00:00:00Z"},
		{Id: "p3", Name: "Linen Overshirt", Slug: "linen-overshirt", Sku: "AP-LIN-004", CategoryId: "cat-apparel", CategoryName: "Apparel", Description: "Relaxed-fit garment-dyed linen overshirt", PriceCents: 12800, Featured: false, CreatedAt: "2024-01-15T00:00:00Z"},
		{Id: "p4", Name: "Aurora Desk Lamp", Slug: "aurora-desk-lamp", Sku: "HM-ARC-007", CategoryId: "cat-home", CategoryName: "Home & Living", Description: "Minimal aluminium task lamp with dimming", PriceCents: 7900, Featured: false, CreatedAt: "2024-03-01T00:00:00Z"},
	}
}

func names(res *catalogv1.ProductsResponse) []string {
	out := make([]string, 0, len(res.GetItems()))
	for _, p := range res.GetItems() {
		out = append(out, p.GetId())
	}
	return out
}

func TestSearchTokenMatchingRankingAndFilters(t *testing.T) {
	catalog := &fakeCatalog{products: sampleProducts()}
	srv := NewSearchServer(catalog)
	ctx := context.Background()

	res, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "wireless headph"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if got := names(res); len(got) != 1 || got[0] != "p1" {
		t.Fatalf("expected prefix token match on headphones, got %v", got)
	}

	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "aurora"})
	if err != nil {
		t.Fatalf("search aurora: %v", err)
	}
	if res.Total != 2 || len(res.Items) != 2 {
		t.Fatalf("expected both aurora products, got %v", names(res))
	}

	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "el-aur"})
	if err != nil || len(res.Items) != 1 || res.Items[0].GetId() != "p1" {
		t.Fatalf("expected SKU search match, got %v err=%v", names(res), err)
	}

	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "smart", CategoryId: "cat-apparel"})
	if err != nil || res.Total != 0 {
		t.Fatalf("expected category filter to exclude watch, got %v err=%v", names(res), err)
	}
	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "smart", CategoryId: "cat-electronics"})
	if err != nil || len(res.Items) != 1 || res.Items[0].GetId() != "p2" {
		t.Fatalf("expected watch in electronics, got %v err=%v", names(res), err)
	}

	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{MinPriceCents: 13000, MaxPriceCents: 30000})
	if err != nil || res.Total != 1 || res.Items[0].GetId() != "p1" {
		t.Fatalf("expected price filter to keep headphones only, got %v err=%v", names(res), err)
	}

	res, err = srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "smart watch headphones"})
	if err != nil || res.Total != 0 {
		t.Fatalf("expected AND semantics across all query tokens, got %v err=%v", names(res), err)
	}
}

func TestSearchSortingAndPagination(t *testing.T) {
	catalog := &fakeCatalog{products: sampleProducts()}
	srv := NewSearchServer(catalog)
	ctx := context.Background()

	res, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Sort: "price_asc", Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if got := names(res); len(got) != 2 || got[0] != "p4" || got[1] != "p3" || res.Total != 4 {
		t.Fatalf("unexpected price_asc page 1: %v total=%d", got, res.Total)
	}
	page2, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Sort: "price_asc", Page: 2, PageSize: 2})
	if err != nil || len(page2.Items) != 2 || page2.Items[0].GetId() != "p1" || page2.Items[1].GetId() != "p2" {
		t.Fatalf("unexpected price_asc page 2: %v err=%v", names(page2), err)
	}
	newest, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Sort: "newest", PageSize: 1})
	if err != nil || len(newest.Items) != 1 || newest.Items[0].GetId() != "p4" {
		t.Fatalf("unexpected newest: %v err=%v", names(newest), err)
	}
}

func TestSearchIndexCachingRefreshAndFallback(t *testing.T) {
	catalog := &fakeCatalog{products: sampleProducts()}
	srv := NewSearchServer(catalog)
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	srv.now = func() time.Time { return now }

	if _, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "aurora"}); err != nil {
		t.Fatalf("first search: %v", err)
	}
	if catalog.calls != 1 {
		t.Fatalf("expected one catalog fetch, got %d", catalog.calls)
	}
	if _, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "aurora"}); err != nil {
		t.Fatalf("second search: %v", err)
	}
	if catalog.calls != 1 {
		t.Fatalf("expected cached index, got %d calls", catalog.calls)
	}

	// While the catalog is down, the stale snapshot is still served.
	catalog.setFail(true)
	now = now.Add(srv.ttl + time.Second)
	res, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "aurora"})
	if err != nil || res.Total != 2 {
		t.Fatalf("expected stale index fallback, got %v err=%v", names(res), err)
	}
	if catalog.calls != 2 {
		t.Fatalf("expected refresh attempt, got %d calls", catalog.calls)
	}

	// Once the catalog recovers, the index refreshes on the next TTL expiry.
	catalog.setFail(false)
	now = now.Add(srv.ttl + time.Second)
	if _, err := srv.SearchProducts(ctx, &searchv1.SearchRequest{Query: "aurora"}); err != nil {
		t.Fatalf("recovered search: %v", err)
	}
	if catalog.calls != 3 {
		t.Fatalf("expected second refresh, got %d calls", catalog.calls)
	}
}

func TestSearchUnavailableWithoutIndexAndLargeCatalogPaging(t *testing.T) {
	catalog := &fakeCatalog{fail: true}
	srv := NewSearchServer(catalog)
	if _, err := srv.SearchProducts(context.Background(), &searchv1.SearchRequest{Query: "x"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("expected unavailable, got %v", err)
	}

	catalog.setFail(false)
	products := make([]*catalogv1.Product, 0, 105)
	for i := 0; i < 105; i++ {
		products = append(products, &catalogv1.Product{
			Id: fmt.Sprintf("p-%03d", i), Name: fmt.Sprintf("Product %03d", i), Sku: fmt.Sprintf("SKU-%03d", i),
			CategoryId: "cat", PriceCents: int64(1000 + i), CreatedAt: "2024-01-01T00:00:00Z",
		})
	}
	products[104].Name = "Needle Special"
	catalog.products = products
	srv2 := NewSearchServer(catalog)
	res, err := srv2.SearchProducts(context.Background(), &searchv1.SearchRequest{Query: "needle"})
	if err != nil || res.Total != 1 || res.Items[0].GetId() != "p-104" {
		t.Fatalf("expected product on second catalog page, got %v err=%v", names(res), err)
	}
}
