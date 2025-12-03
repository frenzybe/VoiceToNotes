// Package kafka provides Kafka producer and consumer functionalities.
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"

	"notification-service/internal/config"
	"notification-service/internal/email"
)

// NotificationMessage defines the structure of messages consumed from the notifications topic.
type NotificationMessage struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Type   string `json:"type"` // e.g., "registration_confirmation", "password_reset"
	Token  string `json:"token,omitempty"`
}

// Consumer represents a Kafka message consumer.
type Consumer struct {
	reader            *kafka.Reader
	emailSender       email.Sender
	log               *slog.Logger
	dlqProducer       *Producer // Dedicated producer for DLQ
	dlqTopic          string
	processedProducer *Producer // Dedicated producer for processed topic
	processedTopic    string
}

// NewConsumer creates and configures a new Kafka consumer.
func NewConsumer(cfg *config.Config, es email.Sender, log *slog.Logger, dlqProducer, processedProducer *Producer) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Kafka.Brokers,
		Topic:          cfg.Kafka.NotificationsTopic,
		GroupID:        "notification-group",
		MinBytes:       cfg.Kafka.Consumer.MinBytes,
		MaxBytes:       cfg.Kafka.Consumer.MaxBytes,
		MaxWait:        cfg.Kafka.Consumer.MaxWait,
		CommitInterval: cfg.Kafka.Consumer.CommitInterval,
		ErrorLogger:    kafka.LoggerFunc(func(msg string, args ...interface{}) { log.Error(msg, args...) }),
	})
	return &Consumer{
		reader:            reader,
		emailSender:       es,
		log:               log,
		dlqProducer:       dlqProducer,
		dlqTopic:          cfg.Kafka.NotificationsDLQTopic,
		processedProducer: processedProducer,
		processedTopic:    cfg.Kafka.NotificationsProcessedTopic,
	}
}

// Start consuming messages from Kafka.
func (c *Consumer) Start(ctx context.Context) {
	c.log.Info("Kafka consumer started. Listening for messages...")
	for {
		select {
		case <-ctx.Done():
			c.log.Info("Kafka consumer stopped.")
			return
		default:
			m, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					c.log.Info("context canceled, Kafka consumer stopping gracefully.")
					return
				}
				c.log.Error("error reading message from Kafka", slog.String("error", err.Error()))
				continue
			}

			c.log.Info("received message", slog.String("topic", m.Topic), slog.Int64("offset", m.Offset), slog.String("key", string(m.Key)), slog.String("value", string(m.Value)))

			var notification NotificationMessage
			if err := json.Unmarshal(m.Value, &notification); err != nil {
				c.log.Error("failed to unmarshal message", slog.String("error", err.Error()), slog.String("value", string(m.Value)))
				// Send to DLQ since message is unparseable
				if err := c.dlqProducer.SendMessage(ctx, c.dlqTopic, m.Key, m.Value); err != nil { // Pass m.Key
					c.log.Error("failed to send unparseable message to DLQ", slog.String("error", err.Error()), slog.String("value", string(m.Value)))
				}
				if err := c.reader.CommitMessages(ctx, m); err != nil { // Log error for CommitMessages
					c.log.Error("failed to commit message offset after DLQ send", slog.String("error", err.Error()), slog.Int64("offset", m.Offset))
				}
				continue
			}

			if err := c.processNotification(notification); err != nil {
				c.log.Error("failed to process notification", slog.String("error", err.Error()), slog.Any("notification", notification))
				// Send to DLQ if processing fails
				if err := c.dlqProducer.SendMessage(ctx, c.dlqTopic, m.Key, m.Value); err != nil { // Pass m.Key
					c.log.Error("failed to send failed message to DLQ", slog.String("error", err.Error()), slog.Any("notification", notification))
				}
				if err := c.reader.CommitMessages(ctx, m); err != nil { // Log error for CommitMessages
					c.log.Error("failed to commit message offset after DLQ send", slog.String("error", err.Error()), slog.Int64("offset", m.Offset))
				}
				continue
			}

			// Mark message as processed for DLQ handler
			// Key can be the original message key or a unique ID for the processed event
			if err := c.processedProducer.SendMessage(ctx, c.processedTopic, []byte(fmt.Sprintf("%d", m.Offset)), []byte(fmt.Sprintf("%d", m.Offset))); err != nil { // Pass key
				c.log.Error("failed to send message to processed topic", slog.String("error", err.Error()), slog.Int64("offset", m.Offset))
			}

			// Commit the message offset
			if err := c.reader.CommitMessages(ctx, m); err != nil {
				c.log.Error("failed to commit message offset", slog.String("error", err.Error()), slog.Int64("offset", m.Offset))
			}
		}
	}
}

func (c *Consumer) processNotification(notification NotificationMessage) error {
	const op = "kafka.processNotification"
	switch notification.Type {
	case "registration_confirmation":
		return c.emailSender.SendConfirmationEmail(notification.Email, notification.Token)
	case "password_reset":
		return c.emailSender.SendPasswordResetEmail(notification.Email, notification.Token)
	case "email_update_confirmation":
		return c.emailSender.SendEmailUpdateConfirmationEmail(notification.Email, notification.Token)
	case "password_changed":
		return c.emailSender.SendPasswordChangedEmail(notification.Email)
	default:
		c.log.Warn("unknown notification type", slog.String("op", op), slog.String("type", notification.Type), slog.Any("notification", notification))
		return fmt.Errorf("unknown notification type: %s", notification.Type)
	}
}

// Close closes the Kafka consumer.
func (c *Consumer) Close() error {
	c.log.Info("closing Kafka consumer...")
	return c.reader.Close()
}
