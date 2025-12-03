// Package kafka provides Kafka producer and consumer functionalities.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// NotificationMessage defines the structure of messages sent to the notifications topic.
type NotificationMessage struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"` // e.g., "registration_confirmation", "password_reset"
	Token  string `json:"token,omitempty"`
}

// KafkaProducer is a wrapper for kafka.Writer to send messages.
type KafkaProducer struct {
	writer *kafka.Writer
	topic  string
	log    *slog.Logger
}

// NewKafkaProducer creates and configures a new Kafka producer.
func NewKafkaProducer(brokers []string, topic string, log *slog.Logger) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		WriteTimeout:           10 * time.Second,
		ReadTimeout:            10 * time.Second,
		MaxAttempts:            3,
		RequiredAcks:           kafka.RequireOne, // Ensure at least one replica has received the message
		Async:                  false,            // Send messages synchronously for simplicity, can be changed to true for higher throughput
		Completion:             nil,              // No callback needed for synchronous sends
		Logger:                 kafka.LoggerFunc(func(msg string, args ...interface{}) { log.Debug(msg, args...) }),
		ErrorLogger:            kafka.LoggerFunc(func(msg string, args ...interface{}) { log.Error(msg, args...) }),
		BatchSize:              1,       // Send message immediately
		BatchBytes:             1048576, // 1MB
		BatchTimeout:           10 * time.Millisecond,
		AllowAutoTopicCreation: true,
	}
	return &KafkaProducer{writer: writer, topic: topic, log: log}
}

// SendMessage sends a notification message to the Kafka topic.
func (p *KafkaProducer) SendMessage(ctx context.Context, message NotificationMessage) error {
	const op = "kafka.SendMessage"
	body, err := json.Marshal(message)
	if err != nil {
		p.log.Error("failed to marshal notification message", slog.String("op", op), slog.String("error", err.Error()))
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	kafkaMsg := kafka.Message{
		Key:   []byte(message.UserID), // Use UserID as key for consistent partitioning
		Value: body,
	}

	err = p.writer.WriteMessages(ctx, kafkaMsg)
	if err != nil {
		p.log.Error("failed to write message to kafka", slog.String("op", op), slog.String("error", err.Error()), slog.String("topic", p.topic), slog.String("user_id", message.UserID))
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	p.log.Info("message sent to kafka", slog.String("op", op), slog.String("topic", p.topic), slog.String("user_id", message.UserID), slog.String("message_type", message.Type))
	return nil
}

// Close closes the Kafka producer.
func (p *KafkaProducer) Close() error {
	p.log.Info("closing Kafka producer...")
	return p.writer.Close()
}
