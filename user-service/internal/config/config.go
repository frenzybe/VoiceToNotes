// Package config provides configuration for the user-service.
package config

import (
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// GRPCConfig holds the configuration for the gRPC server.
type GRPCConfig struct {
	Port int `yaml:"port" env-default:"50051"`
}

// DatabaseConfig holds the configuration for the PostgreSQL database connection.
type DatabaseConfig struct {
	DSN string `env:"DATABASE_URL"`
}

// KafkaConfig holds the configuration for Kafka.
type KafkaConfig struct {
	Brokers            []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	NotificationsTopic string   `yaml:"notifications_topic" env-default:"notifications"`
}

// JWTConfig holds JWT-related configuration.
type JWTConfig struct {
	Secret          string        `yaml:"secret" env:"JWT_SECRET"`
	AccessTokenTTL  time.Duration `yaml:"access_token_ttl" env-default:"15m"`
	RefreshTokenTTL time.Duration `yaml:"refresh_token_ttl" env-default:"720h"` // 30 days
}

// TokenConfig holds token-related configuration.
type TokenConfig struct {
	ConfirmationLength int `yaml:"confirmation_length" env-default:"32"`
	ResetLength        int `yaml:"reset_length" env-default:"32"`
	RefreshLength      int `yaml:"refresh_length" env-default:"64"` // Length for random refresh token string
}

// Config is the main configuration struct for the user-service.
type Config struct {
	Env      string         `yaml:"env" env-default:"local"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	Database DatabaseConfig `yaml:"database"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	JWT      JWTConfig      `yaml:"jwt"`
	Token    TokenConfig    `yaml:"token"`
	Logger   *slog.Logger   `yaml:"-"`
}

// MustLoad loads the configuration from a file and environment variables.
func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "./config/local.yml" // Default absolute path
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
