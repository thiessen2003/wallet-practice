package grpcutil

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// RegisterHealth attaches the standard gRPC health server to s and marks every
// named service (plus the overall server) as SERVING.
// Pass no serviceNames to only set the overall server health.
func RegisterHealth(s *grpc.Server, serviceNames ...string) {
	hs := health.NewServer()
	grpc_health_v1.RegisterHealthServer(s, hs)
	// Overall server health.
	hs.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	for _, name := range serviceNames {
		hs.SetServingStatus(name, grpc_health_v1.HealthCheckResponse_SERVING)
	}
}
