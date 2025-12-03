package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"api-gateway/handler"
	"api-gateway/internal/config"
	"api-gateway/internal/middleware" // Import the new middleware package
	"api-gateway/pkg/media_service"
	"api-gateway/pkg/transcription_service"
	"api-gateway/pkg/user_service"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 1. Load configuration
	cfg := config.MustLoad()
	log := cfg.Logger

	log.Info("Starting API Gateway...", slog.String("env", cfg.Env))

	// --- gRPC Client Initialization ---
	userConn, err := grpc.NewClient(cfg.UserServiceGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("did not connect to user-service", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if cerr := userConn.Close(); cerr != nil {
			log.Error("failed to close user-service gRPC connection", slog.String("error", cerr.Error()))
		}
	}()

	userServiceClient := user_service.NewUserServiceClient(userConn)
	userHandler := handler.NewUserHandler(userServiceClient, log) // Pass log to handler
	log.Info("Successfully connected to user-service", slog.String("address", cfg.UserServiceGRPCAddress))

	// Media Service
	mediaConn, err := grpc.NewClient(cfg.MediaServiceGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("did not connect to media-service", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if cerr := mediaConn.Close(); cerr != nil {
			log.Error("failed to close media-service gRPC connection", slog.String("error", cerr.Error()))
		}
	}()

	mediaServiceClient := media_service.NewMediaServiceClient(mediaConn)
	mediaHandler := handler.NewMediaHandler(mediaServiceClient, log)
	log.Info("Successfully connected to media-service", slog.String("address", cfg.MediaServiceGRPCAddress))

	// Transcription Service
	transcriptionConn, err := grpc.NewClient(cfg.TranscriptionServiceGRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("did not connect to transcription-service", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if cerr := transcriptionConn.Close(); cerr != nil {
			log.Error("failed to close transcription-service gRPC connection", slog.String("error", cerr.Error()))
		}
	}()

	transcriptionServiceClient := transcription_service.NewTranscriptionServiceClient(transcriptionConn)
	transcriptionHandler := handler.NewTranscriptionHandler(transcriptionServiceClient, log)
	log.Info("Successfully connected to transcription-service", slog.String("address", cfg.TranscriptionServiceGRPCAddress))

	// --- HTTP Server Initialization ---
	router := gin.Default()
	router.Use(func(c *gin.Context) {
		c.Set("log", log) // Inject logger into context for handlers
		c.Next()
	})

	v1 := router.Group("/api/v1")
	{
		authRoutes := v1.Group("/auth")
		{
			authRoutes.POST("/register", userHandler.Register)
			authRoutes.POST("/login", userHandler.Login)
			authRoutes.POST("/confirm-registration", userHandler.ConfirmRegistration)
			authRoutes.POST("/request-password-reset", userHandler.RequestPasswordReset)
			authRoutes.POST("/confirm-password-reset", userHandler.ConfirmPasswordReset)
		}

		accountRoutes := v1.Group("/account")
		{
			accountRoutes.Use(middleware.AuthMiddleware(log, cfg.JWTSecret)) // Apply auth middleware to account routes
			accountRoutes.GET("/me", userHandler.GetUser)
			accountRoutes.POST("/email", userHandler.UpdateEmail)
			accountRoutes.POST("/password", userHandler.ChangePassword)
		}

		// Media routes
		mediaRoutes := v1.Group("/media")
		{
			mediaRoutes.Use(middleware.AuthMiddleware(log, cfg.JWTSecret)) // Apply auth middleware to media routes
			mediaRoutes.POST("/upload", mediaHandler.UploadMedia)
			mediaRoutes.GET("/", mediaHandler.GetMediaList)
			mediaRoutes.GET("/:id", mediaHandler.GetMediaRecord)
			mediaRoutes.DELETE("/:id", mediaHandler.DeleteMediaRecord)
			mediaRoutes.GET("/:id/download", mediaHandler.DownloadMedia)
			mediaRoutes.POST("/:id/transcribe", transcriptionHandler.StartTranscription) // New transcription route
		}

		// Transcription routes
		transcriptionRoutes := v1.Group("/transcriptions")
		{
			transcriptionRoutes.Use(middleware.AuthMiddleware(log, cfg.JWTSecret))
			transcriptionRoutes.GET("/:id", transcriptionHandler.GetTranscriptionResult)
			transcriptionRoutes.GET("/:id/status", transcriptionHandler.GetTranscriptionStatus)
		}

		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "UP"})
		})
	}

	// --- Start HTTP Server ---
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second, // Mitigate Slowloris attack
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("failed to run HTTP server", slog.String("error", err.Error()))
			// Signal main goroutine to shut down
			_ = syscall.Kill(syscall.Getpid(), syscall.SIGINT)
		}
	}()

	// --- Graceful Shutdown ---
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("Shutting down API Gateway...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("HTTP server graceful shutdown failed", slog.String("error", err.Error()))
	} else {
		log.Info("HTTP server gracefully stopped.")
	}

	// Perform any cleanup here if necessary before exiting
	log.Info("API Gateway stopped.")
}
