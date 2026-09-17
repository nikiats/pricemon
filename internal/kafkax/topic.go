package kafkax

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

func EnsureTopic(ctx context.Context, brokers []string, topic string) error {
	client := &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: coordinatorTimeout}

	request := &kafka.CreateTopicsRequest{
		Addr:   client.Addr,
		Topics: []kafka.TopicConfig{{Topic: topic, NumPartitions: -1, ReplicationFactor: -1}},
	}

	for {
		err := createTopic(ctx, client, request)
		if err == nil {
			return nil
		}

		slog.WarnContext(ctx, "waiting for kafka topic", "topic", topic, "error", err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(coordinatorBackoff):
		}
	}
}

func createTopic(ctx context.Context, client *kafka.Client, request *kafka.CreateTopicsRequest) error {
	response, err := client.CreateTopics(ctx, request)
	if err != nil {
		return err
	}

	for _, err := range response.Errors {
		if err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
			return err
		}
	}

	return nil
}
