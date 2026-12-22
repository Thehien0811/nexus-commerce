package usecase

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	"github.com/nexus-commerce/backend/pkg/events"
)

func TestSendAndListNotifications(t *testing.T) {
	srv := NewNotificationServer(&testNotificationStore{}, nil)
	ctx := context.Background()

	n, err := srv.SendNotification(ctx, &notificationv1.SendNotificationRequest{
		UserId: "u1", Email: "ada@example.com", Template: "order_confirmation",
	})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if n.Id == "" || n.Channel != "email" || n.Status != "sent" {
		t.Fatalf("unexpected notification: %+v", n)
	}
	if n.Subject == "" || n.Body == "" {
		t.Fatalf("expected template to fill subject and body: %+v", n)
	}

	if _, err := srv.SendNotification(ctx, &notificationv1.SendNotificationRequest{
		UserId: "u2", Email: "grace@example.com", Subject: "Hello", Body: "World",
	}); err != nil {
		t.Fatalf("send custom: %v", err)
	}

	all, err := srv.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{})
	if err != nil || len(all.Items) != 2 {
		t.Fatalf("list all: %+v %v", all, err)
	}
	if all.Items[0].UserId != "u2" {
		t.Fatalf("expected newest first, got %+v", all.Items[0])
	}
	filtered, err := srv.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{UserId: "u1"})
	if err != nil || len(filtered.Items) != 1 || filtered.Items[0].UserId != "u1" {
		t.Fatalf("list filtered: %+v %v", filtered, err)
	}
}

func TestHandleEventUsesTemplatesAndPersists(t *testing.T) {
	srv := NewNotificationServer(&testNotificationStore{}, nil)
	ctx := context.Background()
	publish := func(subject string, data map[string]any) {
		payload, err := json.Marshal(events.Event{ID: subject, Data: data})
		if err != nil {
			t.Fatalf("marshal event: %v", err)
		}
		srv.HandleEvent(ctx, subject, payload)
	}

	publish("orders.created", map[string]any{
		"order_id": "o-1", "user_id": "u1", "user_email": "ada@example.com", "total_cents": float64(12345),
	})
	publish("orders.created", map[string]any{
		"order_id": "o-1", "user_id": "u1", "user_email": "ada@example.com", "total_cents": float64(12345),
	})
	publish("orders.status_changed", map[string]any{
		"order_id": "o-1", "user_id": "u1", "user_email": "ada@example.com", "status": "shipped",
	})
	publish("inventory.low", map[string]any{
		"product_id": "p-1", "sku": "SKU-1", "stock": float64(2),
	})
	srv.HandleEvent(ctx, "orders.created", []byte("not-json"))
	srv.HandleEvent(ctx, "unknown.subject", []byte(`{}`))

	list, err := srv.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list.Items) != 3 {
		t.Fatalf("expected 3 notifications, got %d", len(list.Items))
	}
	low := list.Items[0]
	if low.Template != "inventory_low" || low.Email != "ops@nexus.local" || !strings.Contains(low.Body, "SKU-1") {
		t.Fatalf("unexpected inventory low notification: %+v", low)
	}
	status := list.Items[1]
	if status.Template != "order_status_changed" || !strings.Contains(status.Body, "shipped") {
		t.Fatalf("unexpected status notification: %+v", status)
	}
	confirmed := list.Items[2]
	if confirmed.Template != "order_confirmation" || !strings.Contains(confirmed.Body, "123.45") || confirmed.Email != "ada@example.com" {
		t.Fatalf("unexpected confirmation notification: %+v", confirmed)
	}

	userList, err := srv.ListNotifications(ctx, &notificationv1.ListNotificationsRequest{UserId: "u1"})
	if err != nil || len(userList.Items) != 2 {
		t.Fatalf("expected only user notifications, got %+v err=%v", userList, err)
	}
}

func TestFormatCents(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{float64(12345), "123.45"},
		{int64(500), "5.00"},
		{int(7), "0.07"},
		{json.Number("10000"), "100.00"},
		{"250", "2.50"},
		{nil, "0.00"},
	}
	for _, tc := range cases {
		if got := formatCents(tc.in); got != tc.want {
			t.Fatalf("formatCents(%v) = %s, want %s", tc.in, got, tc.want)
		}
	}
}
