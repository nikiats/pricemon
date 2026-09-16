package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/event"
)

type dealService interface {
	ProcessDeal(ctx context.Context, deal model.Deal) (model.Rejection, error)
}

type Consumer struct {
	reader  *kafka.Reader
	service dealService
}

func New(brokers []string, topic, groupID string, service dealService) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			Topic:   topic,
			GroupID: groupID,
		}),
		service: service,
	}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			return fmt.Errorf("fetch message: %w", err)
		}

		if err := c.handle(ctx, message); err != nil {
			return err
		}

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit message: %w", err)
		}
	}
}

func (c *Consumer) handle(ctx context.Context, message kafka.Message) error {
	var deal event.Deal
	if err := json.Unmarshal(message.Value, &deal); err != nil {
		slog.WarnContext(ctx, "skip malformed deal",
			"partition", message.Partition, "offset", message.Offset, "error", err)
		return nil
	}

	rejection, err := c.service.ProcessDeal(ctx, toDeal(deal))
	if err != nil {
		return fmt.Errorf("process deal: %w", err)
	}

	if rejection != model.Accepted {
		slog.InfoContext(ctx, "deal rejected", "item", deal.Item, "reason", string(rejection))
		return nil
	}

	slog.InfoContext(ctx, "deal accepted",
		"item", deal.Item,
		"buyPlatform", deal.BuyPlatform,
		"buyPrice", deal.BuyPrice,
		"sellPlatform", deal.SellPlatform,
		"sellPrice", deal.SellPrice,
		"profit", deal.SellPrice-deal.BuyPrice,
	)

	return nil
}

func (c *Consumer) Close() error {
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
