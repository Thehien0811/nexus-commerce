package usecase

import "github.com/nexus-commerce/backend/services/inventory-service/internal/domain"

type Item = domain.Item
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
