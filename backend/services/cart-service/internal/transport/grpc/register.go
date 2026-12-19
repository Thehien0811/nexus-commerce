package grpctransport

import (
	cartv1 "github.com/nexus-commerce/backend/api/gen/go/cart/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation cartv1.CartServiceServer) {
	cartv1.RegisterCartServiceServer(server, implementation)
}
