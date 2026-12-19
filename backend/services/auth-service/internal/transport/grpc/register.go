package grpctransport

import (
	authv1 "github.com/nexus-commerce/backend/api/gen/go/auth/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation authv1.AuthServiceServer) {
	authv1.RegisterAuthServiceServer(server, implementation)
}
