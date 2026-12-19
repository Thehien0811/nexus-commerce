package httptransport

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
)

type productJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	PriceCents   int64  `json:"priceCents"`
	Currency     string `json:"currency"`
	ImageURL     string `json:"imageUrl"`
	CategoryID   string `json:"categoryId"`
	CategoryName string `json:"categoryName"`
	SKU          string `json:"sku"`
	Featured     bool   `json:"featured"`
	Stock        int32  `json:"stock"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type categoryJSON struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	ImageURL     string `json:"imageUrl"`
	ProductCount int64  `json:"productCount"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

func productJSONFromProto(p *catalogv1.Product, stock int32) productJSON {
	return productJSON{
		ID: p.GetId(), Name: p.GetName(), Slug: p.GetSlug(), Description: p.GetDescription(),
		PriceCents: p.GetPriceCents(), Currency: p.GetCurrency(), ImageURL: p.GetImageUrl(),
		CategoryID: p.GetCategoryId(), CategoryName: p.GetCategoryName(), SKU: p.GetSku(),
		Featured: p.GetFeatured(), Stock: stock, CreatedAt: p.GetCreatedAt(), UpdatedAt: p.GetUpdatedAt(),
	}
}

func categoryJSONFromProto(c *catalogv1.Category) categoryJSON {
	return categoryJSON{
		ID: c.GetId(), Name: c.GetName(), Slug: c.GetSlug(), Description: c.GetDescription(),
		ImageURL: c.GetImageUrl(), ProductCount: c.GetProductCount(),
		CreatedAt: c.GetCreatedAt(), UpdatedAt: c.GetUpdatedAt(),
	}
}

func (g *Gateway) stockMap(ctx context.Context, ids []string) map[string]int32 {
	out := make(map[string]int32, len(ids))
	if len(ids) == 0 {
		return out
	}
	res, err := g.inventory.GetStockBatch(ctx, &inventoryv1.GetStockBatchRequest{ProductIds: ids})
	if err != nil {
		g.log.Warn("stock_batch_failed", "error", err)
		return out
	}
	for _, it := range res.GetItems() {
		out[it.GetProductId()] = it.GetAvailable()
	}
	return out
}

func productsJSON(items []*catalogv1.Product, stocks map[string]int32) []productJSON {
	out := make([]productJSON, 0, len(items))
	for _, p := range items {
		out = append(out, productJSONFromProto(p, stocks[p.GetId()]))
	}
	return out
}

func intQuery(c *gin.Context, key string, fallback int) int {
	v := strings.TrimSpace(c.Query(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func int64Query(c *gin.Context, key string, fallback int64) int64 {
	v := strings.TrimSpace(c.Query(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}

func boolQuery(c *gin.Context, key string) bool {
	v := strings.ToLower(strings.TrimSpace(c.Query(key)))
	return v == "true" || v == "1" || v == "yes"
}

func (g *Gateway) listProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	query := c.Query("query")
	if query == "" {
		query = c.Query("q")
	}
	categorySlug := c.Query("category")
	categoryID := c.Query("categoryId")
	res, err := g.catalog.ListProducts(ctx, &catalogv1.ListProductsRequest{
		Query: query, CategoryId: categoryID, CategorySlug: categorySlug,
		MinPriceCents: int64Query(c, "minPriceCents", 0), MaxPriceCents: int64Query(c, "maxPriceCents", 0),
		Sort: c.Query("sort"), Page: int32(intQuery(c, "page", 1)), PageSize: int32(intQuery(c, "pageSize", 12)),
		FeaturedOnly: boolQuery(c, "featured"),
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	ids := make([]string, 0, len(res.GetItems()))
	for _, p := range res.GetItems() {
		ids = append(ids, p.GetId())
	}
	stocks := g.stockMap(ctx, ids)
	c.JSON(http.StatusOK, gin.H{
		"items": productsJSON(res.GetItems(), stocks), "total": res.GetTotal(),
		"page": res.GetPage(), "pageSize": res.GetPageSize(),
	})
}

func (g *Gateway) getProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	p, err := g.catalog.GetProduct(ctx, &catalogv1.GetProductRequest{Slug: c.Param("slug")})
	if err != nil {
		grpcError(c, err)
		return
	}
	stock, err := g.inventory.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: p.GetId()})
	available := int32(0)
	if err == nil {
		available = stock.GetAvailable()
	}
	c.JSON(http.StatusOK, productJSONFromProto(p, available))
}

func (g *Gateway) listCategories(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.catalog.ListCategories(ctx, &catalogv1.ListCategoriesRequest{})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]categoryJSON, 0, len(res.GetItems()))
	for _, cat := range res.GetItems() {
		items = append(items, categoryJSONFromProto(cat))
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (g *Gateway) getCategory(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	cat, err := g.catalog.GetCategory(ctx, &catalogv1.GetCategoryRequest{Slug: c.Param("slug")})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, categoryJSONFromProto(cat))
}

func (g *Gateway) searchProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	q := c.Query("q")
	if q == "" {
		q = c.Query("query")
	}
	res, err := g.search.SearchProducts(ctx, &searchv1.SearchRequest{
		Query: q, CategoryId: c.Query("categoryId"),
		MinPriceCents: int64Query(c, "minPriceCents", 0), MaxPriceCents: int64Query(c, "maxPriceCents", 0),
		Sort: c.Query("sort"), Page: int32(intQuery(c, "page", 1)), PageSize: int32(intQuery(c, "pageSize", 12)),
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	ids := make([]string, 0, len(res.GetItems()))
	for _, p := range res.GetItems() {
		ids = append(ids, p.GetId())
	}
	stocks := g.stockMap(ctx, ids)
	c.JSON(http.StatusOK, gin.H{
		"items": productsJSON(res.GetItems(), stocks), "total": res.GetTotal(),
		"page": res.GetPage(), "pageSize": res.GetPageSize(),
	})
}
