package main

import (
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"gorm.io/gorm"

	"user-service/internal/auth"
	"user-service/internal/config"
	"user-service/internal/db"
	"user-service/internal/handler"
	"user-service/internal/handler/middleware"
	"user-service/internal/service"
	"user-service/internal/transport/kafka"
	pb "user-service/pkg/user_service"
)

func main() {
	cfg := config.MustLoad()
	log := cfg.Logger.With(slog.String("env", cfg.Env))

	log.Info("Starting user-service...", slog.String("env", cfg.Env))

	database := initDatabase(cfg, log)
	tokenManager := initTokenManager(cfg)
	kafkaProducer := initKafkaProducer(cfg, log)

	userService := service.NewUserService(cfg, database, kafkaProducer, log, tokenManager)
	userServer := handler.NewUserServer(userService, tokenManager, log)

	grpcServer := initGRPCServer(cfg, log, userServer)

	runGRPCServer(cfg, grpcServer, log)

	waitForShutdown(grpcServer, log)

	log.Info("User-service stopped.")
}

func initDatabase(cfg *config.Config, log *slog.Logger) *gorm.DB {
	database, err := db.New(cfg.Database.DSN)
	if err != nil {
		log.Error("failed to initialize database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	log.Info("Database initialized successfully.")
	return database
}

func initTokenManager(cfg *config.Config) auth.TokenManager {
	return auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)
}

func initKafkaProducer(cfg *config.Config, log *slog.Logger) *kafka.KafkaProducer {
	producer := kafka.NewKafkaProducer(cfg.Kafka.Brokers, cfg.Kafka.NotificationsTopic, log)
	log.Info("Kafka producer initialized.", slog.String("brokers", fmt.Sprintf("%v", cfg.Kafka.Brokers)))
	return producer
}

func initGRPCServer(cfg *config.Config, log *slog.Logger, userServer *handler.UserServer) *grpc.Server {
	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			middleware.LogInterceptor(log),
			middleware.AuthInterceptor(log, []byte(cfg.JWT.Secret), userServer.AccessibleMethods()),
			middleware.RateLimitInterceptor(log, 100, time.Minute), // Example: 100 requests per minute
		),
	)

	pb.RegisterUserServiceServer(grpcServer, userServer)
	healthcheck := health.NewServer()
	grpc_health_v1.RegisterHealthServer(grpcServer, healthcheck)
	reflection.Register(grpcServer) // Enable reflection for gRPCurl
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
