package kafka

import (
	"context"
	"erp/pkg/config"

	sKafka "github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *sKafka.Reader
}

func NewConsumer(cfg config.KafkaConfig) *Consumer {
	reader := sKafka.NewReader(sKafka.ReaderConfig{
		Brokers: []string{cfg.Broker},
		GroupID: cfg.GroupId,
		Topic:   cfg.Topic,
	})

	return &Consumer{reader: reader}
}

func (c *Consumer) Start(handler func([]byte)) {

	for {
		msg, err := c.reader.ReadMessage(context.Background())
		if err != nil {
			panic(err)
		}

		handler(msg.Value)
	}
}