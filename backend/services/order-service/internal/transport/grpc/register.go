package grpctransport

import (
	orderv1 "github.com/nexus-commerce/backend/api/gen/go/order/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation orderv1.OrderServiceServer) {
	orderv1.RegisterOrderServiceServer(server, implementation)
}
