package usecase

import "github.com/nexus-commerce/backend/services/user-service/internal/domain"

type Profile = domain.Profile
type Address = domain.Address
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
