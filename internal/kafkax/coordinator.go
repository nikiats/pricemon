package kafkax

import (
	"context"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	coordinatorTimeout = 10 * time.Second
	coordinatorBackoff = 2 * time.Second
)

func AwaitCoordinator(ctx context.Context, brokers []string, groupID string) error {
	client := &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: coordinatorTimeout}

	request := &kafka.FindCoordinatorRequest{
		Addr:    client.Addr,
		Key:     groupID,
		KeyType: kafka.CoordinatorKeyTypeConsumer,
	}

	for {
		err := findCoordinator(ctx, client, request)
		if err == nil {
			return nil
		}

		slog.WarnContext(ctx, "waiting for kafka group coordinator", "group", groupID, "error", err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(coordinatorBackoff):
		}
	}
}

func findCoordinator(ctx context.Context, client *kafka.Client, request *kafka.FindCoordinatorRequest) error {
	response, err := client.FindCoordinator(ctx, request)
	if err != nil {
		return err
	}

	return response.Error
}
