package usecase

import "github.com/nexus-commerce/backend/services/order-service/internal/domain"

type ShippingAddress = domain.ShippingAddress
type OrderItem = domain.OrderItem
type Order = domain.Order
type ListFilter = domain.ListFilter
type DayStat = domain.DayStat
type Stats = domain.Stats
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
