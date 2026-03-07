package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"inventory-service/internal/config"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(cfg config.KafkaConfig) *Producer {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Topic:    "notifications",
		Balancer: &kafka.LeastBytes{},
	}

	return &Producer{
		writer: writer,
	}
}

func (p *Producer) SendNotification(ctx context.Context, eventType string, payload any) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	event := Event{
		Type:    eventType,
		Payload: payloadBytes,
	}

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	err = p.writer.WriteMessages(ctx, kafka.Message{
		Value: eventBytes,
	})

	if err != nil {
		slog.Error("failed to send kafka message", "error", err, "type", eventType)
		return fmt.Errorf("failed to send kafka message: %w", err)
	}

	slog.Info("sent kafka message", "type", eventType)
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
