package httptransport

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/pkg/config"
	"github.com/nexus-commerce/backend/pkg/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Gateway struct {
	auth          authv1.AuthServiceClient
	users         userv1.UserServiceClient
	catalog       catalogv1.CatalogServiceClient
	inventory     inventoryv1.InventoryServiceClient
	cart          cartv1.CartServiceClient
	orders        orderv1.OrderServiceClient
	payments      paymentv1.PaymentServiceClient
	search        searchv1.SearchServiceClient
	notifications notificationv1.NotificationServiceClient
	log           *slog.Logger
	engine        *gin.Engine
	authorizer    Authorizer
}

// Authorizer evaluates whether an authenticated role may access a resource.
type Authorizer interface {
	Enforce(subject, object, action string) (bool, error)
}

func NewGateway(
	auth authv1.AuthServiceClient,
	users userv1.UserServiceClient,
	catalog catalogv1.CatalogServiceClient,
	inventory inventoryv1.InventoryServiceClient,
	cart cartv1.CartServiceClient,
	orders orderv1.OrderServiceClient,
	payments paymentv1.PaymentServiceClient,
	search searchv1.SearchServiceClient,
	notifications notificationv1.NotificationServiceClient,
	authorizer Authorizer,
	log *slog.Logger,
	allowedOrigins []string,
) *Gateway {
	g := &Gateway{
		auth: auth, users: users, catalog: catalog, inventory: inventory, cart: cart,
		orders: orders, payments: payments, search: search, notifications: notifications, log: log,
		authorizer: authorizer,
	}
	r := httpx.NewServer("api-gateway", log)
	r.Use(httpx.CORS(allowedOrigins))
	r.Use(httpx.APIEnvelope())
	r.NoRoute(func(c *gin.Context) {
		httpx.Abort(c, http.StatusNotFound, "not_found", "route not found")
	})
	r.NoMethod(func(c *gin.Context) {
		httpx.Abort(c, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	})
	g.engine = r
	g.routes()
	return g
}

func (g *Gateway) Handler() http.Handler { return g.engine }

func (g *Gateway) routes() {
	r := g.engine

	// Public routes
	r.GET("/openapi.yaml", g.serveOpenAPI)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", g.register)
		v1.POST("/auth/login", g.login)
		v1.POST("/auth/refresh", g.refresh)
		v1.POST("/auth/logout", g.logout)
		v1.GET("/products", g.listProducts)
		v1.GET("/products/:slug", g.getProduct)
		v1.GET("/categories", g.listCategories)
		v1.GET("/categories/:slug", g.getCategory)
		v1.GET("/search", g.searchProducts)

		// Cart works for guests (X-Cart-Id header) and authenticated users.
		cart := v1.Group("")
		cart.Use(g.optionalAuth())
		{
			cart.GET("/cart", g.getCart)
			cart.POST("/cart/items", g.addCartItem)
			cart.PATCH("/cart/items/:id", g.updateCartItem)
			cart.DELETE("/cart/items/:id", g.removeCartItem)
			cart.DELETE("/cart", g.clearCart)
		}
	}

	// Authenticated routes
	authed := v1.Group("")
	authed.Use(g.requireAuth(), g.authorize())
	{
		authed.GET("/auth/me", g.me)
		authed.GET("/users/me", g.getProfile)
		authed.PATCH("/users/me", g.updateProfile)
		authed.GET("/users/me/addresses", g.listAddresses)
		authed.POST("/users/me/addresses", g.createAddress)
		authed.PATCH("/users/me/addresses/:id", g.updateAddress)
		authed.DELETE("/users/me/addresses/:id", g.deleteAddress)
		authed.POST("/users/me/addresses/:id/default", g.setDefaultAddress)

		authed.POST("/orders", g.createOrder)
		authed.GET("/orders", g.listOrders)
		authed.GET("/orders/:id", g.getOrder)
		authed.GET("/notifications", g.listNotifications)
	}

	// Admin routes
	admin := v1.Group("/admin")
	admin.Use(g.requireAuth(), g.authorize())
	{
		admin.GET("/stats", g.adminStats)
		admin.POST("/products", g.createProduct)
		admin.PATCH("/products/:id", g.updateProduct)
		admin.DELETE("/products/:id", g.deleteProduct)
		admin.POST("/categories", g.createCategory)
		admin.PATCH("/categories/:id", g.updateCategory)
		admin.DELETE("/categories/:id", g.deleteCategory)
		admin.GET("/inventory", g.listInventory)
		admin.PATCH("/inventory/:productId", g.updateInventory)
		admin.GET("/orders", g.adminListOrders)
		admin.PATCH("/orders/:id/status", g.updateOrderStatus)
		admin.GET("/notifications", g.adminListNotifications)
	}
}

type ctxKey string

const (
	ctxUserID = "auth_user_id"
	ctxEmail  = "auth_email"
	ctxRole   = "auth_role"
)

func (g *Gateway) authenticate(c *gin.Context, required bool) bool {
	header := c.GetHeader("Authorization")
	token := ""
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		token = strings.TrimSpace(header[7:])
	}
	if token == "" {
		if required {
			httpx.Abort(c, http.StatusUnauthorized, "unauthorized", "authentication required")
		}
		return !required
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	res, err := g.auth.ValidateToken(ctx, &authv1.ValidateTokenRequest{AccessToken: token})
	if err != nil || !res.GetValid() {
		if !required {
			// Anonymous cart access is still allowed with an expired token;
			// the storefront refreshes tokens on 401 for protected routes.
			return true
		}
		httpx.Abort(c, http.StatusUnauthorized, "unauthorized", "invalid or expired access token")
		return false
	}
	c.Set(ctxUserID, res.GetUserId())
	c.Set(ctxEmail, res.GetEmail())
	c.Set(ctxRole, res.GetRole())
	return true
}

func (g *Gateway) requireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !g.authenticate(c, true) {
			return
		}
		c.Next()
	}
}

func (g *Gateway) optionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		g.authenticate(c, false)
		c.Next()
	}
}

func (g *Gateway) authorize() gin.HandlerFunc {
	return func(c *gin.Context) {
		allowed, err := g.authorizer.Enforce(c.GetString(ctxRole), c.FullPath(), c.Request.Method)
		if err != nil {
			g.log.Error("authorization_evaluation_failed", "path", c.FullPath(), "error", err)
			httpx.Abort(c, http.StatusInternalServerError, "internal_error", "authorization could not be evaluated")
			return
		}
		if !allowed {
			httpx.Abort(c, http.StatusForbidden, "forbidden", "permission denied")
			return
		}
		c.Next()
	}
}

func userID(c *gin.Context) string    { return c.GetString(ctxUserID) }
func userEmail(c *gin.Context) string { return c.GetString(ctxEmail) }

func (g *Gateway) serveOpenAPI(c *gin.Context) {
	c.File(config.Get("OPENAPI_FILE", "api/openapi/nexus.yaml"))
}

// grpcError maps a gRPC status error onto the REST error envelope.
func grpcError(c *gin.Context, err error) {
	st, ok := status.FromError(err)
	if !ok {
		httpx.Abort(c, http.StatusInternalServerError, "internal_error", "unexpected error")
		return
	}
	msg := st.Message()
	switch st.Code() {
	case codes.InvalidArgument:
		httpx.Abort(c, http.StatusBadRequest, "invalid_request", msg)
	case codes.NotFound:
		httpx.Abort(c, http.StatusNotFound, "not_found", msg)
	case codes.AlreadyExists:
		httpx.Abort(c, http.StatusConflict, "conflict", msg)
	case codes.Unauthenticated:
		httpx.Abort(c, http.StatusUnauthorized, "unauthorized", msg)
	case codes.PermissionDenied:
		httpx.Abort(c, http.StatusForbidden, "forbidden", msg)
	case codes.FailedPrecondition:
		httpx.Abort(c, http.StatusUnprocessableEntity, "failed_precondition", msg)
	case codes.Unavailable:
		httpx.Abort(c, http.StatusServiceUnavailable, "service_unavailable", msg)
	default:
		httpx.Abort(c, http.StatusInternalServerError, "internal_error", msg)
	}
}
