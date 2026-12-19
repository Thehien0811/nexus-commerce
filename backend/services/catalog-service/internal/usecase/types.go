package usecase

import "github.com/nexus-commerce/backend/services/catalog-service/internal/domain"

type Category = domain.Category
type Product = domain.Product
type Filter = domain.Filter
type Store = domain.Repository

var errNotFound = domain.ErrNotFound
var errConflict = domain.ErrConflict
var errInUse = domain.ErrInUse
var errInvalid = domain.ErrInvalid
