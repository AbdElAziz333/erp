package kafka

import sKafka "github.com/segmentio/kafka-go"

const (
	TopicUserSignup = "user.signup"
	TopicSendOTP = "otp.send"
	TopicUserVerified = "user.verified"
)

func CreateTopics() {
	CreateTopic("kafka:9092", TopicUserSignup, 3)
	CreateTopic("kafka:9092", TopicSendOTP, 3)
	CreateTopic("kafka:9092", TopicUserVerified, 3)
}

func CreateTopic(broker string, topic string, partitions int) error {
	conn, err := sKafka.Dial("tcp", broker)
	if err != nil {
		return err
	}

	controller, err := conn.Controller()
	if err != nil {
		return err
	}

	controllerConn, err := sKafka.Dial("tcp", controller.Host + ":" + string(rune(controller.Port)))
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