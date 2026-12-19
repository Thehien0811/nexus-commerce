package grpcx

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// RegisterFunc registers service implementations on a gRPC server.
type RegisterFunc func(*grpc.Server)

// Dial opens an insecure gRPC client connection suitable for in-cluster traffic.
// Connections are lazy so services can start before their dependencies.
// mTLS is enforced at the Istio mesh layer in Kubernetes.
func Dial(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
}

// NewServer builds a gRPC server with logging interceptors.
func NewServer(log *slog.Logger) *grpc.Server {
	return grpc.NewServer(
		grpc.UnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			start := time.Now()
			resp, err := handler(ctx, req)
			if log != nil {
				log.Debug("grpc_request", "method", info.FullMethod, "duration_ms", time.Since(start).Milliseconds(), "error", err)
			}
			return resp, err
		}),
	)
}

// Serve listens on addr until the process context is canceled. It gives
// in-flight RPCs ten seconds to finish before forcing the server to stop.
func Serve(ctx context.Context, log *slog.Logger, name, addr string, register RegisterFunc) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := NewServer(log)
	register(srv)
	if log != nil {
		log.Info("grpc_listening", "service", name, "addr", addr)
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(lis) }()
	select {
	case err := <-serveErr:
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	case <-ctx.Done():
		stopped := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(10 * time.Second):
			srv.Stop()
			<-stopped
		}
		err := <-serveErr
		if errors.Is(err, grpc.ErrServerStopped) {
			return nil
		}
		return err
	}
}
