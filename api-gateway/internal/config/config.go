// Package config provides configuration for the API Gateway.
package config

import (
	"fmt"
	"log" // Changed from slog.Logger to log for Fatalf (slog doesn't have Fatalf)
	"log/slog"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds the overall configuration for the API Gateway.
type Config struct {
	Env                             string       `yaml:"env" env-default:"local"`
	HTTPPort                        int          `yaml:"http_port" env-default:"8080"`
	JWTSecret                       string       `yaml:"jwt_secret" env:"JWT_SECRET"` // Add JWT Secret
	UserServiceGRPCHost             string       `yaml:"user_service_grpc_host" env-default:"user-service"`
	UserServiceGRPCPort             int          `yaml:"user_service_grpc_port" env-default:"50051"`
	UserServiceGRPCAddress          string       `yaml:"-"` // Calculated field
	MediaServiceGRPCHost            string       `yaml:"media_service_grpc_host" env-default:"media-service"`
	MediaServiceGRPCPort            int          `yaml:"media_service_grpc_port" env-default:"50052"`
	MediaServiceGRPCAddress         string       `yaml:"-"` // Calculated field
	TranscriptionServiceGRPCHost    string       `yaml:"transcription_service_grpc_host" env-default:"transcription-service"`
	TranscriptionServiceGRPCPort    int          `yaml:"transcription_service_grpc_port" env-default:"50053"`
	TranscriptionServiceGRPCAddress string       `yaml:"-"` // Calculated field
	Logger                          *slog.Logger `yaml:"-"`
}

// MustLoad loads the configuration from a file and environment variables.
func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "/app/config/local.yml" // Default absolute path inside Docker
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("cannot read config: %s", err)
	}

	// Overwrite values from environment variables if present after reading from file
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		// Log, but don't panic, if env vars can't be read, as file was loaded
		slog.Error("failed to read environment variables", slog.String("error", err.Error()))
	}

	cfg.Logger = setupLogger(cfg.Env)
	cfg.UserServiceGRPCAddress = formatGRPCAddress(cfg.UserServiceGRPCHost, cfg.UserServiceGRPCPort)
	cfg.MediaServiceGRPCAddress = formatGRPCAddress(cfg.MediaServiceGRPCHost, cfg.MediaServiceGRPCPort)
	cfg.TranscriptionServiceGRPCAddress = formatGRPCAddress(cfg.TranscriptionServiceGRPCHost, cfg.TranscriptionServiceGRPCPort)

	return &cfg
}

// setupLogger initializes and configures the logger.
func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case "local":
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "dev":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case "prod":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}

// formatGRPCAddress formats the gRPC address from host and port.
func formatGRPCAddress(host string, port int) string {
	return fmt.Sprintf("%s:%d", host, port)
}
