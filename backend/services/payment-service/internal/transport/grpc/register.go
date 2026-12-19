package grpctransport

import (
	paymentv1 "github.com/nexus-commerce/backend/api/gen/go/payment/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation paymentv1.PaymentServiceServer) {
	paymentv1.RegisterPaymentServiceServer(server, implementation)
}
