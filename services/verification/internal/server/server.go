package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	verificationv1 "github.com/gabrielthiessen/credvault/gen/go/credvault/verification/v1"
)

// Server implements verificationv1.VerificationServiceServer.
// Phase 1: all RPCs return Unimplemented; real logic added in Phase 5.
type Server struct {
	verificationv1.UnimplementedVerificationServiceServer
}

// Compile-time interface check.
var _ verificationv1.VerificationServiceServer = (*Server)(nil)

// New creates a new verification Server.
func New() *Server {
	return &Server{}
}

func (s *Server) VerifyCredential(_ context.Context, _ *verificationv1.VerifyCredentialRequest) (*verificationv1.VerifyCredentialResponse, error) {
	return nil, status.Error(codes.Unimplemented, "VerifyCredential not yet implemented")
}

func (s *Server) BatchVerifyCredentials(_ context.Context, _ *verificationv1.BatchVerifyCredentialsRequest) (*verificationv1.BatchVerifyCredentialsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "BatchVerifyCredentials not yet implemented")
}
