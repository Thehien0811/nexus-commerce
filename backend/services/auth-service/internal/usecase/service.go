package usecase

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"time"

	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	pkgauth "github.com/nexus-commerce/backend/pkg/auth"
	"github.com/nexus-commerce/backend/pkg/ids"
	"github.com/nexus-commerce/backend/services/auth-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	store      Store
	kv         domain.RefreshTokenRepository
	tokens     *pkgauth.Manager
	refreshTTL time.Duration
}

func NewAuthServer(store Store, storeKV domain.RefreshTokenRepository, tokens *pkgauth.Manager, refreshTTL time.Duration) *AuthServer {
	return &AuthServer{store: store, kv: storeKV, tokens: tokens, refreshTTL: refreshTTL}
}

func toProtoUser(u User) *authv1.User {
	return &authv1.User{
		Id:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Role:      u.Role,
		CreatedAt: u.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *AuthServer) issue(ctx context.Context, u User) (*authv1.AuthResponse, error) {
	access, err := s.tokens.GenerateAccessToken(u.ID, u.Email, u.Role)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to sign access token")
	}
	refresh := pkgauth.RandomToken(32)
	if err := s.kv.Set(ctx, "refresh:"+refresh, u.ID, s.refreshTTL); err != nil {
		return nil, status.Error(codes.Internal, "failed to persist refresh token")
	}
	return &authv1.AuthResponse{
		User:         toProtoUser(u),
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(s.tokens.TTL().Seconds()),
	}, nil
}

func (s *AuthServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	name := strings.TrimSpace(req.GetName())
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, status.Error(codes.InvalidArgument, "a valid email is required")
	}
	if len(req.GetPassword()) < 8 {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 8 characters")
	}
	if len(name) < 1 {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.GetPassword()), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}
	u, err := s.store.CreateUser(ctx, User{
		ID:           ids.New(),
		Email:        email,
		Name:         name,
		Role:         "customer",
		PasswordHash: string(hash),
	})
	if err != nil {
		if errors.Is(err, errEmailExists) {
			return nil, status.Error(codes.AlreadyExists, "email already registered")
		}
		return nil, status.Error(codes.Internal, "failed to create user")
	}
	return s.issue(ctx, u)
}

func (s *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	u, err := s.store.GetByEmail(ctx, email)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.GetPassword())) != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	return s.issue(ctx, u)
}

func (s *AuthServer) Refresh(ctx context.Context, req *authv1.RefreshRequest) (*authv1.AuthResponse, error) {
	token := strings.TrimSpace(req.GetRefreshToken())
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "refresh token required")
	}
	userID, ok, err := s.kv.Get(ctx, "refresh:"+token)
	if err != nil || !ok {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
	}
	u, err := s.store.GetByID(ctx, userID)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user no longer exists")
	}
	if err := s.kv.Delete(ctx, "refresh:"+token); err != nil {
		return nil, status.Error(codes.Internal, "failed to rotate refresh token")
	}
	return s.issue(ctx, u)
}

func (s *AuthServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	if token := strings.TrimSpace(req.GetRefreshToken()); token != "" {
		if err := s.kv.Delete(ctx, "refresh:"+token); err != nil {
			return nil, status.Error(codes.Internal, "failed to revoke refresh token")
		}
	}
	return &authv1.LogoutResponse{Success: true}, nil
}

func (s *AuthServer) ValidateToken(_ context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	claims, err := s.tokens.ParseAccessToken(req.GetAccessToken())
	if err != nil {
		return &authv1.ValidateTokenResponse{Valid: false}, nil
	}
	return &authv1.ValidateTokenResponse{
		Valid:  true,
		UserId: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	}, nil
}

func (s *AuthServer) GetUser(ctx context.Context, req *authv1.GetUserRequest) (*authv1.User, error) {
	u, err := s.store.GetByID(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return toProtoUser(u), nil
}

func (s *AuthServer) CountUsers(ctx context.Context, _ *authv1.CountUsersRequest) (*authv1.CountUsersResponse, error) {
	n, err := s.store.Count(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to count users")
	}
	return &authv1.CountUsersResponse{Count: n}, nil
}
