package usecase

import (
	"context"
	"time"
)

type testCartStore map[string]string

func (s testCartStore) Get(_ context.Context, key string) (string, bool, error) {
	value, ok := s[key]
	return value, ok, nil
}
func (s testCartStore) Set(_ context.Context, key, value string, _ time.Duration) error {
	s[key] = value
	return nil
}
func (s testCartStore) Delete(_ context.Context, key string) error { delete(s, key); return nil }
