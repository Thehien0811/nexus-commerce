package domain

import (
	"context"
	"time"
)

type Notification struct {
	ID, SourceEventID, UserID, Email, Channel, Template, Subject, Body, Status string
	CreatedAt                                                                  time.Time
}

type Repository interface {
	Create(context.Context, Notification) (Notification, error)
	List(context.Context, string, int) ([]Notification, error)
}
