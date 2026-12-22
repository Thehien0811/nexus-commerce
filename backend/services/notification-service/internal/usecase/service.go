package usecase

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	"github.com/nexus-commerce/backend/pkg/events"
	"github.com/nexus-commerce/backend/pkg/ids"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NotificationServer struct {
	notificationv1.UnimplementedNotificationServiceServer
	store Store
	log   *slog.Logger
}

func NewNotificationServer(store Store, log *slog.Logger) *NotificationServer {
	return &NotificationServer{store: store, log: log}
}

func toProto(n Notification) *notificationv1.Notification {
	return &notificationv1.Notification{
		Id: n.ID, UserId: n.UserID, Email: n.Email, Channel: n.Channel, Template: n.Template,
		Subject: n.Subject, Body: n.Body, Status: n.Status,
		CreatedAt: n.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *NotificationServer) record(ctx context.Context, n Notification) (*notificationv1.Notification, error) {
	if n.ID == "" {
		n.ID = ids.New()
	}
	if n.Channel == "" {
		n.Channel = "email"
	}
	if n.Status == "" {
		n.Status = "sent"
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	saved, err := s.store.Create(ctx, n)
	if err != nil {
		if s.log != nil {
			s.log.Error("notification_persist_failed", "error", err)
		}
		return nil, status.Error(codes.Internal, "failed to persist notification")
	}
	if s.log != nil {
		s.log.Info("notification_sent", "channel", saved.Channel, "template", saved.Template, "email", saved.Email)
	}
	return toProto(saved), nil
}

func (s *NotificationServer) SendNotification(ctx context.Context, req *notificationv1.SendNotificationRequest) (*notificationv1.Notification, error) {
	n := Notification{
		UserID: req.GetUserId(), Email: req.GetEmail(), Channel: req.GetChannel(), Template: req.GetTemplate(),
		Subject: req.GetSubject(), Body: req.GetBody(),
	}
	if subject, body, ok := renderTemplate(n.Template, map[string]any{
		"user_id": n.UserID, "email": n.Email,
	}); ok {
		if n.Subject == "" {
			n.Subject = subject
		}
		if n.Body == "" {
			n.Body = body
		}
	}
	return s.record(ctx, n)
}

func (s *NotificationServer) ListNotifications(ctx context.Context, req *notificationv1.ListNotificationsRequest) (*notificationv1.ListNotificationsResponse, error) {
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	items, err := s.store.List(ctx, strings.TrimSpace(req.GetUserId()), limit)
	if err != nil {
		if s.log != nil {
			s.log.Error("notification_list_failed", "error", err)
		}
		return nil, status.Error(codes.Internal, "failed to list notifications")
	}
	out := make([]*notificationv1.Notification, 0, len(items))
	for _, n := range items {
		out = append(out, toProto(n))
	}
	return &notificationv1.ListNotificationsResponse{Items: out}, nil
}

// HandleEvent translates domain events into customer and operations
// notifications rendered from the built-in template registry.
func (s *NotificationServer) HandleEvent(ctx context.Context, subject string, payload []byte) {
	var evt events.Event
	if err := json.Unmarshal(payload, &evt); err != nil {
		if s.log != nil {
			s.log.Warn("event_decode_failed", "subject", subject, "error", err)
		}
		return
	}
	data := evt.Data
	templateName, email := "", ""
	switch {
	case strings.HasPrefix(subject, "orders.created"):
		templateName, email = "order_confirmation", stringField(data, "user_email")
	case strings.HasPrefix(subject, "orders.status_changed"):
		templateName, email = "order_status_changed", stringField(data, "user_email")
	case strings.HasPrefix(subject, "inventory.low"):
		templateName, email = "inventory_low", "ops@nexus.local"
	default:
		return
	}
	subj, body, ok := renderTemplate(templateName, data)
	if !ok {
		return
	}
	if email == "" {
		email = "customer@nexus.local"
	}
	userID := stringField(data, "user_id")
	if templateName == "inventory_low" {
		userID = ""
	}
	if _, err := s.record(ctx, Notification{
		UserID: userID, Email: email, Channel: "email", Template: templateName, Subject: subj, Body: body,
		SourceEventID: evt.ID,
	}); err != nil && s.log != nil {
		s.log.Warn("notification_event_dropped", "subject", subject, "error", err)
	}
}
