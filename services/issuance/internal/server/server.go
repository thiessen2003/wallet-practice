package server

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	issuancev1 "github.com/gabrielthiessen/credvault/gen/go/credvault/issuance/v1"
)

// Server implements issuancev1.IssuanceServiceServer.
// Phase 1: all RPCs return Unimplemented; real logic added in Phase 2.
type Server struct {
	issuancev1.UnimplementedIssuanceServiceServer
}

// Compile-time interface check.
var _ issuancev1.IssuanceServiceServer = (*Server)(nil)

// New creates a new issuance Server.
func New() *Server {
	return &Server{}
}

func (s *Server) IssueCredential(_ context.Context, _ *issuancev1.IssueCredentialRequest) (*issuancev1.IssueCredentialResponse, error) {
	return nil, status.Error(codes.Unimplemented, "IssueCredential not yet implemented")
}

func (s *Server) GetCredential(_ context.Context, _ *issuancev1.GetCredentialRequest) (*issuancev1.GetCredentialResponse, error) {
	return nil, status.Error(codes.Unimplemented, "GetCredential not yet implemented")
}

func (s *Server) RevokeCredential(_ context.Context, _ *issuancev1.RevokeCredentialRequest) (*issuancev1.RevokeCredentialResponse, error) {
	return nil, status.Error(codes.Unimplemented, "RevokeCredential not yet implemented")
}

func (s *Server) ListCredentials(_ context.Context, _ *issuancev1.ListCredentialsRequest) (*issuancev1.ListCredentialsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "ListCredentials not yet implemented")
}
