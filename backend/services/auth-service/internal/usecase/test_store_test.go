package usecase

import (
	"context"
	"time"

	"github.com/nexus-commerce/backend/services/auth-service/internal/domain"
)

type testUserStore struct{ byID, byEmail map[string]User }

func newTestUserStore() *testUserStore {
	return &testUserStore{byID: make(map[string]User), byEmail: make(map[string]User)}
}

func (s *testUserStore) CreateUser(_ context.Context, user User) (User, error) {
	if _, exists := s.byEmail[user.Email]; exists {
		return User{}, domain.ErrEmailExists
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now().UTC()
	}
	s.byID[user.ID], s.byEmail[user.Email] = user, user
	return user, nil
}

func (s *testUserStore) GetByEmail(_ context.Context, email string) (User, error) {
	user, ok := s.byEmail[email]
	if !ok {
		return User{}, domain.ErrNotFound
	}
	return user, nil
}

func (s *testUserStore) GetByID(_ context.Context, id string) (User, error) {
	user, ok := s.byID[id]
	if !ok {
		return User{}, domain.ErrNotFound
	}
	return user, nil
}

func (s *testUserStore) Count(context.Context) (int64, error) { return int64(len(s.byID)), nil }

type testRefreshTokens map[string]string

func (s testRefreshTokens) Get(_ context.Context, token string) (string, bool, error) {
	userID, ok := s[token]
	return userID, ok, nil
}
func (s testRefreshTokens) Set(_ context.Context, token, userID string, _ time.Duration) error {
	s[token] = userID
	return nil
}
func (s testRefreshTokens) Delete(_ context.Context, token string) error {
	delete(s, token)
	return nil
}
