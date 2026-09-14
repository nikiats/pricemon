package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"

	"pricemon/internal/event"
	"pricemon/internal/pricemon/model"
)

const batchTimeout = 10 * time.Millisecond

type Publisher struct {
	writer *kafka.Writer
}

func New(brokers []string, topic string) *Publisher {
	return &Publisher{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafka.Hash{},
			BatchTimeout:           batchTimeout,
			RequiredAcks:           kafka.RequireAll,
			AllowAutoTopicCreation: true,
		},
	}
}

func (p *Publisher) PublishDeals(ctx context.Context, deals []model.Deal) error {
	if len(deals) == 0 {
		return nil
	}

	messages := make([]kafka.Message, 0, len(deals))
	for _, deal := range deals {
		value, err := json.Marshal(event.Deal{
			Item:         deal.Item.Name,
			BuyPlatform:  deal.BuyPlatform.Name,
			SellPlatform: deal.SellPlatform.Name,
			BuyPrice:     deal.BuyPrice,
			SellPrice:    deal.SellPrice,
			ActualAt:     deal.ActualAt,
		})
		if err != nil {
			return fmt.Errorf("marshal deal: %w", err)
		}

		messages = append(messages, kafka.Message{
			Key:   []byte(deal.Item.Name),
			Value: value,
		})
	}

	if err := p.writer.WriteMessages(context.WithoutCancel(ctx), messages...); err != nil {
		return fmt.Errorf("write deals: %w", err)
	}

	return nil
}

func (p *Publisher) Close() error {
	return p.writer.Close()
}
