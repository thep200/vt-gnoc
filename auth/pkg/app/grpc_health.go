package app

import (
	grpclib "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func RegisterHealth(s *grpclib.Server) {
	hs := health.NewServer()
	hs.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("authsvc.auth", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("authsvc.user", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("authsvc.role", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(s, hs)
}
