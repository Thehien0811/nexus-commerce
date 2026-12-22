package usecase

import (
	"context"
	"sort"
)

type testNotificationStore struct{ items []Notification }

func (s *testNotificationStore) Create(_ context.Context, item Notification) (Notification, error) {
	if item.SourceEventID != "" {
		for _, existing := range s.items {
			if existing.SourceEventID == item.SourceEventID {
				return existing, nil
			}
		}
	}
	s.items = append(s.items, item)
	return item, nil
}
func (s *testNotificationStore) List(_ context.Context, userID string, limit int) ([]Notification, error) {
	items := append([]Notification(nil), s.items...)
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.After(items[j].CreatedAt) })
	filtered := make([]Notification, 0, len(items))
	for _, item := range items {
		if userID == "" || item.UserID == userID {
			filtered = append(filtered, item)
			if len(filtered) == limit {
				break
			}
		}
	}
	return filtered, nil
}
