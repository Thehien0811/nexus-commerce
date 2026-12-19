package app

import (
	"context"
	"testing"
	"time"

	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	pkgauth "github.com/nexus-commerce/backend/pkg/auth"
	"github.com/nexus-commerce/backend/pkg/kv"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func newTestServer() *AuthServer {
	return NewAuthServer(NewMemoryStore(), kv.NewMemory(), pkgauth.NewManager("test-secret", 15*time.Minute), time.Hour)
}

func TestRegisterLoginRefresh(t *testing.T) {
	s := newTestServer()
	ctx := context.Background()
	reg, err := s.Register(ctx, &authv1.RegisterRequest{Email: "Ada@Example.com", Password: "password123", Name: "Ada"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if reg.User.Email != "ada@example.com" || reg.User.Role != "customer" {
		t.Fatalf("unexpected user: %+v", reg.User)
	}
	if reg.AccessToken == "" || reg.RefreshToken == "" {
		t.Fatal("expected tokens")
	}

	if _, err := s.Register(ctx, &authv1.RegisterRequest{Email: "ada@example.com", Password: "password123", Name: "Ada"}); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("expected already exists, got %v", err)
	}
	if _, err := s.Login(ctx, &authv1.LoginRequest{Email: "ada@example.com", Password: "wrong-password"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
	login, err := s.Login(ctx, &authv1.LoginRequest{Email: "ada@example.com", Password: "password123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	valid, err := s.ValidateToken(ctx, &authv1.ValidateTokenRequest{AccessToken: login.AccessToken})
	if err != nil || !valid.Valid || valid.UserId != reg.User.Id {
		t.Fatalf("expected valid token, got %+v %v", valid, err)
	}
	refreshed, err := s.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: login.RefreshToken})
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if refreshed.RefreshToken == login.RefreshToken {
		t.Fatal("refresh token must rotate")
	}
	if _, err := s.Refresh(ctx, &authv1.RefreshRequest{RefreshToken: login.RefreshToken}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("old refresh token should be rejected, got %v", err)
	}
}
