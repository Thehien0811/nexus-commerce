package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/pkg/kv"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ProductSnapshot struct {
	ID       string
	Name     string
	Slug     string
	ImageURL string
	Price    int64
	SKU      string
}

type CatalogClient interface {
	GetProduct(ctx context.Context, id string) (ProductSnapshot, error)
}

type InventoryClient interface {
	GetAvailable(ctx context.Context, productID string) (int32, error)
}

type grpcCatalogClient struct {
	c catalogv1.CatalogServiceClient
}

// NewGRPCCatalogClient adapts the generated catalog client for cart operations.
func NewGRPCCatalogClient(c catalogv1.CatalogServiceClient) CatalogClient {
	return grpcCatalogClient{c: c}
}

func (g grpcCatalogClient) GetProduct(ctx context.Context, id string) (ProductSnapshot, error) {
	p, err := g.c.GetProduct(ctx, &catalogv1.GetProductRequest{Id: id})
	if err != nil {
		return ProductSnapshot{}, err
	}
	return ProductSnapshot{ID: p.GetId(), Name: p.GetName(), Slug: p.GetSlug(), ImageURL: p.GetImageUrl(), Price: p.GetPriceCents(), SKU: p.GetSku()}, nil
}

type grpcInventoryClient struct {
	c inventoryv1.InventoryServiceClient
}

// NewGRPCInventoryClient adapts the generated inventory client for cart operations.
func NewGRPCInventoryClient(c inventoryv1.InventoryServiceClient) InventoryClient {
	return grpcInventoryClient{c: c}
}

func (g grpcInventoryClient) GetAvailable(ctx context.Context, productID string) (int32, error) {
	it, err := g.c.GetStock(ctx, &inventoryv1.GetStockRequest{ProductId: productID})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return 0, nil
		}
		return 0, err
	}
	return it.GetAvailable(), nil
}

type storedItem struct {
	ID        string `json:"id"`
	ProductID string `json:"productId"`
	Quantity  int32  `json:"quantity"`
}

type storedCart struct {
	Items []storedItem `json:"items"`
}

type CartServer struct {
	cartv1.UnimplementedCartServiceServer
	kv        kv.KV
	catalog   CatalogClient
	inventory InventoryClient
	mu        sync.Mutex
}

func NewCartServer(store kv.KV, catalog CatalogClient, inventory InventoryClient) *CartServer {
	return &CartServer{kv: store, catalog: catalog, inventory: inventory}
}

const cartTTL = 14 * 24 * time.Hour

func principal(cartID, userID string) (string, error) {
	if u := strings.TrimSpace(userID); u != "" {
		return u, nil
	}
	if c := strings.TrimSpace(cartID); c != "" {
		return c, nil
	}
	return "", status.Error(codes.InvalidArgument, "cart id or authenticated user required")
}

func (s *CartServer) load(ctx context.Context, key string) (storedCart, error) {
	raw, ok, err := s.kv.Get(ctx, "cart:"+key)
	if err != nil {
		return storedCart{}, status.Error(codes.Internal, "failed to load cart")
	}
	if !ok {
		return storedCart{Items: []storedItem{}}, nil
	}
	var c storedCart
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return storedCart{}, status.Error(codes.Internal, "corrupt cart state")
	}
	if c.Items == nil {
		c.Items = []storedItem{}
	}
	return c, nil
}

func (s *CartServer) save(ctx context.Context, key string, c storedCart) error {
	b, err := json.Marshal(c)
	if err != nil {
		return status.Error(codes.Internal, "failed to encode cart")
	}
	if err := s.kv.Set(ctx, "cart:"+key, string(b), cartTTL); err != nil {
		return status.Error(codes.Internal, "failed to persist cart")
	}
	return nil
}

func (s *CartServer) enrich(ctx context.Context, key string, c storedCart) (*cartv1.Cart, error) {
	out := &cartv1.Cart{Id: key, Items: []*cartv1.CartItem{}}
	for _, it := range c.Items {
		p, err := s.catalog.GetProduct(ctx, it.ProductID)
		if err != nil {
			if status.Code(err) == codes.NotFound {
				continue
			}
			return nil, status.Error(codes.Unavailable, "catalog service unavailable")
		}
		stock, err := s.inventory.GetAvailable(ctx, it.ProductID)
		if err != nil {
			stock = 0
		}
		line := p.Price * int64(it.Quantity)
		out.Items = append(out.Items, &cartv1.CartItem{
			Id: it.ID, ProductId: p.ID, Name: p.Name, Slug: p.Slug, ImageUrl: p.ImageURL,
			PriceCents: p.Price, Quantity: it.Quantity, LineTotalCents: line, Stock: stock, Sku: p.SKU,
		})
		out.SubtotalCents += line
		out.ItemCount += it.Quantity
	}
	return out, nil
}

// migrateGuestCart folds a guest cart into the authenticated user's cart when
// both identities are supplied. This preserves items added before login while
// keeping the authenticated user's cart as the canonical key.
func (s *CartServer) migrateGuestCart(ctx context.Context, cartID, userID string) error {
	cid := strings.TrimSpace(cartID)
	uid := strings.TrimSpace(userID)
	if cid == "" || uid == "" || cid == uid {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	guest, err := s.load(ctx, cid)
	if err != nil {
		return err
	}
	if len(guest.Items) == 0 {
		return nil
	}
	dest, err := s.load(ctx, uid)
	if err != nil {
		return err
	}
	indexByProduct := make(map[string]int, len(dest.Items))
	for i, it := range dest.Items {
		indexByProduct[it.ProductID] = i
	}
	for _, gi := range guest.Items {
		if idx, ok := indexByProduct[gi.ProductID]; ok {
			dest.Items[idx].Quantity += gi.Quantity
			continue
		}
		dest.Items = append(dest.Items, gi)
		indexByProduct[gi.ProductID] = len(dest.Items) - 1
	}
	if err := s.save(ctx, uid, dest); err != nil {
		return err
	}
	if err := s.kv.Delete(ctx, "cart:"+cid); err != nil {
		return status.Error(codes.Internal, "failed to clear guest cart")
	}
	return nil
}

func (s *CartServer) GetCart(ctx context.Context, req *cartv1.GetCartRequest) (*cartv1.Cart, error) {
	key, err := principal(req.GetCartId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	if err := s.migrateGuestCart(ctx, req.GetCartId(), req.GetUserId()); err != nil {
		return nil, err
	}
	c, err := s.load(ctx, key)
	if err != nil {
		return nil, err
	}
	return s.enrich(ctx, key, c)
}

func (s *CartServer) AddItem(ctx context.Context, req *cartv1.AddItemRequest) (*cartv1.Cart, error) {
	key, err := principal(req.GetCartId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	qty := req.GetQuantity()
	if qty < 1 {
		qty = 1
	}
	svc := req.GetProductId()
	if svc == "" {
		return nil, status.Error(codes.InvalidArgument, "product id required")
	}
	if err := s.migrateGuestCart(ctx, req.GetCartId(), req.GetUserId()); err != nil {
		return nil, err
	}
	p, err := s.catalog.GetProduct(ctx, svc)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Unavailable, "catalog service unavailable")
	}
	stock, err := s.inventory.GetAvailable(ctx, svc)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "inventory service unavailable")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.load(ctx, key)
	if err != nil {
		return nil, err
	}
	found := false
	var newQty int32
	for i := range c.Items {
		if c.Items[i].ProductID == p.ID {
			newQty = c.Items[i].Quantity + qty
			if newQty > stock {
				return nil, status.Errorf(codes.FailedPrecondition, "only %d in stock", stock)
			}
			c.Items[i].Quantity = newQty
			found = true
			break
		}
	}
	if !found {
		if qty > stock {
			return nil, status.Errorf(codes.FailedPrecondition, "only %d in stock", stock)
		}
		c.Items = append(c.Items, storedItem{ID: ids.New(), ProductID: p.ID, Quantity: qty})
	}
	if err := s.save(ctx, key, c); err != nil {
		return nil, err
	}
	return s.enrich(ctx, key, c)
}

func (s *CartServer) UpdateItem(ctx context.Context, req *cartv1.UpdateItemRequest) (*cartv1.Cart, error) {
	key, err := principal(req.GetCartId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	if err := s.migrateGuestCart(ctx, req.GetCartId(), req.GetUserId()); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.load(ctx, key)
	if err != nil {
		return nil, err
	}
	idx := -1
	for i := range c.Items {
		if c.Items[i].ID == req.GetItemId() {
			idx = i
			break
		}
	}
	if idx == -1 {
		return nil, status.Error(codes.NotFound, "cart item not found")
	}
	qty := req.GetQuantity()
	if qty <= 0 {
		c.Items = append(c.Items[:idx], c.Items[idx+1:]...)
	} else {
		stock, err := s.inventory.GetAvailable(ctx, c.Items[idx].ProductID)
		if err != nil {
			return nil, status.Error(codes.Unavailable, "inventory service unavailable")
		}
		if qty > stock {
			return nil, status.Errorf(codes.FailedPrecondition, "only %d in stock", stock)
		}
		c.Items[idx].Quantity = qty
	}
	if err := s.save(ctx, key, c); err != nil {
		return nil, err
	}
	return s.enrich(ctx, key, c)
}

func (s *CartServer) RemoveItem(ctx context.Context, req *cartv1.RemoveItemRequest) (*cartv1.Cart, error) {
	key, err := principal(req.GetCartId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	if err := s.migrateGuestCart(ctx, req.GetCartId(), req.GetUserId()); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.load(ctx, key)
	if err != nil {
		return nil, err
	}
	items := c.Items[:0]
	for _, it := range c.Items {
		if it.ID != req.GetItemId() {
			items = append(items, it)
		}
	}
	c.Items = items
	if err := s.save(ctx, key, c); err != nil {
		return nil, err
	}
	return s.enrich(ctx, key, c)
}

func (s *CartServer) ClearCart(ctx context.Context, req *cartv1.ClearCartRequest) (*cartv1.Cart, error) {
	key, err := principal(req.GetCartId(), req.GetUserId())
	if err != nil {
		return nil, err
	}
	if err := s.migrateGuestCart(ctx, req.GetCartId(), req.GetUserId()); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := storedCart{Items: []storedItem{}}
	if err := s.save(ctx, key, c); err != nil {
		return nil, err
	}
	return s.enrich(ctx, key, c)
}

var _ = errors.New
