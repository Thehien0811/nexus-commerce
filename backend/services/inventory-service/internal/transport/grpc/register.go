package grpctransport

import (
	inventoryv1 "github.com/nexus-commerce/backend/api/gen/go/inventory/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation inventoryv1.InventoryServiceServer) {
	inventoryv1.RegisterInventoryServiceServer(server, implementation)
}
