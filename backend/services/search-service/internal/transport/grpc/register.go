package grpctransport

import (
	searchv1 "github.com/nexus-commerce/backend/api/gen/go/search/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation searchv1.SearchServiceServer) {
	searchv1.RegisterSearchServiceServer(server, implementation)
}
