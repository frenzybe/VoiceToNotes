package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"media-service/internal/config"
	"media-service/internal/db"
	"media-service/internal/handler"
	"media-service/internal/handler/middleware"
	"media-service/internal/repository"
	"media-service/internal/service"
	"media-service/internal/storage"
	pb "media-service/pkg/media_service"
)

func main() {
	cfg := config.MustLoad()
	log := cfg.Logger.With(slog.String("env", cfg.Env))

	log.Info("Starting media-service...", slog.String("env", cfg.Env))

	database, err := db.New(cfg.Database.DSN)
	if err != nil {
		log.Error("failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}

	recordingRepo := repository.NewRecordingRepository(database, log)
	minioClient, err := storage.NewMinIOClient(&cfg.MinIO, log)
	if err != nil {
		log.Error("failed to initialize minio client", slog.String("error", err.Error()))
		os.Exit(1)
	}

	mediaService := service.NewMediaService(cfg, log, recordingRepo, minioClient)
	mediaHandler := handler.NewMediaHandler(mediaService, log)

	grpcServer := setupGRPCServer(mediaHandler, log, cfg.JWT.Secret) // Pass JWT secret to setupGRPCServer

	runGRPCServer(cfg, grpcServer, log)

	waitForShutdown(grpcServer, log)

	log.Info("Media-service stopped.")
}

func setupGRPCServer(mediaHandler *handler.MediaHandler, log *slog.Logger, jwtSecret string) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.LogInterceptor(log),
			middleware.AuthInterceptor(log, jwtSecret),
		),
		grpc.ChainStreamInterceptor(
			middleware.StreamAuthInterceptor(log, jwtSecret),
		),
	)
	pb.RegisterMediaServiceServer(grpcServer, mediaHandler)
	healthcheck := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthcheck)
	reflection.Register(grpcServer)
	log.Info("gRPC server initialized.")
	return grpcServer
}

func runGRPCServer(cfg *config.Config, grpcServer *grpc.Server, log *slog.Logger) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPC.Port))
	if err != nil {
		log.Error("failed to listen", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Info("gRPC server listening", slog.Int("port", cfg.GRPC.Port))
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Error("gRPC server failed to serve", slog.String("error", err.Error()))
			_ = syscall.Kill(syscall.Getpid(), syscall.SIGINT) // Signal main goroutine to shut down
		}
	}()
}

func waitForShutdown(grpcServer *grpc.Server, log *slog.Logger) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("Shutting down gRPC server...")
	grpcServer.GracefulStop()
	log.Info("gRPC server stopped.")
}
