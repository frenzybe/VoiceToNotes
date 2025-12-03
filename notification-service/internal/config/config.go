// Package config provides configuration for the notification-service.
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
	Port int `yaml:"port" env-default:"50053"`
}

// KafkaConsumerConfig holds Kafka consumer-specific configuration.
type KafkaConsumerConfig struct {
	MinBytes       int           `yaml:"min_bytes" env-default:"10000"`    // 10KB
	MaxBytes       int           `yaml:"max_bytes" env-default:"10000000"` // 10MB
	MaxWait        time.Duration `yaml:"max_wait" env-default:"1s"`
	CommitInterval time.Duration `yaml:"commit_interval" env-default:"1s"`
}

// KafkaConfig holds the configuration for Kafka.
type KafkaConfig struct {
	Brokers                     []string            `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:","`
	NotificationsTopic          string              `yaml:"notifications_topic" env-default:"notifications"`
	NotificationsDLQTopic       string              `yaml:"notifications_dlq_topic" env-default:"notifications_dlq"`
	NotificationsProcessedTopic string              `yaml:"notifications_processed_topic" env-default:"notifications_dlq_processed"`
	Consumer                    KafkaConsumerConfig `yaml:"consumer"`
}

// SMTPConfig holds the configuration for SMTP.
type SMTPConfig struct {
	Host     string `yaml:"host" env:"SMTP_HOST"`
	Port     int    `yaml:"port" env:"SMTP_PORT"`
	Username string `yaml:"username" env:"SMTP_USERNAME"`
	Password string `yaml:"password" env:"SMTP_PASSWORD"`
	From     string `yaml:"from" env:"SMTP_FROM"`
}

// Config is the main configuration struct for the notification-service.
type Config struct {
	Env         string       `yaml:"env" env-default:"local"`
	FrontendURL string       `yaml:"frontend_url" env:"FRONTEND_URL"`
	GRPC        GRPCConfig   `yaml:"grpc"`
	Kafka       KafkaConfig  `yaml:"kafka"`
	SMTP        SMTPConfig   `yaml:"smtp"`
	Logger      *slog.Logger `yaml:"-"`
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
