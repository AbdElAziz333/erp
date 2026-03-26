package kafka

import (
	"fmt"

	sKafka "github.com/segmentio/kafka-go"
)

const (
	TopicAuthEvents = "auth-events"
)

// func CreateTopics(broker string) {
// 	CreateTopic(broker, TopicUserSignup, 3)
// 	CreateTopic(broker, TopicSendOTP, 3)
// 	CreateTopic(broker, TopicUserVerified, 3)
// }

func CreateTopic(broker string, topic string, partitions int) error {
	conn, err := sKafka.Dial("tcp", broker)
	if err != nil {
		return err
	}

	controller, err := conn.Controller()
	if err != nil {
		return err
	}

	controllerConn, err := sKafka.Dial("tcp", fmt.Sprintf("%s:%d", controller.Host, controller.Port))
	if err != nil {
		return err
	}

	topicConfig := sKafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     partitions,
		ReplicationFactor: 1,
	}

	return controllerConn.CreateTopics(topicConfig)
}