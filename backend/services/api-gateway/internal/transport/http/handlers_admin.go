package httptransport

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"github.com/nexus-commerce/backend/pkg/httpx"
)

type inventoryItemJSON struct {
	ProductID         string `json:"productId"`
	SKU               string `json:"sku"`
	Quantity          int32  `json:"quantity"`
	Reserved          int32  `json:"reserved"`
	Available         int32  `json:"available"`
	LowStockThreshold int32  `json:"lowStockThreshold"`
	UpdatedAt         string `json:"updatedAt"`
}

func inventoryJSONFromProto(it *inventoryv1.InventoryItem) inventoryItemJSON {
	return inventoryItemJSON{
		ProductID: it.GetProductId(), SKU: it.GetSku(), Quantity: it.GetQuantity(), Reserved: it.GetReserved(),
		Available: it.GetAvailable(), LowStockThreshold: it.GetLowStockThreshold(), UpdatedAt: it.GetUpdatedAt(),
	}
}

type salesDayJSON struct {
	Date         string `json:"date"`
	RevenueCents int64  `json:"revenueCents"`
	OrdersCount  int64  `json:"ordersCount"`
}

func (g *Gateway) adminStats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	days := int32(intQuery(c, "days", 14))
	stats, err := g.orders.GetSalesStats(ctx, &orderv1.GetSalesStatsRequest{Days: days})
	if err != nil {
		grpcError(c, err)
		return
	}
	products, err := g.catalog.CountProducts(ctx, &catalogv1.CountProductsRequest{})
	if err != nil {
		grpcError(c, err)
		return
	}
	users, err := g.auth.CountUsers(ctx, &authv1.CountUsersRequest{})
	if err != nil {
		grpcError(c, err)
		return
	}
	low, err := g.inventory.LowStockCount(ctx, &inventoryv1.LowStockCountRequest{})
	if err != nil {
		grpcError(c, err)
		return
	}
	recent, err := g.orders.ListOrders(ctx, &orderv1.ListOrdersRequest{IsAdmin: true, Page: 1, PageSize: 5})
	if err != nil {
		grpcError(c, err)
		return
	}
	byDay := make([]salesDayJSON, 0, len(stats.GetSalesByDay()))
	for _, d := range stats.GetSalesByDay() {
		byDay = append(byDay, salesDayJSON{Date: d.GetDate(), RevenueCents: d.GetRevenueCents(), OrdersCount: d.GetOrdersCount()})
	}
	recentOrders := make([]orderJSON, 0, len(recent.GetItems()))
	for _, o := range recent.GetItems() {
		recentOrders = append(recentOrders, orderJSONFromProto(o))
	}
	c.JSON(http.StatusOK, gin.H{
		"totalRevenueCents": stats.GetTotalRevenueCents(),
		"ordersCount":       stats.GetOrdersCount(),
		"productsCount":     products.GetCount(),
		"customersCount":    users.GetCount(),
		"lowStockCount":     low.GetCount(),
		"salesByDay":        byDay,
		"recentOrders":      recentOrders,
	})
}

type productCreatePayload struct {
	Name              string `json:"name" binding:"required"`
	Slug              string `json:"slug" binding:"required"`
	Description       string `json:"description"`
	PriceCents        int64  `json:"priceCents" binding:"required,gt=0"`
	Currency          string `json:"currency"`
	ImageURL          string `json:"imageUrl"`
	CategoryID        string `json:"categoryId" binding:"required"`
	SKU               string `json:"sku" binding:"required"`
	Featured          bool   `json:"featured"`
	InitialStock      int32  `json:"initialStock"`
	LowStockThreshold int32  `json:"lowStockThreshold"`
}

func (g *Gateway) createProduct(c *gin.Context) {
	var req productCreatePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "name, slug, priceCents, categoryId and sku are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if req.Currency == "" {
		req.Currency = "USD"
	}
	if req.InitialStock < 0 {
		req.InitialStock = 0
	}
	created, err := g.catalog.CreateProduct(ctx, &catalogv1.CreateProductRequest{
		Name: strings.TrimSpace(req.Name), Slug: strings.TrimSpace(req.Slug), Description: req.Description,
		PriceCents: req.PriceCents, Currency: req.Currency, ImageUrl: req.ImageURL, CategoryId: req.CategoryID,
		Sku: strings.TrimSpace(req.SKU), Featured: req.Featured, InitialStock: req.InitialStock,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	threshold := req.LowStockThreshold
	if threshold <= 0 {
		threshold = 5
	}
	stock, err := g.inventory.SetStock(ctx, &inventoryv1.SetStockRequest{
		ProductId: created.GetId(), Sku: created.GetSku(), Quantity: req.InitialStock, LowStockThreshold: threshold,
	})
	if err != nil {
		_, _ = g.catalog.DeleteProduct(ctx, &catalogv1.DeleteProductRequest{Id: created.GetId()})
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusCreated, productJSONFromProto(created, stock.GetAvailable()))
}

type productUpdatePayload struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	PriceCents  *int64  `json:"priceCents"`
	Currency    *string `json:"currency"`
	ImageURL    *string `json:"imageUrl"`
	CategoryID  *string `json:"categoryId"`
	SKU         *string `json:"sku"`
	Featured    *bool   `json:"featured"`
}

func (g *Gateway) updateProduct(c *gin.Context) {
	var req productUpdatePayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	existing, err := g.catalog.GetProduct(ctx, &catalogv1.GetProductRequest{Id: c.Param("id")})
	if err != nil {
		grpcError(c, err)
		return
	}
	upd := &catalogv1.UpdateProductRequest{
		Id: existing.GetId(), Name: existing.GetName(), Slug: existing.GetSlug(), Description: existing.GetDescription(),
		PriceCents: existing.GetPriceCents(), Currency: existing.GetCurrency(), ImageUrl: existing.GetImageUrl(),
		CategoryId: existing.GetCategoryId(), Sku: existing.GetSku(), Featured: existing.GetFeatured(),
	}
	if req.Name != nil {
		upd.Name = strings.TrimSpace(*req.Name)
	}
	if req.Slug != nil {
		upd.Slug = strings.TrimSpace(*req.Slug)
	}
	if req.Description != nil {
		upd.Description = *req.Description
	}
	if req.PriceCents != nil {
		upd.PriceCents = *req.PriceCents
	}
	if req.Currency != nil && *req.Currency != "" {
		upd.Currency = *req.Currency
	}
	if req.ImageURL != nil {
		upd.ImageUrl = *req.ImageURL
	}
	if req.CategoryID != nil {
		upd.CategoryId = *req.CategoryID
	}
	if req.SKU != nil {
		upd.Sku = strings.TrimSpace(*req.SKU)
	}
	if req.Featured != nil {
		upd.Featured = *req.Featured
	}
	updated, err := g.catalog.UpdateProduct(ctx, upd)
	if err != nil {
		grpcError(c, err)
		return
	}
	stock, err := g.inventory.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: updated.GetId()})
	available := int32(0)
	if err == nil {
		available = stock.GetAvailable()
	}
	c.JSON(http.StatusOK, productJSONFromProto(updated, available))
}

func (g *Gateway) deleteProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if _, err := g.catalog.DeleteProduct(ctx, &catalogv1.DeleteProductRequest{Id: c.Param("id")}); err != nil {
		grpcError(c, err)
		return
	}
	_, _ = g.inventory.DeleteStock(ctx, &inventoryv1.DeleteStockRequest{ProductId: c.Param("id")})
	c.Status(http.StatusNoContent)
}

type categoryPayload struct {
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

func (g *Gateway) createCategory(c *gin.Context) {
	var req categoryPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Slug) == "" {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "name and slug are required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	created, err := g.catalog.CreateCategory(ctx, &catalogv1.CreateCategoryRequest{
		Name: strings.TrimSpace(req.Name), Slug: strings.TrimSpace(req.Slug), Description: req.Description, ImageUrl: req.ImageURL,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusCreated, categoryJSONFromProto(created))
}

func (g *Gateway) updateCategory(c *gin.Context) {
	var req categoryPayload
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	updated, err := g.catalog.UpdateCategory(ctx, &catalogv1.UpdateCategoryRequest{
		Id: c.Param("id"), Name: strings.TrimSpace(req.Name), Slug: strings.TrimSpace(req.Slug),
		Description: req.Description, ImageUrl: req.ImageURL,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, categoryJSONFromProto(updated))
}

func (g *Gateway) deleteCategory(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	if _, err := g.catalog.DeleteCategory(ctx, &catalogv1.DeleteCategoryRequest{Id: c.Param("id")}); err != nil {
		grpcError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (g *Gateway) listInventory(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.inventory.ListInventory(ctx, &inventoryv1.ListInventoryRequest{
		Page: int32(intQuery(c, "page", 1)), PageSize: int32(intQuery(c, "pageSize", 20)),
		LowStockOnly: boolQuery(c, "lowStock"), Query: c.Query("query"),
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]inventoryItemJSON, 0, len(res.GetItems()))
	for _, it := range res.GetItems() {
		items = append(items, inventoryJSONFromProto(it))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": res.GetTotal(), "page": res.GetPage(), "pageSize": res.GetPageSize()})
}

func (g *Gateway) updateInventory(c *gin.Context) {
	var req struct {
		Quantity          *int32 `json:"quantity"`
		LowStockThreshold *int32 `json:"lowStockThreshold"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Quantity == nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "quantity is required")
		return
	}
	if *req.Quantity < 0 {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "quantity cannot be negative")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	existing, err := g.inventory.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: c.Param("productId")})
	if err != nil {
		grpcError(c, err)
		return
	}
	threshold := existing.GetLowStockThreshold()
	if threshold <= 0 {
		threshold = 5
	}
	if req.LowStockThreshold != nil && *req.LowStockThreshold > 0 {
		threshold = *req.LowStockThreshold
	}
	updated, err := g.inventory.SetStock(ctx, &inventoryv1.SetStockRequest{
		ProductId: c.Param("productId"), Sku: existing.GetSku(), Quantity: *req.Quantity, LowStockThreshold: threshold,
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, inventoryJSONFromProto(updated))
}

func (g *Gateway) adminListOrders(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.orders.ListOrders(ctx, &orderv1.ListOrdersRequest{
		IsAdmin: true, Status: c.Query("status"),
		Page: int32(intQuery(c, "page", 1)), PageSize: int32(intQuery(c, "pageSize", 20)),
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]orderJSON, 0, len(res.GetItems()))
	for _, o := range res.GetItems() {
		items = append(items, orderJSONFromProto(o))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": res.GetTotal(), "page": res.GetPage(), "pageSize": res.GetPageSize()})
}

func (g *Gateway) updateOrderStatus(c *gin.Context) {
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "status is required")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	o, err := g.orders.UpdateOrderStatus(ctx, &orderv1.UpdateOrderStatusRequest{Id: c.Param("id"), Status: req.Status})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, orderJSONFromProto(o))
}
