package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"notification-service/internal/config"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(cfg config.KafkaConfig) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		GroupID:  "notification-group",
		Topic:    "notifications",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &Consumer{
		reader: reader,
	}
}

func (c *Consumer) Start(ctx context.Context) {
	slog.Info("starting kafka consumer", "brokers", c.reader.Config().Brokers)

	for {
		m, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("failed to read message from kafka", "error", err)
			continue
		}

		slog.Info("received message from kafka", "topic", m.Topic, "partition", m.Partition, "offset", m.Offset)

		var event Event
		if err := json.Unmarshal(m.Value, &event); err != nil {
			slog.Error("failed to unmarshal kafka message", "error", err)
			continue
		}

		c.handleEvent(event)
	}
}

func (c *Consumer) handleEvent(event Event) {
	slog.Info("handling event", "type", event.Type)
	// Here we would implement the logic to send emails, SMS, etc.
	// For now, just log it.
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
