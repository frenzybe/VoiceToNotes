// Package config provides configuration for the media-service.
package config

import (
	"log"
	"log/slog"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// GRPCConfig holds the configuration for the gRPC server.
type GRPCConfig struct {
	Port int `yaml:"port" env-default:"50052"`
}

// HTTPConfig holds the configuration for the HTTP server.
type HTTPConfig struct {
	Port int `yaml:"port" env-default:"8080"`
}

// DatabaseConfig holds the configuration for the PostgreSQL database connection.
type DatabaseConfig struct {
	DSN string `env:"DATABASE_URL"`
}

// MinIOConfig holds the configuration for the MinIO connection.
type MinIOConfig struct {
	Endpoint  string `yaml:"endpoint" env:"MINIO_ENDPOINT"`
	AccessKey string `yaml:"access_key" env:"MINIO_ACCESS_KEY"`
	SecretKey string `yaml:"secret_key" env:"MINIO_SECRET_KEY"`
	Bucket    string `yaml:"bucket" env:"MINIO_BUCKET_NAME"`
	UseSSL    bool   `yaml:"use_ssl" env:"MINIO_USE_SSL"`
}

// JWTConfig holds JWT-related configuration.
type JWTConfig struct {
	Secret string `yaml:"secret" env:"JWT_SECRET"`
}

// Config is the main configuration struct for the media-service.
type Config struct {
	Env      string         `yaml:"env" env-default:"local"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	HTTP     HTTPConfig     `yaml:"http"` // Add HTTP config
	Database DatabaseConfig `yaml:"database"`
	MinIO    MinIOConfig    `yaml:"minio"`
	JWT      JWTConfig      `yaml:"jwt"` // Add JWT config
	Logger   *slog.Logger   `yaml:"-"`
}

// MustLoad loads the configuration from a file and environment variables.
func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "/app/config/local.yml" // Default absolute path inside Docker
		// configPath = "./config/local.yml" // Default absolute path inside Docker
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
		slog.Error("failed to read environment variables", slog.String("error", err.Error()))
	}

	cfg.Logger = setupLogger(cfg.Env)
	// DSN is now directly read from DATABASE_URL env var
	// cfg.Database.DSN = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
	// cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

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
	case "prod":
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}
