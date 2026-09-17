package consumer

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	readinessTimeout = 10 * time.Second
	readinessBackoff = 2 * time.Second
)

func awaitTopic(ctx context.Context, brokers []string, topic string) error {
	client := brokerClient(brokers)

	request := &kafka.CreateTopicsRequest{
		Addr:   client.Addr,
		Topics: []kafka.TopicConfig{{Topic: topic, NumPartitions: -1, ReplicationFactor: -1}},
	}

	return retry(ctx, "waiting for kafka topic", slog.String("topic", topic), func() error {
		return createTopic(ctx, client, request)
	})
}

func awaitCoordinator(ctx context.Context, brokers []string, groupID string) error {
	client := brokerClient(brokers)

	return retry(ctx, "waiting for kafka group coordinator", slog.String("group", groupID), func() error {
		return probeCoordinator(ctx, client, groupID)
	})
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

func probeCoordinator(ctx context.Context, client *kafka.Client, groupID string) error {
	found, err := client.FindCoordinator(ctx, &kafka.FindCoordinatorRequest{
		Addr:    client.Addr,
		Key:     groupID,
		KeyType: kafka.CoordinatorKeyTypeConsumer,
	})
	if err != nil {
		return err
	}
	if found.Error != nil {
		return found.Error
	}

	address := net.JoinHostPort(found.Coordinator.Host, strconv.Itoa(found.Coordinator.Port))

	described, err := client.DescribeGroups(ctx, &kafka.DescribeGroupsRequest{
		Addr:     kafka.TCP(address),
		GroupIDs: []string{groupID},
	})
	if err != nil {
		return err
	}

	for _, group := range described.Groups {
		if group.Error != nil {
			return group.Error
		}
	}

	return nil
}

func retry(ctx context.Context, message string, subject slog.Attr, attempt func() error) error {
	for {
		err := attempt()
		if err == nil {
			return nil
		}

		slog.WarnContext(ctx, message, subject, slog.Any("error", err))

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(readinessBackoff):
		}
	}
}

func brokerClient(brokers []string) *kafka.Client {
	return &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: readinessTimeout}
}
