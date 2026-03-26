package kafka

import (
	"context"
	"encoding/json"
	"erp/pkg/config"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(cfg config.KafkaConfig) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr: kafka.TCP(cfg.Broker),
			// Leave Topic empty here to allow dynamic per-message routing
			Balancer: &kafka.LeastBytes{},
			Async: true,
		},
	}
}

func (p *Producer) Send(ctx context.Context, topic string, key string, event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx,
	kafka.Message{
		Topic: topic,
		Key: []byte(key),
		Value: data,
	})
}