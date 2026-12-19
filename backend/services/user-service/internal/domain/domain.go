package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

type Profile struct {
	UserID    string
	Email     string
	Name      string
	Phone     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Address struct {
	ID         string
	UserID     string
	Label      string
	FullName   string
	Phone      string
	Line1      string
	Line2      string
	City       string
	State      string
	PostalCode string
	Country    string
	IsDefault  bool
}

type Repository interface {
	GetProfile(context.Context, string, string, string) (Profile, error)
	UpdateProfile(context.Context, string, string, string) (Profile, error)
	ListAddresses(context.Context, string) ([]Address, error)
	GetAddress(context.Context, string, string) (Address, error)
	CreateAddress(context.Context, Address) (Address, error)
	UpdateAddress(context.Context, Address) (Address, error)
	DeleteAddress(context.Context, string, string) error
	SetDefaultAddress(context.Context, string, string) (Address, error)
}
