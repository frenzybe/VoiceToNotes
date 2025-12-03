package main

import (
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/segmentio/kafka-go"
)

const (
	mainTopic      = "notifications"
	dlqTopic       = "notifications_dlq"
	processedTopic = "notifications_dlq_processed"
	kafkaURL       = "localhost:9092"
)

func main() {
	action := flag.String("action", "view", "Action to perform: view, fix, discard")
	offset := flag.Int64("offset", -1, "Offset of the message to fix or discard")
	flag.Parse()

	// Use a channel for graceful shutdown or error signaling
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	if err := run(context.Background(), *action, *offset); err != nil {
		log.Printf("DLQ handler failed: %v", err)
		os.Exit(1)
	}

	<-stop // Wait for interrupt signal for graceful shutdown (if background processes)
	log.Println("DLQ handler gracefully stopped.")
}

func run(ctx context.Context, action string, offset int64) error {
	switch action {
	case "view":
		return viewMessages(ctx)
	case "fix":
		if offset == -1 {
			return errors.New("offset is required for fix action")
		}
		return fixMessage(ctx, offset)
	case "discard":
		if offset == -1 {
			return errors.New("offset is required for discard action")
		}
		return discardMessage(ctx, offset)
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}

func viewMessages(ctx context.Context) error {
	processedOffsets, err := getProcessedOffsets(ctx)
	if err != nil {
		return fmt.Errorf("failed to get processed offsets: %w", err)
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{kafkaURL},
		Topic:     dlqTopic,
		Partition: 0,
	})
	defer func() {
		if cerr := r.Close(); cerr != nil {
			log.Printf("failed to close Kafka reader: %v", cerr)
		}
	}()

	fmt.Println("Viewing messages in DLQ. Press Ctrl+C to exit.")

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			m, err := r.ReadMessage(ctx)
			if err != nil {
				if errors.Is(err, context.Canceled) { // Allow graceful exit
					return nil
				}
				return fmt.Errorf("failed to read message: %w", err)
			}

			if processedOffsets[m.Offset] {
				continue // Skip already processed messages
			}

			fmt.Printf("\n--- Offset: %d ---\n%s\n", m.Offset, string(m.Value))
		}
	}
}

func fixMessage(ctx context.Context, offset int64) error {
	msg, err := readMessageAt(ctx, offset)
	if err != nil {
		return fmt.Errorf("failed to read message at offset %d: %w", offset, err)
	}

	editedMsg, err := editMessageInEditor(msg.Value)
	if err != nil {
		return fmt.Errorf("failed to edit message: %w", err)
	}

	if string(editedMsg) == string(msg.Value) {
		fmt.Println("Message not changed. Aborting.")
		return nil
	}

	w := &kafka.Writer{
		Addr:     kafka.TCP(kafkaURL),
		Topic:    mainTopic,
		Balancer: &kafka.LeastBytes{},
	}
	defer func() {
		if cerr := w.Close(); cerr != nil {
			log.Printf("failed to close Kafka writer: %v", cerr)
		}
	}()

	err = w.WriteMessages(ctx, kafka.Message{Value: editedMsg})
	if err != nil {
		return fmt.Errorf("failed to write message back to main topic: %w", err)
	}

	if err := markAsProcessed(ctx, offset); err != nil {
		return fmt.Errorf("failed to mark message as processed: %w", err)
	}

	fmt.Printf("Message from offset %d successfully re-queued to topic '%s' and marked as processed.\n", offset, mainTopic)
	return nil
}

func discardMessage(ctx context.Context, offset int64) error {
	if err := markAsProcessed(ctx, offset); err != nil {
		return fmt.Errorf("failed to mark message as processed: %w", err)
	}
	fmt.Printf("Message at offset %d marked as discarded.\n", offset)
	return nil
}

func markAsProcessed(ctx context.Context, offset int64) error {
	w := &kafka.Writer{
		Addr:     kafka.TCP(kafkaURL),
		Topic:    processedTopic,
		Balancer: &kafka.LeastBytes{},
	}
	defer func() {
		if cerr := w.Close(); cerr != nil {
			log.Printf("failed to close Kafka writer: %v", cerr)
		}
	}()

	buf := make([]byte, 8)
	// G115: integer overflow conversion int64 -> uint64 - offset can be negative, but Kafka offsets are non-negative.
	// Adding a check to ensure non-negative offset before conversion.
	if offset < 0 {
		return fmt.Errorf("invalid offset for marking as processed: %d", offset)
	}
	binary.BigEndian.PutUint64(buf, uint64(offset))

	return w.WriteMessages(ctx, kafka.Message{Value: buf})
}

func getProcessedOffsets(ctx context.Context) (map[int64]bool, error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{kafkaURL},
		Topic:     processedTopic,
		Partition: 0,
	})
	defer func() {
		if cerr := r.Close(); cerr != nil {
			log.Printf("failed to close Kafka reader: %v", cerr)
		}
	}()

	offsets := make(map[int64]bool)
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			m, err := r.ReadMessage(ctx)
			if err != nil {
				if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) { // Allow graceful exit or end of topic
					return offsets, nil
				}
				return nil, fmt.Errorf("failed to read message: %w", err)
			}
			if len(m.Value) == 8 {
				// G115: integer overflow conversion uint64 -> int64 - assuming message value holds a valid uint64 offset
				val := binary.BigEndian.Uint64(m.Value)
				if val > uint64(maxInt64) { // Check for potential overflow to int64
					log.Printf("warning: processed offset value %d exceeds max int64, might cause issues", val)
				}
				offsets[int64(val)] = true
			} else {
				log.Printf("warning: received message with unexpected value length (%d) in processed topic: %v", len(m.Value), m.Value)
			}
		}
	}
}

// maxInt64 is the maximum value an int64 can hold.
const maxInt64 = 1<<63 - 1

func readMessageAt(ctx context.Context, offset int64) (kafka.Message, error) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:   []string{kafkaURL},
		Topic:     dlqTopic,
		Partition: 0,
	})
	defer func() {
		if cerr := r.Close(); cerr != nil {
			log.Printf("failed to close Kafka reader: %v", cerr)
		}
	}()

	if err := r.SetOffset(offset); err != nil {
		return kafka.Message{}, fmt.Errorf("failed to set offset %d: %w", offset, err)
	}

	return r.ReadMessage(ctx)
}

func editMessageInEditor(content []byte) ([]byte, error) {
	tmpfile, err := os.CreateTemp("", "dlq-msg-*.json") // Replaced ioutil.TempFile
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() {
		if err := os.Remove(tmpfile.Name()); err != nil { // Unchecked error fix
			log.Printf("failed to remove temp file %s: %v", tmpfile.Name(), err)
		}
	}()

	if _, err := tmpfile.Write(content); err != nil {
		_ = tmpfile.Close() // Close before returning error
		return nil, fmt.Errorf("failed to write to temp file: %w", err)
	}
	if err := tmpfile.Close(); err != nil {
		return nil, fmt.Errorf("failed to close temp file: %w", err)
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vim" // Default editor
	}
	// TODO: G204: Subprocess launched with variable - sanitize or restrict 'editor' command
	// For now, assuming EDITOR is trusted or user is aware of the risk.

	cmd := exec.Command(editor, tmpfile.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("editor command failed: %w", err)
	}

	editedContent, err := os.ReadFile(tmpfile.Name()) // Replaced ioutil.ReadFile
	if err != nil {
		return nil, fmt.Errorf("failed to read edited file: %w", err)
	}
	return editedContent, nil
}
