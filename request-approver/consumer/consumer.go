package consumer

import (
	"github.com/confluentinc/confluent-kafka-go/kafka"
	"github.com/pkg/errors"
)

func InitConsumer(bootstrapServer, topic, groupId string) (*kafka.Consumer, error) {
	c, err := kafka.NewConsumer(
		&kafka.ConfigMap{
			"bootstrap.servers": bootstrapServer,
			// "client.id":         "kek",
			"group.id": groupId,
			// "enable.auto.commit":   false,
			// "max.poll.interval.ms": 30000000,
			// "fetch.min.bytes":      10,
		},
	)
	if err != nil {
		return nil, errors.Wrapf(err, "Failed to create producer")
	}
	c.SubscribeTopics([]string{topic}, nil)
	return c, nil
}
