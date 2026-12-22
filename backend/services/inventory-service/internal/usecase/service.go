package usecase

import (
	"context"
	"errors"
	"log/slog"
	"time"

	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/seed"
	"github.com/nexus-commerce/backend/services/inventory-service/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type InventoryServer struct {
	inventoryv1.UnimplementedInventoryServiceServer
	store Store
	bus   events.Bus
	gate  ReservationGate
	log   *slog.Logger
}

type ReservationGate interface {
	Reserve(context.Context, string, string, int32, int32) (bool, error)
	Release(context.Context, string, string, int32) error
	Invalidate(context.Context, string) error
}

func NewInventoryServer(store Store, bus events.Bus, gate ReservationGate, log *slog.Logger) *InventoryServer {
	return &InventoryServer{store: store, bus: bus, gate: gate, log: log}
}

func (s *InventoryServer) invalidateGate(ctx context.Context, productID string) {
	if s.gate != nil {
		if err := s.gate.Invalidate(ctx, productID); err != nil && s.log != nil {
			s.log.Warn("redis_inventory_cache_invalidate_failed", "product_id", productID, "error", err)
		}
	}
}

func toProtoItem(it Item) *inventoryv1.InventoryItem {
	return &inventoryv1.InventoryItem{
		ProductId:         it.ProductID,
		Sku:               it.SKU,
		Quantity:          it.Quantity,
		Reserved:          it.Reserved,
		Available:         it.Available(),
		LowStockThreshold: it.LowStockThreshold,
		UpdatedAt:         it.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *InventoryServer) emit(ctx context.Context, subject string, data map[string]any) {
	if s.bus == nil {
		return
	}
	_ = s.bus.Publish(ctx, subject, events.Event{Data: data})
}

func (s *InventoryServer) GetStock(ctx context.Context, req *inventoryv1.GetStockRequest) (*inventoryv1.InventoryItem, error) {
	it, err := s.store.Get(ctx, req.GetProductId())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "stock record not found")
		}
		return nil, status.Error(codes.Internal, "failed to load stock")
	}
	return toProtoItem(it), nil
}

func (s *InventoryServer) GetStockBatch(ctx context.Context, req *inventoryv1.GetStockBatchRequest) (*inventoryv1.GetStockBatchResponse, error) {
	items, err := s.store.GetBatch(ctx, req.GetProductIds())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to load stock")
	}
	out := make([]*inventoryv1.InventoryItem, 0, len(items))
	for _, it := range items {
		out = append(out, toProtoItem(it))
	}
	return &inventoryv1.GetStockBatchResponse{Items: out}, nil
}

func (s *InventoryServer) SetStock(ctx context.Context, req *inventoryv1.SetStockRequest) (*inventoryv1.InventoryItem, error) {
	if req.GetProductId() == "" {
		return nil, status.Error(codes.InvalidArgument, "product id required")
	}
	threshold := req.GetLowStockThreshold()
	if threshold <= 0 {
		threshold = 5
	}
	it, err := s.store.Set(ctx, Item{
		ProductID: req.GetProductId(), SKU: req.GetSku(), Quantity: req.GetQuantity(), LowStockThreshold: threshold,
	})
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	s.invalidateGate(ctx, it.ProductID)
	s.emit(ctx, "inventory.updated", map[string]any{"product_id": it.ProductID, "stock": it.Available()})
	if it.Low() {
		s.emit(ctx, "inventory.low", map[string]any{"product_id": it.ProductID, "sku": it.SKU, "stock": it.Available()})
	}
	return toProtoItem(it), nil
}

func (s *InventoryServer) ReserveStock(ctx context.Context, req *inventoryv1.ReserveStockRequest) (*inventoryv1.ReserveStockResponse, error) {
	if req.GetOrderId() == "" || req.GetProductId() == "" || req.GetQuantity() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "order id, product id, and positive quantity are required")
	}
	gateAttempted, gateAllowed := false, false
	if s.gate != nil {
		if current, getErr := s.store.Get(ctx, req.GetProductId()); getErr == nil {
			allowed, gateErr := s.gate.Reserve(ctx, req.GetOrderId(), req.GetProductId(), req.GetQuantity(), current.Available())
			gateAttempted = true
			if errors.Is(gateErr, domain.ErrReservationConflict) {
				return nil, status.Error(codes.FailedPrecondition, "reservation conflicts with existing order reservation")
			}
			if gateErr == nil {
				gateAllowed = allowed
			} else if s.log != nil {
				s.log.Warn("redis_inventory_gate_failed_using_postgres", "product_id", req.GetProductId(), "error", gateErr)
			}
		}
	}
	it, err := s.store.Reserve(ctx, req.GetOrderId(), req.GetProductId(), req.GetQuantity())
	if err != nil {
		if gateAttempted {
			if cleanupErr := s.gate.Release(ctx, req.GetOrderId(), req.GetProductId(), req.GetQuantity()); cleanupErr != nil && s.log != nil {
				s.log.Warn("redis_inventory_hold_cleanup_failed", "order_id", req.GetOrderId(), "product_id", req.GetProductId(), "error", cleanupErr)
			}
			s.invalidateGate(ctx, req.GetProductId())
		}
		if errors.Is(err, domain.ErrInsufficientStock) || errors.Is(err, errNotFound) {
			return &inventoryv1.ReserveStockResponse{Success: false, Message: "insufficient stock"}, nil
		}
		if errors.Is(err, domain.ErrReservationConflict) {
			return nil, status.Error(codes.FailedPrecondition, "reservation conflicts with existing order reservation")
		}
		return nil, status.Error(codes.Unavailable, "inventory reservation could not be persisted")
	}
	if s.gate != nil && (!gateAttempted || !gateAllowed) {
		// PostgreSQL accepted a reservation that the cache could not admit.
		// Drop only the counter so the next Lua call initializes from durable stock.
		s.invalidateGate(ctx, req.GetProductId())
	}
	s.emit(ctx, "inventory.updated", map[string]any{"product_id": it.ProductID, "stock": it.Available(), "order_id": req.GetOrderId()})
	if it.Low() {
		s.emit(ctx, "inventory.low", map[string]any{"product_id": it.ProductID, "sku": it.SKU, "stock": it.Available()})
	}
	return &inventoryv1.ReserveStockResponse{Success: true, Available: it.Available()}, nil
}

func (s *InventoryServer) ReleaseStock(ctx context.Context, req *inventoryv1.ReleaseStockRequest) (*inventoryv1.ReleaseStockResponse, error) {
	it, hasReservation, err := s.store.Release(ctx, req.GetOrderId(), req.GetProductId(), req.GetQuantity())
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "stock record not found")
		}
		return nil, status.Error(codes.Unavailable, "inventory release could not be persisted")
	}
	if s.gate != nil {
		if hasReservation {
			if err := s.gate.Release(ctx, req.GetOrderId(), req.GetProductId(), req.GetQuantity()); err != nil && s.log != nil {
				s.log.Warn("redis_inventory_release_cache_failed", "order_id", req.GetOrderId(), "product_id", req.GetProductId(), "error", err)
			}
		} else {
			s.invalidateGate(ctx, req.GetProductId())
		}
	}
	s.emit(ctx, "inventory.updated", map[string]any{"product_id": it.ProductID, "stock": it.Available(), "order_id": req.GetOrderId()})
	return &inventoryv1.ReleaseStockResponse{Success: true}, nil
}

func (s *InventoryServer) ListInventory(ctx context.Context, req *inventoryv1.ListInventoryRequest) (*inventoryv1.ListInventoryResponse, error) {
	page, size := int(req.GetPage()), int(req.GetPageSize())
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	items, total, err := s.store.List(ctx, page, size, req.GetLowStockOnly(), req.GetQuery())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list inventory")
	}
	out := make([]*inventoryv1.InventoryItem, 0, len(items))
	for _, it := range items {
		out = append(out, toProtoItem(it))
	}
	return &inventoryv1.ListInventoryResponse{Items: out, Total: total, Page: int32(page), PageSize: int32(size)}, nil
}

func (s *InventoryServer) LowStockCount(ctx context.Context, _ *inventoryv1.LowStockCountRequest) (*inventoryv1.LowStockCountResponse, error) {
	n, err := s.store.LowStockCount(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count low stock")
	}
	return &inventoryv1.LowStockCountResponse{Count: n}, nil
}

func (s *InventoryServer) DeleteStock(ctx context.Context, req *inventoryv1.DeleteStockRequest) (*inventoryv1.DeleteStockResponse, error) {
	if err := s.store.Delete(ctx, req.GetProductId()); err != nil {
		return nil, status.Error(codes.Internal, "failed to delete stock")
	}
	s.invalidateGate(ctx, req.GetProductId())
	return &inventoryv1.DeleteStockResponse{Success: true}, nil
}

func SeedInventory(ctx context.Context, store Store) (int, error) {
	count := 0
	for _, p := range seed.Products {
		if _, err := store.Get(ctx, p.ID); err == nil {
			continue
		} else if !errors.Is(err, errNotFound) {
			return count, err
		}
		if _, err := store.Set(ctx, Item{
			ProductID: p.ID, SKU: p.SKU, Quantity: p.Stock, LowStockThreshold: p.Threshold,
		}); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
