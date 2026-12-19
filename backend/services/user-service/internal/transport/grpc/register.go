package grpctransport

import (
	userv1 "github.com/nexus-commerce/backend/api/gen/go/user/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation userv1.UserServiceServer) {
	userv1.RegisterUserServiceServer(server, implementation)
}
