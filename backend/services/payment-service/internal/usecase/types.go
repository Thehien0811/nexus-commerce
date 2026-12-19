package usecase

import "github.com/nexus-commerce/backend/services/payment-service/internal/domain"

type Payment = domain.Payment
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
