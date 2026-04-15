package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	verificationv1 "github.com/gabrielthiessen/credvault/gen/go/credvault/verification/v1"
	"github.com/gabrielthiessen/credvault/internal/grpcutil"
	"github.com/gabrielthiessen/credvault/internal/telemetry"
	"github.com/gabrielthiessen/credvault/services/verification/internal/config"
	"github.com/gabrielthiessen/credvault/services/verification/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := telemetry.New("verification")

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatal().Err(err).Str("port", cfg.GRPCPort).Msg("failed to listen")
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
		// Phase 2: add logging, auth, and tracing interceptors here.
		),
	)

	verificationv1.RegisterVerificationServiceServer(grpcServer, server.New())
	grpcutil.RegisterHealth(grpcServer, "credvault.verification.v1.VerificationService")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		log.Info().Str("port", cfg.GRPCPort).Msg("verification gRPC server listening")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("graceful stop")
	grpcServer.GracefulStop()
}
