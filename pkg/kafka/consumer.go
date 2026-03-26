package kafka

import (
	"context"
	"erp/pkg/config"
	"fmt"

	sKafka "github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *sKafka.Reader
}

func NewConsumer(cfg config.KafkaConfig) *Consumer {
	reader := sKafka.NewReader(sKafka.ReaderConfig{
		Brokers: []string{cfg.Broker},
		GroupTopics: cfg.Topics,
		GroupID: cfg.GroupId,
	})

	return &Consumer{reader: reader}
}

func (c *Consumer) Start(ctx context.Context, handler func([]byte) error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				// log instead of panic
				fmt.Printf("kafka read error: %v\n", err)
				continue
			}

			if err := handler(msg.Value); err != nil {
				fmt.Printf("handler error: %v\n", err)
				// optionally: retry / DLQ
			}
		}
	}
}