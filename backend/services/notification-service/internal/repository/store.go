package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/nexus-commerce/backend/services/notification-service/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification = domain.Notification
type Store = domain.Repository

type pgStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) Store { return &pgStore{pool: pool} }

const notificationColumns = `id,source_event_id,user_id,email,channel,template,subject,body,status,created_at`

func scanNotification(row interface{ Scan(...any) error }) (Notification, error) {
	var n Notification
	err := row.Scan(&n.ID, &n.SourceEventID, &n.UserID, &n.Email, &n.Channel, &n.Template, &n.Subject, &n.Body, &n.Status, &n.CreatedAt)
	return n, err
}

func (p *pgStore) Create(ctx context.Context, n Notification) (Notification, error) {
	saved, err := scanNotification(p.pool.QueryRow(ctx, `INSERT INTO notifications
		(id,source_event_id,user_id,email,channel,template,subject,body,status,created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (source_event_id) WHERE source_event_id <> '' DO NOTHING RETURNING `+notificationColumns,
		n.ID, n.SourceEventID, n.UserID, n.Email, n.Channel, n.Template, n.Subject, n.Body, n.Status, n.CreatedAt))
	if errors.Is(err, pgx.ErrNoRows) && n.SourceEventID != "" {
		return scanNotification(p.pool.QueryRow(ctx, `SELECT `+notificationColumns+` FROM notifications WHERE source_event_id=$1`, n.SourceEventID))
	}
	if err != nil {
		return Notification{}, err
	}
	return saved, nil
}

func (p *pgStore) List(ctx context.Context, userID string, limit int) ([]Notification, error) {
	query := `SELECT ` + notificationColumns + ` FROM notifications`
	args := make([]any, 0, 2)
	if userID != "" {
		args = append(args, userID)
		query += fmt.Sprintf(` WHERE user_id=$%d`, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, len(args))
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Notification, 0, limit)
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
