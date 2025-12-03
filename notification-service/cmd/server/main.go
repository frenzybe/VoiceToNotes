package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"notification-service/internal/config"
	"notification-service/internal/email"
	"notification-service/internal/kafka"
)

func main() {
	// 1. Загрузка конфигурации и инициализация логгера
	cfg := config.MustLoad()
	log := cfg.Logger

	log.Info("Starting notification-service...", slog.String("env", cfg.Env))

	// 2. Инициализация отправителя email
	emailSender := email.NewEmailSender(cfg, log)

	// 3. Инициализация Kafka-продюсера для DLQ
	dlqProducer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.NotificationsDLQTopic, log)
	defer func() {
		if err := dlqProducer.Close(); err != nil {
			log.Error("failed to close DLQ producer", slog.String("error", err.Error()))
		}
	}()

	// 4. Инициализация Kafka-продюсера для processed_topic
	processedProducer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.NotificationsProcessedTopic, log)
	defer func() {
		if err := processedProducer.Close(); err != nil {
			log.Error("failed to close processed producer", slog.String("error", err.Error()))
		}
	}()

	// 5. Инициализация Kafka-потребителя
	kConsumer := kafka.NewConsumer(cfg, emailSender, log, dlqProducer, processedProducer)
	defer func() {
		if err := kConsumer.Close(); err != nil {
			log.Error("failed to close Kafka consumer", slog.String("error", err.Error()))
		}
	}()

	// 6. Запуск Kafka-потребителя в отдельной горутине
	ctx, cancel := context.WithCancel(context.Background())
	go kConsumer.Start(ctx)

	log.Info("Kafka consumer started. Listening for messages...", slog.String("topic", cfg.Kafka.NotificationsTopic))

	// 7. Ожидание сигнала завершения работы
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("Shutting down notification-service...")

	// 8. Корректное завершение работы
	cancel() // Отменяем контекст для остановки консьюмера
	log.Info("Notification-service stopped gracefully.")
}
