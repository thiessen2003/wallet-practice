package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"

	workerv1 "github.com/gabrielthiessen/credvault/gen/go/credvault/worker/v1"
	"github.com/gabrielthiessen/credvault/internal/grpcutil"
	"github.com/gabrielthiessen/credvault/internal/telemetry"
	"github.com/gabrielthiessen/credvault/services/worker/internal/config"
	"github.com/gabrielthiessen/credvault/services/worker/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		os.Stderr.WriteString("config error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := telemetry.New("worker")

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatal().Err(err).Str("port", cfg.GRPCPort).Msg("failed to listen")
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
		// Phase 5: add logging, auth, and tracing interceptors here.
		),
	)

	workerv1.RegisterWorkerServiceServer(grpcServer, server.New())
	grpcutil.RegisterHealth(grpcServer, "credvault.worker.v1.WorkerService")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go func() {
		log.Info().Str("port", cfg.GRPCPort).Msg("worker gRPC server listening")
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatal().Err(err).Msg("gRPC server error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("graceful stop")
	grpcServer.GracefulStop()
}
