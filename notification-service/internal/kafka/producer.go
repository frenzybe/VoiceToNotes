// Package kafka provides Kafka producer and consumer functionalities.
package kafka

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

// Producer is a wrapper for kafka.Writer to send messages.
type Producer struct {
	writer *kafka.Writer
	log    *slog.Logger
}

// NewProducer creates and configures a new Kafka producer.
func NewProducer(brokers []string, topic string, log *slog.Logger) *Producer {
	writer := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafka.LeastBytes{},
		WriteTimeout:           10 * time.Second,
		ReadTimeout:            10 * time.Second,
		MaxAttempts:            3,
		RequiredAcks:           kafka.RequireOne,
		Async:                  false,
		Logger:                 kafka.LoggerFunc(func(msg string, args ...interface{}) { log.Debug(msg, args...) }),
		ErrorLogger:            kafka.LoggerFunc(func(msg string, args ...interface{}) { log.Error(msg, args...) }),
		BatchSize:              1,       // Send message immediately
		BatchBytes:             1048576, // 1MB
		BatchTimeout:           10 * time.Millisecond,
		AllowAutoTopicCreation: true,
	}
	return &Producer{writer: writer, log: log}
}

// SendMessage sends a message to the Kafka topic.
func (p *Producer) SendMessage(ctx context.Context, topic string, key, value []byte) error {
	const op = "kafka.Producer.SendMessage"
	kafkaMsg := kafka.Message{
		Topic: topic,
		Key:   key, // Use provided key
		Value: value,
	}

	err := p.writer.WriteMessages(ctx, kafkaMsg)
	if err != nil {
		p.log.Error("failed to write message to kafka", slog.String("op", op), slog.String("error", err.Error()), slog.String("topic", topic))
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}

	p.log.Info("message sent to kafka", slog.String("op", op), slog.String("topic", topic))
	return nil
}

// Close closes the Kafka producer.
func (p *Producer) Close() error {
	p.log.Info("closing Kafka producer...")
	return p.writer.Close()
}
