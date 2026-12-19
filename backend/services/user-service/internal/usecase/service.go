package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"github.com/nexus-commerce/backend/pkg/ids"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserServer struct {
	userv1.UnimplementedUserServiceServer
	store Store
}

func NewUserServer(store Store) *UserServer { return &UserServer{store: store} }

func toProtoProfile(p Profile) *userv1.Profile {
	return &userv1.Profile{
		UserId:    p.UserID,
		Email:     p.Email,
		Name:      p.Name,
		Phone:     p.Phone,
		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toProtoAddress(a Address) *userv1.Address {
	return &userv1.Address{
		Id:         a.ID,
		UserId:     a.UserID,
		Label:      a.Label,
		FullName:   a.FullName,
		Phone:      a.Phone,
		Line1:      a.Line1,
		Line2:      a.Line2,
		City:       a.City,
		State:      a.State,
		PostalCode: a.PostalCode,
		Country:    a.Country,
		IsDefault:  a.IsDefault,
	}
}

func (s *UserServer) GetProfile(ctx context.Context, req *userv1.GetProfileRequest) (*userv1.Profile, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user id required")
	}
	p, err := s.store.GetProfile(ctx, req.GetUserId(), req.GetEmail(), req.GetName())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to load profile")
	}
	return toProtoProfile(p), nil
}

func (s *UserServer) UpdateProfile(ctx context.Context, req *userv1.UpdateProfileRequest) (*userv1.Profile, error) {
	p, err := s.store.UpdateProfile(ctx, req.GetUserId(), strings.TrimSpace(req.GetName()), strings.TrimSpace(req.GetPhone()))
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "profile not found")
		}
		return nil, status.Error(codes.Internal, "failed to update profile")
	}
	return toProtoProfile(p), nil
}

func (s *UserServer) ListAddresses(ctx context.Context, req *userv1.ListAddressesRequest) (*userv1.ListAddressesResponse, error) {
	list, err := s.store.ListAddresses(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list addresses")
	}
	out := make([]*userv1.Address, 0, len(list))
	for _, a := range list {
		out = append(out, toProtoAddress(a))
	}
	return &userv1.ListAddressesResponse{Addresses: out}, nil
}

func (s *UserServer) GetAddress(ctx context.Context, req *userv1.GetAddressRequest) (*userv1.Address, error) {
	a, err := s.store.GetAddress(ctx, req.GetUserId(), req.GetAddressId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "address not found")
	}
	return toProtoAddress(a), nil
}

func validateAddress(a Address) error {
	if a.FullName == "" || a.Line1 == "" || a.City == "" || a.PostalCode == "" || a.Country == "" {
		return status.Error(codes.InvalidArgument, "full name, line1, city, postal code and country are required")
	}
	return nil
}

func (s *UserServer) CreateAddress(ctx context.Context, req *userv1.CreateAddressRequest) (*userv1.Address, error) {
	a := Address{
		ID: ids.New(), UserID: req.GetUserId(), Label: req.GetLabel(), FullName: req.GetFullName(),
		Phone: req.GetPhone(), Line1: req.GetLine1(), Line2: req.GetLine2(), City: req.GetCity(),
		State: req.GetState(), PostalCode: req.GetPostalCode(), Country: req.GetCountry(), IsDefault: req.GetIsDefault(),
	}
	if err := validateAddress(a); err != nil {
		return nil, err
	}
	created, err := s.store.CreateAddress(ctx, a)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create address")
	}
	return toProtoAddress(created), nil
}

func (s *UserServer) UpdateAddress(ctx context.Context, req *userv1.UpdateAddressRequest) (*userv1.Address, error) {
	a := Address{
		ID: req.GetAddressId(), UserID: req.GetUserId(), Label: req.GetLabel(), FullName: req.GetFullName(),
		Phone: req.GetPhone(), Line1: req.GetLine1(), Line2: req.GetLine2(), City: req.GetCity(),
		State: req.GetState(), PostalCode: req.GetPostalCode(), Country: req.GetCountry(), IsDefault: req.GetIsDefault(),
	}
	if err := validateAddress(a); err != nil {
		return nil, err
	}
	updated, err := s.store.UpdateAddress(ctx, a)
	if err != nil {
		if errors.Is(err, errNotFound) {
			return nil, status.Error(codes.NotFound, "address not found")
		}
		return nil, status.Error(codes.Internal, "failed to update address")
	}
	return toProtoAddress(updated), nil
}

func (s *UserServer) DeleteAddress(ctx context.Context, req *userv1.DeleteAddressRequest) (*userv1.DeleteAddressResponse, error) {
	if err := s.store.DeleteAddress(ctx, req.GetUserId(), req.GetAddressId()); err != nil {
		return nil, status.Error(codes.NotFound, "address not found")
	}
	return &userv1.DeleteAddressResponse{Success: true}, nil
}

func (s *UserServer) SetDefaultAddress(ctx context.Context, req *userv1.SetDefaultAddressRequest) (*userv1.Address, error) {
	a, err := s.store.SetDefaultAddress(ctx, req.GetUserId(), req.GetAddressId())
	if err != nil {
		return nil, status.Error(codes.NotFound, "address not found")
	}
	return toProtoAddress(a), nil
}
