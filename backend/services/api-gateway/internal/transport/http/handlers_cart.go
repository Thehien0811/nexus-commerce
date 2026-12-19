package httptransport

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	"github.com/nexus-commerce/backend/pkg/httpx"
)

type cartItemJSON struct {
	ID             string `json:"id"`
	ProductID      string `json:"productId"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	ImageURL       string `json:"imageUrl"`
	PriceCents     int64  `json:"priceCents"`
	Quantity       int32  `json:"quantity"`
	LineTotalCents int64  `json:"lineTotalCents"`
	Stock          int32  `json:"stock"`
	SKU            string `json:"sku"`
}

type cartJSON struct {
	ID            string         `json:"id"`
	Items         []cartItemJSON `json:"items"`
	SubtotalCents int64          `json:"subtotalCents"`
	ItemCount     int32          `json:"itemCount"`
}

func cartJSONFromProto(c *cartv1.Cart) cartJSON {
	items := make([]cartItemJSON, 0, len(c.GetItems()))
	for _, it := range c.GetItems() {
		items = append(items, cartItemJSON{
			ID: it.GetId(), ProductID: it.GetProductId(), Name: it.GetName(), Slug: it.GetSlug(),
			ImageURL: it.GetImageUrl(), PriceCents: it.GetPriceCents(), Quantity: it.GetQuantity(),
			LineTotalCents: it.GetLineTotalCents(), Stock: it.GetStock(), SKU: it.GetSku(),
		})
	}
	return cartJSON{ID: c.GetId(), Items: items, SubtotalCents: c.GetSubtotalCents(), ItemCount: c.GetItemCount()}
}

func cartIdentity(c *gin.Context) (string, string) {
	return c.GetHeader("X-Cart-Id"), userID(c)
}

func (g *Gateway) getCart(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	cartID, uid := cartIdentity(c)
	res, err := g.cart.GetCart(ctx, &cartv1.GetCartRequest{CartId: cartID, UserId: uid})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, cartJSONFromProto(res))
}

func (g *Gateway) addCartItem(c *gin.Context) {
	var req struct {
		ProductID string `json:"productId" binding:"required"`
		Quantity  int32  `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "productId is required")
		return
	}
	if req.Quantity < 1 {
		req.Quantity = 1
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	cartID, uid := cartIdentity(c)
	res, err := g.cart.AddItem(ctx, &cartv1.AddItemRequest{CartId: cartID, UserId: uid, ProductId: req.ProductID, Quantity: req.Quantity})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, cartJSONFromProto(res))
}

func (g *Gateway) updateCartItem(c *gin.Context) {
	var req struct {
		Quantity int32 `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	cartID, uid := cartIdentity(c)
	res, err := g.cart.UpdateItem(ctx, &cartv1.UpdateItemRequest{CartId: cartID, UserId: uid, ItemId: c.Param("id"), Quantity: req.Quantity})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, cartJSONFromProto(res))
}

func (g *Gateway) removeCartItem(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	cartID, uid := cartIdentity(c)
	res, err := g.cart.RemoveItem(ctx, &cartv1.RemoveItemRequest{CartId: cartID, UserId: uid, ItemId: c.Param("id")})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, cartJSONFromProto(res))
}

func (g *Gateway) clearCart(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	cartID, uid := cartIdentity(c)
	res, err := g.cart.ClearCart(ctx, &cartv1.ClearCartRequest{CartId: cartID, UserId: uid})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, cartJSONFromProto(res))
}
