package grpctransport

import (
	notificationv1 "github.com/nexus-commerce/backend/api/gen/go/notification/v1"
	"google.golang.org/grpc"
)

func Register(server *grpc.Server, implementation notificationv1.NotificationServiceServer) {
	notificationv1.RegisterNotificationServiceServer(server, implementation)
}
