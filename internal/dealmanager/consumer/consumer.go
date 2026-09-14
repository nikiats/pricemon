package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/segmentio/kafka-go"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/event"
)

type dealService interface {
	ProcessDeal(ctx context.Context, deal model.Deal) error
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

		var deal event.Deal
		if err := json.Unmarshal(message.Value, &deal); err != nil {
			log.Printf("skip malformed deal at partition %d offset %d: %v", message.Partition, message.Offset, err)
		} else if err := c.service.ProcessDeal(ctx, toDeal(deal)); err != nil {
			return fmt.Errorf("process deal: %w", err)
		}

		if err := c.reader.CommitMessages(ctx, message); err != nil {
			return fmt.Errorf("commit message: %w", err)
		}
	}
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
