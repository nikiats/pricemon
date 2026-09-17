package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/event"
	"pricemon/internal/kafkax"
)

const capacityRecheckInterval = time.Second

var errClosed = errors.New("consumer is closed")

type dealService interface {
	FailExpiredTasks(ctx context.Context) error
	HasTradeCapacity(ctx context.Context) (bool, error)
	OpenTrade(ctx context.Context, deal model.Deal) (model.DealResult, error)
	TradeFinished() <-chan struct{}
}

type Consumer struct {
	config  kafka.ReaderConfig
	service dealService

	mu     sync.Mutex
	reader *kafka.Reader
	closed bool
}

func New(brokers []string, topic, groupID string, service dealService) *Consumer {
	return &Consumer{
		config: kafka.ReaderConfig{
			Brokers:     brokers,
			Topic:       topic,
			GroupID:     groupID,
			Logger:      kafkax.Logger(),
			ErrorLogger: kafkax.ErrorLogger(),
		},
		service: service,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	if err := kafkax.EnsureTopic(ctx, c.config.Brokers, c.config.Topic); err != nil {
		return err
	}

	if err := kafkax.AwaitCoordinator(ctx, c.config.Brokers, c.config.GroupID); err != nil {
		return err
	}

	reader, err := c.openReader()
	if err != nil {
		return err
	}

	var pending *kafka.Message

	for {
		if err := c.awaitCapacity(ctx); err != nil {
			return err
		}

		if pending == nil {
			message, err := reader.FetchMessage(ctx)
			if err != nil {
				return fmt.Errorf("fetch message: %w", err)
			}
			pending = &message
		}

		deferred, err := c.handle(ctx, *pending)
		if err != nil {
			return err
		}
		if deferred {
			continue
		}

		if err := reader.CommitMessages(ctx, *pending); err != nil {
			return fmt.Errorf("commit message: %w", err)
		}
		pending = nil
	}
}

func (c *Consumer) awaitCapacity(ctx context.Context) error {
	for {
		if err := c.service.FailExpiredTasks(ctx); err != nil {
			return err
		}

		free, err := c.service.HasTradeCapacity(ctx)
		if err != nil {
			return err
		}
		if free {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.service.TradeFinished():
		case <-time.After(capacityRecheckInterval):
		}
	}
}

func (c *Consumer) handle(ctx context.Context, message kafka.Message) (bool, error) {
	var payload event.Deal
	if err := json.Unmarshal(message.Value, &payload); err != nil {
		slog.WarnContext(ctx, "skip malformed deal",
			"partition", message.Partition, "offset", message.Offset, "error", err)
		return false, nil
	}

	deal := toDeal(payload)

	result, err := c.service.OpenTrade(ctx, deal)
	if err != nil {
		return false, err
	}

	switch result.Outcome {
	case model.DealDeferred:
		return true, nil
	case model.DealRejected:
		slog.InfoContext(ctx, "deal rejected", "item", deal.Item, "reason", string(result.Rejection))
	case model.DealOpened:
		slog.InfoContext(ctx, "trade opened",
			"trade", result.TradeID,
			"item", deal.Item,
			"buyPlatform", deal.BuyPlatform,
			"buyPrice", deal.BuyPrice,
			"sellPlatform", deal.SellPlatform,
			"sellPrice", deal.SellPrice,
			"profit", deal.Profit(),
		)
	}

	return false, nil
}

func (c *Consumer) openReader() (*kafka.Reader, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, errClosed
	}

	c.reader = kafka.NewReader(c.config)
	return c.reader, nil
}

func (c *Consumer) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.closed = true
	if c.reader == nil {
		return nil
	}

	return c.reader.Close()
}

func toDeal(deal event.Deal) model.Deal {
	return model.Deal{
		Item:         deal.Item,
		BuyPlatform:  deal.BuyPlatform,
		SellPlatform: deal.SellPlatform,
		BuyPrice:     deal.BuyPrice,
		SellPrice:    deal.SellPrice,
		ActualAt:     deal.ActualAt,
	}
}
