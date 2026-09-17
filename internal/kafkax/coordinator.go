package kafkax

import (
	"context"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	coordinatorTimeout = 10 * time.Second
	coordinatorBackoff = 2 * time.Second
)

func AwaitCoordinator(ctx context.Context, brokers []string, groupID string) error {
	client := &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: coordinatorTimeout}

	for {
		err := probeCoordinator(ctx, client, groupID)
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
