package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	workerv1 "github.com/gabrielthiessen/credvault/gen/go/credvault/worker/v1"
)

// Server implements workerv1.WorkerServiceServer.
// Phase 1: all RPCs return Unimplemented; real logic added in Phase 5.
type Server struct {
	workerv1.UnimplementedWorkerServiceServer
}

// Compile-time interface check.
var _ workerv1.WorkerServiceServer = (*Server)(nil)

// New creates a new worker Server.
func New() *Server {
	return &Server{}
}

func (s *Server) EnqueueJob(_ context.Context, _ *workerv1.EnqueueJobRequest) (*workerv1.EnqueueJobResponse, error) {
	return nil, status.Error(codes.Unimplemented, "EnqueueJob not yet implemented")
}

func (s *Server) GetJobStatus(_ context.Context, _ *workerv1.GetJobStatusRequest) (*workerv1.GetJobStatusResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetJobStatus not yet implemented")
}
