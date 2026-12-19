package usecase

import "github.com/nexus-commerce/backend/services/auth-service/internal/domain"

type User = domain.User
type Store = domain.UserRepository

var errNotFound = domain.ErrNotFound
var errEmailExists = domain.ErrEmailExists
