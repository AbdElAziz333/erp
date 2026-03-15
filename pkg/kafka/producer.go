package kafka

import (
	"context"
	"encoding/json"
	"erp/pkg/config"

	sKafka "github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *sKafka.Writer
}

func NewProducer(cfg config.KafkaConfig) *Producer {
	return &Producer{
		writer: &sKafka.Writer{
			Addr: sKafka.TCP(cfg.Broker),
			Topic: cfg.Topic,
			Balancer: &sKafka.LeastBytes{},
		},
	}
}

func (p *Producer) Send(ctx context.Context, event interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx,
	sKafka.Message{
		Value: data,
	})
}