package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrEmailExists = errors.New("email already registered")
)

type User struct {
	ID           string
	Email        string
	Name         string
	Role         string
	PasswordHash string
	CreatedAt    time.Time
}

type UserRepository interface {
	CreateUser(context.Context, User) (User, error)
	GetByEmail(context.Context, string) (User, error)
	GetByID(context.Context, string) (User, error)
	Count(context.Context) (int64, error)
}

type RefreshTokenRepository interface {
	Get(context.Context, string) (string, bool, error)
	Set(context.Context, string, string, time.Duration) error
	Delete(context.Context, string) error
}
