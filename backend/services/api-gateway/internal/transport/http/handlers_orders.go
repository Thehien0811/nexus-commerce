package httptransport

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"google.golang.org/grpc/metadata"
)

type shippingAddressJSON struct {
	FullName   string `json:"fullName"`
	Phone      string `json:"phone"`
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
}

type orderItemJSON struct {
	ID             string `json:"id"`
	ProductID      string `json:"productId"`
	Name           string `json:"name"`
	SKU            string `json:"sku"`
	PriceCents     int64  `json:"priceCents"`
	Quantity       int32  `json:"quantity"`
	LineTotalCents int64  `json:"lineTotalCents"`
}

type orderJSON struct {
	ID              string              `json:"id"`
	UserID          string              `json:"userId"`
	UserEmail       string              `json:"userEmail"`
	Status          string              `json:"status"`
	PaymentStatus   string              `json:"paymentStatus"`
	PaymentID       string              `json:"paymentId"`
	PaymentMethod   string              `json:"paymentMethod"`
	SubtotalCents   int64               `json:"subtotalCents"`
	ShippingCents   int64               `json:"shippingCents"`
	TotalCents      int64               `json:"totalCents"`
	Currency        string              `json:"currency"`
	ShippingAddress shippingAddressJSON `json:"shippingAddress"`
	Items           []orderItemJSON     `json:"items"`
	CreatedAt       string              `json:"createdAt"`
	UpdatedAt       string              `json:"updatedAt"`
}

func orderJSONFromProto(o *orderv1.Order) orderJSON {
	sa := o.GetShippingAddress()
	items := make([]orderItemJSON, 0, len(o.GetItems()))
	for _, it := range o.GetItems() {
		items = append(items, orderItemJSON{
			ID: it.GetId(), ProductID: it.GetProductId(), Name: it.GetName(), SKU: it.GetSku(),
			PriceCents: it.GetPriceCents(), Quantity: it.GetQuantity(), LineTotalCents: it.GetLineTotalCents(),
		})
	}
	return orderJSON{
		ID: o.GetId(), UserID: o.GetUserId(), UserEmail: o.GetUserEmail(), Status: o.GetStatus(),
		PaymentStatus: o.GetPaymentStatus(), PaymentID: o.GetPaymentId(), PaymentMethod: o.GetPaymentMethod(),
		SubtotalCents: o.GetSubtotalCents(), ShippingCents: o.GetShippingCents(), TotalCents: o.GetTotalCents(),
		Currency: o.GetCurrency(),
		ShippingAddress: shippingAddressJSON{
			FullName: sa.GetFullName(), Phone: sa.GetPhone(), Line1: sa.GetLine1(), Line2: sa.GetLine2(),
			City: sa.GetCity(), State: sa.GetState(), PostalCode: sa.GetPostalCode(), Country: sa.GetCountry(),
		},
		Items: items, CreatedAt: o.GetCreatedAt(), UpdatedAt: o.GetUpdatedAt(),
	}
}

func (g *Gateway) createOrder(c *gin.Context) {
	var req struct {
		AddressID       string               `json:"addressId"`
		ShippingAddress *shippingAddressJSON `json:"shippingAddress"`
		PaymentMethod   string               `json:"paymentMethod"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", "invalid payload")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	if key := c.GetHeader("Idempotency-Key"); key != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, "idempotency-key", key)
	}
	protoReq := &orderv1.CreateOrderRequest{
		UserId: userID(c), UserEmail: userEmail(c), CartId: c.GetHeader("X-Cart-Id"),
		AddressId: req.AddressID, PaymentMethod: req.PaymentMethod,
	}
	if req.ShippingAddress != nil {
		protoReq.ShippingAddress = &orderv1.ShippingAddress{
			FullName: req.ShippingAddress.FullName, Phone: req.ShippingAddress.Phone, Line1: req.ShippingAddress.Line1,
			Line2: req.ShippingAddress.Line2, City: req.ShippingAddress.City, State: req.ShippingAddress.State,
			PostalCode: req.ShippingAddress.PostalCode, Country: req.ShippingAddress.Country,
		}
	}
	o, err := g.orders.CreateOrder(ctx, protoReq)
	if err != nil {
		grpcError(c, err)
		return
	}
	statusCode := http.StatusCreated
	if o.GetStatus() == "pending" {
		statusCode = http.StatusAccepted
	}
	c.JSON(statusCode, orderJSONFromProto(o))
}

func (g *Gateway) listOrders(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.orders.ListOrders(ctx, &orderv1.ListOrdersRequest{
		UserId: userID(c), Status: c.Query("status"),
		Page: int32(intQuery(c, "page", 1)), PageSize: int32(intQuery(c, "pageSize", 10)),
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

func (g *Gateway) getOrder(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	o, err := g.orders.GetOrder(ctx, &orderv1.GetOrderRequest{Id: c.Param("id"), UserId: userID(c)})
	if err != nil {
		grpcError(c, err)
		return
	}
	c.JSON(http.StatusOK, orderJSONFromProto(o))
}

func (g *Gateway) listNotifications(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.notifications.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{
		UserId: userID(c), Limit: int32(intQuery(c, "limit", 20)),
	})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]*notificationv1.Notification, 0, len(res.GetItems()))
	items = append(items, res.GetItems()...)
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (g *Gateway) adminListNotifications(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	res, err := g.notifications.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{Limit: int32(intQuery(c, "limit", 50))})
	if err != nil {
		grpcError(c, err)
		return
	}
	items := make([]*notificationv1.Notification, 0, len(res.GetItems()))
	items = append(items, res.GetItems()...)
	c.JSON(http.StatusOK, gin.H{"items": items})
}
