package grpctransport

import (
	catalogv1 "github.com/nexus-commerce/backend/api/gen/go/catalog/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation catalogv1.CatalogServiceServer) {
	catalogv1.RegisterCatalogServiceServer(server, implementation)
}
